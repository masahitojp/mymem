package p278

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p277"
	"sync/atomic"
	p "unsafe"
)

func Fn190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, b, e, f, n, o, q, g, r, h, c, s, j, t, w i
	var k i
	if l0 != 0 {
		goto b
	}
	d = l1 + 216
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if b == 0 {
		return 0
	}
	e = 0
	f = Fn564(m, l0, l1, l2, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 1 {
		goto d
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 522226, 345, 68575)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, f, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
b:
	d = l0 + 1768
	goto c
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if h != 0 {
		j = h
		goto e
	}
	c = Fn4780(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = c
	if c == 0 {
		k = e
		goto f
	}
	j = c
e:
	t = Fn4792(m, j, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = base.B2i32(t != 0)
f:
	return k
a:
	return 0
}
func Fn562(m *base.Module, l0 int32) {
	var a, k, l, b, n, o, c, q, r, d, s, t, e, u, v, f i
	var w, x, g, y, z, h, A, B, j, C, D i
	_, _, _, _, _, _, _, _, _ = k, n, q, s, u, w, y, A, C
	a = 0
	k = Fn553(m, l0, a, a, a, a)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	n = Fn553(m, l0, b, b, b, 1)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	q = Fn553(m, l0, c, c, c, 2)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	s = Fn553(m, l0, d, d, d, 3)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	u = Fn553(m, l0, e, e, e, 4)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	w = Fn553(m, l0, f, f, f, 5)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	y = Fn553(m, l0, g, g, g, 6)
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	A = Fn553(m, l0, h, h, h, 7)
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	C = Fn553(m, l0, j, j, j, 8)
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
}
func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, b, e, h, j, c, k, f, l, n, d i
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	if e != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 524123, 183, 122807)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 20, 290, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	if f != 0 {
		goto d
	}
	d = 0
	goto b
a:
	return 0
d:
	l = Fn508(m, l0, l1, l2, l3, l4, l5, b+12, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto b
}
func Fn1654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, j, b, e, f, k, l, g, n, o, h, q, r, d i
	c = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	if l0 == c {
		d = c
		goto a
	}
	e = b + 8
	f = b + 12
	if e == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
d:
	if f == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l
e:
	if l3 == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+12))
	if g == 0 {
		goto b
	}
	n = Fn3817(m, l1, l2, 43428, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		d = c
		goto a
	}
b:
	h = *I(p.Add(a, v(u(b))+8))
	if h == 0 {
		goto f
	}
	q = Fn3817(m, l1, l2, 532576, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		d = c
		goto a
	}
f:
	d = 1
a:
	m.G0 = b + 16
	return d
c:
	return 0
}
func Fn1992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, j, f, k, l, n, o, g, q, r, s, t, w, b, h i
	var x, y, z, d i
	_ = y
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e != 0 {
		f = e
		goto d
	}
	c = Fn1366(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	if c == 0 {
		goto b
	}
	f = c
d:
	k = Fn7015(m, l0, f, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 1 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n != 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+12))
	g = Fn2036(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = g
	if g == 0 {
		goto b
	}
e:
	r = Fn1993(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = 1
		goto c
	}
b:
	t = *I(p.Add(a, v(u(l0))+20))
	Fn1360(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	*I(p.Add(a, v(u(l0))+20)) = b
	h = *I(p.Add(a, v(u(l0))+16))
	if h == b {
		d = b
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+12))
	y = Fn2064(m, x, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = b
c:
	return d
a:
	return 0
}
func Fn1995(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, c, j, k, d, l, n, e, o, q, r i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 520677, 424, 27499)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786690, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 172, 4)))
	if d != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 520677, 429, 27499)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 786689, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
d:
	q = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, h, j, k, d, l, e, n, o, q, r, f, s, t, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c != 0 {
		e = c
		goto b
	}
	b = Fn1366(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = b
	if b != 0 {
		e = b
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520677, 1001, 43322)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 524291, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	n = Fn1374(m, l1, l2, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 520677, 1005, 43322)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 524291, f, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	g = 1
	*I(p.Add(a, v(u(l0))+56)) = t + g
	return g
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, l, n, e, f, o, g j
	var a, c, h, q i
	d = 0
	a = 0
	for {
		if a == 56 {
			break
		}
		l = j(*U(p.Add(b, base.MemoryEA(m, v(u(l1+a)), 0, 4))))
		n = j(*U(p.Add(b, base.MemoryEA(m, v(u(l2+a)), 0, 4))))
		e = d + l - n
		*U(p.Add(b, base.MemoryEA(m, v(u(l0+a)), 0, 4))) = u(e)
		d = e >> 32
		a = a + 4
		continue
		break
	}
	f = 0
	c = 0
	for {
		if c == 56 {
			break
		}
		h = l0 + c
		o = j(*U(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 4))))
		q = *I(p.Add(b, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4)))
		g = f + o + base.I64_extend_i32_u(q&(l3+base.I32_wrap_i64(d)))
		*U(p.Add(b, u(h))) = u(g)
		f = j(v(g) >> 32)
		c = c + 4
		continue
		break
	}
	return
}
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, f, n, b, o, g, q, c, r, e, d, s, t, h, w, j i
	var k, x i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l != 16 {
		d = 0
		goto b
	}
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == f {
		d = f
		goto b
	}
	b = Fn1098(m, 9490580, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		d = 0
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = Fn1077(m, g)
	a = m.M
	if l1 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
d:
	if l2 == 0 {
		goto c
	}
	r = Fn1078(m, g)
	a = m.M
	if l3 < c {
		goto e
	}
	e = c
f:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, l2, r, e)
c:
	if c != -1 {
		j = c
		k = b
		goto g
	}
	d = b
b:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 532251, 203, 77469)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 13, 109, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = -1
	k = d
g:
	Fn1129(m, k, 9490580)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return j
	}
a:
	return 0
e:
	e = l3
	goto f
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, q, b, r, s, t, e, h, w, j, k, l, g, f, x i
	var y, z, n, A, c, B, C i
	o = m.G0
	d = o - 48
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	b = Fn3127(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	h = l3 + -2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	j = Fn4797(m, w)
	a = m.M
	if e < j {
		goto e
	}
	k = e
f:
	if u(k) <= u(h) {
		c = e
		goto a
	}
	l = Fn4615(m, b)
	a = m.M
	if l != 0 {
		goto g
	}
	n = 0
h:
	if n == 0 {
		c = e
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+h<<2)), 0, 4)))
	c = A
a:
	B = Fn3181(m, l0, l1, l2, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = d + 48
		return B
	}
b:
	return 0
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	c = t
	goto a
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = s
	goto a
e:
	k = j
	goto f
g:
	g = d
	f = 0
i:
	if l == f {
		n = 1
		goto h
	}
	x = *I(p.Add(a, v(u(b))+76))
	y = Fn4798(m, x, f)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = z
	g = g + 4
	f = f + 1
	goto i
}
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, j, k, w, l, d, n, o, e, f, g, q, x, r, y i
	var s, z, A, h i
	t = m.G0
	c = t - 80
	m.G0 = c
	if l0 != 0 {
		l = l0
		goto d
	}
	j = 0
	k = Fn3537(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if k == 0 {
		h = j
		goto a
	}
	l = k
d:
	d = c + 16
	base.MemoryFill(m, d, i(0), i(64))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*I(p.Add(a, v(u(c))+8)) = 64
	n = 63
	if u(l2) < u(n) {
		goto e
	}
	o = n
f:
	if l1 == 0 {
		goto b
	}
	e = d
	f = l1
	g = o
g:
	if g == 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if q == 0 {
		goto b
	}
	x = q & 223
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(x)
	r = 1
	e = e + r
	f = f + r
	g = g + -1
	goto g
a:
	m.G0 = c + 80
	return h
c:
	return 0
e:
	o = l2
	goto f
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	s = Fn3529(m, y, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if s == 0 {
		h = 0
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	h = A
	goto a
b:
	goto h
}
func Fn3583(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	_ = c
	c = Fn4030(m, 17637664, 1052)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	switch l0 + -1001 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		b = 253726
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	default:
	}
k:
	b = 0
e:
	return b
a:
	return 0
j:
	return 474549
i:
	f = 0
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 17637408, 1))))
	if g == f {
		goto k
	}
	return 17637417
h:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17637668, 4)))
	return e
g:
	return 9500694
f:
	return 1089853
d:
	return 150472
c:
	return 1061756
b:
	return 304675
}
func Fn3803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, j, k i
	b = Fn3731(m, 40, 530304, 55)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+4)) = l4
	*I(p.Add(a, u(b))) = l1
	c = i(u(l3+7) >> 3)
	*I(p.Add(a, v(u(b))+8)) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	if l5 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = e + c
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = Fn4792(m, g, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h <= 0 {
		goto d
	}
	return b
a:
	return 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = f + c
	goto c
d:
	Fn3734(m, b, 530304, 68)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn3865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, c, k, l, n, o i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 523578, 1478, 313143)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 15, 786690, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == l3 {
		goto d
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 523578, 1482, 313143)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 129, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
d:
	if l2 == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	return 1
}
func Fn3886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j, k, l, b i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 529317, 38, 383604)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 786690, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
c:
	Fn3884(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 1
	if l2 == 0 {
		goto d
	}
	h = Fn3750(m, l1, l2, 529317, 43)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = h
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	if b != 0 {
		goto f
	}
	return 0
a:
	return 0
d:
	k = Fn3730(m, 1, 529317, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
	goto e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	return 1
}
func Fn3993(m *base.Module, l0 int32) {
	a := m.M
	var n, c, o, q, r, j, s, e, k, l, b, f, g, t, w, x i
	var d, y, h, z, A, B, C, D i
	_, _ = A, D
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn3934(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	r = Fn9564(m, q)
	a = m.M
	if base.B2i32(r == 0) == 0 {
		goto d
	}
	j = *I(p.Add(a, v(u(c))+8))
	if j != 0 {
		goto e
	}
	e = -1
f:
	k = 0
	if k < e {
		goto g
	}
	l = k
h:
	b = 0
i:
	if l == b {
		goto j
	}
	f = *I(p.Add(a, v(u(c))+8))
	g = 0
	if f == g {
		d = g
		goto a
	}
	if b < 0 {
		d = g
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t <= b {
		d = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+b<<2)), 0, 4)))
	d = x
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y != l0 {
		goto k
	}
	h = *I(p.Add(a, v(u(c))+8))
	if h == 0 {
		goto b
	}
	if b < 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if z <= b {
		goto b
	}
	A = Fn4787(m, h, b)
	a = m.M
b:
	Fn3734(m, d, 529502, 2260)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
j:
	C = *I(p.Add(a, v(u(c))+16))
	D = Fn9562(m, C)
	a = m.M
d:
	return
c:
	return
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e = s
	goto f
g:
	l = e
	goto h
k:
	b = b + 1
	goto i
}
func Fn5004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, n, d, o, q, r, s i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if e != 64 {
		goto b
	}
	f = Fn4952(m, l0, l1+1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
c:
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 530282, 56, 398631)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 34, 150, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
b:
	h = Fn5303(m, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = h
		goto c
	}
a:
	return 0
d:
	d = Fn5242(m, 0, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, u(l1))))
	if q != 64 {
		goto e
	}
	Fn4953(m, l0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return d
e:
	Fn4796(m, b, 459)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return d
}
func Fn5230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, r, c, s, f, t, g, h, j, e, l, w, n, x, y i
	var o, z, q, d i
	_ = s
	if l2 == 0 {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	k = b & 2
	if k == 0 {
		goto g
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 1))))
	if r&4 == 0 {
		goto b
	}
g:
	if b&1 == 0 {
		goto h
	}
	h = i(u(b)>>4) & 1
d:
	return h
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if j&2 == 0 {
		goto i
	}
	e = 0
	if j&4 == e {
		d = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4)))
	if l == 0 {
		d = e
		goto a
	}
	if l&-193 != 0 {
		d = e
		goto a
	}
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	if w != 64 {
		goto e
	}
	n = Fn5372(m, l1, 126, -1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto k
	}
	if n < 0 {
		goto l
	}
	y = *I(p.Add(a, v(u(l1))+56))
	o = Fn5434(m, y, n)
	a = m.M
	if o != 0 {
		goto m
	}
	q = 0
n:
	if q == 0 {
		d = 0
		goto a
	}
l:
	return 1
c:
	h = g
	goto d
b:
	g = 0
	goto c
h:
	c = 8256
	s = base.B2i32(b&c == c)
	if b&c == c {
		goto o
	}
	f = 4
p:
	if b&c == c {
		g = f
		goto c
	}
	if k != 0 {
		g = f
		goto c
	}
	if b&8 == 0 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 1))))
	if t&7 == 0 {
		goto b
	}
	h = 5
	goto d
o:
	f = 3
	goto p
a:
	return d
e:
	d = 0
	goto a
i:
	if j&4 == 0 {
		goto e
	}
	goto j
k:
	return 0
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = base.B2i32(0 < z)
	goto n
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, d, j, e, k, l, f, n, o, q, r, g, b, s i
	h = m.G0
	c = h - 32
	m.G0 = c
	d = Fn2612(m, l1, 1072115, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = 0
	k = Fn5602(m, l0, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
c:
	if k < 0 {
		b = e
		goto a
	}
	if d == 0 {
		b = e
		goto a
	}
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = Fn2624(m, n, o, c, f, d, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		b = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l3 == 0 {
		b = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 1
	b = g
a:
	Fn2603(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 32
		return b
	}
b:
	return 0
}
func Fn5917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o, q, r i
	b = l0 + 16
	if l2 == 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
		return base.B2i32(d == 0)
	}
	if l1 != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if e != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 521069, 120, 232416)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 240, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if l&1 == 0 {
		goto d
	}
	n = Fn5907(m, b, l2, l1, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return base.B2i32(0 < n)
c:
	j = Fn5905(m, b, l2, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return base.B2i32(j == 1)
	}
a:
	return 0
d:
	q = Fn5910(m, b, l2, l1, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return base.B2i32(0 < q)
}
func Fn5971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, a1, b, bJ, F, h, j, k, G, H, ap, J, aq, K, ar, a2 i
	var as, at, q, D, au, bK, bL, a3, bM, bN, bO, av, bP, a4, bQ, a5 i
	var a6, L, N, O, P, Q, a7, R, a8, a9, ba, bb, w, aw, r, ax i
	var bR, bS, bT, bU, bV, ay, az, aA, aB, bW, bc, bd, S, T, U, V i
	var W, be, X, bf, bg, bh, bi, x, aC, e, aD, bX, bY, bZ, b0, b1 i
	var aE, aF, aG, y, aH, b2, b3, b4, b5, b6, bj, b7, bk, b8, bl, bm i
	var b9, bn, g, d, Y, l, n, o, Z, aa, aI, ab, aJ, ac, aK, bo i
	var aL, aM, s, E, aN, ca, cb, bp, cc, cd, ce, aO, cf, bq, cg, br i
	var bs, ad, ae, af, ag, ah, bt, ai, bu, bv, bw, bx, z, aP, t, aQ i
	var ch, ci, cj, ck, cl, aR, aS, aT, aU, cm, by, bz, aj, ak, al, am i
	var an, bA, ao, bB, bC, bD, bE, A, aV, f, aW, cn, co, cp, cq, cr i
	var aX, aY, aZ, C, a0, cs, ct, cu, cv, cw, bF, cx, bG, cy, bH, bI i
	_ = b9
	c = l0 + 128
	a1 = i(u(l2) >> 1)
	b = a1 << 3
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if bJ&2 == 0 {
		goto g
	}
	if l1 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if b == 128 {
		goto c
	}
	if b == 256 {
		goto c
	}
	if b == 192 {
		goto c
	}
h:
	bn = 793
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 4))) = bn
	g = l1 + a1
	d = l0 + 376
	if g == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if b == 128 {
		goto d
	}
	if b == 256 {
		goto d
	}
	if b == 192 {
		goto d
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4))) = 0
	*I(p.Add(a, v(u(l0))+628)) = d
	*I(p.Add(a, v(u(l0))+624)) = l0 + 128
	*I(p.Add(a, v(u(l0))+636)) = 793
	return 1
g:
	b9 = Fn2638(m, l1, b, c)
	a = m.M
	bn = 794
	goto i
a:
	goto h
c:
	if b != 128 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 10
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = 24
	j = 65280
	k = 8
	G = F<<(uint(h)%32) | F&j<<(uint(k)%32) | (i(u(F)>>(uint(k)%32))&j | i(u(F)>>(uint(h)%32)))
	*I(p.Add(a, u(c))) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ap = H<<(uint(h)%32) | H&j<<(uint(k)%32) | (i(u(H)>>(uint(k)%32))&j | i(u(H)>>(uint(h)%32)))
	*I(p.Add(a, v(u(c))+4)) = ap
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aq = J<<(uint(h)%32) | J&j<<(uint(k)%32) | (i(u(J)>>(uint(k)%32))&j | i(u(J)>>(uint(h)%32)))
	*I(p.Add(a, v(u(c))+8)) = aq
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ar = K<<(uint(h)%32) | K&j<<(uint(k)%32) | (i(u(K)>>(uint(k)%32))&j | i(u(K)>>(uint(h)%32)))
	*I(p.Add(a, v(u(c))+12)) = ar
	if b != 128 {
		goto l
	}
	a2 = G
	as = 9479440
	at = -160
m:
	q = c + at
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q+172)), 0, 4)))
	au = 1020
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(D)>>14)&au)), 9475347, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(D)>>6)&au)), 9476370, 1))))
	a3 = 16
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(D&255<<2)), 9477393, 1))))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(D)>>22)&au)), 9478416, 1))))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	av = bK<<24 ^ a2 ^ bL<<(uint(a3)%32) ^ bM<<8 ^ bN ^ bO
	*I(p.Add(a, base.MemoryEA(m, v(u(q+176)), 0, 4))) = av
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(q+164)), 0, 4)))
	a4 = bP ^ av
	*I(p.Add(a, base.MemoryEA(m, v(u(q+180)), 0, 4))) = a4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(q+168)), 0, 4)))
	a5 = bQ ^ a4
	*I(p.Add(a, base.MemoryEA(m, v(u(q+184)), 0, 4))) = a5
	*I(p.Add(a, base.MemoryEA(m, v(u(q+188)), 0, 4))) = a5 ^ D
	a6 = at + a3
	if a6 != 0 {
		a2 = av
		as = as + 4
		at = a6
		goto m
	}
n:
	goto a
k:
	if b == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 12
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 14
	goto e
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	N = 24
	O = 65280
	P = 8
	*I(p.Add(a, v(u(c))+16)) = L<<(uint(N)%32) | L&O<<(uint(P)%32) | (i(u(L)>>(uint(P)%32))&O | i(u(L)>>(uint(N)%32)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	a7 = Q<<(uint(N)%32) | Q&O<<(uint(P)%32) | (i(u(Q)>>(uint(P)%32))&O | i(u(Q)>>(uint(N)%32)))
	*I(p.Add(a, v(u(c))+20)) = a7
	if b != 192 {
		goto o
	}
	R = -168
	a8 = G
	a9 = ar
	ba = ap
	bb = aq
	w = a7
	aw = 9479440
p:
	r = c + R
	ax = 1020
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>14)&ax)), 9475347, 1))))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>6)&ax)), 9476370, 1))))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(w&255<<2)), 9477393, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>22)&ax)), 9478416, 1))))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ay = bR<<24 ^ a8 ^ bS<<16 ^ bT<<8 ^ bU ^ bV
	*I(p.Add(a, base.MemoryEA(m, v(u(r+192)), 0, 4))) = ay
	az = ba ^ ay
	*I(p.Add(a, base.MemoryEA(m, v(u(r+196)), 0, 4))) = az
	aA = bb ^ az
	*I(p.Add(a, base.MemoryEA(m, v(u(r+200)), 0, 4))) = aA
	aB = a9 ^ aA
	*I(p.Add(a, base.MemoryEA(m, v(u(r+204)), 0, 4))) = aB
	if R == 0 {
		goto n
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(r+184)), 0, 4)))
	bc = bW ^ aB
	*I(p.Add(a, base.MemoryEA(m, v(u(r+208)), 0, 4))) = bc
	bd = bc ^ w
	*I(p.Add(a, base.MemoryEA(m, v(u(r+212)), 0, 4))) = bd
	R = R + 24
	a8 = ay
	a9 = aB
	ba = az
	bb = aA
	w = bd
	aw = aw + 4
	goto p
o:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	T = 24
	U = 65280
	V = 8
	*I(p.Add(a, v(u(c))+24)) = S<<(uint(T)%32) | S&U<<(uint(V)%32) | (i(u(S)>>(uint(V)%32))&U | i(u(S)>>(uint(T)%32)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	be = W<<(uint(T)%32) | W&U<<(uint(V)%32) | (i(u(W)>>(uint(V)%32))&U | i(u(W)>>(uint(T)%32)))
	*I(p.Add(a, v(u(c))+28)) = be
	if b != 256 {
		goto a
	}
	X = -192
	bf = G
	bg = ar
	bh = ap
	bi = aq
	x = be
	aC = 9479440
q:
	e = c + X
	aD = 1020
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>14)&aD)), 9475347, 1))))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>6)&aD)), 9476370, 1))))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x&255<<2)), 9477393, 1))))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(x)>>22)&aD)), 9478416, 1))))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aE = bX<<24 ^ bf ^ bY<<16 ^ bZ<<8 ^ b0 ^ b1
	*I(p.Add(a, base.MemoryEA(m, v(u(e+224)), 0, 4))) = aE
	aF = bh ^ aE
	*I(p.Add(a, base.MemoryEA(m, v(u(e+228)), 0, 4))) = aF
	aG = bi ^ aF
	*I(p.Add(a, base.MemoryEA(m, v(u(e+232)), 0, 4))) = aG
	y = bg ^ aG
	*I(p.Add(a, base.MemoryEA(m, v(u(e+236)), 0, 4))) = y
	if X == 0 {
		goto a
	}
	aH = 1020
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>22)&aH)), 9475347, 1))))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(e+208)), 0, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>14)&aH)), 9476370, 1))))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>6)&aH)), 9477393, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y&255<<2)), 9478416, 1))))
	bj = b2<<24 ^ b3 ^ b4<<16 ^ b5<<8 ^ b6
	*I(p.Add(a, base.MemoryEA(m, v(u(e+240)), 0, 4))) = bj
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(e+212)), 0, 4)))
	bk = b7 ^ bj
	*I(p.Add(a, base.MemoryEA(m, v(u(e+244)), 0, 4))) = bk
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(e+216)), 0, 4)))
	bl = b8 ^ bk
	*I(p.Add(a, base.MemoryEA(m, v(u(e+248)), 0, 4))) = bl
	bm = bl ^ x
	*I(p.Add(a, base.MemoryEA(m, v(u(e+252)), 0, 4))) = bm
	X = X + 32
	bf = aE
	bg = y
	bh = aF
	bi = aG
	x = bm
	aC = aC + 4
	goto q
b:
	goto j
d:
	if b != 128 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4))) = 10
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = 24
	n = 65280
	o = 8
	Z = Y<<(uint(l)%32) | Y&n<<(uint(o)%32) | (i(u(Y)>>(uint(o)%32))&n | i(u(Y)>>(uint(l)%32)))
	*I(p.Add(a, u(d))) = Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aI = aa<<(uint(l)%32) | aa&n<<(uint(o)%32) | (i(u(aa)>>(uint(o)%32))&n | i(u(aa)>>(uint(l)%32)))
	*I(p.Add(a, v(u(d))+4)) = aI
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aJ = ab<<(uint(l)%32) | ab&n<<(uint(o)%32) | (i(u(ab)>>(uint(o)%32))&n | i(u(ab)>>(uint(l)%32)))
	*I(p.Add(a, v(u(d))+8)) = aJ
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aK = ac<<(uint(l)%32) | ac&n<<(uint(o)%32) | (i(u(ac)>>(uint(o)%32))&n | i(u(ac)>>(uint(l)%32)))
	*I(p.Add(a, v(u(d))+12)) = aK
	if b != 128 {
		goto s
	}
	bo = Z
	aL = 9479440
	aM = -160
t:
	s = d + aM
	E = *I(p.Add(a, base.MemoryEA(m, v(u(s+172)), 0, 4)))
	aN = 1020
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(E)>>14)&aN)), 9475347, 1))))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(E)>>6)&aN)), 9476370, 1))))
	bp = 16
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(E&255<<2)), 9477393, 1))))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(E)>>22)&aN)), 9478416, 1))))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aO = ca<<24 ^ bo ^ cb<<(uint(bp)%32) ^ cc<<8 ^ cd ^ ce
	*I(p.Add(a, base.MemoryEA(m, v(u(s+176)), 0, 4))) = aO
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(s+164)), 0, 4)))
	bq = cf ^ aO
	*I(p.Add(a, base.MemoryEA(m, v(u(s+180)), 0, 4))) = bq
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(s+168)), 0, 4)))
	br = cg ^ bq
	*I(p.Add(a, base.MemoryEA(m, v(u(s+184)), 0, 4))) = br
	*I(p.Add(a, base.MemoryEA(m, v(u(s+188)), 0, 4))) = br ^ E
	bs = aM + bp
	if bs != 0 {
		bo = aO
		aL = aL + 4
		aM = bs
		goto t
	}
u:
	goto b
r:
	if b == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4))) = 12
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4))) = 14
	goto f
s:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ae = 24
	af = 65280
	ag = 8
	*I(p.Add(a, v(u(d))+16)) = ad<<(uint(ae)%32) | ad&af<<(uint(ag)%32) | (i(u(ad)>>(uint(ag)%32))&af | i(u(ad)>>(uint(ae)%32)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	bt = ah<<(uint(ae)%32) | ah&af<<(uint(ag)%32) | (i(u(ah)>>(uint(ag)%32))&af | i(u(ah)>>(uint(ae)%32)))
	*I(p.Add(a, v(u(d))+20)) = bt
	if b != 192 {
		goto v
	}
	ai = -168
	bu = Z
	bv = aK
	bw = aI
	bx = aJ
	z = bt
	aP = 9479440
w:
	t = d + ai
	aQ = 1020
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(z)>>14)&aQ)), 9475347, 1))))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(z)>>6)&aQ)), 9476370, 1))))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(z&255<<2)), 9477393, 1))))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(z)>>22)&aQ)), 9478416, 1))))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aR = ch<<24 ^ bu ^ ci<<16 ^ cj<<8 ^ ck ^ cl
	*I(p.Add(a, base.MemoryEA(m, v(u(t+192)), 0, 4))) = aR
	aS = bw ^ aR
	*I(p.Add(a, base.MemoryEA(m, v(u(t+196)), 0, 4))) = aS
	aT = bx ^ aS
	*I(p.Add(a, base.MemoryEA(m, v(u(t+200)), 0, 4))) = aT
	aU = bv ^ aT
	*I(p.Add(a, base.MemoryEA(m, v(u(t+204)), 0, 4))) = aU
	if ai == 0 {
		goto u
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(t+184)), 0, 4)))
	by = cm ^ aU
	*I(p.Add(a, base.MemoryEA(m, v(u(t+208)), 0, 4))) = by
	bz = by ^ z
	*I(p.Add(a, base.MemoryEA(m, v(u(t+212)), 0, 4))) = bz
	ai = ai + 24
	bu = aR
	bv = aU
	bw = aS
	bx = aT
	z = bz
	aP = aP + 4
	goto w
v:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	ak = 24
	al = 65280
	am = 8
	*I(p.Add(a, v(u(d))+24)) = aj<<(uint(ak)%32) | aj&al<<(uint(am)%32) | (i(u(aj)>>(uint(am)%32))&al | i(u(aj)>>(uint(ak)%32)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	bA = an<<(uint(ak)%32) | an&al<<(uint(am)%32) | (i(u(an)>>(uint(am)%32))&al | i(u(an)>>(uint(ak)%32)))
	*I(p.Add(a, v(u(d))+28)) = bA
	if b != 256 {
		goto b
	}
	ao = -192
	bB = Z
	bC = aK
	bD = aI
	bE = aJ
	A = bA
	aV = 9479440
x:
	f = d + ao
	aW = 1020
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(A)>>14)&aW)), 9475347, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(A)>>6)&aW)), 9476370, 1))))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(A&255<<2)), 9477393, 1))))
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(A)>>22)&aW)), 9478416, 1))))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aX = cn<<24 ^ bB ^ co<<16 ^ cp<<8 ^ cq ^ cr
	*I(p.Add(a, base.MemoryEA(m, v(u(f+224)), 0, 4))) = aX
	aY = bD ^ aX
	*I(p.Add(a, base.MemoryEA(m, v(u(f+228)), 0, 4))) = aY
	aZ = bE ^ aY
	*I(p.Add(a, base.MemoryEA(m, v(u(f+232)), 0, 4))) = aZ
	C = bC ^ aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(f+236)), 0, 4))) = C
	if ao == 0 {
		goto b
	}
	a0 = 1020
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(C)>>22)&a0)), 9475347, 1))))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(f+208)), 0, 4)))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(C)>>14)&a0)), 9476370, 1))))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(C)>>6)&a0)), 9477393, 1))))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(C&255<<2)), 9478416, 1))))
	bF = cs<<24 ^ ct ^ cu<<16 ^ cv<<8 ^ cw
	*I(p.Add(a, base.MemoryEA(m, v(u(f+240)), 0, 4))) = bF
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(f+212)), 0, 4)))
	bG = cx ^ bF
	*I(p.Add(a, base.MemoryEA(m, v(u(f+244)), 0, 4))) = bG
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(f+216)), 0, 4)))
	bH = cy ^ bG
	*I(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 4))) = bH
	bI = bH ^ A
	*I(p.Add(a, base.MemoryEA(m, v(u(f+252)), 0, 4))) = bI
	ao = ao + 32
	bB = aX
	bC = C
	bD = aY
	bE = aZ
	A = bI
	aV = aV + 4
	goto x
}
func Fn6338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = Fn3819(m, l1, 155499)
	b = m.M
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 36
	if c == 0 {
		goto c
	}
	g = Fn3856(m, c, a+12, 256)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
c:
	d = Fn3819(m, l1, 384686)
	b = m.M
	*I(p.Add(b, v(u(a))+12)) = l0 + 4
	if d == 0 {
		goto d
	}
	j = Fn3856(m, d, a+12, 32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
d:
	e = 1
e:
	m.G0 = a + 16
	return e
b:
	e = 0
	goto e
a:
	return 0
}
func Fn6578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1563, 430168)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1087, 757212, b, 2300, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1563, 430168)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1564, 431755)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1087, 757212, b, 2301, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1564, 431755)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1565, 430536)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1087, 757212, b, 2302, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1565, 430536)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1566, 432123)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1087, 757212, b, 2303, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1566, 432123)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1567, 430919)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1087, 757384, b, 2304, l5, l6, b, 2314)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1567, 430919)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1568, 432506)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1087, 757384, b, 2305, l5, l6, b, 2314)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1568, 432506)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1569, 430257)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1088, 757249, b, 2300, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1569, 430257)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1570, 431844)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1088, 757249, b, 2301, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1570, 431844)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1571, 430607)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1088, 757249, b, 2302, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1571, 430607)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1572, 432194)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1088, 757249, b, 2303, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1572, 432194)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1573, 431002)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1088, 757419, b, 2304, l5, l6, b, 2314)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1573, 431002)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1574, 432589)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1088, 757419, b, 2305, l5, l6, b, 2314)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1574, 432589)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1575, 430123)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1034, 757193, b, 2300, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1575, 430123)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1576, 431710)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1034, 757193, b, 2301, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1576, 431710)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1577, 430500)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1034, 757193, b, 2302, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1577, 430500)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1578, 432087)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1034, 757193, b, 2303, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1578, 432087)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1579, 430877)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1034, 757366, b, 2304, l5, l6, b, 2314)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1579, 430877)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1580, 432464)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1034, 757366, b, 2305, l5, l6, b, 2314)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1580, 432464)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1581, 430214)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1035, 757232, b, 2300, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1581, 430214)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1582, 431801)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1035, 757232, b, 2301, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1582, 431801)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1583, 430573)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1035, 757232, b, 2302, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1583, 430573)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1584, 432160)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1035, 757232, b, 2303, l5, l6, b, 2313)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1584, 432160)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1585, 430962)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1035, 757403, b, 2304, l5, l6, b, 2314)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1585, 430962)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, a, f, b, g, h, j, k, c, l i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1586, 432549)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&2 == 0 {
		goto c
	}
	b = 0
	g = Fn6368(m, l0, l1, l2, 1035, 757403, b, 2305, l5, l6, b, 2314)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 1586, 432549)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, j, k, l, c, n, d, e, o, q, r, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn2930(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l1 == 0 {
		f = b
		goto c
	}
	if b != -1 {
		goto d
	}
	d = l3
e:
	e = 0
	o = *I(p.Add(a, v(u(l0))+4))
	q = Fn2931(m, o, l1, d, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 1 {
		g = e
		goto b
	}
	f = d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	return 1
a:
	return 0
b:
	return g
d:
	if u(b) <= u(l3) {
		d = b
		goto e
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 527981, 117, 368845)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 106, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = c
	goto b
}
func Fn6950(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, k, l, n, o, q, r, s, t, w, d i
	var x, y, z, A i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6949(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = Fn5724(m, g, h, c+16, c+20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = Fn5724(m, l, n, c+24, c+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	t = Fn5724(m, r, s, c+36, c+40)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	d = 4
	x = Fn5715(m, c+d, l0+d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = i(*B(p.Add(a, v(u(l0))+32)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(z)
	return c
c:
	return 0
a:
	return 0
b:
	Fn6951(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, j, b, e, f, k, l, g, n, o, h, q, r, d i
	c = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	if l0 == c {
		d = c
		goto a
	}
	e = b + 8
	f = b + 12
	if e == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
d:
	if f == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l
e:
	if l3 == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+12))
	if g == 0 {
		goto b
	}
	n = Fn3817(m, l1, l2, 43428, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		d = c
		goto a
	}
b:
	h = *I(p.Add(a, v(u(b))+8))
	if h == 0 {
		goto f
	}
	q = Fn3817(m, l1, l2, 532576, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		d = c
		goto a
	}
f:
	d = 1
a:
	m.G0 = b + 16
	return d
c:
	return 0
}
func Fn7300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, j, g, k, c, l, n, d, o, q, r, s, t, h, w i
	var x, b i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		goto c
	}
	g = 0
d:
	if l1 == 0 {
		b = e
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k == 0 {
		b = e
		goto a
	}
	c = 0
	l = Fn5717(m, l0+8, l1, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = c
		goto a
	}
	d = Fn3819(m, l1, 30181)
	a = m.M
	if d == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o != 5 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	s = Fn7301(m, l0, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		b = c
		goto a
	}
e:
	h = Fn3819(m, l1, 365951)
	a = m.M
	if h == 0 {
		goto f
	}
	w = Fn3847(m, h, l0+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		b = c
		goto a
	}
f:
	b = 1
a:
	return b
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = j
	goto d
b:
	return 0
}
func Fn7460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, g, a, e, h, j, k, f, l, n, c i
	d = 0
	g = m.G0
	a = g - 80
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	if l0 == 0 {
		c = d
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if e == 0 {
		c = d
		goto a
	}
	if l1 != 0 {
		goto c
	}
	f = 0
d:
	l = Fn7462(m, l0, l1, l2, l3, a+16, f)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
a:
	m.G0 = a + 80
	return c
c:
	h = Fn2617(m, e, a+16, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = 0
		goto a
	}
	k = *I(p.Add(b, v(u(a))+12))
	f = k
	goto d
b:
	return 0
}
func Fn7531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, g, a, e, h, j, k, f, l, n, c i
	d = 0
	g = m.G0
	a = g - 80
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	if l0 == 0 {
		c = d
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if e == 0 {
		c = d
		goto a
	}
	if l1 != 0 {
		goto c
	}
	f = 0
d:
	l = Fn7533(m, l0, l1, l2, l3, a+16, f)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
a:
	m.G0 = a + 80
	return c
c:
	h = Fn2617(m, e, a+16, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = 0
		goto a
	}
	k = *I(p.Add(b, v(u(a))+12))
	f = k
	goto d
b:
	return 0
}
func Fn7606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, j, d, k, l, n, o, q, r, s, t, c i
	if l1 == 0 {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if e == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 528272, 684, 85283)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2574(m, 57, 122, 128982, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	if l2 != 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j != 0 {
		goto e
	}
d:
	d = 0
	k = Fn7598(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 4)))
	if o != 2 {
		c = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	r = q & 224
	*B(p.Add(a, v(u(l0))+272)) = b(r)
e:
	s = Fn7599(m, l0, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
c:
	return c
a:
	return 0
}
func Fn7623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, j, d, k, l, n, o, q, r, s, t, c i
	if l1 == 0 {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if e == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 528272, 718, 85314)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2574(m, 57, 122, 128982, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	if l2 != 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j != 0 {
		goto e
	}
d:
	d = 0
	k = Fn7598(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 4)))
	if o != 3 {
		c = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = 4
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	r = q & 228
	*B(p.Add(a, v(u(l0))+272)) = b(r)
e:
	s = Fn7599(m, l0, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
c:
	return c
a:
	return 0
}
func Fn7743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, c, b, g, h, j, e, k, l, n i
	if l0 != 0 {
		goto c
	}
	d = 0
d:
	if l1&2 == 0 {
		goto a
	}
	c = Fn3819(m, l2, 142840)
	a = m.M
	if c == 0 {
		goto a
	}
	b = Fn3731(m, 16, 530864, 47)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1
	*I(p.Add(a, u(b))) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = Fn3750(m, h, j, 530864, 55)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	if e == 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	return b
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = f
	goto d
a:
	return 0
b:
	return 0
e:
	Fn7742(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, d i
	var f, g, h, k, l, n, o, q, r, s, t, w j
	e = 0
	for {
		if e == 64 {
			break
		}
		c = l1 + e
		d = l0 + e
		f = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(f)
		g = j(*H(p.Add(a, v(u(d))+6)))
		*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))) = b(g)
		h = *J(p.Add(a, u(d)))
		k = j(v(h) >> 40)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))) = b(k)
		l = j(*U(p.Add(a, v(u(d))+4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(l)
		n = *J(p.Add(a, u(d)))
		o = j(v(n) >> 24)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(o)
		q = *J(p.Add(a, u(d)))
		r = j(v(q) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))) = b(r)
		s = *J(p.Add(a, u(d)))
		t = j(v(s) >> 8)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))) = b(t)
		w = *J(p.Add(a, u(d)))
		*B(p.Add(a, base.MemoryEA(m, v(u(c+7)), 0, 1))) = b(w)
		e = e + 8
		continue
		break
	}
	return
}
func Fn7866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, j, x, k, l, c, d, e, f i
	var y, z, n, A, o i
	q = m.G0
	b = q - 16
	m.G0 = b
	g = l0 + 56
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if h == 0 {
		goto e
	}
	r = Fn4068(m, g, l1, l2, l3, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = r
f:
	if j != 0 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 1))))
	k = 2
	if l5 != i(u(x)>>(uint(k)%32))&14+k {
		l = 0
		goto g
	}
	if l5 == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l0+72, l5)
h:
	l = l5
g:
	if l == 0 {
		goto a
	}
	c = b
	d = l4
	e = l5
	f = 0
i:
	if e == 0 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = 1
	c = c + n
	d = d + n
	e = e + -1
	f = y ^ z | f
	goto i
e:
	t = Fn4065(m, g, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = t
		goto f
	}
b:
	return 0
d:
	m.G0 = b + 16
	return o
a:
	Fn3737(m, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = 0
	goto d
c:
	if f&255 != 0 {
		goto a
	}
	o = 1
	goto d
	goto c
}
func Fn8174(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = f, h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 9687192
	b = l0 + -8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9687152
	*I(p.Add(a, v(u(l0))+4)) = 9686584
	*I(p.Add(a, u(l0))) = 9687172
	c = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+36))
	e = *I(p.Add(a, v(u(l0))+44))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	f = Fn8423(m, l0+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn8067(m, l0+56)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		Fn9018(m, b, 148)
		a = m.M
		return
	}
b:
	return
}
func Fn8175(m *base.Module, l0 int32) int32 {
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
		return b
	}
b:
	return 0
}
func Fn8436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, o, q, r, b, c i
	var s j
	_ = q
	d = m.G0
	if 127 < u(l1) {
		c = l1
		goto c
	}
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
	r = Fn9248(m, l1)
	a = m.M
	if r != l1 {
		goto e
	}
	b = l1
f:
	c = b
c:
	return c
a:
	return 0
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn8950(m, 17640228)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
e:
	b = l1 + -32
	goto f
}
func Fn8438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, o, q, b, c i
	var r j
	_ = q
	d = m.G0
	if 127 < u(l1) {
		c = l1
		goto c
	}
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
	if u(l1+-65) < 26 {
		goto e
	}
	b = l1
f:
	c = b
c:
	return c
a:
	return 0
d:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn8950(m, 17640228)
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
e:
	b = l1 + 32
	goto f
}
func Fn8447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, o, q, b, c i
	var r j
	_ = q
	d = m.G0
	if l1 < 0 {
		c = l1
		goto c
	}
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
	if u(l1+-97) < 26 {
		goto e
	}
	b = l1
f:
	c = b
c:
	return base.I32_extend8_s(c)
a:
	return 0
d:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn8950(m, 17640228)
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
e:
	b = l1 + -32
	goto f
}
func Fn8449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, o, q, b, c i
	var r j
	_ = q
	d = m.G0
	if l1 < 0 {
		c = l1
		goto c
	}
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
	if u(l1+-65) < 26 {
		goto e
	}
	b = l1
f:
	c = b
c:
	return base.I32_extend8_s(c)
a:
	return 0
d:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn8950(m, 17640228)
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
e:
	b = l1 + 32
	goto f
}
func Fn8832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, j, d, e, o, q, k, l, r, s, n, t, w i
	var x, y i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+1) <= u(g) {
		k = f
		l = c
		goto b
	}
	h = g << 1
	j = c + 993
	if u(j) < u(h) {
		goto c
	}
	d = j
d:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, f, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(l1))+4))
	k = e
	l = q
b:
	r = 126
	*B(p.Add(a, base.MemoryEA(m, v(u(k+l)), 0, 1))) = b(r)
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = s + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, n, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
e:
	Fn9185(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = h
	goto d
a:
	return
}
func Fn9397(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var c, f, g, h, d, k, l, n, o, q, r i
	var b, e, s j
	_ = l
	if l2 != 1 {
		b = l1
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		b = l1
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	b = l1 - base.I64_extend_i32_s(c-f)
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if g == h {
		goto b
	}
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+20))
	if o == 0 {
		return -1
	}
b:
	*I(p.Add(a, v(u(l0))+24)) = 0
	e = 0
	*J(p.Add(a, v(u(l0))+16)) = e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	s = m.T0[q].(func(*base.Module, i, j, i) j)(m, l0, b, l2)
	a = m.M
	if e <= s {
		goto d
	}
	return -1
c:
	return 0
d:
	*J(p.Add(a, v(u(l0))+4)) = 0
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = r & -17
	return 0
}
func Fn9417(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, j, l, e, n, o, f, q, r, s, t, w i
	_ = o
	c = l0
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14762216, 4)))
	if d < g {
		goto c
	}
	if d == 0 {
		goto a
	}
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+376)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if d&1073741823 != l {
		goto a
	}
c:
	e = c & 255
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14762220, 4)))
	if e == n {
		goto b
	}
	o = 0
	f = *I(p.Add(a, k[1]))
	q = *I(p.Add(a, k[2]))
	if f == q {
		goto b
	}
	*I(p.Add(a, k[1])) = f + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(c)
	return e
a:
	t = Fn9418(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	return t
b:
	r = Fn9388(m, 14762144, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
d:
	return 0
}
func Fn9490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, f, g, n, A, C, h, D, j, o, b, q, r, s, t, c i
	var k, w, x, y, d, e, z i
	l = 0
	f = l0 + 3
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	n = base.B2i32(g != l)
	if g == l {
		d = f
		e = n
		goto a
	}
	A = i(*B(p.Add(a, v(u(l0))+1)))
	C = i(*B(p.Add(a, u(l0))))
	h = 24
	D = i(*B(p.Add(a, v(u(l0))+2)))
	j = 8
	o = A<<16 | C<<(uint(h)%32) | D<<(uint(j)%32) | g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = 65280
	r = b<<(uint(h)%32) | b&q<<(uint(j)%32) | (i(u(b)>>(uint(j)%32))&q | i(u(b)>>(uint(h)%32)))
	if o == r {
		d = f
		e = n
		goto a
	}
	s = f
	t = o
b:
	c = s + 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	w = 0
	x = base.B2i32(k != w)
	if k == w {
		d = c
		e = x
		goto a
	}
	y = t<<8 | k
	if y != r {
		s = c
		t = y
		goto b
	}
	d = c
	e = x
a:
	if e != 0 {
		goto c
	}
	z = 0
d:
	return z
c:
	z = d + -3
	goto d
}
func Fn10008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, t, w, x, y, e, f, g, h, j, o, q, k, l, n i
	var c i
	var r, z, A d
	b = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s == b {
		c = b
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 128, 4)))
	r = m.T0[w].(func(*base.Module, i) d)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if y != 0 {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, v(u(l0))+8))
	if f == 0 {
		n = e
		goto c
	}
	g = f
	h = e
d:
	j = i(u(g) >> 1)
	o = h + j<<3
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = base.F64_lt(z, r)
	if q != 0 {
		goto e
	}
	k = h
f:
	if q != 0 {
		goto g
	}
	l = j
h:
	if l != 0 {
		g = l
		h = k
		goto d
	}
	n = k
c:
	if n == e+f<<3 {
		c = b
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	c = base.F64_lt(r, A) ^ 1
a:
	return c
b:
	return 0
e:
	k = o + 8
	goto f
g:
	l = g + (j ^ -1)
	goto h
}
func Fn10019(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, c, k, d, l, n, o, b i
	var e j
	f = m.G0
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(k-d) < 16 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 16
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = e
	*I(p.Add(a, u(b))) = 9749288
c:
	return b
a:
	l = Fn52150(m, c, 16)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn10020(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, c, k, d, l, n, o, b i
	var e j
	f = m.G0
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(k-d) < 16 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 16
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = e
	*I(p.Add(a, u(b))) = 9749360
c:
	return b
a:
	l = Fn52150(m, c, 16)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn10056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, n, o, f, b, q, g, h, j, r, s, k, c, l, t, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == e {
		goto a
	}
	if u(l1) <= u(e) {
		goto c
	}
	n = Fn10592(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+8))
	if l1 == f {
		goto a
	}
	b = f
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != q {
		c = b
		goto e
	}
	g = b << 1
	h = 20
	if u(h) < u(g) {
		goto f
	}
	j = h
g:
	r = Fn10592(m, l0, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if r != 0 {
		d = k
		goto h
	}
	c = k
e:
	l = c + 1
	*I(p.Add(a, v(u(l0))+8)) = l
	t = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+c<<3)), 0, 8))) = 0
	d = l
h:
	if l1 != d {
		b = d
		goto d
	}
a:
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
f:
	j = g
	goto g
}
func Fn10097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, h, k, l, n, o, q, r, s, f, t, w, x, g i
	var y, z, A j
	c = 0
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(c)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if e == c {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+116))
	k = Fn12008(m, l1, e, h, 15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		g = d
		goto d
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = 0
	n = i(*B(p.Add(a, v(u(l0))+132)))
	if n != 1 {
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 188, 4)))
	y = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 192, 4)))
	z = m.T0[w].(func(*base.Module, i) j)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	A = *J(p.Add(a, v(u(l0))+152))
	*J(p.Add(a, v(u(l0))+152)) = z | A
b:
	g = 0
d:
	return g
a:
	return 0
}
func Fn10553(m *base.Module, l0 int32) int32 {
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
	return l0
a:
	return 0
}
func Fn10677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, n, o, q, e, r, f, s, g, c, t, w, h, x, y i
	var z, A, C, j i
	_ = A
	l = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	switch l1 + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = 0
	}
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	h = Fn10675(m, l0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if h != 0 {
		j = h
		goto f
	}
	if l1 == 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(d))+v(k[3])))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	if z != w {
		goto c
	}
	A = Fn10630(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	j = c
f:
	return j
d:
	c = 2
	goto a
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	q = i(*B(p.Add(a, v(u(l0))+145)))
	Fn52017(m, o, q, l2)
	a = m.M
	if n == 0 {
		goto g
	}
	e = 1
	r = i(*B(p.Add(a, v(u(l0))+144)))
	if r != e {
		g = e
		goto h
	}
	f = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	*J(p.Add(a, u(l2))) = 1
	g = f
h:
	*B(p.Add(a, v(u(l2))+12)) = b(g)
g:
	c = 3
	goto a
b:
	return 0
}
func Fn10679(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var o, A, c, C, d, q, r, e, f, g, D, k, s, t, w, E i
	var F, G, H i
	var x, K, y, h, l, L, n, z, N j
	o = 0
	A = m.G0
	c = A - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = o
	*I(p.Add(a, v(u(c))+16)) = 9
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	if l2 == o {
		goto b
	}
	C = 0
	*B(p.Add(a, v(u(c))+20)) = b(C)
	h = l1
c:
	d = c + 8
	if base.B2i32(h == 0) == 0 {
		goto d
	}
	e = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if e < f {
		goto f
	}
	g = f
g:
	*I(p.Add(a, u(d))) = g * 9
	if f == 0 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	n = h
	k = g<<2 + D + -4
	s = g
i:
	z = base.I64_div_u_s(n, j(1000000000))
	N = z*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = u(N)
	t = s + -1
	if t != 0 {
		n = z
		k = k + -4
		s = t
		goto i
	}
h:
	if f < e {
		goto j
	}
	w = 0
k:
	E = Fn28811(m, d, 28, w)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn10677(m, l0, E, c+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.G0 = c + 64
	return G
b:
	x = 63
	K = j(v(l1) >> (uint(x) % 64))
	*B(p.Add(a, v(u(c))+20)) = b(K)
	y = l1 >> (uint(x) % 64)
	h = l1 ^ y - y
	goto c
d:
	q = 0
	l = h
l:
	r = q + 1
	L = base.I64_div_u_s(l, j(1000000000))
	if 999999999 < v(l) {
		q = r
		l = L
		goto l
	}
	e = r
	goto e
f:
	g = e
	goto g
j:
	w = 2
	goto k
a:
	return 0
}
func Fn10705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, l, n, o, q, r, s, t, w, x, y, c i
	var z, A, C, D i
	var d, e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto d
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if f&g != 0 {
		goto a
	}
b:
	t = *I(p.Add(a, v(u(l0))+4))
	d = j(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if w != 0 {
		goto e
	}
	e = d
f:
	x = *I(p.Add(a, v(u(l0))+96))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if y != 0 {
		goto g
	}
	c = 0
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	C = m.T0[A].(func(*base.Module, i, j, i) i)(m, l1, e, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	return C
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	return r
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 1 {
		goto i
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto b
	}
	goto a
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 1 {
		goto b
	}
	goto a
c:
	return 0
e:
	e = d & 255
	goto f
g:
	c = x
	goto h
}
func Fn10735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, d, b, h, j, k, l, n, e, o, q, r, s, t i
	var w, x, y i
	_ = j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = f + 1
	g = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
	d = g * 12
	if u(d) < u(c) {
		goto b
	}
	b = d
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(b) < u(h) {
		goto d
	}
	j = Fn28750(m, l1, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *I(p.Add(a, u(l1)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if n != 0 {
		goto e
	}
	e = -10
f:
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, 108, 15078284, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 64, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i, i) i)(m, 15078284, l, b, e, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = t
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if x != 1 {
		goto g
	}
	Fn10624(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	return l1
b:
	b = c
	goto c
a:
	return 0
e:
	e = 10
	goto f
}
func Fn10745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, d, b, h, k, l, n, o, e, q, r, s, t, w i
	var x, y i
	var z j
	_ = k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = f + 1
	g = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
	d = g * 22
	if u(d) < u(c) {
		goto b
	}
	b = d
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(b) < u(h) {
		goto d
	}
	k = Fn28750(m, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = *I(p.Add(a, u(l1)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if o != 0 {
		goto e
	}
	e = -10
f:
	q = *I(p.Add(a, v(u(l0))+4))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	r = *I(p.Add(a, base.MemoryEA(m, 108, 15078284, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i, j) i)(m, 15078284, n, b, e, z)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = t
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if x != 1 {
		goto g
	}
	Fn10624(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	return l1
b:
	b = c
	goto c
a:
	return 0
e:
	e = 10
	goto f
}
func Fn10845(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.M
	var k, a, d, e, l, n i
	var f, o, g, h j
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 4))) = 2
	*I(p.Add(c, v(u(a))+16)) = 0
	*J(p.Add(c, v(u(a))+8)) = 0
	f = 63
	o = j(v(l1) >> (uint(f) % 64))
	*B(p.Add(c, v(u(a))+36)) = b(o)
	g = l1 >> (uint(f) % 64)
	h = l1 ^ g - g
	*I(p.Add(c, v(u(a))+32)) = base.I32_wrap_i64(h) & 16777215
	d = base.I32_wrap_i64(j(v(h) >> 24))
	e = 63
	*I(p.Add(c, v(u(a))+28)) = d & e
	*I(p.Add(c, v(u(a))+24)) = i(u(d)>>6) & e
	*I(p.Add(c, v(u(a))+20)) = i(u(d)>>12) & 1023
	l = Fn10837(m, l0, a+8, a)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	m.G0 = a + 48
	return l
}
func Fn10943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, k, l, b, d, f, n, o, q, r, g, s, h, t, w i
	var j, x, y, z, A, C i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if e != 1 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	b = k
c:
	d = *I(p.Add(a, v(u(l0))+144))
	f = c + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	o = base.I32_div_u_s(l2, n)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	g = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, d, f, f+b, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+144))
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+156))
	if u(g) < u(b) {
		goto d
	}
	j = b
e:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i, i) i)(m, h, t+w, j, l1+2, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return A
b:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	b = l
	goto c
a:
	return 0
d:
	j = g
	goto e
}
func Fn10946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, l, f, n, o, b, e, q, r, g, s, h, t, j, k i
	var w, x, y, z i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if f != 1 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	b = n
c:
	e = c + f
	q = *I(p.Add(a, v(u(d))+108))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	g = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, d, e, e+b, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+144))
	t = *I(p.Add(a, v(u(l0))+152))
	if u(g) < u(b) {
		goto d
	}
	j = b
e:
	if l == 1 {
		goto f
	}
	k = 128
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i, i, i, i) i)(m, h, l1, l2, t, e, j, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
b:
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	b = o
	goto c
a:
	return 0
d:
	j = g
	goto e
f:
	k = 0
	goto g
}
func Fn10989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, c, f, d, e, l, n, o, q, r, s, t, g, b i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = base.I32_wrap_i64(j(-1) << (uint(base.I64_extend_i32_u(k<<3)) % 64))
	if u(c) <= 4294967039 {
		goto d
	}
	d = 249
b:
	if h != d {
		b = 0
		goto a
	}
	e = 0
	l = Fn16375(m, l1, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+156))
	if l != o+8 {
		b = e
		goto a
	}
	q = Fn10910(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		b = e
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	t = *I(p.Add(a, v(u(l0))+144))
	if s == t {
		goto e
	}
	g = 2
f:
	b = g
a:
	return b
d:
	if !(u(c) <= 4294901759) {
		d = 252
		goto b
	}
	if 4278190079 < u(c) {
		goto g
	}
	f = 251
h:
	d = f
	goto b
g:
	f = 250
	goto h
c:
	return 0
e:
	g = 1
	goto f
}
func Fn11071(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.M
	var n, a, c, o, q, r, s i
	var d, e, f, g, h, k, l j
	n = m.G0
	a = n - 16
	m.G0 = a
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	k = 4278190080
	l = 8
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = l1<<(uint(d)%64) | l1&e<<(uint(f)%64) | (l1&g<<(uint(h)%64) | l1&k<<(uint(l)%64)) | (j(v(l1)>>(uint(l)%64))&k | j(v(l1)>>(uint(h)%64))&g | (j(v(l1)>>(uint(f)%64))&e | j(v(l1)>>(uint(d)%64))))
	c = 8
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l0, a+c, c, 0)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	m.G0 = a + 16
	return r
}
func Fn11106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, o, q, r, c, h, k, s, d, f, t, w, x, y i
	var z, g, A j
	l = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, v(u(l1))+4))
	if u(n-e) < 248 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = e + 248
	c = e
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9766920
	h = 4
	base.MemoryCopy(m, c+h, l0+h, i(140))
	*I(p.Add(a, u(c))) = 9767332
	k = 152
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4))) = s
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	*I(p.Add(a, u(c))) = 9774432
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+188)) = f
	g = 0
	*J(p.Add(a, v(u(c))+180)) = g
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = f
	*J(p.Add(a, v(u(c))+160)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(d)
	*I(p.Add(a, v(u(c))+216)) = d
	*I(p.Add(a, v(u(c))+212)) = f
	*J(p.Add(a, v(u(c))+204)) = g
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	*B(p.Add(a, v(u(c))+200)) = b(t)
	w = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, v(u(c))+156)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = 0
	*I(p.Add(a, u(c))) = 9769800
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4))) = x
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = A
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 1))) = b(y)
c:
	return c
a:
	o = Fn52150(m, l1, 248)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn11586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, k, l, n, d, o, q, e, r, f i
	var s j
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if h != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = 0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 4528, 8)))
	*J(p.Add(a, u(l1))) = s
	f = 0
b:
	m.G0 = c + 16
	return f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	n = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 240, 4)))
	e = m.T0[q].(func(*base.Module, i, i, i) i)(m, d, l1, c+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*B(p.Add(a, v(u(l0))+106)) = b(e)
		f = e
		goto b
	}
	return 0
}
func Fn11633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, d, n, o, q, f, r, s, g, t, w, x, h, j i
	var e i
	c = 1
	k = Fn12006(m, l0, l1, 0, c, c, 12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = c
		goto b
	}
	d = 1
	n = Fn12006(m, l0, l1, d, -1, d, 15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		e = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 216, 4)))
	g = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+104)) = b(g)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	w = 12
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	x = 1
	*B(p.Add(a, v(u(l0))+105)) = b(x)
	h = 0
	j = g & 255
	*I(p.Add(a, v(u(l0))+80)) = j + base.B2i32(j != h) + 19
	e = h
b:
	return e
a:
	return 0
}
func Fn11669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, b, r, s, t i
	var w, x i
	_, _, _, _, _, _ = c, e, h, k, n, w
	c = Fn28764(m, l2, 99204, 10)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn9813(m, l2, 40)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	switch g {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
b:
	q = *I(p.Add(a, v(u(l0))+116))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 220, 4)))
	m.T0[s].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9813(m, l2, 41)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
e:
	n = Fn28764(m, l2, 1553867, 6)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	k = Fn28764(m, l2, 1553863, 10)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	h = Fn28764(m, l2, 1553856, 6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11985(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b d
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, d(1.58969099521155e-10)), d(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(2.7557313707070068e-06)), d(-0.0001984126982985795))), d(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 != 0 {
		return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, d(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, d(0.16666666666666632))))
	}
	return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), d(-0.16666666666666632))), l0)
}
func Fn11989(m *base.Module, l0 float64) float64 {
	C := m.M
	var ae, g, r, E, af, ag, F, G, ah, H, I, ai, aj, J, s i
	var t, K, e, w, h, L, a, N, l, O, P, Q, R, S, x, y d
	var T, c, z, k, U, b, A, f, V, W, X, Y, Z, B, aa, ab d
	var ac, n d
	var o, q, ad j
	ae = m.G0
	g = ae - 16
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			ah = Fn11984(m, l0, g)
			C = m.M
			x = *D(p.Add(C, base.MemoryEA(m, v(u(g)), 0, 8)))
			y = *D(p.Add(C, base.MemoryEA(m, v(u(g)), 8, 8)))
			H = ah & 1
			I = 0
			q = base.I64_reinterpret_f64(x)
			ai = base.B2i32(v(q&9223372002495037440) < 4604249089280835585)
			if ai == I {
				aj = base.B2i32(-1 < q)
				if -1 < q {
					T = y
				} else {
					T = base.F64_neg(y)
				}
				c = base.F64_add(base.F64_sub(d(0.7853981633974483), base.F64_abs(x)), base.F64_sub(d(3.061616997868383e-17), T))
				z = d(0)
				J = aj
			} else {
				c = x
				z = y
				J = I
			}
			k = base.F64_mul(c, c)
			U = base.F64_mul(c, k)
			b = base.F64_mul(k, k)
			A = base.F64_add(base.F64_mul(U, d(0.3333333333333341)), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-1.8558637485527546e-05)), d(7.817944429395571e-05))), d(0.0005880412408202641))), d(0.0035920791075913124))), d(0.021869488294859542))), d(0.13333333333320124)), base.F64_mul(k, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(2.590730518636337e-05)), d(7.140724913826082e-05))), d(0.0002464631348184699))), d(0.0014562094543252903))), d(0.0088632398235993))), d(0.05396825397622605))))), z)), z))
			f = base.F64_add(c, A)
			if v(q&9223372002495037440) < 4604249089280835585 {
				if H == 0 {
					ab = f
				} else {
					Z = base.F64_div(d(-1), f)
					ad = -4294967296
					B = base.F64_reinterpret_i64(base.I64_reinterpret_f64(Z) & ad)
					aa = base.F64_reinterpret_i64(base.I64_reinterpret_f64(f) & ad)
					ab = base.F64_add(base.F64_mul(Z, base.F64_add(base.F64_mul(B, base.F64_sub(A, base.F64_sub(aa, c))), base.F64_add(base.F64_mul(B, aa), d(1)))), B)
				}
				ac = ab
			} else {
				s = 1
				V = base.F64_convert_i32_s(s - H<<(uint(s)%32))
				W = base.F64_add(c, base.F64_sub(A, base.F64_div(base.F64_mul(f, f), base.F64_add(f, V))))
				X = base.F64_sub(V, base.F64_add(W, W))
				if J&s != 0 {
					Y = X
				} else {
					Y = base.F64_neg(X)
				}
				ac = Y
			}
			n = ac
		} else {
			n = base.F64_sub(l0, l0)
		}
	} else {
		if u(r) < 1044381696 {
			n = l0
		} else {
			t = d(0)
			E = 0
			o = base.I64_reinterpret_f64(l0)
			af = base.B2i32(v(o&9223372002495037440) < 4604249089280835585)
			if af == E {
				ag = base.B2i32(-1 < o)
				if -1 < o {
					K = t
				} else {
					K = base.F64_neg(t)
				}
				e = base.F64_add(base.F64_sub(d(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(d(3.061616997868383e-17), K))
				w = d(0)
				F = ag
			} else {
				e = l0
				w = t
				F = E
			}
			h = base.F64_mul(e, e)
			L = base.F64_mul(e, h)
			a = base.F64_mul(h, h)
			N = base.F64_add(base.F64_mul(L, d(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-1.8558637485527546e-05)), d(7.817944429395571e-05))), d(0.0005880412408202641))), d(0.0035920791075913124))), d(0.021869488294859542))), d(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(2.590730518636337e-05)), d(7.140724913826082e-05))), d(0.0002464631348184699))), d(0.0014562094543252903))), d(0.0088632398235993))), d(0.05396825397622605))))), w)), w))
			l = base.F64_add(e, N)
			if v(o&9223372002495037440) < 4604249089280835585 {
				S = l
			} else {
				G = 1
				O = base.F64_convert_i32_s(G)
				P = base.F64_add(e, base.F64_sub(N, base.F64_div(base.F64_mul(l, l), base.F64_add(l, O))))
				Q = base.F64_sub(O, base.F64_add(P, P))
				if F&G != 0 {
					R = Q
				} else {
					R = base.F64_neg(Q)
				}
				S = R
			}
			n = S
		}
	}
	m.G0 = g + 16
	return n
}
func Fn12224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, d, j, k, l, n, o, q, r, e, b, c, s, t, w i
	var x, y, f, z, A, B i
	_, _, _, _ = l, o, s, A
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 664, 4)))
	d = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9478(m, d)
	a = m.M
	l = Fn28764(m, l2, d, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9813(m, l2, 40)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if r == 0 {
		goto b
	}
	e = 0
	b = e
	c = e
c:
	if c == 0 {
		goto d
	}
	s = Fn9813(m, l2, 44)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+b)), 0, 4)))
	Fn13028(m, x, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = c + 1
	z = *I(p.Add(a, v(u(l0))+128))
	if u(f) < u(z) {
		b = b + 4
		c = f
		goto c
	}
b:
	A = Fn9813(m, l2, 41)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
a:
	return
}
func Fn12260(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, l, d, n, o, q, r, s, t, w, x, y i
	var e, f j
	g = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if h == 0 {
		f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 5904, 8)))
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5928, 1))))
		if x != 0 {
		} else {
			y = 1
			*B(p.Add(a, v(u(c))+v(k[4]))) = b(y)
			*J(p.Add(a, v(u(c))+v(k[5]))) = f
		}
		return f
	}
	l = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	e = m.T0[o].(func(*base.Module, i) j)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 5904, 8))) = e
	r = 1
	*B(p.Add(a, v(u(c))+v(k[6]))) = b(r)
	s = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	return e
}
func Fn12267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, h, e, j, k, l, n, o, c, b, q, f, r, s, t i
	var w, x, y i
	_, _ = s, x
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if g != 0 {
		goto b
	}
	d = 0
	if l2 == d {
		c = d
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	if j != 5 {
		goto c
	}
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1752, 4)))
	c = n
a:
	b = l1 + 3128
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if q&15 != 0 {
		goto d
	}
	f = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if r == f {
		goto e
	}
d:
	s = Fn9547(m, b, 0)
	a = m.M
e:
	t = Fn12268(m, l1, l0+256, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+164)) = t
	x = Fn9550(m, b)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+164))
	if y == 0 {
		return 1
	}
b:
	return 0
c:
	o = *I(p.Add(a, v(u(e))+44))
	c = o
	goto a
f:
	return 0
}
func Fn13248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, j, k, l, n, o, f, q, r, s, g, t, w i
	var x, y, b i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 4)))
	if d == 0 {
		goto b
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 396, 4)))
	if j != 5 {
		b = e
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 1))))
	if k != 0 {
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 496, 1))))
	if l != 1 {
		b = e
		goto a
	}
c:
	n = *I(p.Add(a, v(u(d))+156))
	return base.B2i32(n == 0)
a:
	return b
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4)))
	if o == 5 {
		goto d
	}
	f = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 97, 1))))
	if r != 1 {
		b = f
		goto a
	}
	s = *I(p.Add(a, v(u(c))+140))
	if s == 0 {
		b = f
		goto a
	}
d:
	g = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 1))))
	if t != 1 {
		b = g
		goto a
	}
	w = *I(p.Add(a, v(u(c))+156))
	if w != 0 {
		b = g
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 460, 4)))
	b = base.B2i32(y == 0)
	goto a
}
func Fn13253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, h, q, j, d, e, k, r, s, l, f, t, w, x, y i
	var z, A, n, o, g i
	c = 0
	if l1 == c {
		g = c
		goto a
	}
	b = l1
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if h == j {
		goto b
	}
	d = h
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	l = e + 164
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if f == s {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 156, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 100, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, k, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	if z == 0 {
		l = f
		goto e
	}
	g = e
a:
	return g
h:
	g = c
	goto a
b:
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto c
	}
	goto h
f:
	n = *I(p.Add(a, u(d)))
	if n != j {
		d = n
		goto d
	}
	goto b
g:
	return 0
}
func Fn13768(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, j, d, k, e, f, l i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+172)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+20)))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+16)) = c
		*B(p.Add(a, v(u(l0))+20)) = b(c)
		j = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+4)) = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-112)), 0, 4))) = 9948048
	d = l0 + -72
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if k != 1 {
	} else {
		e = 0
		*B(p.Add(a, u(d))) = b(e)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-76)), 0, 4))) = e
		f = l0 + -88
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	}
	return
}
func Fn14610(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, c, f, o, g, h, j, q, d, k, r, s, t, w, x i
	var l, y i
	_ = t
	e = 0
	n = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = e
	if f == e {
		g = c
		goto b
	}
	Fn9058(m, f)
	a = m.M
	o = *I(p.Add(a, v(u(l0))+8))
	g = o
b:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(h)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j == h {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+16))
	d = q
	k = j << 2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	t = Fn13846(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	l = k + -4
	if l != 0 {
		d = d + 4
		k = l
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+20))
	if y == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
a:
	return l0
d:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn14620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, k, d, h, c, l, n, o, q, e, r, s, t, w, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if g == 0 {
	} else {
		k = *I(p.Add(a, v(u(f))+8))
		d = k
		h = g << 2
		for {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if l1 == 0 {
				s = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(s)
				t = i(*B(p.Add(a, v(u(c))+1689)))
				w = t & 223
				*B(p.Add(a, v(u(c))+1689)) = b(w)
			} else {
				l = 1
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(l)
				n = i(*B(p.Add(a, v(u(c))+1689)))
				o = n | 32
				*B(p.Add(a, v(u(c))+1689)) = b(o)
				q = *I(p.Add(a, u(c)))
				e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 356, 4)))
				if e == 0 {
				} else {
					if e == 0 {
					} else {
						r = *I(p.Add(a, v(u(c))+236))
						base.MemoryFill(m, r, i(255), e)
					}
				}
			}
			j = h + -4
			if j != 0 {
				d = d + 4
				h = j
				continue
			}
			break
			break
		}
	}
	return
}
func Fn14637(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, h, c, k, l, n, o, q, r, s, e, f, g i
	var t j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if u(k) < u(h+c) {
		goto c
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, d, h, c)
d:
	l = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+16)) = l + c
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn14638(m, r, l0+16, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == e {
		g = e
		goto b
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = t + 1
	g = e
b:
	return g
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, b, d, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		g = -1
		goto b
	}
	goto e
a:
	return 0
}
func Fn14799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int64 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q i
	var c j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn14783(m, f, l1, l2, l3, b, b+8, b+12, b+7, l7)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == -1 {
		goto b
	}
	h = i(*B(p.Add(a, u(l6))))
	if h&64 != 0 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(b))+7)))
	if k&1 != 0 {
		goto c
	}
	l = Fn14797(m, l0, l1, c, l6, l5, l7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
c:
	o = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l6))) = o
	q = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = q
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn14815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	_, _, _ = l, s, z
	b = Fn24176(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	l = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, b, l1, l2, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, k[7]))
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, b, l3, l4, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, k[7]))
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, b, l5, l6, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 92, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return D
	}
a:
	return 0
}
func Fn15274(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, b, j, k, l, g, n, e, h, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			h = d
		} else {
			b = f + -16
			for {
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					l = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					Fn9018(m, k, l&2147483647)
					a = m.M
				}
				if b != c {
					b = b + -16
					continue
				}
				break
				break
			}
			g = *I(p.Add(a, u(l0)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			e = n
			h = g
		}
		*I(p.Add(a, v(u(d))+4)) = c
		o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
		Fn9018(m, e, o-e)
		a = m.M
	}
	return
}
func Fn15371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, d, e, h, k, l, n, o, q, r, s, t, w, x i
	var y, z j
	f = m.G0
	c = Fn9012(m, 28)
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
	y = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = y
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
d:
	x = 1
	*B(p.Add(a, v(u(l0))+8)) = b(x)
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
	z = j(m.ExcVals[0])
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
	Fn9018(m, c, 28)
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
func Fn15841(m *base.Module, l0 int32) {
	a := m.M
	var h, e, d, j, f, c, k, l, n, o, q, r, b, g, s, t i
	var w, x, y, z, A, B, C i
	_ = t
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4)))))
	if h == 0 {
		goto c
	}
	e = l0 + 8
d:
	d = Fn52043(m, l0+28)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	c = Fn52063(m, e, d, 8919, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if u(c) < 2 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = Fn52061(m, e, d, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, r)
	a = m.M
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if b == 0 {
		goto b
	}
	g = b + 116
	Fn15673(m, g)
	a = m.M
	Fn15673(m, g)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	Fn15220(m, b+104, s)
	a = m.M
	t = Fn15221(m, b+84)
	a = m.M
	w = *I(p.Add(a, v(u(b))+76))
	Fn15122(m, b+72, w)
	a = m.M
	x = *I(p.Add(a, v(u(b))+64))
	Fn15122(m, b+60, x)
	a = m.M
	y = *I(p.Add(a, v(u(b))+48))
	Fn15222(m, b+44, y)
	a = m.M
	z = *I(p.Add(a, v(u(b))+32))
	Fn15122(m, b+28, z)
	a = m.M
	A = *I(p.Add(a, v(u(b))+20))
	Fn15122(m, b+16, A)
	a = m.M
	Fn9058(m, b)
	a = m.M
b:
	B = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), u(B))
	Fn52044(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
c:
	return
a:
	return
}
func Fn16275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, l, n, o, q, c, r, d, s, t, b, w, x, y i
	var z, A, B, e, C, D, E, F, G, H, J, K i
	var L j
	_, _, _, _ = o, q, t, y
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	l = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	q = Fn9546(m, 17823660)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17823744, 4)))
	r = *I(p.Add(a, k[8]))
	d = l | base.B2i32(u(c) <= u(r))
	if d != 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = s + 1
b:
	y = Fn9550(m, 17823660)
	a = m.M
	if d != 0 {
		goto e
	}
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	m.T0[A].(func(*base.Module, i, i, i, i))(m, l1, 1040, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	m.T0[J].(func(*base.Module, i))(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	return
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = G + 1
	goto f
a:
	return
d:
	t = 0
	b = c + 1
	*I(p.Add(a, k[9])) = b
	w = *I(p.Add(a, k[10]))
	if u(b) <= u(w) {
		goto b
	}
	x = 0
	*I(p.Add(a, k[10])) = b
	L = Fn9095(m, x)
	a = m.M
	*U(p.Add(a, base.MemoryEA(m, 0, 17823756, 4))) = u(L)
	goto b
}
func Fn16484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, b, g, c, d, h, j, k, e i
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l5
	*I(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, u(l0))) = 9976684
	*I(p.Add(a, v(u(l0))+4)) = l1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = (l6 + 7) & -8
	if u(g-c) < u(d) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = c + d
	e = c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l6
	*I(p.Add(a, v(u(l0))+24)) = e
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
func Fn16580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, k, l, f, n, o, g, d, q, r, s, h, t i
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(e)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if l1 != 0 {
		f = l
	} else {
		f = e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	o = *I(p.Add(a, v(u(l0))+188))
	if l1 != 0 {
		g = c + 15
	} else {
		g = 0
	}
	d = Fn18650(m, k, f, l0+224, n, o, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if d == 0 {
	} else {
		r = *I(p.Add(a, v(u(l0))+196))
		*I(p.Add(a, v(u(l0))+196)) = r + 1
		s = *I(p.Add(a, v(u(l0))+204))
		h = *I(p.Add(a, v(u(l0))+208))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(h)>>7)&33554428)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(t+h&511<<3)), 4, 4))) = d
	}
	m.G0 = c + 16
	return base.B2i32(d == 0)
}
func Fn16614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, f, g, q, r, s, c, t, h, w, k, x i
	var y, z, A, B, l i
	var C j
	_, _ = x, A
	n = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != o {
		c = b
		goto b
	}
	d = 1
	e = b << (uint(d) % 32)
	f = 20
	if u(f) < u(e) {
		goto c
	}
	g = f
d:
	q = Fn16613(m, l0, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		l = d
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+8))
	c = s
b:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	t = *I(p.Add(a, v(u(l0))+4))
	h = Fn18641(m, t+c*1120, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 560
	x = Fn18641(m, h+k, l1+k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	l = 0
e:
	return l
c:
	g = e
	goto d
a:
	return 0
f:
	z = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	A = Fn18643(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn16687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, l, b, n, h, o, c, e, q, f, r, d i
	var k j
	g = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if n != 1 {
		d = g
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if h == 0 {
		d = g
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = o
	e = h<<2 + -4
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*J(p.Add(a, u(b))) = k
	f = Fn13113(m, q, l1, b, l3, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if f != 0 {
		d = f
		goto a
	}
	if e != 0 {
		c = c + 4
		e = e + -4
		goto b
	}
	d = f
a:
	m.G0 = b + 16
	return d
c:
	return 0
}
func Fn16755(m *base.Module, l0 int32) {
	a := m.M
	var c, h, k, l, d, n, o, q, r, s, e, t, w, x, f, y i
	var z, A, C, D, E i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 676, 4)))
	m.T0[k].(func(*base.Module, i))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+212))
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 668, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, d, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 676, 4)))
	m.T0[w].(func(*base.Module, i))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+216))
	y = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 668, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, f, z)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8))) = g
		E = 1
		*B(p.Add(a, v(u(l0))+106)) = b(E)
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8))) = g
		return
	}
a:
	return
}
func Fn16791(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, d, h, k, l, n, b, o, q, r, s, t, w i
	var x, y, z, A, C, D, E i
	var F j
	_, _, _ = l, t, D
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	m.T0[f].(func(*base.Module, i))(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+160))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+112))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if o != 2 {
		goto b
	}
	F = *J(p.Add(a, v(u(l0))+224))
	q = i(*B(p.Add(a, v(u(l0))+107)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, j, i) i)(m, b, F, q)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
b:
	x = *I(p.Add(a, v(u(l0))+232))
	y = *I(p.Add(a, v(u(l0))+236))
	z = *I(p.Add(a, v(u(l0))+240))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, b, x, y, z)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn16803(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, b, h, k, l, n, o, c, q, f, r, s i
	var t j
	var w, e d
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if h != 2 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	e = base.F64_convert_i64_u(t)
a:
	m.G0 = b + 16
	return e
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	c = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if c == 0 {
		e = d(0)
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f + r
	w = Fn65650(m, f, b+8, b+12)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = w
		goto a
	}
c:
	return d(0)
}
func Fn16847(m *base.Module, l0 int32) {
	a := m.M
	var r, e, s, t, f, w, h, x, j, y, k, c, d, l, n, o i
	var z, g, q, A i
	_ = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))))
	if r != 0 {
		goto d
	}
	e = 0
	*I(p.Add(a, v(u(l0))+244)) = e
	s = Fn28751(m, l0+232, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 642, 1))) = b(f)
	*B(p.Add(a, v(u(l0))+640)) = b(f)
	w = 1
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	h = *I(p.Add(a, v(u(l0))+604))
	if h == f {
		goto e
	}
	Fn52310(m, h, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	j = *I(p.Add(a, v(u(l0))+608))
	if j == 0 {
		goto f
	}
	Fn28407(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	k = *I(p.Add(a, v(u(l0))+612))
	if k == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1764, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto c
	}
	l = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = 0
	*I(p.Add(a, u(d))) = o
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = z - l
	if n == o {
		goto c
	}
	g = n
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, g)
	a = m.M
	if q != 0 {
		g = q
		goto g
	}
c:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(A)
b:
	return
a:
	return
}
func Fn16902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, d, k, l, n, o, q, r, s, e, t, w, x, y, z i
	var f, g, A, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if j != 0 {
		goto c
	}
	d = 1
	k = i(*B(p.Add(a, v(u(c))+272)))
	if k != d {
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
	if r != 0 {
		h = d
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 232, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+220))
	f = z + 106
	g = x
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	h = g
d:
	return h
c:
	f = l0 + 105
	g = 1
	goto e
a:
	return 0
}
func Fn16903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, k, l, n, o, q, r, s, e, t, w, x, y, z i
	var f, g, A, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if j != 0 {
		goto c
	}
	d = 1
	k = i(*B(p.Add(a, v(u(c))+272)))
	if k != d {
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
	if r != 0 {
		h = d
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 236, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+220))
	f = z + 106
	g = x
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	h = g
d:
	return h
c:
	f = l0 + 105
	g = 1
	goto e
a:
	return 0
}
func Fn16918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, d, k, l, n, o, q, r, s, e, t, w, x, y, z i
	var f, g, A, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if j != 0 {
		goto c
	}
	d = 1
	k = i(*B(p.Add(a, v(u(c))+272)))
	if k != d {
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
	if r != 0 {
		h = d
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 232, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+236))
	f = z + 106
	g = x
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	h = g
d:
	return h
c:
	f = l0 + 105
	g = 1
	goto e
a:
	return 0
}
func Fn16919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, k, l, n, o, q, r, s, e, t, w, x, y, z i
	var f, g, A, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if j != 0 {
		goto c
	}
	d = 1
	k = i(*B(p.Add(a, v(u(c))+272)))
	if k != d {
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
	if r != 0 {
		h = d
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 236, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+236))
	f = z + 106
	g = x
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	h = g
d:
	return h
c:
	f = l0 + 105
	g = 1
	goto e
a:
	return 0
}
func Fn16955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, d, k, l j
	var s, n, f, t, w, g, x, o, e, c i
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
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = l
	e = 1
	*I(p.Add(a, v(u(l0))+136)) = e
	*B(p.Add(a, v(u(l0))+132)) = b(e)
	*I(p.Add(a, v(u(l0))+128)) = e
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 210, 1))) = b(c)
	*H(p.Add(a, v(u(l0))+208)) = h(c)
	*B(p.Add(a, v(u(l0))+198)) = b(e)
	*I(p.Add(a, v(u(l0))+180)) = c
	*B(p.Add(a, v(u(l0))+170)) = b(c)
	*H(p.Add(a, v(u(l0))+168)) = h(c)
	*I(p.Add(a, v(u(l0))+164)) = l3
	*I(p.Add(a, v(u(l0))+160)) = c
	*I(p.Add(a, u(l0))) = 9978124
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = l
	return l0
}
func Fn17101(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, c, l, d, n i
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9996360
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 1))))
	if f != 1 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+286)))
	if g&1 == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+216))
	Fn27368(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = 0
	*B(p.Add(a, v(u(l0))+286)) = b(c)
	*I(p.Add(a, v(u(l0))+216)) = c
a:
	*I(p.Add(a, u(l0))) = 9948048
	l = i(*B(p.Add(a, v(u(l0))+40)))
	if l != 1 {
		goto c
	}
	d = 0
	*I(p.Add(a, v(u(l0))+36)) = d
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	n = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, n)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn17723(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var o, b, c, q, r, s, d i
	var e, f, g, t, w, h, k, l, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = o - base.I32_wrap_i64(l1)<<4
	*I(p.Add(a, v(u(l0))+12)) = b
	e = 3298534884633
	if l1 == 0 {
		n = e
		goto a
	}
	f = l1
	g = e
	c = b
b:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	h = 1099511628211
	k = (t^w*h)*h ^ g
	l = f + -1
	if base.B2i32(l == 0) == 0 {
		f = l
		g = k
		c = c + 16
		goto b
	}
	n = k
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if 7 < q-b {
		d = b
		goto c
	}
	Fn17721(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+12))
	d = s
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = n
	*I(p.Add(a, v(u(l0))+12)) = d + 8
	return 1
d:
	return 0
}
func Fn17776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, j, e, c, f, g, k, h, a, l i
	if l1 == l2 {
		a = l1
		goto a
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if d&248 == 48 {
		goto b
	}
	if d&254 != 56 {
		a = l1
		goto a
	}
b:
	j = d + -48
	*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = j
	e = l1 + 1
	if e == l2 {
		a = e
		goto a
	}
	c = e
	f = j
c:
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g&248 == 48 {
		goto d
	}
	if g&254 != 56 {
		a = c
		goto a
	}
d:
	if 214748364 <= f {
		goto e
	}
	k = f*10 + g + -48
	*I(p.Add(b, u(l3))) = k
	h = c + 1
	if h != l2 {
		c = h
		f = k
		goto c
	}
	a = h
a:
	return a
e:
	Fn17779(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn17951(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.M
	var g, a, c, d, e, k, l, n, o, q, r i
	var f, s j
	_, _ = n, q
	g = m.G0
	a = g - 32
	m.G0 = a
	f = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = f
	*J(p.Add(b, v(u(a))+8)) = l2
	if v(l2) < 2147483648 {
		goto b
	}
	c = 470
c:
	if -1 < l2 {
		goto d
	}
	d = 278
e:
	if v(l2) < 4294967296 {
		goto f
	}
	e = d
g:
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(e)
	Fn17920(m, l0, l1, a+8, l3)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 32
	return l0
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
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn17964(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.M
	var g, a, c, d, e, k, l, n, o, q, r i
	var f, s j
	_, _ = n, q
	g = m.G0
	a = g - 32
	m.G0 = a
	f = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = f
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
	Fn17963(m, l0, 1, a+8, l2, 0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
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
h:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return
}
func Fn17982(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.M
	var g, a, c, d, e, k, l, n, o, q, r, s i
	var f, t j
	_, _ = o, r
	g = m.G0
	a = g - 32
	m.G0 = a
	f = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = f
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
	k = Fn17727(m, l0, a+8, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto h
	}
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = a + 32
	return k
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
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn17561(m, a+8)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn18122(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var o, b, c, q, r, s, d i
	var e, f, g, t, w, h, k, l, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = o - base.I32_wrap_i64(l1)<<4
	*I(p.Add(a, v(u(l0))+12)) = b
	e = 3298534884633
	if l1 == 0 {
		n = e
		goto a
	}
	f = l1
	g = e
	c = b
b:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	h = 1099511628211
	k = (t^w*h)*h ^ g
	l = f + -1
	if base.B2i32(l == 0) == 0 {
		f = l
		g = k
		c = c + 16
		goto b
	}
	n = k
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if 7 < q-b {
		d = b
		goto c
	}
	Fn18082(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+12))
	d = s
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = n
	*I(p.Add(a, v(u(l0))+12)) = d + 8
	return 1
d:
	return 0
}
func Fn18132(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var q, k, b, e, r, s, l, t, w, x, y, z, f, g, A, C i
	var E, n, h i
	var F, c d
	var o j
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 1))))
	k = 1
	b = l0 + 328
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	if e&512 == 0 {
		goto e
	}
	F = *D(p.Add(a, u(b)))
	c = F
a:
	if q != 1 {
		goto f
	}
	if base.F64_le(l2, c) != 0 {
		goto b
	}
	h = k
c:
	return h
e:
	if e&32 != 0 {
		r = *I(p.Add(a, u(b)))
		c = base.F64_convert_i32_s(r)
		goto a
	}
	if e&64 != 0 {
		s = *I(p.Add(a, u(b)))
		c = base.F64_convert_i32_u(s)
		goto a
	}
	o = *J(p.Add(a, u(b)))
	if e&128 != 0 {
		c = base.F64_convert_i64_s(o)
		goto a
	}
	c = base.F64_convert_i64_u(o)
	goto a
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = i(*B(p.Add(a, v(u(l0))+400)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	m.T0[x].(func(*base.Module, i, d, i, i))(m, l, l2, b, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = i(*B(p.Add(a, v(u(l0))+400)))
	if z != 0 {
		goto g
	}
	f = 4
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = f
	g = Fn18062(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 2))))
	if E&4096 != 0 {
		goto i
	}
	n = C
j:
	*I(p.Add(a, v(u(l1))+20)) = n
	h = 0
	goto c
f:
	if base.F64_lt(l2, c) == 0 {
		h = k
		goto c
	}
	goto b
d:
	return 0
g:
	f = 5
	goto h
i:
	n = g
	goto j
}
func Fn18133(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var q, k, b, e, r, s, l, t, w, x, y, z, f, g, A, C i
	var E, n, h i
	var F, c d
	var o j
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 401, 1))))
	k = 1
	b = l0 + 352
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	if e&512 == 0 {
		goto e
	}
	F = *D(p.Add(a, u(b)))
	c = F
a:
	if q != 1 {
		goto f
	}
	if base.F64_ge(l2, c) != 0 {
		goto b
	}
	h = k
c:
	return h
e:
	if e&32 != 0 {
		r = *I(p.Add(a, u(b)))
		c = base.F64_convert_i32_s(r)
		goto a
	}
	if e&64 != 0 {
		s = *I(p.Add(a, u(b)))
		c = base.F64_convert_i32_u(s)
		goto a
	}
	o = *J(p.Add(a, u(b)))
	if e&128 != 0 {
		c = base.F64_convert_i64_s(o)
		goto a
	}
	c = base.F64_convert_i64_u(o)
	goto a
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = i(*B(p.Add(a, v(u(l0))+401)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	m.T0[x].(func(*base.Module, i, d, i, i))(m, l, l2, b, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = i(*B(p.Add(a, v(u(l0))+401)))
	if z != 0 {
		goto g
	}
	f = 2
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = f
	g = Fn18062(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 2))))
	if E&4096 != 0 {
		goto i
	}
	n = C
j:
	*I(p.Add(a, v(u(l1))+20)) = n
	h = 0
	goto c
f:
	if base.F64_gt(l2, c) == 0 {
		h = k
		goto c
	}
	goto b
d:
	return 0
g:
	f = 3
	goto h
i:
	n = g
	goto j
}
func Fn18794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
	} else {
		c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
		if -1 < c {
		} else {
			d = *I(p.Add(a, v(u(l1))+20))
			e = *I(p.Add(a, v(u(l1))+28))
			Fn9018(m, d, e&2147483647)
			a = m.M
		}
	}
	Fn9018(m, l1, 32)
	a = m.M
	return
}
func Fn18885(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var U, ao, E d
	var V, ap, F, G, H, e, W, X, aq, r, s, ar, as, at, Y, Z i
	var aa, k, l, ab, ac, J, au, f, av, t, b, K, L, aw, g, ax i
	var w, N, c, O, h, ad, ay, P, j, ae, az, x, Q, aA, af, ag i
	var n, ah, o, ai, y, z, A, q, aB, aj, ak, aC, R, al, aD, am i
	var an, S, C, T, aE i
	U = d(0)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if V == 0 {
		E = U
		goto b
	}
	ap = *I(p.Add(a, v(u(l0))+76))
	F = V
	G = ap
g:
	H = i(u(F) >> 1)
	e = G + H<<6
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if W != X {
		goto h
	}
	aq = *I(p.Add(a, v(u(l1))+4))
	r = 8
	s = 9
	ar = base.I32_div_s(aq+r, s)
	as = *I(p.Add(a, v(u(e))+4))
	at = base.I32_div_s(as+r, s)
	Y = *I(p.Add(a, u(l1)))
	Z = base.I32_div_s(Y+r, s)
	aa = 2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ab = *I(p.Add(a, u(e)))
	ac = base.I32_div_s(ab+r, s)
	J = l + ac<<(uint(aa)%32)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if au != 0 {
		b = l
		K = ac
		goto i
	}
	if ab < 1 {
		t = l
		goto c
	}
	f = l + 4
j:
	if u(J) <= u(f) {
		t = f
		goto c
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if av == 0 {
		f = f + 4
		goto j
	}
	t = f
c:
	b = t
	K = (J - t) >> 2
i:
	L = k + Z<<(uint(aa)%32)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if aw != 0 {
		N = Z
		c = k
		goto k
	}
	if Y < 1 {
		w = k
		goto d
	}
	g = k + 4
l:
	if u(L) <= u(g) {
		w = g
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ax == 0 {
		g = g + 4
		goto l
	}
	w = g
d:
	N = (L - w) >> 2
	c = w
k:
	if N <= K {
		goto m
	}
	R = 1
e:
	al = R
n:
	aD = i(*B(p.Add(a, v(u(e))+12)))
	if aD == al {
		goto o
	}
	am = -1
p:
	an = am
q:
	S = i(u(an) >> 31)
r:
	if S != 0 {
		goto s
	}
	C = G
t:
	if S != 0 {
		goto u
	}
	T = H
v:
	if T != 0 {
		F = T
		G = C
		goto g
	}
	aE = *I(p.Add(a, v(u(l0))+76))
	if C == aE {
		E = U
		goto b
	}
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(C+-8)), 0, 8)))
	E = ao
b:
	return E
h:
	S = base.B2i32(u(X) < u(W))
	goto r
m:
	if N != K {
		goto f
	}
	O = at<<2 + -4
w:
	h = J + O
	ad = base.B2i32(u(h) < u(b))
	if u(h) < u(b) {
		goto x
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ay == 0 {
		O = O + -4
		goto w
	}
x:
	P = ar<<2 + -4
y:
	j = L + P
	ae = base.B2i32(u(j) < u(c))
	if u(j) < u(c) {
		goto z
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if az == 0 {
		P = P + -4
		goto y
	}
z:
	if u(b) <= u(h) {
		goto A
	}
	y = b
	z = c
	A = ad
	q = ae
a:
	if A != 0 {
		goto B
	}
	if q != 0 {
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aj = y
	ak = aB
C:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	R = base.B2i32(aC < ak)
	goto e
f:
	al = 0
	goto n
B:
	if q != 0 {
		goto D
	}
	R = 1
	goto e
A:
	if u(j) < u(c) {
		y = b
		z = c
		A = ad
		q = ae
		goto a
	}
	x = b
	Q = c
E:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aA != af {
		aj = x
		ak = af
		goto C
	}
	ag = 4
	n = Q + ag
	ah = base.B2i32(u(j) < u(n))
	o = x + ag
	ai = base.B2i32(u(h) < u(o))
	if u(h) < u(o) {
		y = o
		z = n
		A = ai
		q = ah
		goto a
	}
	if u(n) <= u(j) {
		x = o
		Q = n
		goto E
	}
	y = o
	z = n
	A = ai
	q = ah
	goto a
D:
	an = 0
	goto q
o:
	am = 1
	goto p
s:
	C = e + 64
	goto t
u:
	T = F + (H ^ -1)
	goto v
}
func Fn19114(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, g, h, j, k, l, c, n, o, q, r, s, t, w, x i
	var y i
	var z d
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if e != 0 {
		goto a
	}
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 684, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l0, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+164))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if n != 0 {
		goto a
	}
	o = 0
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4)))
	z = m.T0[r].(func(*base.Module, i) d)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return z
a:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 680, 4)))
	m.T0[w].(func(*base.Module, i))(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(y)
		return d(0)
	}
b:
	return d(0)
}
func Fn19127(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, b, j, d, e, k, l, n, o, q, r, s, t, g, f i
	_ = s
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	if d == c {
		f = c
		goto b
	}
	e = d
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 352, 4)))
	if q == 0 {
		goto d
	}
	*I(p.Add(a, u(b))) = 21442
	Fn52178(m, 1235, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 1
b:
	m.G0 = b + 16
	return f
e:
	f = c
	goto b
d:
	s = Fn19128(m, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+8))
	if g != 0 {
		e = g
		goto c
	}
	goto e
a:
	return 0
}
func Fn19586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, n, o, c, q, r, s, d i
	var f j
	_ = r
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
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	r = Fn17377(m, c, l1, b+16, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = c
		goto b
	}
a:
	return 0
}
func Fn20337(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, k, l, e, n i
	var d, f j
	g = m.G0
	c = g - 16
	m.G0 = c
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 15041312, 1))))
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 456922
	Fn52179(m, 1683, 1330251, 0, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(n)
	f = 0
d:
	m.G0 = c + 16
	return f
b:
	l = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l+544)), 0, 4)))
	if e != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = 0
	goto a
c:
	return 0
e:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = d
	if d != 0 {
		f = d
		goto d
	}
	goto a
	goto a
}
func Fn20407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, r, s, g, t, w, h, c, j, k, l, x, e, y, z i
	var n, A, C, D, o, E, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	f = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != f {
		return 0
	}
	r = Fn13023(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		d = f
		goto a
	}
	g = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if t == g {
		d = g
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+112))
	h = 0
	c = h
	j = w
	k = h
c:
	l = j + c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = Fn10068(m, x, l1, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e != 0 {
		d = e
		goto a
	}
	z = i(*B(p.Add(a, v(u(l0))+111)))
	n = *I(p.Add(a, v(u(l0))+112))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 111, 1))))
	D = z | C
	*B(p.Add(a, v(u(l0))+111)) = b(D)
	o = k + 1
	E = *I(p.Add(a, v(u(l0))+136))
	if u(o) < u(E) {
		c = c + 4
		j = n
		k = o
		goto c
	}
	d = e
a:
	return d
b:
	return 0
}
func Fn20446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, k, l, n, o, q, r, s i
	var b, t j
	_, _ = e, g
	d = m.G0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	e = Fn9696(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 12
	g = Fn9696(m, l0+c, l1+c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return l0
	}
a:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < l {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, n, o&2147483647)
	a = m.M
b:
	q = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn20465(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, l, C, f, n, c, o, b, D, d, E, q, F, r, g, h i
	var j, s, t, w, x, y, k, z, G, e i
	_ = E
	A = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14775900, 4)))
	if l == 14775904 {
		e = A
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f != 0 {
		goto c
	}
	n = 84561
d:
	if f != 0 {
		goto e
	}
	c = 7
f:
	o = 0
	b = l
g:
	if b == 0 {
		e = o
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	E = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	q = d
i:
	if c != q {
		goto j
	}
	F = *I(p.Add(a, v(u(b))+8))
	if d < 0 {
		goto k
	}
	r = b + 8
l:
	g = 0
	if c == g {
		k = g
		goto b
	}
	h = r
	j = n
	s = c
m:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if t != w {
		goto n
	}
	x = 1
	y = s + -1
	if y != 0 {
		h = h + x
		j = j + x
		s = y
		goto m
	}
	k = g
b:
	if k == 0 {
		goto o
	}
j:
	z = *I(p.Add(a, v(u(b))+4))
	if z != 14775904 {
		b = z
		goto g
	}
	e = o
a:
	return e
c:
	n = C
	goto d
e:
	c = f
	goto f
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = G
	goto a
h:
	q = D
	goto i
k:
	r = F
	goto l
n:
	k = t - w
	goto b
}
func Fn20539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ae, d, O, af, P, h, ag, c, ah, Q, t, b, e, j, k i
	var l, n, R, w, x, y, S, z, ai, A, B, C, o, D, E, F i
	var T, G, aj, H, J, q, U, K, r, s, V, ak, al, am, W, an i
	var f, ao, L, X, Y, Z, ap, aa, ab, ac, aq, N, ar, ad i
	_, _, _, _ = ag, ai, aj, ao
	g = 0
	ae = m.G0
	d = ae - 16
	m.G0 = d
	O = d + 4
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	P = l0 + 8
	h = *I(p.Add(a, v(u(l0))+4))
	ag = base.B2i32(h < g)
	if h < g {
		goto b
	}
	c = P
c:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h < g {
		goto d
	}
	Q = h
e:
	t = c + Q<<2
	if t != c {
		goto f
	}
	r = c
	s = c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = s
	*I(p.Add(a, u(O))) = r
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if V == ak {
		ad = g
		goto g
	}
	al = *I(p.Add(a, v(u(l0))+8))
	am = *I(p.Add(a, v(u(l0))+4))
	if am < 0 {
		goto h
	}
	W = P
i:
	an = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	ao = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	L = l0 + 8
k:
	X = (V - W) >> 2 << 2
	Y = L + X
	Z = Y + 4
	ap = *I(p.Add(a, v(u(l0))+12))
	if f < 0 {
		goto l
	}
	aa = f
m:
	ab = aa << 2
	if Z == L+ab {
		N = f
		goto n
	}
	ac = ab - X + -4
	if ac == 0 {
		goto o
	}
	base.MemoryCopy(m, Y, Z, ac)
o:
	aq = *I(p.Add(a, v(u(l0))+4))
	N = aq
n:
	if N < 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+4)) = N + -1
q:
	ad = 1
g:
	m.G0 = d + 16
	return ad
b:
	c = af
	goto c
d:
	Q = ah
	goto e
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = c
	j = t
	k = (t - c) >> 2
r:
	l = i(u(k) >> 1)
	n = e + l<<2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if u(b) <= u(R) {
		goto s
	}
	q = n + 4
	U = j
	K = k + (l ^ -1)
t:
	if K != 0 {
		e = q
		j = U
		k = K
		goto r
	}
	r = q
	s = q
	goto a
s:
	if !(u(R) <= u(b)) {
		q = e
		U = n
		K = l
		goto t
	}
	if k == 1 {
		C = e
		goto u
	}
	w = e
	x = l
v:
	y = i(u(x) >> 1)
	S = w + y<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ai = base.B2i32(u(z) < u(b))
	if u(z) < u(b) {
		goto w
	}
	A = w
x:
	if u(z) < u(b) {
		goto y
	}
	B = y
z:
	if B != 0 {
		w = A
		x = B
		goto v
	}
	C = A
u:
	o = n + 4
	if j == o {
		r = C
		s = o
		goto a
	}
	D = o
	E = (j - o) >> 2
A:
	F = i(u(E) >> 1)
	T = D + F<<2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aj = base.B2i32(u(b) < u(G))
	if u(b) < u(G) {
		goto B
	}
	H = T + 4
C:
	if u(b) < u(G) {
		goto D
	}
	J = E + (F ^ -1)
E:
	if J != 0 {
		D = H
		E = J
		goto A
	}
	r = C
	s = H
	goto a
w:
	A = S + 4
	goto x
y:
	B = x + (y ^ -1)
	goto z
B:
	H = D
	goto C
D:
	J = F
	goto E
h:
	W = al
	goto i
j:
	L = an
	goto k
l:
	aa = ap
	goto m
p:
	ar = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ar + -1
	goto q
}
func Fn20549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ae, d, O, af, P, h, ag, c, ah, Q, t, b, e, j, k i
	var l, n, R, w, x, y, S, z, ai, A, B, C, o, D, E, F i
	var T, G, aj, H, J, q, U, K, r, s, V, ak, al, am, W, an i
	var f, ao, L, X, Y, Z, ap, aa, ab, ac, aq, N, ar, ad i
	_, _, _, _ = ag, ai, aj, ao
	g = 0
	ae = m.G0
	d = ae - 16
	m.G0 = d
	O = d + 4
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	P = l0 + 8
	h = *I(p.Add(a, v(u(l0))+4))
	ag = base.B2i32(h < g)
	if h < g {
		goto b
	}
	c = P
c:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h < g {
		goto d
	}
	Q = h
e:
	t = c + Q<<2
	if t != c {
		goto f
	}
	r = c
	s = c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = s
	*I(p.Add(a, u(O))) = r
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if V == ak {
		ad = g
		goto g
	}
	al = *I(p.Add(a, v(u(l0))+8))
	am = *I(p.Add(a, v(u(l0))+4))
	if am < 0 {
		goto h
	}
	W = P
i:
	an = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+4))
	ao = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	L = l0 + 8
k:
	X = (V - W) >> 2 << 2
	Y = L + X
	Z = Y + 4
	ap = *I(p.Add(a, v(u(l0))+12))
	if f < 0 {
		goto l
	}
	aa = f
m:
	ab = aa << 2
	if Z == L+ab {
		N = f
		goto n
	}
	ac = ab - X + -4
	if ac == 0 {
		goto o
	}
	base.MemoryCopy(m, Y, Z, ac)
o:
	aq = *I(p.Add(a, v(u(l0))+4))
	N = aq
n:
	if N < 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+4)) = N + -1
q:
	ad = 1
g:
	m.G0 = d + 16
	return ad
b:
	c = af
	goto c
d:
	Q = ah
	goto e
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = c
	j = t
	k = (t - c) >> 2
r:
	l = i(u(k) >> 1)
	n = e + l<<2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if u(b) <= u(R) {
		goto s
	}
	q = n + 4
	U = j
	K = k + (l ^ -1)
t:
	if K != 0 {
		e = q
		j = U
		k = K
		goto r
	}
	r = q
	s = q
	goto a
s:
	if !(u(R) <= u(b)) {
		q = e
		U = n
		K = l
		goto t
	}
	if k == 1 {
		C = e
		goto u
	}
	w = e
	x = l
v:
	y = i(u(x) >> 1)
	S = w + y<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ai = base.B2i32(u(z) < u(b))
	if u(z) < u(b) {
		goto w
	}
	A = w
x:
	if u(z) < u(b) {
		goto y
	}
	B = y
z:
	if B != 0 {
		w = A
		x = B
		goto v
	}
	C = A
u:
	o = n + 4
	if j == o {
		r = C
		s = o
		goto a
	}
	D = o
	E = (j - o) >> 2
A:
	F = i(u(E) >> 1)
	T = D + F<<2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aj = base.B2i32(u(b) < u(G))
	if u(b) < u(G) {
		goto B
	}
	H = T + 4
C:
	if u(b) < u(G) {
		goto D
	}
	J = E + (F ^ -1)
E:
	if J != 0 {
		D = H
		E = J
		goto A
	}
	r = C
	s = H
	goto a
w:
	A = S + 4
	goto x
y:
	B = x + (y ^ -1)
	goto z
B:
	H = D
	goto C
D:
	J = F
	goto E
h:
	W = al
	goto i
j:
	L = an
	goto k
l:
	aa = ap
	goto m
p:
	ar = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ar + -1
	goto q
}
func Fn20627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, l, n, e, o, q, r, s, t, w, x, y, c i
	var d i
	var z, A j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if b == 0 {
		c = 1
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	l = m.T0[h].(func(*base.Module, i, i) i)(m, b, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		c = 1
		goto a
	}
	e = l2 << 2
	d = e + i(k[11])
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 8, 8)))
	if z != 0 {
		goto c
	}
	q = *I(p.Add(a, u(d)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 4, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 1))))
	c = s
a:
	return c & 1
b:
	return 0
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+w)), 4, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 1))))
	c = base.B2i32(j(v(A)>>(uint(base.I64_extend_i32_u(l1))%64))&1 == 0) ^ y
	goto a
}
func Fn20713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, j, c, k, d, l, n, o, e, q, r i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn16390(m, g, 20000, b+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l1))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1108, 4)))
	if d == 0 {
		e = c
		goto c
	}
	l = Fn23435(m, d, 150246, 5, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l1))+4))
	e = o
c:
	Fn24163(m, e, l0+20, 1149, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return 1
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 150246
	Fn52178(m, 1453, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21294(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, g, b, c, k, h, l, n, o, q, d, e, r i
	j = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
		goto a
	}
	b = g
b:
	c = b + -16
	*I(p.Add(a, v(u(l0))+8)) = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if h != 0 {
		goto c
	}
	d = c
d:
	if f != d {
		b = d
		goto b
	}
a:
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, e, r-e)
	a = m.M
e:
	return l0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[h].(func(*base.Module, i))(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		q = *I(p.Add(a, v(u(l0))+8))
		d = q
		goto d
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn21399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, c, g, h, k, l, d i
	var n j
	e = m.G0
	a = e - 32
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 296, 4)))
	if c == 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = 267108
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = a + 12
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*I(p.Add(b, v(u(a))+24)) = 12604
	g = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 300, 4)))
	n = *J(p.Add(b, v(u(a))+24))
	*J(p.Add(b, u(a))) = n
	k = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, c, a, 2, a+20)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		d = 1
		goto c
	}
a:
	d = 0
c:
	m.G0 = a + 32
	return d
b:
	return 0
}
func Fn21520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, d, k, l, n, o, q, r, s, t, w i
	var c i
	_, _ = h, t
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn21515(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	h = Fn12334(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	d = Fn9798(m, 128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	c = 1
	goto b
a:
	return 0
d:
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = Fn11994(m, d, n, o, q, 4, 3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = r
	t = Fn12334(m, l0, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = l
	goto b
}
func Fn21570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, l, x, e, y, q, z, A, n, o, r, s, t, w i
	var C, D, E, F, G i
	var f j
	_ = y
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = 10231712
	*I(p.Add(a, v(u(l0))+136)) = 10233016
	*I(p.Add(a, v(u(l0))+140)) = 10
	c = l0 + 152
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
	*I(p.Add(a, v(u(c))+36)) = l0 + 184
	*I(p.Add(a, v(u(c))+60)) = l0 + 208
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+236)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = d
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*I(p.Add(a, v(u(c))+96)) = l0 + 244
	*I(p.Add(a, v(u(c))+92)) = l
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+116)) = l0 + 264
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+284)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+292)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = d
	*J(p.Add(a, v(u(c))+232)) = f
	*B(p.Add(a, v(u(c))+216)) = b(g)
	*B(p.Add(a, v(u(c))+200)) = b(g)
	*B(p.Add(a, v(u(c))+184)) = b(g)
	*B(p.Add(a, v(u(c))+168)) = b(g)
	*B(p.Add(a, v(u(c))+152)) = b(g)
	*I(p.Add(a, v(u(c))+244)) = l
	*I(p.Add(a, v(u(c))+248)) = l0 + 396
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = d
	*I(p.Add(a, v(u(c))+268)) = d
	x = 256
	*I(p.Add(a, v(u(c))+260)) = l0 + 408
	*I(p.Add(a, v(u(c))+256)) = l
	*I(p.Add(a, v(u(c))+272)) = l
	*I(p.Add(a, v(u(c))+276)) = l0 + 424
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = l
	*I(p.Add(a, v(u(c))+288)) = l0 + 436
	*I(p.Add(a, v(u(c))+300)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = f
	*H(p.Add(a, v(u(c))+296)) = h(x)
	*I(p.Add(a, v(u(l0))+136)) = 10239376
	*I(p.Add(a, u(l0))) = 10239276
	e = l0 + 4
	y = 10239232
	q = *I(p.Add(a, base.MemoryEA(m, 10239232, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = q
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 10239232, 8, 4)))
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
	w = *I(p.Add(a, k[13]))
	*I(p.Add(a, u(e))) = w
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 10239232, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+C)), 0, 4))) = D
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-16)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, 10239232, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 8))) = 0
	*I(p.Add(a, v(u(e))+116)) = l0 + 116
	*I(p.Add(a, v(u(e))+112)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 4))) = G
	*I(p.Add(a, v(u(l0))+136)) = 10239104
	*I(p.Add(a, u(l0))) = 10238872
	*I(p.Add(a, u(e))) = 10238948
	*I(p.Add(a, u(c))) = 10239208
	return l0
}
func Fn21658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, l, n, o, q, c, r, s, d, t i
	var w, x i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))))
	if e != 1 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if f != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b = 0
	Fn20661(m, g, 10242896, 369366, 4, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+-12)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k+4)), 0, 4)))
	if l == 23 {
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if n != 1 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 133, 1))))
	c = q << 3
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10214256, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 10214260, 4)))
	d = 0
	Fn20661(m, o, 10242918, r, s, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	w = Fn21544(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
b:
	return 0
}
func Fn22078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, f, w, x, y, z, A, l, C, D, g, h, d, n, j i
	var E, o, F, q, r, G, s, H, J, e i
	t = m.G0
	c = t - 16
	m.G0 = c
	f = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = Fn16390(m, w, 20000, c+15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		e = f
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 244, 4)))
	if A != 3 {
		goto e
	}
	l = *I(p.Add(a, v(u(l1))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1756, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	g = 1656
	h = 0
	d = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 4)))
	if g < j {
		goto c
	}
	if n+j <= g {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	o = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+(g-j)<<(uint(o)%32)+h<<(uint(o)%32))), 0, 4)))
	r = F
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	Fn24162(m, l, l0+4, 202486, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 16
	return e
a:
	return 0
e:
	s = Fn22149(m, l1+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s == 0 {
		e = f
		goto b
	}
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))) = b(J)
	e = 0
	goto b
d:
	r = 433701
	goto g
c:
	q = d + 4
	if q != 0 {
		h = n + h
		d = q
		goto f
	}
	goto d
	goto d
}
func Fn22208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, C, D, l, E, n, o, F, e, G, J, q, r, s, t i
	var c, f, K, g, w, d, x, L, y, N, z, O, P, Q, R, S i
	var T, j i
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 74, 1))) = b(k)
	if l2 == k {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 276, 4)))
	l = *I(p.Add(a, v(u(l0))+56))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 160, 4)))
	n = E + D*112
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	F = m.G1
	e = 0
	if l == e {
		d = e
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1394, 1))))
	if J&1 != 0 {
		goto f
	}
	q = 12
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n+q)), 0, 4)))
	if r == 0 {
		d = e
		goto b
	}
	s = 24
	t = 0
	c = o + s
	f = l
h:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-10)), 0, 2))))
	g = t + K
	if u(o+r*s) <= u(c) {
		d = g
		goto b
	}
	w = 1
	if u(w) < u(f) {
		t = g
		c = c + 24
		f = i(u(f) >> (uint(w) % 32))
		goto h
	}
	d = g
b:
	*I(p.Add(a, v(u(l0))+52)) = d
	x = Fn22209(m, l0, l1, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if x != 0 {
		j = x
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+60))
	if 7 < u(y) {
		goto d
	}
	if i(1)<<(uint(y)%32)&212 == 0 {
		goto d
	}
	N = 257
	*H(p.Add(a, v(u(l0))+73)) = h(N)
d:
	P = i(*B(p.Add(a, v(u(l0))+73)))
	if P != 0 {
		goto i
	}
	Q = Fn22210(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return Q
c:
	return j
e:
	z = Fn22209(m, l0, l1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if z != 0 {
		j = z
		goto c
	}
	goto d
f:
	q = 16
	goto g
a:
	return 0
i:
	S = Fn22211(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = S
	goto c
}
func Fn22284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d, h, k, l, n, o, q, r, s, t i
	var w j
	_, _, _, _ = h, l, o, r
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	Fn22278(m, c+8, f, l1, c+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = Fn9696(m, d+24, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9696(m, d+36, l1+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = w
	o = Fn9696(m, d+56, l1+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9696(m, d+68, l1+44)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(t)
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn22385(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, c, C, Y, q, Z, f, D, l, E, aa, r, F, s, ab, ac i
	var ad, ae, n, af, o, G, ag, t, ah, g, J, k, K, ai, w, L i
	var x, aj, ak, al, am, y i
	var d, N, O, P, z, Q, R, e, S, T, U, A, V, W j
	X = m.G0
	c = X - 32
	m.G0 = c
	if l2 == 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	C = -10
g:
	Y = m.G0
	q = Y - 16
	m.G0 = q
	if -1 < l0 {
		d = l0
		f = c
		goto a
	}
	if -1 < C {
		d = l0
		f = c
		goto a
	}
	Z = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(Z)
	d = 0 - l0
	f = c + 1
a:
	D = Fn65655(m, q+15, d)
	a = m.M
	l = f + D
	if D&1 != 0 {
		goto h
	}
	r = l
	P = d
i:
	if u(r) <= u(f) {
		goto j
	}
	F = r
	z = P
k:
	s = F + -2
	Q = 100
	R = base.I64_div_u_s(z, Q)
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(z-R*Q)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(ab)
	if u(f) < u(s) {
		F = s
		z = R
		goto k
	}
j:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ac)
	m.G0 = q + 16
	ad = Fn22386(m, c, l-c, l2, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	y = ad
c:
	m.G0 = c + 32
	return y
e:
	n = Fn22387(m, l3, 23, 1024)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if n != 0 {
		goto l
	}
	y = 1
	goto c
f:
	C = 10
	goto g
h:
	E = l + -1
	N = 10
	O = base.I64_div_u_s(d, N)
	aa = base.I32_wrap_i64(d-O*N) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aa)
	r = E
	P = O
	goto i
b:
	return 0
l:
	o = n + 1
	if l1 != 0 {
		goto m
	}
	G = -10
n:
	ag = m.G0
	t = ag - 16
	m.G0 = t
	if -1 < l0 {
		e = l0
		g = o
		goto d
	}
	if -1 < G {
		e = l0
		g = o
		goto d
	}
	ah = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ah)
	e = 0 - l0
	g = n + 2
d:
	J = Fn65655(m, t+15, e)
	a = m.M
	k = g + J
	if J&1 != 0 {
		goto o
	}
	w = k
	U = e
p:
	if u(w) <= u(g) {
		goto q
	}
	L = w
	A = U
r:
	x = L + -2
	V = 100
	W = base.I64_div_u_s(A, V)
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(A-W*V)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(aj)
	if u(g) < u(x) {
		L = x
		A = W
		goto r
	}
q:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(ak)
	m.G0 = t + 16
	al = k - o
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = k - am
	y = 0
	goto c
m:
	G = 10
	goto n
o:
	K = k + -1
	S = 10
	T = base.I64_div_u_s(e, S)
	ai = base.I32_wrap_i64(e-T*S) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ai)
	w = K
	U = T
	goto p
}
func Fn22403(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, d, n, e, o, q, r, s, t, w, f, g, x, h, y i
	var z, k i
	l = m.G0
	c = l - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if n != 1 {
		goto a
	}
	e = 1
	*I(p.Add(a, v(u(l0))+40)) = d + e
	o = 251
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(o)
	q = *I(p.Add(a, v(u(l0))+16))
	r = Fn10168(m, q, c+15, e, 1024)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = r
c:
	m.G0 = c + 16
	return k
a:
	t = *I(p.Add(a, v(u(l0))+16))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	f = d + 2
	g = w + i(u(f)>>3)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	h = 1
	y = i(j(x) | j(h<<(uint(f&7)%32)))
	*B(p.Add(a, v(u(g))+1)) = b(y)
	z = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = z + h
	k = 0
	goto c
b:
	return 0
}
func Fn22433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, o, q, r, c, g, f, s, d i
	var h j
	l = Fn52094(m, l0+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = Fn52215(m, o, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		d = e
		goto a
	}
	if l != 0 {
		d = e
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if g == 3 {
		d = e
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	*J(p.Add(a, v(u(l1))+v(k[16]))) = h
	if u(g+-3) < 2 {
		d = 0
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 616, 8))) = 0
	*J(p.Add(a, v(u(c))+608)) = h
	f = 0
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = s
	d = f
a:
	*I(p.Add(a, v(u(l0))+28)) = -1
	return d
b:
	return 0
}
func Fn22482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) int32 {
	a := m.M
	var f, y, c, z, A, C, l, n, E, e, o, h, g, j, q, r i
	var F, G, H, K, s i
	var L, t, k, N, w, O, x d
	f = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(f)
	*B(p.Add(a, v(u(c))+30)) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*J(p.Add(a, v(u(c))+16)) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(c))+12)) = z
	Fn22483(m, l0, l1, l2, l3, l4, c+12, c+31, c+30)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(c))+20))
	if C == 0 {
		s = f
		goto b
	}
	l = c + 12
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if n != 0 {
		goto c
	}
	r = 0
d:
	F = i(*B(p.Add(a, v(u(c))+31)))
	G = i(*B(p.Add(a, v(u(c))+30)))
	H = Fn22485(m, l0, l1, l2, r, l5, F, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = H
b:
	m.G0 = c + 32
	return s
a:
	return 0
c:
	E = *I(p.Add(a, v(u(l))+4))
	e = 0
	o = n << 2
	h = E
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if e == 0 {
		goto f
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	k = d(2.220446049250313e-16)
	N = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_gt(base.F64_add(base.F64_add(base.F64_sub(L, base.F64_mul(t, k)), base.F64_sub(N, base.F64_mul(w, k))), base.F64_sub(O, base.F64_mul(x, k))), base.F64_add(x, base.F64_add(w, t))) == 0 {
		j = e
		goto g
	}
f:
	j = g
g:
	q = o + -4
	if q != 0 {
		e = j
		o = q
		h = h + 4
		goto e
	}
	r = j
	goto d
}
func Fn22516(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, e, f, h, b, j, r, s, k, t, c, d, l, n, w, o i
	var x, y, z, A, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if g == 0 {
		return 0
	}
	e = 0
	f = g + -1
	if f == e {
		n = e
		goto b
	}
	h = f
	b = i(u(f) >> 1)
	j = 0
c:
	r = *I(p.Add(a, v(u(l0))+40))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+b<<2)), 0, 4)))
	k = Fn22517(m, l0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	c = j
e:
	if k != 0 {
		goto f
	}
	d = b
g:
	l = i(u(c+d) >> 1)
	if c != d {
		h = d
		b = l
		j = c
		goto c
	}
	n = l
b:
	w = *I(p.Add(a, v(u(l0))+40))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4)))
	x = Fn22517(m, l0, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		q = e
		goto h
	}
	z = Fn22518(m, l0, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = base.B2i32(z == 0)
h:
	return q
a:
	return 0
d:
	c = b + 1
	goto e
f:
	d = h
	goto g
}
func Fn22641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, e, k, l, f, n, o, q, r, s, t, b, w, x i
	var g, y, z, A, C, D, E, F, d i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn22651(m, l2, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	f = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	o = i(*B(p.Add(a, v(u(c))+1)))
	q = i(*B(p.Add(a, u(f))))
	r = Fn22637(m, k, l, n, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if -1 < r {
		d = e
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	*I(p.Add(a, u(l0))) = b
	if b == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	z = i(*B(p.Add(a, u(b))))
	A = i(*B(p.Add(a, v(u(g))+1)))
	C = Fn22637(m, w, x, y, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 1 {
		d = e
		goto b
	}
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	*I(p.Add(a, u(l1))) = F
c:
	d = 1
b:
	return d
a:
	return 0
}
func Fn22710(m *base.Module, l0 int32, l1 int32) int32 {
	var n u
	a := m.M
	var o, b, c, q, r, s, d, t, g, e, h, f, w, x, y, z i
	var k, l, A, B i
	var C j
	_, _ = q, x
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	c = l0 + 36
	q = Fn9563(m, c, 0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn22719(m, b+8, r, l1, l1, b+4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
d:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = 0
	e = d & 2147483647
	if e == 1 {
		goto e
	}
	h = d + -1
f:
	if e == 2147483647 {
		goto g
	}
	f = h
h:
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(d), base.Ui32(f)))
	if d != w {
		goto d
	}
	if f != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	if -1 < d {
		goto a
	}
i:
	x = Fn9368(m, c, e)
	a = m.M
a:
	k = *I(p.Add(a, v(u(b))+4))
	l = 0
	*I(p.Add(a, v(u(b))+4)) = l
	if k == l {
		goto j
	}
	A = Fn22718(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	Fn9018(m, A, 72)
	a = m.M
j:
	m.G0 = b + 16
	return 0
c:
	y = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn22720(m, b+4, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
b:
	return 0
e:
	h = g
	goto f
g:
	f = g
	goto h
}
func Fn22836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, b, g, e, h, j, k, l i
	_ = h
	f = m.G0
	c = f - 16
	m.G0 = c
	d = l0 + 20
	b = Fn9646(m, c+4, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	e = Fn22832(m, d, b)
	a = m.M
	if e != l0+24 {
		h = Fn22833(m, d, e)
		a = m.M
	} else {
	}
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < j {
	} else {
		k = *I(p.Add(a, u(b)))
		l = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, k, l&2147483647)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn22966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, k, c, d, e i
	var l j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	b = 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = g
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = l
	h = *I(p.Add(a, u(l1)))
	switch h {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	default:
	}
e:
	return l0
d:
	e = 16
	base.MemoryCopy(m, l0+e, l1+e, i(392))
	goto e
c:
	d = 16
	base.MemoryCopy(m, l0+d, l1+d, i(200))
	return l0
b:
	c = 16
	base.MemoryCopy(m, l0+c, l1+c, i(228))
	return l0
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = k
	return l0
}
func Fn23163(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	_, _ = g, j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	e = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, f)
	a = m.M
a:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	g = Fn8423(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = Fn8075(m, b+64)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return b
	}
b:
	return 0
}
func Fn23312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, c, s, t, g, w, x, f, l, y, z, A, C, n, D i
	var E, o i
	var q, r j
	e = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = q
	*B(p.Add(a, v(u(d))+76)) = b(e)
	*H(p.Add(a, v(u(d))+68)) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+600)) = e
	*I(p.Add(a, v(u(d))+588)) = e
	*I(p.Add(a, v(u(d))+72)) = e
	c = *I(p.Add(a, v(u(l1))+v(k[3])))
	s = *I(p.Add(a, v(u(l1))+1024))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1096, 4)))
	if t != 2 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = g
	w = *I(p.Add(a, v(u(c))+632))
	x = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = g + w + x
a:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = f
	*I(p.Add(a, v(u(c))+44)) = f
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	l = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = y + l
	z = *I(p.Add(a, v(u(l1))+v(k[17])))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 180, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A+C<<2)), 0, 4)))
	if n == 0 {
		o = l
		goto b
	}
	D = Fn23473(m, n, l0+36)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	o = D
b:
	return o
c:
	return 0
}
func Fn23460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, g, k, l, h, d, n, o, f i
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+8)) = c + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k == e {
		f = e
		goto a
	}
	Fn23449(m, g, c+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	h = 1
	d = Fn27327(m, l1, c+4, h, 0, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	if d == 0 {
		f = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4))) = 9359917
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1691, 1))) = b(o)
	f = 0
a:
	m.G0 = c + 16
	return f
b:
	return 0
}
func Fn23824(m *base.Module) int32 {
	a := m.M
	var g, h, b, j, l, n, o, c, d, q, r, s, t, e, f, w i
	var x, y, z i
	_, _ = n, y
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, 1069588, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+12))
	if c != 0 {
		goto b
	}
	d = 0
	e = d
	f = d
c:
	w = *I(p.Add(a, k[18]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 16
		return f
	}
a:
	return 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = m.T0[q].(func(*base.Module) i)(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+12))
	e = t
	f = base.B2i32(r != 0)
	goto c
}
func Fn23878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, d, s, e, j, l, t, g, f, n, o, q, w, x, y i
	var z, A, C i
	r = m.G0
	c = r - 432
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 8))) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	d = c + 28
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(s)
	e = 0
a:
	j = d + e
	if e == 192 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[19]))), 0, 1))))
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
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[19]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(o)
	q = 1
	if o != 0 {
		g = g + q
		f = f + q
		goto d
	}
f:
	x = f + -5
	*H(p.Add(a, u(d))) = h(x)
	y = i(*H(p.Add(a, v(u(d))+2)))
	z = f - y + -8
	*H(p.Add(a, v(u(d))+4)) = h(z)
	*I(p.Add(a, v(u(c))+428)) = 143
	*I(p.Add(a, v(u(c))+424)) = 512701
	*I(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+12)) = l2
	*I(p.Add(a, v(u(c))+8)) = l1
	A = Fn15017(m, l0+776, c+8, base.I64_extend_i32_u(l3))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	m.G0 = c + 432
	return A
b:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+7)), 0, 1))) = b(t)
	goto c
e:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(w)
	goto f
g:
	return 0
}
func Fn23879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, e, k, l, c, n, f, o i
	var g j
	h = m.G0
	d = h - 16
	m.G0 = d
	e = Fn23877(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 10281964
	Fn15035(m, l1+776, d+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(n+-3) < 2 {
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = g
	f = 0
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = g
b:
	m.G0 = d + 16
	return e
a:
	return 0
}
func Fn24151(m *base.Module, l0 int32) {
	a := m.M
	var e, o, q, c, r, s, t, w, x, f, g, d, h, j, y, z i
	var A, C, D, E, F, G, l, n, H, J i
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if o != 3 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+76))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8964, 4)))
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 69, 1))) = b(r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 680, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if t == 4 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0+672)), 0, 4)))
	*I(p.Add(a, v(u(c))+592)) = w
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+676)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+596)), 0, 1))) = b(x)
	f = 0
	*B(p.Add(a, v(u(c))+597)) = b(f)
	g = c + 76
	d = f
d:
	h = g + d
	if d == 511 {
		goto e
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+156+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
	if j != 0 {
		d = d + 1
		goto d
	}
f:
	z = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, v(u(c))+72)) = 3
	*I(p.Add(a, v(u(c))+588)) = z
c:
	A = *I(p.Add(a, v(u(l0))+76))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8964, 4)))
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 69, 1))) = b(D)
	return
b:
	if e == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	if F != 0 {
		goto a
	}
	if e != 1053 {
		n = e
		goto g
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if G != 0 {
		goto h
	}
	l = 1317
i:
	n = l
g:
	H = i(*B(p.Add(a, v(u(l0))+v(k[20]))))
	if H != 0 {
		goto a
	}
	Fn52178(m, n, 1024, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto j
	}
a:
	return
e:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(y)
	goto f
h:
	l = 1053
	goto i
j:
	return
}
func Fn24258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, k i
	var l, n, o j
	e = l6
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223024
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	*I(p.Add(a, u(l0))) = 10223072
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c
	*J(p.Add(a, v(u(l0))+24)) = 281474976710656
	*I(p.Add(a, v(u(l0))+20)) = 10736364
	g = i(*B(p.Add(a, u(l5))))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = l4
	if g != 0 {
		d = c
	} else {
		d = f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))) = b(e)
	h = i(*B(p.Add(a, u(l5))))
	k = h ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))) = b(k)
	return l0
}
func Fn24344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, g, k j
	var s, l, e, t, w, f, x, n, o, d, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = e
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		n = f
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
	*I(p.Add(a, v(u(l0))+128)) = 2
	d = 0
	*I(p.Add(a, v(u(l0))+112)) = d
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, u(l0))) = 10053140
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+172)) = d
	*I(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, v(u(l0))+160)) = 9359917
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	y = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+168)) = y
	return l0
}
func Fn24731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, k, d, l, e, b, n, f, o, g i
	var q, r j
	h = m.G0
	c = h - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16390(m, k, 20000, c+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, v(u(e))+136)) = q | 128
	b = *I(p.Add(a, v(u(l1))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	f = n & -131
	*I(p.Add(a, v(u(b))+104)) = f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	switch o + -1 {
	case 0:
		g = 2
		goto a
	case 1:
		goto d
	default:
	}
e:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, v(u(b))+112)) = r | 128
c:
	m.G0 = c + 16
	return d
b:
	return 0
a:
	*I(p.Add(a, v(u(b))+104)) = g | f
	goto e
d:
	g = 128
	goto a
}
func Fn24874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, c, f, g, h, b, d, j, k, l, n i
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = e
	f = e
b:
	g = -48
	h = o + c
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if u((b+g)&255) < 10 {
		d = g
		goto a
	}
	if 6 <= u((b+-65)&255) {
		goto c
	}
	d = -55
a:
	j = 1
	*I(p.Add(a, u(l1))) = h + j
	k = 4
	l = f<<(uint(k)%32) + b + d
	n = c + j
	if n != k {
		c = n
		f = l
		goto b
	}
	return l
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = 8
	return 0
c:
	if 6 <= u((b+-97)&255) {
		goto d
	}
	d = -87
	goto a
}
func Fn24888(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.M
	var g, a, c, d, e, k, l, n, o, q, r i
	var f, s j
	_, _ = n, q
	g = m.G0
	a = g - 32
	m.G0 = a
	f = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = f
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
	Fn24887(m, l0, 1, a+8, l2, 0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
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
h:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
a:
	return
}
func Fn25132(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, d, r, s, t, h, w, x, y, z, A, g, C, D, E i
	var F, G, c, j, k, H, e, K, l, f, L, n, N i
	_, _ = y, D
	o = m.G0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1697, 1))))
	if r != 1 {
		g = d
		goto c
	}
	s = 0
	*B(p.Add(a, v(u(d))+1697)) = b(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if t != 1 {
		g = d
		goto c
	}
	h = *I(p.Add(a, v(u(d))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 260, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, h, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+8))
	g = A
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	D = Fn13846(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn23914(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+8))
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1784, 4)))
	*I(p.Add(a, v(u(c))+1784)) = j
	if k == j {
		goto d
	}
	Fn9058(m, k)
	a = m.M
d:
	H = 0
	*B(p.Add(a, v(u(c))+1780)) = b(H)
	e = *I(p.Add(a, v(u(c))+1768))
	if e == 0 {
		goto e
	}
	Fn16430(m, e+20)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	Fn9058(m, K)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = 0
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4))) = l
	*I(p.Add(a, v(u(c))+1768)) = l
e:
	f = *I(p.Add(a, v(u(c))+1772))
	if f == 0 {
		goto b
	}
	Fn16430(m, f+20)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	Fn9058(m, L)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8))) = 0
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4))) = n
	*I(p.Add(a, v(u(c))+1772)) = n
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn25213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, j, k, d, e, c, f, g, l, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if h == 4 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4))) = l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, v(u(l0))+592)) = j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+596)), 0, 1))) = b(k)
	d = 0
	*B(p.Add(a, v(u(l0))+597)) = b(d)
	e = l0 + 76
	c = d
b:
	f = e + c
	if c == 511 {
		goto c
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	if g != 0 {
		c = c + 1
		goto b
	}
d:
	n = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, v(u(l0))+72)) = 3
	*I(p.Add(a, v(u(l0))+588)) = n
a:
	return
c:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(l)
	goto d
}
func Fn25529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, h, b, j, k, l, n, o, q, c, r, f, g, s, t i
	_, _, _ = k, r, s
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 540, 4)))
	if e != 1 {
		b = e
		goto d
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	b = h
d:
	if b != 0 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 4)))
	if j == 0 {
		goto b
	}
e:
	k = Fn28764(m, l2, 1519919, 8)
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
	return
a:
	return
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 4)))
	r = base.B2i32(c == 3)
	if c == 3 {
		goto g
	}
	f = 369366
h:
	if c == 3 {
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
	goto b
g:
	f = 383293
	goto h
i:
	g = 5
	goto j
}
func Fn25543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, e, o, q, r, s i
	var t, b, w, x, y, f, c, g, h j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 356, 4)))
	if d != 0 {
		goto b
	}
	b = 0
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = b
	e = *I(p.Add(a, v(u(l2))+352))
	if e == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	w = m.T0[q].(func(*base.Module, i) j)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	x = *J(p.Add(a, v(u(l0))+104))
	f = x
	c = w
a:
	g = c + f
	if v(g) < v(c) {
		goto f
	}
	h = g
g:
	*J(p.Add(a, v(u(l0))+96)) = h
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	t = m.T0[l].(func(*base.Module, i) j)(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = t
		goto c
	}
e:
	return 0
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 498, 1))))
	if s != 1 {
		f = b
		c = -1
		goto a
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1448, 8)))
	f = b
	c = y
	goto a
f:
	h = -1
	goto g
}
func Fn25577(m *base.Module, l0 int32, l1 int64) {
	b := m.M
	var r, a, e, d i
	var h, k, c, l, n, f, g, s, t, o, q j
	r = m.G0
	a = r - 16
	m.G0 = a
	if base.B2i32(l1 == 0) == 0 {
		k = l1 >> 63
		c = l1 ^ k - k
		l = 0
		e = base.I32_wrap_i64(base.I64_clz(c))
		d = e + 49
		if d&64 == 0 {
			if d == 0 {
				f = c
				g = l
			} else {
				n = base.I64_extend_i32_u(d)
				f = c << (uint(n) % 64)
				g = j(v(c)>>(uint(base.I64_extend_i32_u(64-d))%64)) | l<<(uint(n)%64)
			}
		} else {
			f = 0
			g = c << (uint(base.I64_extend_i32_u(e+-15)) % 64)
		}
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = g
		s = *J(p.Add(b, v(u(a))+8))
		t = *J(p.Add(b, u(a)))
		o = t
		q = s ^ 281474976710656 + base.I64_extend_i32_u(16446-e)<<48 | l1&j(-9223372036854775807-1)
	} else {
		h = 0
		o = h
		q = h
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8))) = o
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = q
	m.G0 = a + 16
	return
}
func Fn25681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, c, d, e, f, g, h, s, k, t, l i
	var w, n, o, x j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	if b == c {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		if d == e {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			if f == g {
				w = *J(p.Add(a, v(u(l0))+8))
				n = -4611686018427387905
				o = 0
				x = *J(p.Add(a, v(u(l1))+8))
				h = base.B2i32(x&n != o)
				if base.B2i32(w&n == o) == h {
					l = h
				} else {
					s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
					k = 2
					t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
					l = base.B2i32(u(s&k) < u(t&k))
				}
				return l
			}
			return base.B2i32(u(f) < u(g))
		}
		return base.B2i32(u(d) < u(e))
	}
	return base.B2i32(u(b) < u(c))
}
func Fn25769(m *base.Module, l0 int32) {
	a := m.M
	var j, f, e, g, k, b, c, l, d, n, h, o i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if j == 0 {
	} else {
		f = 0
		e = f
		g = f
		for {
			k = *I(p.Add(a, v(u(l0))+4))
			b = k + e
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
			if c == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = c
				l = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
				Fn9018(m, c, l-c)
				a = m.M
			}
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if d == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4))) = d
				n = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
				Fn9018(m, d, n-d)
				a = m.M
			}
			h = g + 1
			o = *I(p.Add(a, v(u(l0))+8))
			if u(h) < u(o) {
				e = e + 64
				g = h
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	return
}
func Fn25820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, d, j, k, l, c, n, o, e i
	f = m.G0
	if l4 != 0 {
		goto c
	}
	if l3 == 0 {
		e = l2
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if g != 2 {
		e = l2
		goto a
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	if u(h-d) < 136 {
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = d + 136
	c = d
e:
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, c, l2, i(136))
f:
	n = Fn25792(m, l0, l1, c, l3, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
a:
	return e
d:
	j = Fn52150(m, b, 136)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto e
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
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
func Fn26134(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e j
	var c i
	d = 0
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = c
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+104)) = b(c)
	*B(p.Add(a, v(u(l0))+100)) = b(c)
	*I(p.Add(a, v(u(l0))+96)) = c
	*I(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(c)
	*I(p.Add(a, v(u(l0))+48)) = 14814388
	*J(p.Add(a, v(u(l0))+80)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+128)) = c
	*I(p.Add(a, v(u(l0))+52)) = l0 + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+85)), 0, 8))) = d
	e = *J(p.Add(a, base.MemoryEA(m, 0, 10807896, 8)))
	*J(p.Add(a, v(u(l0))+120)) = e
	*J(p.Add(a, v(u(l0))+112)) = e
	return l0
}
func Fn26142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, j, k, l, b, n, d, e, c, f, o, q i
	if l1 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1060, 4))) = 1
	g = *I(p.Add(a, v(u(l0))+56))
	if g != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = l1
	f = h
d:
	*I(p.Add(a, v(u(l0))+56)) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 248, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return
c:
	j = Fn9798(m, 200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+56))
	b = Fn10092(m, j, l, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4))) = d
		e = 9761284
		*I(p.Add(a, u(b))) = e
		*I(p.Add(a, v(u(b))+188)) = 14814388
		*I(p.Add(a, v(u(b))+184)) = d
		*I(p.Add(a, v(u(b))+192)) = b + 188
		c = b
		f = e
		goto d
	}
a:
	return
}
func Fn26255(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, n, o, e, d, q, r, s, t, f, w i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(c) < u(g) {
		e = 1
		*I(p.Add(a, v(u(l0))+12)) = c + e
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 1))))
		if q != e {
			t = *I(p.Add(a, v(u(d))+168))
			f = t + c<<4 + 8
		} else {
			r = *I(p.Add(a, v(u(d))+168))
			s = *I(p.Add(a, v(u(d))+32))
			f = r + s*c*20 + 12
		}
		w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		return w
	}
	h = i(*B(p.Add(a, v(u(l0))+4)))
	if h != 1 {
		n = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+12)) = n
		o = i(*B(p.Add(a, v(u(l0))+5)))
		*B(p.Add(a, v(u(l0))+4)) = b(o)
		return -1
	}
	j = 0
	*B(p.Add(a, v(u(l0))+4)) = b(j)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 284, 4)))
	return l
}
func Fn26358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, f, q, r, g, d, h, e, s, t, j, l, n, w, x i
	var y, z, b i
	_, _ = r, y
	if l0 == 0 {
		goto b
	}
	c = l0 + 3128
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if o&15 != 0 {
		goto c
	}
	f = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if q == f {
		goto d
	}
c:
	r = Fn9547(m, c, 0)
	a = m.M
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	if g == 0 {
		goto e
	}
	d = g
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn9058(m, d)
	a = m.M
	if h != 0 {
		d = h
		goto f
	}
e:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1872, 4))) = e
	*I(p.Add(a, v(u(l0))+1352)) = e
	b = l0 + i(k[21])
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if s == e {
		goto g
	}
	t = *I(p.Add(a, v(u(b))+12))
	Fn24108(m, l0+9036, t)
	a = m.M
	j = 0
	*I(p.Add(a, v(u(b))+12)) = j
	l = *I(p.Add(a, v(u(b))+4))
	if l == j {
		goto a
	}
	n = l << 2
	if n == 0 {
		goto a
	}
	w = *I(p.Add(a, u(b)))
	base.MemoryFill(m, w, i(0), n)
a:
	*I(p.Add(a, v(u(b))+20)) = 0
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn9058(m, x)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 0
	*J(p.Add(a, u(l1))) = 0
	y = Fn9550(m, c)
	a = m.M
	return
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn9058(m, z)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 0
	*J(p.Add(a, u(l1))) = 0
	return
}
func Fn26415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, F, G, H, e, c, K, L, N, O, k, P, l, n, Q i
	var R, S, T, o, V, q, r, s, W, t, w, x, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap j
	var aq, ar, as, at, au, av, y, aw, ax, ay, az, aA, aB, aC, aD, aE j
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU j
	var aV, aW, aX, aY, aZ, a0, z, a1, a2, a3 j
	var a4, a5, A, f, g, h, C d
	_ = G
	E = m.G0
	b = E - 80
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, l3, b+72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = e & 511
	if 256 < c {
		goto c
	}
	switch c + -1 {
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
	case 6:
		goto j
	case 7:
		goto k
	default:
	}
	switch c + -130 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	s = i(u(e^-1)>>11) & 2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = s
	W = *I(p.Add(a, u(l1)))
	if W&8192 != 0 {
		goto o
	}
	t = s
p:
	*I(p.Add(a, v(u(b))+28)) = t
	A = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	w = base.F64_ne(f, d(0)) & base.F64_gt(g, f)
	if w != 0 {
		goto q
	}
	h = g
r:
	x = base.F64_lt(h, A)
	if x != 0 {
		goto s
	}
	C = h
t:
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = C
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Y = Fn22963(m, l0, X, w|x, g)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 80
		return Y
	}
b:
	return 0
u:
	a3 = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a3
	if e&32768 != 0 {
		goto v
	}
	r = 9
w:
	*I(p.Add(a, v(u(b))+24)) = r
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2
	a2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a2
	goto a
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(b))+20)) = q
	a0 = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, v(u(b))+32)) = a0
	z = -1
	a1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))))
	*J(p.Add(a, v(u(b))+48)) = z<<(uint(a1)%64) ^ z
	goto a
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(b))+20)) = o
	aZ = j(*U(p.Add(a, v(u(l1))+24)))
	*J(p.Add(a, v(u(b))+32)) = aZ
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(V + -1)
	goto a
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aW
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aX
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aY
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = base.I32_trunc_sat_f64_s(a5)
	goto a
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 8
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aT
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(aV)
	goto a
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 7
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aQ
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(aR)
	goto a
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 6
	aL = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aL
	aM = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aM
	aN = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aN
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = T
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5
	aI = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aI
	aJ = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aJ
	aK = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aK
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = S
	goto a
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 4
	aF = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aF
	aG = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aG
	aH = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aH
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = R
	goto a
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 3
	aC = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aC
	aD = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aD
	aE = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aE
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = Q
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aB
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = base.I32_trunc_sat_f64_s(a4)
	goto a
h:
	ay = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ay
	if e&32768 != 0 {
		goto H
	}
	n = 9
I:
	*I(p.Add(a, v(u(b))+24)) = n
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2
	ax = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ax
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(b))+20)) = l
	av = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, v(u(b))+32)) = av
	y = -1
	aw = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))))
	*J(p.Add(a, v(u(b))+48)) = y<<(uint(aw)%64) ^ y
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(b))+20)) = k
	au = j(*U(p.Add(a, v(u(l1))+24)))
	*J(p.Add(a, v(u(b))+32)) = au
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(P + -1)
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 8
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(at)
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 7
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(ap)
	goto a
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 6
	aj = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aj
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ak
	al = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = al
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = O
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5
	ag = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ag
	ah = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ah
	ai = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ai
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = N
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 4
	ad = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ad
	ae = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ae
	af = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = af
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = L
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 3
	aa = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aa
	ab = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ab
	ac = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ac
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = K
	goto a
c:
	switch c + -257 {
	case 0:
		goto x
	case 1:
		goto G
	case 2:
		goto E
	case 3:
		goto C
	case 4:
		goto u
	case 5:
		goto z
	case 6:
		goto y
	case 7:
		goto A
	default:
	}
	switch c + -386 {
	case 0:
		goto F
	case 1:
		goto D
	case 2:
		goto B
	default:
		goto a
	}
H:
	n = 10
	goto I
v:
	r = 10
	goto w
o:
	t = 1
	goto p
q:
	h = f
	goto r
s:
	C = A
	goto t
}
func Fn26680(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, y, l, n, z, A, C, D, E, F, G, H, J, o, q, r i
	var f, b, g, h, c, j, K, L, s, t, w, x, d, e, N, O i
	var P i
	k = Fn26678(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 420, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1912, 4)))
	if z != 2 {
		goto b
	}
	m.T0[l].(func(*base.Module, i, i))(m, l0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 55
	*I(p.Add(a, u(l0))) = 395466
	return
d:
	C = Fn26677(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	E = Fn26677(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if G == 0 {
		goto b
	}
	H = Fn26677(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	q = 884717
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if r == 0 {
		x = q
		goto e
	}
	f = o + 1
	b = q
	g = 3
	h = r
f:
	c = h & 255
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if j == 0 {
		d = b
		e = c
		goto c
	}
	if g == 0 {
		d = b
		e = c
		goto c
	}
	if h&255 == j {
		goto g
	}
	K = Fn9245(m, c)
	a = m.M
	L = Fn9245(m, j)
	a = m.M
	if K != L {
		d = b
		e = c
		goto c
	}
g:
	s = 1
	t = b + s
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if w != 0 {
		f = f + s
		b = t
		g = g + -1
		h = w
		goto f
	}
	x = t
e:
	d = x
	e = 0
c:
	N = Fn9245(m, e)
	a = m.M
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	P = Fn9245(m, O)
	a = m.M
	if N-P != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 54
	*I(p.Add(a, u(l0))) = 395158
	return
a:
	return
}
func Fn27026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, h, l, n, o, q, r, s, t, w, f i
	var x j
	_, _ = h, n
	g = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))))
	d = 1
	*B(p.Add(a, v(u(l0))+v(k[22]))) = b(d)
	e = i(*B(p.Add(a, v(u(l0))+v(k[23]))))
	*B(p.Add(a, v(u(l0))+v(k[23]))) = b(d)
	if l1 == 0 {
		goto b
	}
	h = Fn28317(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28314(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	f = 1
d:
	*B(p.Add(a, v(u(l0))+v(k[22]))) = b(c)
	*B(p.Add(a, v(u(l0))+v(k[23]))) = b(e)
	return f
a:
	w = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6896, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+v(k[23]))) = b(e)
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
b:
	q = Fn28316(m, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	s = Fn28312(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto d
}
func Fn27062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, o, q, c, d, r, e, f, g, s, h, t i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	k = Fn46339(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = k
	n = Fn16374(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = q
	c = 0
	d = *I(p.Add(a, v(u(l1))+44))
	if d == c {
		e = c
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = r
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*I(p.Add(a, v(u(l0))+12)) = e
	f = *I(p.Add(a, v(u(l1))+28))
	switch f {
	case 0:
		goto d
	case 1, 2, 3:
		goto a
	case 4, 5:
		goto e
	default:
	}
	if f != 246 {
		goto a
	}
d:
	s = *I(p.Add(a, v(u(l1))+32))
	h = s
f:
	*I(p.Add(a, v(u(l0))+16)) = h
a:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 82, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(t)
	return
b:
	return
e:
	g = *I(p.Add(a, v(u(l1))+32))
	if g != 31 {
		h = g
		goto f
	}
	goto a
	goto a
}
func Fn27074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, o, q, r, g, c, e, h, k, s, l, d i
	var n j
	b = l1 + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f != 0 {
		goto c
	}
	o = Fn25106(m, l2, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if o == 0 {
		goto e
	}
	return 1
a:
	return d
b:
	h = 0
	if e != 0 {
		d = h
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1744, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	if k != 0 {
		goto f
	}
	l = s
g:
	*I(p.Add(a, u(b))) = l
	d = h
	goto a
c:
	g = 0
	if f != 16005200 {
		d = g
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	if n&268435968 != 512 {
		d = g
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1908, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	if n&256 == 0 {
		e = c
		goto b
	}
	*I(p.Add(a, u(l1))) = c
	e = c
	goto b
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = r
	goto b
d:
	return 0
f:
	l = k
	goto g
}
func Fn27270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, c, l, d, n, e, s, t, o, w, q, x, y, z, f i
	var g, h, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	j = l0 + 4604
	c = *I(p.Add(a, v(u(l0))+v(k[24])))
	if c < 0 {
		goto b
	}
	l = j
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = l + d*36
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if l2 == 0 {
		goto d
	}
	if e != 0 {
		f = b
		g = c
		h = d
		goto a
	}
	s = Fn14662(m, 0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	q = s
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4))) = q
	x = *I(p.Add(a, v(u(l0))+v(k[24])))
	y = *I(p.Add(a, v(u(l1))+8))
	z = *I(p.Add(a, v(u(l0))+v(k[25])))
	f = z
	g = x
	h = y
a:
	if g < 0 {
		goto g
	}
	r = j
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(r+h*36)), 0, 4))) = l2
	return
b:
	l = b
	goto c
d:
	if e == 0 {
		f = b
		g = c
		h = d
		goto a
	}
	o = 0
	Fn26325(m, o, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		q = o
		goto f
	}
e:
	return
g:
	r = f
	goto h
}
func Fn27438(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, d, r, s, t, h, w, x, y, z, A, g, C, D, E i
	var F, G, c, j, k, H, e, K, l, f, L, n, N i
	_, _ = y, D
	o = m.G0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1697, 1))))
	if r != 1 {
		g = d
		goto c
	}
	s = 0
	*B(p.Add(a, v(u(d))+1697)) = b(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if t != 1 {
		g = d
		goto c
	}
	h = *I(p.Add(a, v(u(d))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 260, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, h, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+8))
	g = A
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	D = Fn13846(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn23914(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+8))
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1784, 4)))
	*I(p.Add(a, v(u(c))+1784)) = j
	if k == j {
		goto d
	}
	Fn9058(m, k)
	a = m.M
d:
	H = 0
	*B(p.Add(a, v(u(c))+1780)) = b(H)
	e = *I(p.Add(a, v(u(c))+1768))
	if e == 0 {
		goto e
	}
	Fn16430(m, e+20)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	Fn9058(m, K)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = 0
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4))) = l
	*I(p.Add(a, v(u(c))+1768)) = l
e:
	f = *I(p.Add(a, v(u(c))+1772))
	if f == 0 {
		goto b
	}
	Fn16430(m, f+20)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	Fn9058(m, L)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8))) = 0
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4))) = n
	*I(p.Add(a, v(u(c))+1772)) = n
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn27645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, c, r, d, e, f, g, h, l, s, n i
	var o j
	_ = q
	q = 17902200
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+132)) = c
	*I(p.Add(a, v(u(l0))+128)) = l7
	*I(p.Add(a, v(u(l0))+124)) = c
	*I(p.Add(a, v(u(l0))+120)) = l6
	*I(p.Add(a, v(u(l0))+116)) = l3
	*I(p.Add(a, v(u(l0))+112)) = l5
	*I(p.Add(a, v(u(l0))+36)) = 6
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+28)) = 1
	*I(p.Add(a, v(u(l0))+24)) = c
	*B(p.Add(a, v(u(l0))+20)) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = 10272720
	*I(p.Add(a, v(u(l0))+8)) = l1
	r = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = r
	d = 56
	base.MemoryFill(m, l0+d, i(0), d)
	*I(p.Add(a, v(u(l0))+68)) = base.I32_wrap_i64(j(v(o) >> 32))
	*I(p.Add(a, v(u(l0))+48)) = l2
	*I(p.Add(a, v(u(l0))+44)) = base.I32_wrap_i64(o)
	*I(p.Add(a, v(u(l0))+40)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = 0
	*I(p.Add(a, v(u(l0))+652)) = 1
	*J(p.Add(a, v(u(l0))+72)) = base.I64_extend_i32_s(i(9359917))
	*I(p.Add(a, v(u(l0))+52)) = l3 + 17709728
	e = 0
	*B(p.Add(a, v(u(l0))+689)) = b(e)
	*B(p.Add(a, v(u(l0))+656)) = b(e)
	f = l0 + 140
	base.MemoryFill(m, f, i(0), i(512))
	*I(p.Add(a, v(u(l0))+96)) = f
	g = *I(p.Add(a, base.MemoryEA(m, 17902200, 4, 4)))
	if g == 0 {
		*I(p.Add(a, k[26])) = l0
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l0
	}
	*I(p.Add(a, k[27])) = l0
	h = 0
	*B(p.Add(a, v(u(l0))+136)) = b(h)
	*I(p.Add(a, u(l0))) = 10824748
	*I(p.Add(a, v(u(l0))+36)) = 20
	l = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[28]))), 0, 4))) = 9359917
	*I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[29]))), 0, 4))) = h
	s = *I(p.Add(a, v(u(l0))+28))
	if s&2048 != 0 {
		n = 10
	} else {
		n = 9
	}
	*I(p.Add(a, v(u(l0))+64)) = n
	return l0
}
func Fn27718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, f, K, g, l, o, L, e, N, O, q i
	var c, r, h, P d
	var b, s, t, w, x, y, Q, R, z, n, S, T, A, U, B, C j
	var E, F, G j
	H = m.G0
	f = H - 16
	m.G0 = f
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if K == 0 {
		goto c
	}
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	g = f + 8
	b = base.I64_reinterpret_f64(c)
	l = base.I32_wrap_i64(j(v(b)>>52)) & 2047
	o = l + -1023
	if u(l) < 1075 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = c
	if b&4503599627370495 == 0 {
		goto e
	}
	if o == 1024 {
		r = c
		goto b
	}
e:
	h = base.F64_reinterpret_i64(b & j(-9223372036854775807-1))
a:
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4544, 8))) = base.I64_trunc_sat_f64_s(base.F64_nearest(P))
	w = base.I64_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(h, d(1e+06))))
	x = 999999
	if w < x {
		goto f
	}
	y = x
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4552, 8))) = y
	L = m.G0
	e = L - 16
	m.G0 = e
h:
	N = Fn9091(m, e, 0)
	a = m.M
	if N != 0 {
		goto h
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	R = *J(p.Add(a, u(e)))
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4568, 8))) = z
	n = Q + R*1000000
	*J(p.Add(a, v(u(l0))+v(k[31]))) = n
	S = *J(p.Add(a, v(u(l0))+v(k[32])))
	T = *J(p.Add(a, v(u(l0))+v(k[30])))
	if S|T == z {
		goto i
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[32]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[33]))), 0, 8))) = A
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[30]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[34]))), 0, 8))) = U
	F = A
j:
	O = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O+544)), 0, 4)))
	if q == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 2192, 8))) = F
k:
	m.G0 = e + 16
l:
	m.G0 = f + 16
	return 0
c:
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4544, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[30]))), 0, 8))) = G
	goto l
b:
	h = r
	goto a
d:
	if !(1022 < u(l)) {
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = b & j(-9223372036854775807-1)
		h = c
		goto a
	}
	s = base.I64_extend_i32_u(o)
	if b<<(uint(s)%64)&4503599627370495 == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = c
		h = base.F64_reinterpret_i64(b & j(-9223372036854775807-1))
		goto a
	}
	t = j(-4503599627370496) >> (uint(s) % 64) & b
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = t
	r = base.F64_sub(c, base.F64_reinterpret_i64(t))
	goto b
f:
	y = w
	goto g
i:
	B = 1000000
	C = base.I64_div_u_s(n, B)
	E = base.I64_extend32_s(C)
	*J(p.Add(a, v(u(l0))+v(k[33]))) = E
	*J(p.Add(a, v(u(l0))+v(k[34]))) = n - C*B
	F = E
	goto j
}
func Fn27757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, j, f, l, d, n, g, o, q, e, r, c i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	if l1 != 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 976, 4)))
	e = j
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[28]))), 0, 4))) = e
	c = 0
a:
	m.G0 = b + 16
	return c
d:
	f = Fn27758(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if f != -1 {
		e = f
		goto b
	}
	d = Fn9461(m, l1, b+12, 10)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(b))+12))
	if u(g) <= u(l1) {
		c = l1
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if o != 0 {
		c = l1
		goto a
	}
	if d < 0 {
		c = l1
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	if u(q) <= u(d) {
		c = l1
		goto a
	}
	e = d
	goto b
c:
	return 0
}
func Fn27771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	if c == 0 {
		goto a
	}
	Fn15659(m, b+14, c, 859543, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	if g != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 859484
	Fn52178(m, 1227, 0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 1
c:
	m.G0 = b + 16
	return d
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if j != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = 0
	*I(p.Add(a, v(u(l2))+16)) = 9359917
d:
	k = Fn15286(m, l1, l2+16)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto c
	}
b:
	return 0
}
func Fn27789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, o, C, q, e, f, c, r, g, D, s, E, t, w, F i
	var h, l, d, x, n, G, y, H, z, A, K i
	var L j
	B = m.G0
	b = B - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if L != 0 {
		goto e
	}
	e = 4166
	f = 0
	c = -40
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[14]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[15]))), 0, 4)))
	if e < g {
		goto a
	}
	if r+g <= e {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+(e-g)<<(uint(s)%32)+f<<(uint(s)%32))), 0, 4)))
	w = E
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1220633
	*I(p.Add(a, u(b))) = o
	Fn25222(m, l1, 1, 4166, w, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
h:
	m.G0 = b + 32
	return 0
e:
	h = 1681
	l = 0
	d = -40
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 4)))
	if h < n {
		goto c
	}
	if x+n <= h {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	y = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+(h-n)<<(uint(y)%32)+l<<(uint(y)%32))), 0, 4)))
	A = H
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	Fn25222(m, l1, 1, 1681, A, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto h
k:
	w = 433701
	goto g
a:
	t = c + 4
	if t != 0 {
		f = r + f
		c = t
		goto f
	}
	goto k
b:
	return 0
d:
	A = 433701
	goto j
c:
	z = d + 4
	if z != 0 {
		l = x + l
		d = z
		goto i
	}
	goto d
	goto d
}
func Fn27886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, h, y, z, A, k, B, l, C, f, n, g, o, c, D i
	var e, E, q, F, r, G, s, H, d, K, t i
	var w j
	_ = E
	x = m.G0
	b = x - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if h == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l2)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = z
	*I(p.Add(a, v(u(b))+20)) = y
	*I(p.Add(a, v(u(b))+16)) = h
	Fn25222(m, l1, 1, 1287, 383760, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
b:
	w = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = w
	*J(p.Add(a, v(u(b))+8)) = w
	k = b + 8
	B = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14775900, 4)))
	if l == 14775904 {
		d = B
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if f != 0 {
		goto d
	}
	n = 84561
e:
	if f != 0 {
		goto f
	}
	g = 7
g:
	o = 0
	c = l
h:
	if c == 0 {
		d = o
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	E = base.B2i32(e < 0)
	if e < 0 {
		goto i
	}
	q = e
j:
	if g != q {
		goto k
	}
	F = *I(p.Add(a, v(u(c))+8))
	if e < 0 {
		goto l
	}
	r = c + 8
m:
	G = Fn9463(m, r, n, g)
	a = m.M
	if G == 0 {
		goto n
	}
k:
	s = *I(p.Add(a, v(u(c))+4))
	if s != 14775904 {
		c = s
		goto h
	}
	d = o
a:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	m.G0 = b + 48
	if d != 0 {
		goto o
	}
	t = 17826112
p:
	return K + t
c:
	return 0
d:
	n = C
	goto e
f:
	g = f
	goto g
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = H
	goto a
i:
	q = D
	goto j
l:
	r = F
	goto m
o:
	t = d
	goto p
}
func Fn28162(m *base.Module, l0 int32) {
	a := m.M
	var z, A, C, d, e, f, D, g, h, E, F, G, J, k, l, K i
	var L, n, N, o, O, q, r, P, s, c, Q, R, t, w, S, T i
	var x, y, U, V, W i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = *I(p.Add(a, v(u(l0))+172))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 104, 2))))
	e = 3
	f = A + i(u(d)>>(uint(e)%32))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	g = 1
	h = 7
	E = i(j(D) | j(g<<(uint(d&h)%32)))
	*B(p.Add(a, u(f))) = b(E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	J = *I(p.Add(a, v(u(l0))+172))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 104, 2))))
	l = G + i(u(k)>>(uint(e)%32))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	L = i(j(K) | j(g<<(uint(k&h)%32)))
	*B(p.Add(a, u(l))) = b(L)
	n = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 456, 4)))
	if N == 0 {
	} else {
		o = *I(p.Add(a, v(u(n))+448))
		O = *I(p.Add(a, v(u(l0))+340))
		q = *I(p.Add(a, v(u(l0))+160))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q+o*112)), 12, 4)))
		if r == 0 {
		} else {
			P = *I(p.Add(a, base.MemoryEA(m, v(u(q+o*112)), 52, 4)))
			s = r * 24
			c = P + 16
			for {
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
				R = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
				t = R + -1
				w = Q + i(u(t)>>3)
				S = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
				T = i(j(S) | j(i(1)<<(uint(t&7)%32)))
				*B(p.Add(a, u(w))) = b(T)
				x = s + -24
				if x != 0 {
					s = x
					c = c + 24
					continue
				}
				break
				break
			}
		}
	}
	y = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 152, 4)))
	m.T0[V].(func(*base.Module, i))(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		return
	}
	return
}
func Fn28315(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, l, n, o, q, r, s, t i
	var w j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 4)))
	*I(p.Add(a, v(u(l0))+v(k[35]))) = c & -8194
	d = Fn14683(m, l0, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	w = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = w & -1048577
	f = *I(p.Add(a, v(u(l0))+v(k[36])))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9028, 4)))
	Fn22889(m, g, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+v(k[37])))
	if b == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
b:
	r = *I(p.Add(a, v(u(l0))+1028))
	Fn47115(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *I(p.Add(a, v(u(l0))+v(k[38])))
	*I(p.Add(a, v(u(l0))+v(k[39]))) = t
	return base.B2i32(d != 0)
a:
	return 0
}
func Fn28344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, j, k, l i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(e-c) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = c + 8
	b = c
b:
	if b != 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	f = Fn52150(m, l1, 8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto b
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = l + 1
	goto d
}
func Fn28471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, c, h, j, l, n, o, q, d, r, s, t, w, x i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 216, 1))) = b(e)
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17827376, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn20484(m, g, c+4, h+j+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn28517(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 37, 1))))
	if q != 1 {
		goto b
	}
	d = *I(p.Add(a, k[41]))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))))
	if r != 0 {
		goto d
	}
	Fn28456(m, l1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn44974(m, d, l1, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 4)))
	*I(p.Add(a, v(u(l1))+v(k[40]))) = x & -21
	return
a:
	return
d:
	Fn44975(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn28695(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, j, e, k, l, n i
	f = m.G0
	b = f - 16
	m.G0 = b
b:
	c = Fn28611(m, l0, 0, b+15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if c == -1 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if j == 0 {
		goto b
	}
	if h&1 != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4)))
	if e&512 == 0 {
		goto a
	}
	if e&16777216 == 0 {
		goto d
	}
	Fn28604(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return base.B2i32(c == -1)
c:
	return 0
d:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4))) = l
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 2))))
	*I(p.Add(a, v(u(l0))+708)) = n
	goto a
}
func Fn28750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, f, n, g, o, d, q, r, h, j, e i
	c = l1&-8 + 8
	if u(c) <= u(l1) {
		e = 1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(k) < u(c) {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	h = l
c:
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
	e = j
a:
	return e
b:
	f = 1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if n != f {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(l0))+12)) = g
	*B(p.Add(a, v(u(l0))+16)) = b(g)
	o = *I(p.Add(a, u(l0)))
	Fn9058(m, o)
	a = m.M
	*J(p.Add(a, u(l0))) = 0
d:
	d = Fn52206(m, c, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = d
	if d == 0 {
		e = f
		goto a
	}
	r = 1
	*B(p.Add(a, v(u(l0))+16)) = b(r)
	*I(p.Add(a, v(u(l0))+12)) = c
	h = d
	goto c
e:
	return 0
}
func Fn28883(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, h, k, b, l, n, o, e, q, f, g, r, s, t i
	var w j
	_, _ = q, r
	d = m.G0
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	h = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, v(u(l0))+16))
	b = Fn52206(m, 24, 16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	*I(p.Add(a, u(b))) = 10839004
	o = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = o
	e = 12
	q = base.B2i32(c < 0)
	if c < 0 {
		goto d
	}
	f = l0 + e
e:
	if c < 0 {
		goto f
	}
	g = c
g:
	r = Fn9782(m, b+e, f, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
c:
	return b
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
h:
	t = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
d:
	f = h
	goto e
f:
	g = k
	goto g
}
func Fn28990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, o, d, e, f, b, q, g, h, j, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n == 4 {
		k = l2
		l = 0
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
		if o != 1 {
			if u(l2) < u(c) {
				e = l2
			} else {
				e = c
			}
			f = e
		} else {
			if u(c) < u(l2) {
				d = l2 + (c ^ -1)
			} else {
				d = 0
			}
			f = d
		}
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
		if q != 1 {
			if u(l2) < u(b) {
				h = l2
			} else {
				h = b
			}
			j = h
		} else {
			if u(b) < u(l2) {
				g = l2 + (b ^ -1)
			} else {
				g = 0
			}
			j = g
		}
		k = j + base.B2i32(u(b) < u(l2))
		l = f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = k
	*I(p.Add(a, u(l0))) = l
	return
}
func Fn29085(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, c, r, s, t, w i
	var x, y i
	_, _, _, _, _ = e, g, k, t, x
	d = m.G0
	b = d - 128
	m.G0 = b
	e = Fn28764(m, l0, 1555618, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn28764(m, l0, l3, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn28764(m, l0, 1498851, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i, i, j))(m, l1, b+8, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = b + 48
	r = Fn65685(m, b+8, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn28764(m, l0, c, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn28764(m, l0, 1498852, 1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 128
		return
	}
a:
	return
}
func Fn29186(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, j, e, l, n, o, q, r, s, t, c i
	_, _ = l, s
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	d = g + 432
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h != 0 {
		c = 0
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400900, 1))))
	if j != 0 {
		goto b
	}
	e = 1
	l = 0
	n = *I(p.Add(a, k[42]))
	*I(p.Add(a, k[42])) = n + e
	c = e
a:
	m.G0 = b + 16
	return c
b:
	*I(p.Add(a, u(d))) = l0
	o = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(o+436)), 0, 4))) = b + 15
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+376)), 0, 4)))
	s = Fn29187(m, 18367368, r, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = 0
		goto a
	}
	return 0
}
func Fn29740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, f, n, b, o, q, r, g, d, h, j, s, t, w i
	var x, y, z, A, e, B i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, u(l0)))
	if u(l1) <= u((l-f)>>4) {
		goto a
	}
	if 268435456 <= u(l1) {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+4))
	b = Fn29744(m, c+12, l1, (n-f)>>4, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = r - g
	h = q - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, h, g, d)
d:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	s = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, v(u(b))+4)) = j
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = w
	*I(p.Add(a, v(u(b))+8)) = t
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y
	*I(p.Add(a, v(u(b))+12)) = x
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = z
	Fn29752(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, B-e)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn29747(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn29783(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, h, j, k, l, b i
	var c, n, o, q, r, e d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return d(0)
	}
	if u(h) < 4 {
		e = d(0)
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		l = *I(p.Add(a, v(u(l0))+4))
		c = d(0)
		b = k + -40
		for {
			if b+16 != l {
				n = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
				o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
				q = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
				r = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
				c = base.F64_add(base.F64_mul(base.F64_add(n, o), base.F64_sub(q, r)), c)
				b = b + -24
				continue
			}
			break
			break
		}
		e = base.F64_mul(c, d(0.5))
	}
	return e
}
func Fn30091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, e, f, g, b i
	var j, k, l, n, o, q d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	switch h {
	case 0:
		j = *D(p.Add(a, u(l0)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = j
		b = l0 + 8
	case 1:
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
		b = c + 16
	case 2:
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
		l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = l
		b = e + 16
	case 3:
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = n
		b = f + 16
	default:
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = o
		b = g + 16
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = q
	return
}
func Fn30178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, f, n, b, o, q, r, g, d, h, j, s, t, w i
	var x, y, z, A, e, B i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, u(l0)))
	if u(l1) <= u((l-f)>>4) {
		goto a
	}
	if 268435456 <= u(l1) {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+4))
	b = Fn30182(m, c+12, l1, (n-f)>>4, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = r - g
	h = q - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, h, g, d)
d:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	s = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, v(u(b))+4)) = j
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = w
	*I(p.Add(a, v(u(b))+8)) = t
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y
	*I(p.Add(a, v(u(b))+12)) = x
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = z
	Fn30190(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, B-e)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn30185(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn30584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, k, l, n, o, q, r, s, t, w, e, c, f, x, g i
	var d i
	var y j
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn34333(m, a+4, l0, l1, l4, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+4))
	n = *I(p.Add(b, v(u(a))+8))
	if l != n {
		goto b
	}
	o = Fn34334(m, l0, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
c:
	x = m.G0
	g = 16
	d = x - g
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 4
	Fn29848(m, d+12)
	b = m.M
	m.G0 = d + g
	m.G0 = a + 16
	return f
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = m.G0
	e = 16
	c = w - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 4
	Fn29848(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	r = Fn34335(m, a+4, l0, l1, l3, l4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
}
func Fn30587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, k, l, n, o, q, r, s, t, w, e, c, f, x, g i
	var d i
	var y j
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn34362(m, a+4, l0, l1, l4, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+4))
	n = *I(p.Add(b, v(u(a))+8))
	if l != n {
		goto b
	}
	o = Fn34334(m, l0, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
c:
	x = m.G0
	g = 16
	d = x - g
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 4
	Fn29848(m, d+12)
	b = m.M
	m.G0 = d + g
	m.G0 = a + 16
	return f
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = m.G0
	e = 16
	c = w - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 4
	Fn29848(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	r = Fn34363(m, a+4, l0, l1, l3, l4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
}
func Fn30589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, k, c, l, n, e, d, f, o, g, q, r, s i
	var t, w j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = k
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == l {
		goto b
	}
	n = m.G0
	e = 32
	d = n - e
	m.G0 = d
	f = d + 16
	Fn29839(m, c, f)
	a = m.M
	Fn29839(m, l1, d)
	a = m.M
	o = Fn29840(m, f, d)
	a = m.M
	m.G0 = d + e
	if o != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	g = 8
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = w
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l3, b+g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
c:
	c = c + 24
	goto a
b:
	m.G0 = b + 32
	return l3
d:
	return 0
}
func Fn30609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, k, l, n, o, q, r, s, t, w, e, c, f, x, g i
	var d i
	var y j
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn32751(m, a+4, l0, l1, l4, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+4))
	n = *I(p.Add(b, v(u(a))+8))
	if l != n {
		goto b
	}
	o = Fn32752(m, l0, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
c:
	x = m.G0
	g = 16
	d = x - g
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 4
	Fn29848(m, d+12)
	b = m.M
	m.G0 = d + g
	m.G0 = a + 16
	return f
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = m.G0
	e = 16
	c = w - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 4
	Fn29848(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	r = Fn32753(m, a+4, l0, l1, l3, l4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
}
func Fn30612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, k, l, n, o, q, r, s, t, w, e, c, f, x, g i
	var d i
	var y j
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn33050(m, a+4, l0, l1, l4, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+4))
	n = *I(p.Add(b, v(u(a))+8))
	if l != n {
		goto b
	}
	o = Fn32752(m, l0, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
c:
	x = m.G0
	g = 16
	d = x - g
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 4
	Fn29848(m, d+12)
	b = m.M
	m.G0 = d + g
	m.G0 = a + 16
	return f
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = m.G0
	e = 16
	c = w - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 4
	Fn29848(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	r = Fn33051(m, a+4, l0, l1, l3, l4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
}
func Fn30643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, k, l, n, o, q, r, s, t, w, e, c, f, x, g i
	var d i
	var y j
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn32345(m, a+4, l0, l1, l4, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+4))
	n = *I(p.Add(b, v(u(a))+8))
	if l != n {
		goto b
	}
	o = Fn32346(m, l0, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
c:
	x = m.G0
	g = 16
	d = x - g
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 4
	Fn29448(m, d+12)
	b = m.M
	m.G0 = d + g
	m.G0 = a + 16
	return f
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = m.G0
	e = 16
	c = w - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 4
	Fn29448(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	r = Fn32347(m, a+4, l0, l1, l3, l4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
}
func Fn30646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, k, l, n, o, q, r, s, t, w, e, c, f, x, g i
	var d i
	var y j
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn32374(m, a+4, l0, l1, l4, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+4))
	n = *I(p.Add(b, v(u(a))+8))
	if l != n {
		goto b
	}
	o = Fn32346(m, l0, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
c:
	x = m.G0
	g = 16
	d = x - g
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 4
	Fn29448(m, d+12)
	b = m.M
	m.G0 = d + g
	m.G0 = a + 16
	return f
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = m.G0
	e = 16
	c = w - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 4
	Fn29448(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	r = Fn32375(m, a+4, l0, l1, l3, l4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
}
func Fn30648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, b, n, f, o, e, q, r, g, h, s, t, w i
	var x, y d
	var z, A j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == n {
		goto b
	}
	f = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	x = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = x
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(e))) = y
	q = Fn29370(m, e+8, e)
	a = m.M
	if q == f {
		g = f
		goto c
	}
	r = Fn29440(m, b, l1)
	a = m.M
	g = r
c:
	m.G0 = e + 16
	if g != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841320
	h = 8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = A
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, l3, c+h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
d:
	b = b + 24
	goto a
b:
	m.G0 = c + 32
	return l3
e:
	return 0
}
func Fn30670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, k, l, n, o, q, r, s, t, w, e, c, f, x, g i
	var d i
	var y j
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn30712(m, a+4, l0, l1, l4, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+4))
	n = *I(p.Add(b, v(u(a))+8))
	if l != n {
		goto b
	}
	o = Fn30713(m, l0, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
c:
	x = m.G0
	g = 16
	d = x - g
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 4
	Fn29448(m, d+12)
	b = m.M
	m.G0 = d + g
	m.G0 = a + 16
	return f
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = m.G0
	e = 16
	c = w - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 4
	Fn29448(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	r = Fn30714(m, a+4, l0, l1, l3, l4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
}
func Fn30672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, k, l, n, o, q, r, s, t, w, e, c, f, x, g i
	var d i
	var y j
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn31017(m, a+4, l0, l1, l4, l2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+4))
	n = *I(p.Add(b, v(u(a))+8))
	if l != n {
		goto b
	}
	o = Fn30713(m, l0, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
c:
	x = m.G0
	g = 16
	d = x - g
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 4
	Fn29448(m, d+12)
	b = m.M
	m.G0 = d + g
	m.G0 = a + 16
	return f
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = m.G0
	e = 16
	c = w - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 4
	Fn29448(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	r = Fn31018(m, a+4, l0, l1, l3, l4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto c
}
func Fn30694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, o, q, F, G, H, J, r, K, c, L, N, l, n, O, P i
	var Q, s, t, j, R, k, w, S, e, T, U, x, y, V, f, W i
	var X, z, A, Y, g, Z, aa, C, h i
	var ab, ac, ad, ae, af, ag d
	E = m.G0
	o = E - 16
	m.G0 = o
	q = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if u(H) < 2 {
		h = q
		goto a
	}
	r = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(r)
	*I(p.Add(a, v(u(c))+8)) = r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	N = *I(p.Add(a, v(u(l1))+4))
	l = N
c:
	n = l + 24
	if n == L {
		goto d
	}
	O = Fn30696(m, l0, l, n, c+8)
	a = m.M
	if O != 0 {
		l = n
		goto c
	}
d:
	P = *I(p.Add(a, v(u(c))+8))
	Q = i(*B(p.Add(a, v(u(c))+12)))
	m.G0 = c + 16
	if P != 0 {
		goto e
	}
	s = -1
f:
	if Q != 0 {
		goto g
	}
	t = s
h:
	if t != 0 {
		h = q
		goto a
	}
	j = *I(p.Add(a, v(u(l1))+4))
	R = *I(p.Add(a, v(u(l1))+8))
	k = R + -24
	w = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ab
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(e))) = ac
	T = Fn29370(m, e+8, e)
	a = m.M
	if T == w {
		x = w
		goto i
	}
	U = Fn29440(m, j, k)
	a = m.M
	x = U
i:
	m.G0 = e + 16
	if x == 0 {
		goto j
	}
	h = 1
a:
	m.G0 = o + 16
	return h
b:
	return 0
e:
	s = 1
	goto f
g:
	t = 0
	goto h
j:
	y = 0
	V = m.G0
	f = V - 16
	m.G0 = f
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ad
	ae = *D(p.Add(a, v(u(j))+8))
	*D(p.Add(a, u(f))) = ae
	W = Fn29370(m, f+8, f)
	a = m.M
	if W == y {
		z = y
		goto k
	}
	X = Fn29440(m, l0, j)
	a = m.M
	z = X
k:
	m.G0 = f + 16
	if z != 0 {
		h = 0
		goto a
	}
	A = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	af = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = af
	ag = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(g))) = ag
	Z = Fn29370(m, g+8, g)
	a = m.M
	if Z == A {
		C = A
		goto l
	}
	aa = Fn29440(m, l0, k)
	a = m.M
	C = aa
l:
	m.G0 = g + 16
	h = C ^ 1
	goto a
}
func Fn30713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h, k, l, n, o, q, r, s i
	var t j
	_, _, _ = f, o, r
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10842864
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = c
	e = *I(p.Add(b, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = e
	f = Fn30716(m, a+16, l0+4)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 28, 4)))
	m.T0[k].(func(*base.Module, i, i))(m, l1, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = Fn30458(m, a+12)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.G0 = a + 32
	return l1
a:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn30458(m, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn31412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, c, e, j, k, l, n, z, o, A, C, h, D, g, E, F i
	var G, H, d, q, f, K, L, r, N, O, s, P, Q, t, w, x i
	y = m.G0
	c = y - 32
	m.G0 = c
	e = c + 28
	j = c + 24
	k = l1 + 4
	if l2 == k {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if n <= l {
		goto d
	}
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == z {
		h = l2
		goto e
	}
	o = Fn31417(m, l2)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if C <= A {
		goto b
	}
	h = o
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if D != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = l2
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		w = q
		x = 0
		goto g
	}
	f = Fn9012(m, 20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(r)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*J(p.Add(a, u(f))) = 0
	*I(p.Add(a, v(u(f))+8)) = N
	*I(p.Add(a, u(d))) = f
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if s == 0 {
		goto i
	}
	*I(p.Add(a, u(l1))) = s
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, P, f)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = Q + 1
	t = 0
	*I(p.Add(a, v(u(c))+12)) = t
	Fn31420(m, c+12, t)
	a = m.M
	w = f
	x = r
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(x)
	*I(p.Add(a, u(l0))) = w
	m.G0 = c + 32
	return
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = j
	goto a
b:
	H = Fn31419(m, l1, e, l3)
	a = m.M
	d = H
	goto a
d:
	if l <= n {
		goto j
	}
	g = Fn31418(m, l2, 1)
	a = m.M
	if g == k {
		goto k
	}
	E = *I(p.Add(a, u(l3)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if F <= E {
		goto b
	}
k:
	G = *I(p.Add(a, v(u(l2))+4))
	if G != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l2
	d = l2 + 4
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = h
	d = h + 4
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = g
	d = g
	goto a
h:
	return
}
func Fn31811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, k, c, l, n, f, o, d, g, q, h, r i
	var s j
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(e)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l3 == e {
		goto b
	}
	Fn31812(m, l0, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	d = l2 - l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l2 == l1 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, g, l1, d)
a:
	*I(p.Add(a, v(u(l0))+4)) = g + d
b:
	q = 1
	*B(p.Add(a, v(u(c))+12)) = b(q)
	h = c + 8
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	if r != 0 {
		goto d
	}
	Fn31816(m, h)
	a = m.M
d:
	m.G0 = c + 16
	return
c:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 8
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if o != 0 {
		goto e
	}
	Fn31816(m, f)
	a = m.M
e:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	return
}
func Fn31897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, d, b, c, e, f, g, h, k, l, n i
	var o, s, q, t j
	r = m.G0
	d = r - 32
	if l0 == l1 {
	} else {
		b = l0
		c = l1 + -24
		for {
			if u(c) <= u(b) {
				break
			}
			e = 16
			f = b + e
			o = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			g = c + e
			s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			*J(p.Add(a, u(f))) = s
			h = 8
			k = b + h
			q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
			l = c + h
			t = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			*J(p.Add(a, u(k))) = t
			n = 24
			*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = q
			*J(p.Add(a, u(l))) = q
			*J(p.Add(a, u(g))) = o
			b = b + n
			c = c + -24
			continue
			break
		}
	}
	return
}
func Fn32270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, f, n, o, q, b, r, s, t, g, d, w, h, j i
	var x, y, z, A, B, C, D, e, E i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(l-f, i(40))
	if u(l1) <= u(n) {
		goto a
	}
	if 107374183 <= u(l1) {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = base.I32_div_s(o-f, i(40))
	b = Fn32274(m, c+12, l1, q, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = t - g
	w = base.I32_div_s(d, i(-40))
	h = s + w*40
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, h, g, d)
d:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	x = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, v(u(b))+4)) = j
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = z
	*I(p.Add(a, v(u(b))+8)) = y
	A = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = B
	*I(p.Add(a, v(u(b))+12)) = A
	C = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = C
	Fn32283(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, E-e)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn32277(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn32752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h, k, l, n, o, q, r, s i
	var t j
	_, _, _ = f, o, r
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10843052
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = c
	e = *I(p.Add(b, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = e
	f = Fn32755(m, a+16, l0+4)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 28, 4)))
	m.T0[k].(func(*base.Module, i, i))(m, l1, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = Fn30511(m, a+12)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.G0 = a + 32
	return l1
a:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn30511(m, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn32993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, e, f, g, b i
	var j, k, l, n, o, q d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	switch h {
	case 0:
		j = *D(p.Add(a, u(l0)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = j
		b = l0 + 8
	case 1:
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = k
		b = c + 16
	case 2:
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
		l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = l
		b = e + 16
	case 3:
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = n
		b = f + 16
	default:
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = o
		b = g + 16
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = q
	return
}
func Fn33858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, d, b, c, e, f, g, h, k, l, n i
	var o, s, q, t j
	r = m.G0
	d = r - 32
	if l0 == l1 {
	} else {
		b = l0
		c = l1 + -24
		for {
			if u(c) <= u(b) {
				break
			}
			e = 16
			f = b + e
			o = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			g = c + e
			s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			*J(p.Add(a, u(f))) = s
			h = 8
			k = b + h
			q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
			l = c + h
			t = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			*J(p.Add(a, u(k))) = t
			n = 24
			*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = q
			*J(p.Add(a, u(l))) = q
			*J(p.Add(a, u(g))) = o
			b = b + n
			c = c + -24
			continue
			break
		}
	}
	return
}
func Fn34230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, f, n, o, q, b, r, s, t, g, d, w, h, j i
	var x, y, z, A, B, C, D, e, E i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(l-f, i(40))
	if u(l1) <= u(n) {
		goto a
	}
	if 107374183 <= u(l1) {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = base.I32_div_s(o-f, i(40))
	b = Fn34234(m, c+12, l1, q, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = t - g
	w = base.I32_div_s(d, i(-40))
	h = s + w*40
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, h, g, d)
d:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	x = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, v(u(b))+4)) = j
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = z
	*I(p.Add(a, v(u(b))+8)) = y
	A = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = B
	*I(p.Add(a, v(u(b))+12)) = A
	C = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = C
	Fn34243(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, E-e)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn34237(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn35051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, e, d, f, g, l, h, j, n, o, q i
	_ = o
	k = m.G0
	c = k - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+8)) = l0 + 12
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	d = l1
	f = e
	for {
		if d == l2 {
			break
		}
		g = Fn31909(m, f, d)
		a = m.M
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = 10843264
		*I(p.Add(a, u(g))) = 10843180
		l = *I(p.Add(a, v(u(c))+28))
		h = 24
		j = l + h
		*I(p.Add(a, v(u(c))+28)) = j
		d = d + h
		f = j
		continue
		break
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	o = Fn30485(m, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = f
	m.G0 = c + 32
	return
}
func Fn35069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, e, d, f, g, l, h, j, n, o, q i
	_ = o
	k = m.G0
	c = k - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+8)) = l0 + 12
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	d = l1
	f = e
	for {
		if d == l2 {
			break
		}
		g = Fn33870(m, f, d)
		a = m.M
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = 10843528
		*I(p.Add(a, u(g))) = 10843444
		l = *I(p.Add(a, v(u(c))+28))
		h = 24
		j = l + h
		*I(p.Add(a, v(u(c))+28)) = j
		d = d + h
		f = j
		continue
		break
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	o = Fn30538(m, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = f
	m.G0 = c + 32
	return
}
func Fn35168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C i
	var b, E, F d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(b, E) == 0 {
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
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = b
b:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if base.F64_gt(b, F) == 0 {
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
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = b
c:
	Fn35170(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
a:
	return
}
func Fn35169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C i
	var b, E, F d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(b, E) == 0 {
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
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = b
b:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if base.F64_gt(b, F) == 0 {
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
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = b
c:
	Fn35171(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
a:
	return
}
func Fn35185(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, b i
	var z, A, B, C d
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_ne(z, d(1.7976931348623157e+308)) != 0 {
		b = c
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if base.F64_ne(A, d(1.7976931348623157e+308)) != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if base.F64_ne(B, d(-1.7976931348623157e+308)) != 0 {
		b = c
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	b = base.F64_eq(C, d(-1.7976931348623157e+308))
b:
	return b
a:
	return 0
}
func Fn36621(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, h, j, k, l, b i
	var c, n, o, q, r, e d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return d(0)
	}
	if u(h) < 4 {
		e = d(0)
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		l = *I(p.Add(a, v(u(l0))+4))
		c = d(0)
		b = k + -40
		for {
			if b+16 != l {
				n = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
				o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
				q = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
				r = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
				c = base.F64_add(base.F64_mul(base.F64_add(n, o), base.F64_sub(q, r)), c)
				b = b + -24
				continue
			}
			break
			break
		}
		e = base.F64_mul(c, d(0.5))
	}
	return e
}
func Fn36721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, c, b, k, e, l, n, o, f i
	var h, q, r, s d
	g = 0
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, l0, b, e+15)
	a = m.M
	m.G0 = e + c
	if l != 0 {
		f = g
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		f = g
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_div(q, h)
	Fn36668(m, l1, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	s = *D(p.Add(a, u(l0)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_div(r, s)
	Fn36669(m, l1, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = 1
a:
	m.G0 = b + 16
	return f
b:
	return 0
}
func Fn36747(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, c, g, d, e, h, k, l, n, o, q, r, s, t i
	var w, x j
	_, _ = q, s
	f = m.G0
	a = f - 48
	m.G0 = a
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(b, v(u(l0))+16)) = w | 2199023255552
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == 0 {
		d = -1
		goto c
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 4)))
	d = g
c:
	if c != 0 {
		goto d
	}
	e = -1
e:
	if d == e {
		goto f
	}
	h = Fn36671(m, l1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l0
	base.MemoryFill(m, a+12, i(0), i(36))
	Fn36745(m, a+8, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn36764(m, a+12, a+24, h)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = Fn36746(m, a+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	m.G0 = a + 48
	return
d:
	e = 0
	goto e
a:
	return
b:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn36746(m, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn37065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, Y, n, Z, G, e, aa, ab, ac, ad, q, H, K, r, L, N i
	var O, P, s, f, ae, Q, R, S, af, ag, ah, T, U, ai, t, w i
	var aj, x, ak, o, b, c, y, V, h, z, A, B, W, C, al, am i
	var D, an, k, X, ao, E, ap, aq, l, ar, g i
	var as, at, au j
	var av d
	F = 0
	Y = m.G0
	n = Y - 16
	m.G0 = n
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = Z
h:
	if e == G {
		goto c
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	if 9218868437227405311 < as&9223372036854775807 {
		goto c
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	if at&9223372036854775807 <= 9218868437227405311 {
		e = e + 24
		goto h
	}
c:
	if e != G {
		g = F
		goto a
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 44, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	if u(ac) < 4 {
		g = F
		goto a
	}
	au = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = au
	q = 0
	H = n + 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	r = *I(p.Add(a, u(H)))
	L = base.I32_div_s(K-r, i(24))
	if u(L) < 2 {
		R = L
		goto e
	}
	N = r
	O = r
	P = 0
i:
	s = P + 1
	f = N
j:
	if f != K {
		goto k
	}
	S = s
l:
	if u(S) < 4 {
		g = q
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, v(u(l0))+8))
	ah = Fn29294(m, af, ag+-24)
	a = m.M
	if ah == 0 {
		g = q
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	ai = base.I32_div_s(T-U, i(24))
	if u(ai) < 2 {
		goto f
	}
	t = U
m:
	w = t + 24
	if w == T {
		goto f
	}
	aj = Fn37152(m, t, w)
	a = m.M
	if aj == 0 {
		t = w
		goto m
	}
f:
	x = 0
	ak = m.G0
	o = ak - 16
	m.G0 = o
	b = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	y = Fn37153(m, c, b)
	a = m.M
	if b == y {
		l = x
		goto b
	}
	V = Fn37153(m, y, b)
	a = m.M
	if V == b {
		l = x
		goto b
	}
	z = V
	B = y
	C = c
	h = z
	A = B
	W = C
n:
	if h == b {
		goto o
	}
	al = Fn31648(m, W, h, A, o+14)
	a = m.M
	if al == 0 {
		goto p
	}
	l = 1
b:
	m.G0 = o + 16
	if l != 0 {
		g = q
		goto a
	}
	av = Fn29783(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	g = base.F64_gt(av, d(0))
a:
	m.G0 = n + 16
	return g
d:
	return 0
e:
	S = R
	goto l
q:
	R = Q
	goto e
r:
	Q = 5
	if s != Q {
		N = f
		O = f
		P = s
		goto i
	}
	goto q
k:
	ae = Fn29294(m, f, O)
	a = m.M
	if ae == 0 {
		goto r
	}
	f = f + 24
	goto j
o:
	D = b + -24
	an = Fn29294(m, c, D)
	a = m.M
	if an == 0 {
		l = x
		goto b
	}
	if b == c {
		E = c
		goto g
	}
	k = D
s:
	if k == c {
		E = k
		goto g
	}
	X = k + -24
	ao = Fn29294(m, X, D)
	a = m.M
	if ao != 0 {
		k = X
		goto s
	}
	E = k
g:
	ap = Fn37153(m, c, b)
	a = m.M
	aq = Fn31648(m, E+-24, ap, c, o+15)
	a = m.M
	l = aq
	goto b
p:
	am = Fn37153(m, h, b)
	a = m.M
	z = am
	B = h
	C = A
	h = z
	A = B
	W = C
	goto n
}
func Fn37066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, Y, n, Z, G, e, aa, ab, ac, ad, q, H, K, r, L, N i
	var O, P, s, f, ae, Q, R, S, af, ag, ah, T, U, ai, t, w i
	var aj, x, ak, o, b, c, y, V, h, z, A, B, W, C, al, am i
	var D, an, k, X, ao, E, ap, aq, l, ar, g i
	var as, at, au j
	var av d
	F = 0
	Y = m.G0
	n = Y - 16
	m.G0 = n
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = Z
h:
	if e == G {
		goto c
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	if 9218868437227405311 < as&9223372036854775807 {
		goto c
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	if at&9223372036854775807 <= 9218868437227405311 {
		e = e + 24
		goto h
	}
c:
	if e != G {
		g = F
		goto a
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 44, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	if u(ac) < 4 {
		g = F
		goto a
	}
	au = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = au
	q = 0
	H = n + 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	r = *I(p.Add(a, u(H)))
	L = base.I32_div_s(K-r, i(24))
	if u(L) < 2 {
		R = L
		goto e
	}
	N = r
	O = r
	P = 0
i:
	s = P + 1
	f = N
j:
	if f != K {
		goto k
	}
	S = s
l:
	if u(S) < 4 {
		g = q
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, v(u(l0))+8))
	ah = Fn29294(m, af, ag+-24)
	a = m.M
	if ah == 0 {
		g = q
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	ai = base.I32_div_s(T-U, i(24))
	if u(ai) < 2 {
		goto f
	}
	t = U
m:
	w = t + 24
	if w == T {
		goto f
	}
	aj = Fn37152(m, t, w)
	a = m.M
	if aj == 0 {
		t = w
		goto m
	}
f:
	x = 0
	ak = m.G0
	o = ak - 16
	m.G0 = o
	b = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	y = Fn37153(m, c, b)
	a = m.M
	if b == y {
		l = x
		goto b
	}
	V = Fn37153(m, y, b)
	a = m.M
	if V == b {
		l = x
		goto b
	}
	z = V
	B = y
	C = c
	h = z
	A = B
	W = C
n:
	if h == b {
		goto o
	}
	al = Fn31648(m, W, h, A, o+14)
	a = m.M
	if al == 0 {
		goto p
	}
	l = 1
b:
	m.G0 = o + 16
	if l != 0 {
		g = q
		goto a
	}
	av = Fn29783(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	g = base.F64_lt(av, d(0))
a:
	m.G0 = n + 16
	return g
d:
	return 0
e:
	S = R
	goto l
q:
	R = Q
	goto e
r:
	Q = 5
	if s != Q {
		N = f
		O = f
		P = s
		goto i
	}
	goto q
k:
	ae = Fn29294(m, f, O)
	a = m.M
	if ae == 0 {
		goto r
	}
	f = f + 24
	goto j
o:
	D = b + -24
	an = Fn29294(m, c, D)
	a = m.M
	if an == 0 {
		l = x
		goto b
	}
	if b == c {
		E = c
		goto g
	}
	k = D
s:
	if k == c {
		E = k
		goto g
	}
	X = k + -24
	ao = Fn29294(m, X, D)
	a = m.M
	if ao != 0 {
		k = X
		goto s
	}
	E = k
g:
	ap = Fn37153(m, c, b)
	a = m.M
	aq = Fn31648(m, E+-24, ap, c, o+15)
	a = m.M
	l = aq
	goto b
p:
	am = Fn37153(m, h, b)
	a = m.M
	z = am
	B = h
	C = A
	h = z
	A = B
	W = C
	goto n
}
func Fn37561(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, g, h, j, k, l, b i
	var c, n, o, q, r, e d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return d(0)
	}
	if u(h) < 4 {
		e = d(0)
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		l = *I(p.Add(a, v(u(l0))+4))
		c = d(0)
		b = k + -40
		for {
			if b+16 != l {
				n = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
				o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
				q = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
				r = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
				c = base.F64_add(base.F64_mul(base.F64_add(n, o), base.F64_sub(q, r)), c)
				b = b + -24
				continue
			}
			break
			break
		}
		e = base.F64_mul(c, d(0.5))
	}
	return e
}
func Fn37562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, d, g, h, k, c, l, n, o, q, r, s, t, w i
	var x j
	_, _ = q, t
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, u(l0)))
	g = base.I32_div_s(f-d, i(24))
	if u(l1) <= u(g) {
		goto b
	}
	if 178956971 <= u(l1) {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+4))
	k = base.I32_div_s(h-d, i(24))
	c = Fn32204(m, b+12, l1, k, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn32205(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	t = Fn32206(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	Fn29807(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = Fn32206(m, c)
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
	return
	goto a
}
func Fn38315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, d, g, h, k, c, l, n, o, q, r, s, t, w i
	var x j
	_, _ = q, t
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, u(l0)))
	g = base.I32_div_s(f-d, i(24))
	if u(l1) <= u(g) {
		goto b
	}
	if 178956971 <= u(l1) {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+4))
	k = base.I32_div_s(h-d, i(24))
	c = Fn34163(m, b+12, l1, k, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn34164(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	t = Fn34165(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	Fn30386(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = Fn34165(m, c)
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
	return
	goto a
}
func Fn39884(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, g, h, j, k, l, b i
	var c, n, o, q, r, e d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return d(0)
	}
	if u(h) < 4 {
		e = d(0)
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		l = *I(p.Add(a, v(u(l0))+4))
		c = d(0)
		b = k + -40
		for {
			if b+16 != l {
				n = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
				o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
				q = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
				r = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
				c = base.F64_add(base.F64_mul(base.F64_add(n, o), base.F64_sub(q, r)), c)
				b = b + -24
				continue
			}
			break
			break
		}
		e = base.F64_mul(c, d(0.5))
	}
	return e
}
func Fn40146(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64, l4 int32) float64 {
	a := m.M
	var o, q, c, f, r, e, j, s, t, w, x i
	var g, h, k, y, z, l, A, C, n d
	o = 0
	q = m.G0
	c = q - 96
	m.G0 = c
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = l1
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = l0
	*D(p.Add(a, v(u(c))+72)) = l2
	*D(p.Add(a, v(u(c))+64)) = l3
	f = c + 48
	r = m.G0
	e = r - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))) = b(o)
	*J(p.Add(a, u(f))) = 0
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l2
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = l0
	j = base.F64_gt(l1, l3)
	if j != 0 {
		goto a
	}
	g = l1
b:
	if j != 0 {
		goto c
	}
	h = l3
d:
	k = Fn29860(m, e+8, e)
	a = m.M
	s = Fn40138(m, g, h, k)
	a = m.M
	if s == 0 {
		goto e
	}
	y = Fn40148(m, g, h, l4)
	a = m.M
	l = y
f:
	w = 1
	*B(p.Add(a, v(u(f))+8)) = b(w)
	*D(p.Add(a, u(f))) = l
g:
	m.G0 = e + 16
	x = i(*B(p.Add(a, v(u(c))+56)))
	if x != 1 {
		goto h
	}
	A = *D(p.Add(a, v(u(c))+48))
	n = A
i:
	m.G0 = c + 96
	return n
e:
	t = Fn40139(m, k)
	a = m.M
	if t == 0 {
		goto g
	}
	z = Fn40149(m, g, h, l4)
	a = m.M
	l = z
	goto f
a:
	g = l3
	goto b
c:
	h = l1
	goto d
h:
	Fn30067(m, c+8, c+88, c+80, c+72, c+64, l4)
	a = m.M
	C = *D(p.Add(a, v(u(c))+8))
	n = C
	goto i
}
func Fn40154(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var b, c, e, f, g d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_lt(b, d(-3.9269908169872414)) != 0 {
		return base.F64_add(b, d(4.71238898038469))
	}
	if base.F64_gt(b, d(3.9269908169872414)) != 0 {
		c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*D(p.Add(a, u(l1))) = base.F64_neg(c)
		e = *D(p.Add(a, u(l0)))
		return base.F64_sub(d(4.71238898038469), e)
	}
	if base.F64_lt(b, d(0)) == 0 {
		goto a
	}
	if base.F64_gt(b, d(-2.356194490192345)) != 0 {
		f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*D(p.Add(a, u(l1))) = base.F64_neg(f)
		g = *D(p.Add(a, u(l0)))
		return base.F64_sub(d(-1.5707963267948966), g)
	}
a:
	return base.F64_add(b, d(-1.5707963267948966))
}
func Fn40628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, f, g, h, k, e, c, A, l, C, D, E, F, n, G, H i
	var K, d, L, o, N, O, P, Q, q, R, S, T, r, s, t, w i
	var x, y i
	var U, V, W, X, Y, Z, aa, ab j
	z = m.G0
	f = z - 64
	m.G0 = f
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = V
	g = 8
	h = l0 + g
	W = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l1 + g
	X = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = X
	*J(p.Add(a, u(l1))) = U
	*J(p.Add(a, u(k))) = W
	e = l0 + 16
	base.MemoryCopy(m, f+16, e, i(48))
	c = l1 + 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Y
	r = 21
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = Z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = A
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = l
	C = *I(p.Add(a, v(u(c))+16))
	if l == C {
	} else {
		D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = D
		t = 44
		E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 1))) = b(E)
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = F
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = n
	G = *I(p.Add(a, v(u(c))+32))
	if n == G {
	} else {
		H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = H
		w = 60
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 1))) = b(K)
	}
	d = f + 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(c))) = aa
	s = 21
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8))) = ab
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = o
	N = *I(p.Add(a, v(u(d))+16))
	if o == N {
	} else {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
		*I(p.Add(a, v(u(c))+24)) = O
		x = 44
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 1))) = b(P)
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(a, v(u(c))+32)) = Q
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	*I(p.Add(a, v(u(c))+36)) = q
	R = *I(p.Add(a, v(u(d))+32))
	if q == R {
	} else {
		S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = S
		y = 60
		T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+y)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 1))) = b(T)
	}
	m.G0 = f + 64
	return
}
func Fn40688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, f, g, h, d, c, q, k, r, s, e, t, l, w, x i
	var n i
	var y, z, A, B j
	_, _ = s, x
	o = m.G0
	b = o - 80
	m.G0 = b
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = z
	f = 8
	g = l0 + f
	A = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	h = l1 + f
	B = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(g))) = B
	*J(p.Add(a, u(l1))) = y
	*J(p.Add(a, u(h))) = A
	d = l0 + 16
	base.MemoryCopy(m, b+24, d, i(56))
	c = l1 + 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = q
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = k
	r = *I(p.Add(a, u(c)))
	if k == r {
	} else {
		n = 24
		s = Fn40497(m, l0+n, l1+n)
		a = m.M
	}
	e = b + 24
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(c))) = t
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = l
	w = *I(p.Add(a, u(e)))
	if l == w {
	} else {
		x = Fn40497(m, l1+24, b+32)
		a = m.M
	}
	m.G0 = b + 80
	return
}
func Fn40710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, d, h, k, l, n i
	var o j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = -1
	*J(p.Add(a, v(u(b))+16)) = 0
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
	Fn40587(m, c, l1, b)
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
	Fn40588(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn40870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var E, b, f, o, c, F, e, q, G, I, K, L, N, r, j, O i
	var k, s, P, g, Q i
	var R, S, T, U, V, W, X, Y, Z, t, aa, w, x, y, z, A d
	var l, B, ab, n, ac, C d
	E = m.G0
	b = E - 48
	m.G0 = b
	f = b + 40
	o = 32
	c = b + o
	F = m.G0
	e = F - o
	m.G0 = e
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
	q = 8
	G = Fn40770(m, l7+q, l6+q)
	a = m.M
	if G != 0 {
		goto c
	}
	T = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = base.F64_neg(T)
c:
	I = Fn40772(m, c, l3, l5)
	a = m.M
	if I == 0 {
		goto d
	}
	*J(p.Add(a, u(c))) = 0
	j = 1
a:
	m.G0 = e + 32
	if j != 0 {
		goto e
	}
	O = m.G0
	k = O - 48
	m.G0 = k
	s = Fn30059(m, l0)
	a = m.M
	base.MemoryFill(m, k+8, i(0), i(40))
	P = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 152, 2))) = h(P)
	base.MemoryCopy(m, s+154, k+6, i(42))
	m.G0 = k + 48
f:
	m.G0 = b + 48
	return
e:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	x = *D(p.Add(a, v(u(b))+32))
	if l9 == 0 {
		z = x
		goto g
	}
	y = base.F64_sub(w, x)
	*D(p.Add(a, v(u(b))+32)) = y
	z = y
g:
	*D(p.Add(a, v(u(b))+16)) = w
	*D(p.Add(a, v(u(b))+8)) = z
	g = b + 8
	A = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(l, A) == 0 {
		n = l
		goto h
	}
	B = base.F64_neg(l)
	*D(p.Add(a, v(u(g))+8)) = B
	ab = *D(p.Add(a, u(g)))
	*D(p.Add(a, u(g))) = base.F64_neg(ab)
	n = B
h:
	if base.F64_eq(n, d(0)) != 0 {
		C = A
		goto i
	}
	ac = *D(p.Add(a, u(g)))
	C = base.F64_div(base.F64_mul(ac, d(1e+06)), n)
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = C
	Fn30062(m, l0, l1, b+8, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	goto f
d:
	U = *D(p.Add(a, u(f)))
	V = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_sub(U, V)
	K = Fn40772(m, e+8, l4, l5)
	a = m.M
	if K != 0 {
		W = *D(p.Add(a, u(f)))
		*D(p.Add(a, u(c))) = W
		j = 1
		goto a
	}
	if l10 == 0 {
		goto b
	}
	L = Fn29370(m, l8, 10890976)
	a = m.M
	if L == 0 {
		goto k
	}
	*J(p.Add(a, u(c))) = 0
	j = 1
	goto a
b:
	r = Fn29600(m, e+8, c, f)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	j = base.F64_ge(t, d(0)) & base.F64_le(t, aa)
	goto a
k:
	X = *D(p.Add(a, u(f)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*D(p.Add(a, v(u(e))+8)) = base.F64_sub(X, Y)
	N = Fn29370(m, e+8, 10890976)
	a = m.M
	if N == 0 {
		goto b
	}
	Z = *D(p.Add(a, u(f)))
	*D(p.Add(a, u(c))) = Z
	j = 1
	goto a
j:
	return
}
func Fn40878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, f, g, h, k, e, c, A, l, C, D, E, F, n, G, H i
	var K, d, L, o, N, O, P, Q, q, R, S, T, r, s, t, w i
	var x, y i
	var U, V, W, X, Y, Z, aa, ab j
	z = m.G0
	f = z - 64
	m.G0 = f
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = V
	g = 8
	h = l0 + g
	W = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l1 + g
	X = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = X
	*J(p.Add(a, u(l1))) = U
	*J(p.Add(a, u(k))) = W
	e = l0 + 16
	base.MemoryCopy(m, f+16, e, i(48))
	c = l1 + 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Y
	r = 21
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = Z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = A
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = l
	C = *I(p.Add(a, v(u(c))+16))
	if l == C {
	} else {
		D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = D
		t = 44
		E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 1))) = b(E)
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = F
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = n
	G = *I(p.Add(a, v(u(c))+32))
	if n == G {
	} else {
		H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = H
		w = 60
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 1))) = b(K)
	}
	d = f + 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(c))) = aa
	s = 21
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8))) = ab
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = o
	N = *I(p.Add(a, v(u(d))+16))
	if o == N {
	} else {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
		*I(p.Add(a, v(u(c))+24)) = O
		x = 44
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+x)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 1))) = b(P)
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(a, v(u(c))+32)) = Q
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	*I(p.Add(a, v(u(c))+36)) = q
	R = *I(p.Add(a, v(u(d))+32))
	if q == R {
	} else {
		S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = S
		y = 60
		T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+y)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 1))) = b(T)
	}
	m.G0 = f + 64
	return
}
func Fn40887(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var r, c, f, g, h, e, k, l, n, o, s, q, b i
	var t, w, x, y, z, A, B, C, E, F, G d
	var H, K j
	r = m.G0
	c = r - 64
	m.G0 = c
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = f
	*I(p.Add(a, v(u(c))+16)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = w
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = x
	y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = y
	e = 8
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(c))) = K
	k = 16
	l = c + k
	n = 40
	o = c + n
	s = m.G0
	q = 80
	b = s - q
	m.G0 = b
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = B
	C = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = F
	Fn40731(m, b+56, b+48, b+n, b+32, b+24, b+k, b+e, c)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	m.G0 = b + q
	m.G0 = c + 64
	return G
}
func Fn40942(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, f, g, h, d, c, q, k, r, s, e, t, l, w, x i
	var n i
	var y, z, A, B j
	_, _ = s, x
	o = m.G0
	b = o - 80
	m.G0 = b
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = z
	f = 8
	g = l0 + f
	A = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	h = l1 + f
	B = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(g))) = B
	*J(p.Add(a, u(l1))) = y
	*J(p.Add(a, u(h))) = A
	d = l0 + 16
	base.MemoryCopy(m, b+24, d, i(56))
	c = l1 + 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = q
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = k
	r = *I(p.Add(a, u(c)))
	if k == r {
	} else {
		n = 24
		s = Fn40750(m, l0+n, l1+n)
		a = m.M
	}
	e = b + 24
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(c))) = t
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = l
	w = *I(p.Add(a, u(e)))
	if l == w {
	} else {
		x = Fn40750(m, l1+24, b+32)
		a = m.M
	}
	m.G0 = b + 80
	return
}
func Fn40962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, c, d, h, k, l, n i
	var o j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = -1
	*J(p.Add(a, v(u(b))+16)) = 0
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
	Fn40834(m, c, l1, l2, b)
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
	Fn40835(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn41844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, a, b, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x i
	var y j
	_, _, _ = n, s, w
	c = m.G0
	a = c - 160
	m.G0 = a
	b = Fn15194(m, a+12)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = Fn41845(m, b+8, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn29411(m, e, 1476966)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn8117(m, g, l2)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn29411(m, k, 1475708)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn29412(m, l0, b+12)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	w = Fn15197(m, b)
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.G0 = a + 160
	return
a:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn15197(m, b)
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
b:
	return
	goto b
}
func Fn42138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, t, w, b, f, x, k, l, y, z, A, B, c, C, n, o d
	var E, F, G, H, e d
	var I, K, L, N, O, g, q, P, Q, h, r, R i
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	I = base.AtomicLoad32_8u(m, i(0), i(18372928))
	if I&1 != 0 {
		goto c
	}
	K = Fn8947(m, 18372928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372920, 8))) = 4599676419421066581
	Fn8949(m, 18372928)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
c:
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, 0, 18372920, 8)))
	b = base.F64_mul(s, w)
	f = base.F64_add(b, b)
	O = m.G0
	g = O - 16
	m.G0 = g
	q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(q) {
		goto e
	}
	if u(q) < 1044816030 {
		c = d(1)
		goto a
	}
	x = Fn11982(m, f, d(0))
	a = m.M
	c = x
a:
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(t, d(0.9772050238058398)), base.F64_add(base.F64_add(c, c), d(-1)))
	Q = m.G0
	h = Q - 16
	m.G0 = h
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto f
	}
	if u(r) < 1045430272 {
		e = b
		goto b
	}
	C = Fn11985(m, b, d(0), 0)
	a = m.M
	e = C
b:
	m.G0 = h + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(e, d(3.0699801238394655))
	return
d:
	return
e:
	if !(u(q) < 2146435072) {
		c = base.F64_sub(f, f)
		goto a
	}
	P = Fn11984(m, f, g)
	a = m.M
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	l = *D(p.Add(a, u(g)))
	switch P & 3 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	}
	y = Fn11982(m, l, k)
	a = m.M
	c = y
	goto a
i:
	B = Fn11985(m, l, k, 1)
	a = m.M
	c = B
	goto a
h:
	A = Fn11982(m, l, k)
	a = m.M
	c = base.F64_neg(A)
	goto a
g:
	z = Fn11985(m, l, k, 1)
	a = m.M
	c = base.F64_neg(z)
	goto a
f:
	if !(u(r) < 2146435072) {
		e = base.F64_sub(b, b)
		goto b
	}
	R = Fn11984(m, b, h)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	o = *D(p.Add(a, u(h)))
	switch R & 3 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	E = Fn11985(m, o, n, 1)
	a = m.M
	e = E
	goto b
l:
	H = Fn11982(m, o, n)
	a = m.M
	e = base.F64_neg(H)
	goto b
k:
	G = Fn11985(m, o, n, 1)
	a = m.M
	e = base.F64_neg(G)
	goto b
j:
	F = Fn11982(m, o, n)
	a = m.M
	e = F
	goto b
}
func Fn42675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, n, h, g, E, k, t, F, G, l, w, H i
	var I, b, y, z, A, c, J, o, q, K, L, N, O, e, P, r d
	var s, Q, R, S, T, f, U, V, x, W, X, Y, Z, aa, B d
	C = m.G0
	n = C - 48
	m.G0 = n
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_eq(I, d(0)) != 0 {
		aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
		B = base.F64_neg(aa)
	} else {
		h = n + 8
		b = *D(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
		y = base.F64_mul(b, b)
		z = base.F64_mul(b, y)
		*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = base.F64_mul(base.F64_add(base.F64_mul(b, d(-0.005696614583333333)), d(0.3645833333333333)), z)
		*D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8))) = base.F64_mul(base.F64_mul(b, z), d(0.3076171875))
		*D(p.Add(a, v(u(h))+16)) = base.F64_mul(y, base.F64_sub(d(0.46875), base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.007120768229166667)), d(0.013020833333333334)))))
		A = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.01068115234375)), d(0.01953125))), d(0.046875)))
		*D(p.Add(a, v(u(h))+8)) = base.F64_mul(b, base.F64_sub(d(0.75), A))
		*D(p.Add(a, u(h))) = base.F64_sub(d(1), base.F64_mul(b, base.F64_add(A, d(0.25))))
		g = l1 + 8
		base.MemoryCopy(m, g, n+8, i(40))
		c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
		E = m.G0
		k = E - 16
		m.G0 = k
		t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
		if 1072243195 < u(t) {
			if u(t) < 2146435072 {
				F = Fn11984(m, c, k)
				a = m.M
				o = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
				q = *D(p.Add(a, u(k)))
				switch F & 3 {
				default:
					K = Fn11985(m, q, o, 1)
					a = m.M
					e = K
				case 1:
					L = Fn11982(m, q, o)
					a = m.M
					e = L
				case 2:
					N = Fn11985(m, q, o, 1)
					a = m.M
					e = base.F64_neg(N)
				case 3:
					O = Fn11982(m, q, o)
					a = m.M
					e = base.F64_neg(O)
				}
			} else {
				e = base.F64_sub(c, c)
			}
		} else {
			if u(t) < 1045430272 {
				e = c
			} else {
				J = Fn11985(m, c, d(0), 0)
				a = m.M
				e = J
			}
		}
		m.G0 = k + 16
		G = m.G0
		l = G - 16
		m.G0 = l
		w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
		if 1072243195 < u(w) {
			if u(w) < 2146435072 {
				H = Fn11984(m, c, l)
				a = m.M
				r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
				s = *D(p.Add(a, u(l)))
				switch H & 3 {
				default:
					Q = Fn11982(m, s, r)
					a = m.M
					f = Q
				case 1:
					R = Fn11985(m, s, r, 1)
					a = m.M
					f = base.F64_neg(R)
				case 2:
					S = Fn11982(m, s, r)
					a = m.M
					f = base.F64_neg(S)
				case 3:
					T = Fn11985(m, s, r, 1)
					a = m.M
					f = T
				}
			} else {
				f = base.F64_sub(c, c)
			}
		} else {
			if u(w) < 1044816030 {
				f = d(1)
			} else {
				P = Fn11982(m, c, d(0))
				a = m.M
				f = P
			}
		}
		m.G0 = l + 16
		U = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8)))
		x = base.F64_mul(e, e)
		W = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
		X = *D(p.Add(a, v(u(g))+24))
		Y = *D(p.Add(a, v(u(g))+16))
		Z = *D(p.Add(a, v(u(g))+8))
		B = base.F64_sub(base.F64_mul(U, V), base.F64_mul(base.F64_mul(e, f), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, W), X)), Y)), Z)))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = B
	m.G0 = n + 48
	return
}
func Fn43611(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, d, e, f, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 10997528
	*I(p.Add(a, v(u(l0))+128)) = 11010380
	*I(p.Add(a, u(l0))) = 11010328
	b = 264
	for {
		c = l0 + b
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, u(c))) = 0
		d = b + 4
		if d != 328 {
			b = d
			continue
		}
		break
		break
	}
	*I(p.Add(a, v(u(l0))+128)) = 11011844
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4))) = e
	f = *I(p.Add(a, v(u(l0))+132))
	if f == e {
	} else {
		h = i(*B(p.Add(a, v(u(l0))+136)))
		if h != 1 {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+132)) = 0
	}
	return l0
}
func Fn43766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, l, j, k, n, d, o, q, e, r, s, f, t, w, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4)))
	if l != 0 {
		goto b
	}
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if k != 0 {
		g = k
		h = j
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1732, 4)))
	d = *I(p.Add(a, v(u(l1))+1728))
	o = *I(p.Add(a, v(u(c))+304))
	q = *I(p.Add(a, v(u(c))+364))
	e = (o<<1 + q<<2 + 7) & -8
	if u(n-d) < u(e) {
		goto c
	}
	*I(p.Add(a, v(u(l1))+1728)) = d + e
	f = d
d:
	*I(p.Add(a, v(u(l1))+64)) = f
	g = f
	h = j
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	return
b:
	t = Fn52206(m, l2, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	g = t
	h = 1
	goto a
c:
	r = Fn52150(m, l1+1724, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto d
	}
e:
	return
}
func Fn44032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, e, f, c, g, n, h, k, o, q, r, s, t, d i
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = b + 16
	return d
b:
	if f != 255 {
		goto c
	}
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17711176, 4)))
	n = *I(p.Add(a, v(u(l0))+24))
	h = base.B2i32(g != c) & base.B2i32(n == 3)
	if h != 0 {
		goto d
	}
	k = c
e:
	*I(p.Add(a, u(e))) = k
	if h != 1 {
		d = c
		goto a
	}
c:
	o = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = m.T0[r].(func(*base.Module, i, i, j) i)(m, l1, b+12, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	d = s
	goto a
d:
	k = g
	goto e
f:
	return 0
}
func Fn44041(m *base.Module, l0 int32, l1 int32) int32 {
	var r u
	a := m.M
	var h, s, t, w, x, j, y, z, l, d, c, A, n, e, o, f i
	var C, D, E, F, g, G, q i
	_, _ = w, D
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	if -1 < h {
		q = h
		goto a
	}
	if l1 == 0 {
		goto c
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	w = Fn9559(m, t+4, s)
	a = m.M
	x = *I(p.Add(a, k[43]))
	j = Fn44950(m, x, l0+424)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+160)) = j
	*I(p.Add(a, v(u(l0))+368)) = j
	z = 0
	l = *I(p.Add(a, k[44]))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(z)
	d = l + 4
e:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = 0
	e = c & 2147483647
	if e == 1 {
		goto f
	}
	o = c + -1
g:
	if e == 2147483647 {
		goto h
	}
	f = o
i:
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != C {
		goto e
	}
	if f != 0 {
		goto b
	}
	if A != 0 {
		goto j
	}
	if -1 < c {
		goto b
	}
j:
	D = Fn9368(m, d, e)
	a = m.M
b:
	E = *I(p.Add(a, v(u(l0))+368))
	return E
a:
	return q
c:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	g = Fn44950(m, F, l0+424)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*I(p.Add(a, v(u(l0))+160)) = g
		*I(p.Add(a, v(u(l0))+368)) = g
		q = g
		goto a
	}
d:
	return 0
f:
	o = n
	goto g
h:
	f = n
	goto i
}
func Fn44083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var b j
	var c, e, d i
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	c = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))) = h(c)
	*J(p.Add(a, v(u(l0))+72)) = b
	*I(p.Add(a, v(u(l0))+64)) = c
	*I(p.Add(a, v(u(l0))+56)) = 4
	*J(p.Add(a, v(u(l0))+40)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = 1095216660480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = l1
	*I(p.Add(a, u(l0))) = 10997512
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = b
	if l2 != 0 {
		d = l2
	} else {
		e = Fn9478(m, l1)
		a = m.M
		d = e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = l4
	*I(p.Add(a, v(u(l0))+100)) = l3
	*I(p.Add(a, v(u(l0))+96)) = d
	return l0
}
func Fn44391(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, g, h, j, k, b, y, l, n, z, o, q, r, c, s, d i
	var e, A, f, t, w i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = x * 6
	h = *I(p.Add(a, u(l0)))
	j = l0 + 4
	if h == j {
		w = g
	} else {
		k = g
		b = h
		for {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
			if l < 0 {
				n = y
			} else {
				n = l
			}
			z = *I(p.Add(a, v(u(b))+20))
			o = i(*S(p.Add(a, v(u(b))+27)))
			if o < 0 {
				q = z
			} else {
				q = o
			}
			r = *I(p.Add(a, v(u(b))+4))
			if r == 0 {
				d = b
				for {
					e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					if d != A {
						d = e
						continue
					}
					break
					break
				}
				f = e
			} else {
				c = r
				for {
					s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if s != 0 {
						c = s
						continue
					}
					break
					break
				}
				f = c
			}
			t = q + k + n
			if f != j {
				k = t
				b = f
				continue
			}
			break
			break
		}
		w = t
	}
	return w
}
func Fn44639(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, g, b, c, k, h, l, n, o, q, d, e, r i
	j = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
		goto a
	}
	b = g
b:
	c = b + -16
	*I(p.Add(a, v(u(l0))+8)) = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if h != 0 {
		goto c
	}
	d = c
d:
	if f != d {
		b = d
		goto b
	}
a:
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, e, r-e)
	a = m.M
e:
	return l0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[h].(func(*base.Module, i))(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		q = *I(p.Add(a, v(u(l0))+8))
		d = q
		goto d
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn44736(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var j, k, l, n, o, c, d, q, e, f, r, b, g, h i
	_ = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11012700
	j = Fn44739(m, l0+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn44740(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 11012844
	c = n * l
	d = Fn9014(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	e = 0
	*I(p.Add(a, v(u(l0))+40)) = e
	*I(p.Add(a, v(u(l0))+36)) = 11012900
	*I(p.Add(a, v(u(l0))+32)) = d
	f = *I(p.Add(a, v(u(l0))+8))
	if f == e {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+12))
	b = d
	g = f
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l2
	h = g + -1
	if h != 0 {
		b = b + r
		g = h
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn44970(m *base.Module, l0 int32) {
	a := m.M
	var h, e, j, f, k, l, n, c, A, o, C, D, q, E, r, s i
	var F, G, H, J, t, K, L, N, w, x, O, P, g, d, y, z i
	_, _ = G, L
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	e = *I(p.Add(a, v(u(l0))+532))
	if e < 0 {
		j = h
	} else {
		j = e
	}
	if j < 2 {
	} else {
		f = l0 + 536
		k = h
		l = e
		n = i(u(e) >> 31)
		c = 1
		for {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if n&1 != 0 {
				o = A
			} else {
				o = f
			}
			C = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+c)), 0, 1))))
			if C != 1 {
				g = k
				d = l
			} else {
				D = *I(p.Add(a, v(u(l0))+40))
				q = l0 + 40
				E = *I(p.Add(a, v(u(l0))+36))
				if E < 0 {
					r = D
				} else {
					r = q
				}
				s = c << 2
				F = *I(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 4)))
				G = Fn9514(m, F+28)
				a = m.M
				H = *I(p.Add(a, v(u(l0))+40))
				J = *I(p.Add(a, v(u(l0))+36))
				if J < 0 {
					t = H
				} else {
					t = q
				}
				K = *I(p.Add(a, base.MemoryEA(m, v(u(t+s)), 0, 4)))
				L = Fn9550(m, K)
				a = m.M
				N = *I(p.Add(a, v(u(l0))+536))
				w = *I(p.Add(a, v(u(l0))+532))
				if w < 0 {
					x = N
				} else {
					x = f
				}
				O = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(x+c)), 0, 1))) = b(O)
				P = *I(p.Add(a, v(u(l0))+540))
				g = P
				d = w
			}
			y = c + 1
			if d < 0 {
				z = g
			} else {
				z = d
			}
			if y < z {
				k = g
				l = d
				n = i(u(d) >> 31)
				c = y
				continue
			}
			break
			break
		}
	}
	return
}
func Fn44984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, g, d, h, j, k, b, e, s, c, t, l, w, n, x, y i
	var z, o, f, A, q, C, D i
	_, _ = t, D
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	g = *I(p.Add(a, v(u(l1))+40))
	if g < 0 {
		goto b
	}
	d = g
c:
	if d < 1 {
		goto d
	}
	h = l1 + 44
	j = 0
	k = j
	b = j
e:
	e = k + 1
	s = *I(p.Add(a, v(u(l1))+48))
	c = *I(p.Add(a, v(u(l1))+40))
	t = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	l = c
g:
	if l < e {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c < 0 {
		goto h
	}
	n = h
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 4)))
	if x == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	z = *I(p.Add(a, v(u(l0))+36))
	if z < 0 {
		goto j
	}
	o = l0 + 40
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o+b+4)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if A&15 != 0 {
		goto l
	}
	q = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if C == q {
		goto a
	}
l:
	D = Fn9547(m, f, 0)
	a = m.M
a:
	if d != e {
		k = e
		b = b + 4
		goto e
	}
d:
	return
b:
	d = r
	goto c
f:
	l = s
	goto g
h:
	n = w
	goto i
j:
	o = y
	goto k
}
func Fn44985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, f, d, g, h, j, b, e, q, c, r, k, s, l, t, w i
	var x, n, y, z i
	_, _ = r, z
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	f = *I(p.Add(a, v(u(l1))+40))
	if f < 0 {
		d = o
	} else {
		d = f
	}
	if d < 1 {
	} else {
		g = l1 + 44
		h = 0
		j = h
		b = h
		for {
			e = j + 1
			q = *I(p.Add(a, v(u(l1))+48))
			c = *I(p.Add(a, v(u(l1))+40))
			r = base.B2i32(c < 0)
			if c < 0 {
				k = q
			} else {
				k = c
			}
			if k < e {
			} else {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				if c < 0 {
					l = s
				} else {
					l = g
				}
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l+b)), 0, 4)))
				if t == 0 {
				} else {
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
					x = *I(p.Add(a, v(u(l0))+36))
					if x < 0 {
						n = w
					} else {
						n = l0 + 40
					}
					y = *I(p.Add(a, base.MemoryEA(m, v(u(n+b+4)), 0, 4)))
					z = Fn9550(m, y)
					a = m.M
				}
			}
			if d != e {
				j = e
				b = b + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn44986(m *base.Module, l0 int32, l1 int32) {
	var t u
	a := m.M
	var w, j, d, k, l, n, b, e, x, c, y, o, z, q, A, B i
	var C, r, s, f, D, E, F, g, h, G, H i
	_, _, _ = y, E, H
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	j = *I(p.Add(a, v(u(l1))+40))
	if j < 0 {
		d = w
	} else {
		d = j
	}
	if d < 1 {
	} else {
		k = l1 + 44
		l = 0
		n = l
		b = l
		for {
			e = n + 1
			x = *I(p.Add(a, v(u(l1))+48))
			c = *I(p.Add(a, v(u(l1))+40))
			y = base.B2i32(c < 0)
			if c < 0 {
				o = x
			} else {
				o = c
			}
			if o < e {
			} else {
				z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				if c < 0 {
					q = z
				} else {
					q = k
				}
				A = *I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4)))
				if A == 0 {
				} else {
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
					C = *I(p.Add(a, v(u(l0))+36))
					if C < 0 {
						r = B
					} else {
						r = l0 + 40
					}
					s = *I(p.Add(a, base.MemoryEA(m, v(u(r+b+4)), 0, 4)))
					f = s + 28
					D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if D != 0 {
						F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
						if F == 0 {
						} else {
							g = s + 36
							for {
								t++
								if t&16383 == 0 {
									base.SpinRelax()
								}
								h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
								G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(h), base.Ui32(h+1)))
								if h != G {
									continue
								}
								break
								break
							}
							H = Fn9368(m, g, 2147483647)
							a = m.M
						}
					} else {
						E = Fn9521(m, f, -1)
						a = m.M
					}
				}
			}
			if d != e {
				n = e
				b = b + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn44989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, o, h, j, q, r, s, t, f, c, w, x, k, l i
	var y, n i
	_ = x
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto a
	}
	e = d
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < d {
		goto c
	}
	h = o
d:
	if e != h {
		f = g
		c = d
		goto e
	}
	j = 1
	q = Fn44996(m, l0, e<<(uint(j)%32))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if q != 0 {
		n = j
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+4))
	f = s
	c = t
e:
	w = *I(p.Add(a, v(u(l0))+8))
	x = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	k = l0 + 8
i:
	if c < 0 {
		goto j
	}
	l = c
k:
	if c < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 1
m:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+l)), 0, 1))) = b(y)
	n = 0
g:
	return n
a:
	e = g
	goto b
c:
	h = 8
	goto d
f:
	return 0
h:
	k = w
	goto i
j:
	l = f
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = f + 1
	goto m
}
func Fn45028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, j, e, k, f, l, n, o, g, q i
	_ = j
	c = l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*S(p.Add(a, v(u(l0))+11)))
	j = base.B2i32(d < 0)
	if d < 0 {
		e = h&2147483647 + -1
	} else {
		e = 10
	}
	if u(e) < u(c) {
		o = *I(p.Add(a, v(u(l0))+4))
		if d < 0 {
			g = o
		} else {
			g = d
		}
		Fn43967(m, l0, e, c-e, g, 0, g, c, l1)
		a = m.M
		q = m.ExcPending
		if q != 0 {
			return 0
		}
		return l0
	}
	k = *I(p.Add(a, u(l0)))
	if d < 0 {
		f = k
	} else {
		f = l0
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, f, l1, c)
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
		*B(p.Add(a, v(u(l0))+11)) = b(c)
	} else {
		*I(p.Add(a, v(u(l0))+4)) = c
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 1))) = b(n)
	return l0
}
func Fn45057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d, g i
	b = Fn52206(m, 8, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = Fn52206(m, 12, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = Fn52206(m, 8, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l2
	*I(p.Add(a, u(d))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	*I(p.Add(a, u(b))) = c
	return b
a:
	return 0
b:
	if b == 0 {
		goto c
	}
	Fn9058(m, b)
	a = m.M
c:
	if c == 0 {
		goto d
	}
	Fn9058(m, c)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	Fn9058(m, d)
	a = m.M
e:
	return 0
}
func Fn45058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, e, q, r, s, t, w, c, f, g, h, d, k, l, n i
	var x j
	_ = s
	o = m.G0
	b = o - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = Fn45059(m, b, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	s = Fn45060(m, l0, e, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(b))+12))
	k = 0
	*I(p.Add(a, v(u(b))+12)) = k
	if d == k {
		goto b
	}
	if d == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l == 0 {
		goto e
	}
	Fn9058(m, l)
	a = m.M
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if n == 0 {
		goto f
	}
	Fn9058(m, n)
	a = m.M
f:
	Fn9058(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return 0
a:
	return 0
d:
	w = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	if c == f {
		goto c
	}
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto g
	}
	Fn9058(m, g)
	a = m.M
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h == 0 {
		goto h
	}
	Fn9058(m, h)
	a = m.M
h:
	Fn9058(m, c)
	a = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn45192(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, d, h, j, k, b, c, e, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if u(g-d) < 4096 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = d + 4096
	b = d
b:
	if b != 0 {
		goto c
	}
	return 2
a:
	h = Fn52150(m, l0, 4096)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = h
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
c:
	c = 16
e:
	e = b + c
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = e
	if u(c+-16) < 4064 {
		c = c + 16
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4088, 4))) = l
	*I(p.Add(a, v(u(l0))+40)) = b
	return 0
}
func Fn45911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, o, c, d, q, e, f, r, b, g, h i
	_ = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11020172
	j = Fn45925(m, l0+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn45926(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 11012844
	c = n * l
	d = Fn9014(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	e = 0
	*I(p.Add(a, v(u(l0))+40)) = e
	*I(p.Add(a, v(u(l0))+36)) = 11012900
	*I(p.Add(a, v(u(l0))+32)) = d
	f = *I(p.Add(a, v(u(l0))+8))
	if f == e {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+12))
	b = d
	g = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l2
	h = g + -1
	if h != 0 {
		b = b + r
		g = h
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn45977(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, f, k, g, l, n, o, q, d, r, s, t, w, x, y i
	var h, z, A, C, D, b, c i
	e = 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if j != e {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3084, 4)))
	if f != 0 {
		c = f
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	switch k {
	case 0:
		goto d
	default:
		c = 0
	case 2:
		goto e
	case 3:
		goto f
	}
a:
	return c
b:
	*I(p.Add(a, v(u(l0))+3084)) = b
	c = b
	goto a
f:
	h = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	C = Fn14717(m, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	b = C
	goto b
e:
	d = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = Fn14724(m, r, s, l0+10, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	b = x
	goto b
d:
	g = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	o = Fn14704(m, l, n)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
c:
	return 0
}
func Fn46318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	b = m.T0[e].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn46319(m, l0, l1, b, l2, l3, l4, l5, l6, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	k = Fn47019(m, h, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	m.T0[t].(func(*base.Module, i))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	return k
b:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if b == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	m.T0[q].(func(*base.Module, i))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn46646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, d, l, f, g, c, n, o, q, r, s, t, h, e, w, x i
	var y, z i
	var A, C j
	k = m.G0
	d = Fn9012(m, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	g = d + 16
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if n < f {
		goto c
	}
	A = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = o
d:
	z = 1
	*B(p.Add(a, v(u(l0))+8)) = b(z)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 0
	return
a:
	return
c:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, v(u(c))+4))
	Fn16351(m, g, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	h = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = h
	if e == h {
		goto e
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if w != 1 {
		goto b
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < x {
		goto b
	}
	y = *I(p.Add(a, v(u(e))+16))
	Fn9058(m, y)
	a = m.M
b:
	Fn9018(m, e, 32)
	a = m.M
e:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
}
func Fn46705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, c, k, l, d, n, e, o, f, q, r, s, t i
	var w i
	_ = n
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	c = m.T0[j].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	n = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	e = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	o = *I(p.Add(a, v(u(c))+4))
	if d < 0 {
		goto d
	}
	f = d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	q = Fn26321(m, l0, b, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+8)) = s
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = b + 12
	t = Fn46751(m, l1, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 16
		return t
	}
a:
	return 0
b:
	e = l
	goto c
d:
	f = o
	goto e
}
func Fn47152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, d, l, f, g, c, n, o, q, r, s, t, h, e, w, x i
	var y, z i
	var A, C j
	k = m.G0
	d = Fn9012(m, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	g = d + 16
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if n < f {
		goto c
	}
	A = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = o
d:
	z = 1
	*B(p.Add(a, v(u(l0))+8)) = b(z)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 0
	return
a:
	return
c:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, v(u(c))+4))
	Fn16351(m, g, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	h = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = h
	if e == h {
		goto e
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if w != 1 {
		goto b
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < x {
		goto b
	}
	y = *I(p.Add(a, v(u(e))+16))
	Fn9058(m, y)
	a = m.M
b:
	Fn9018(m, e, 32)
	a = m.M
e:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
}
func Fn47485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, h, k i
	var f j
	_ = k
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = f
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+12)) = d
	b = l1 + 128
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto a
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto b
	}
a:
	k = Fn9547(m, b, 0)
	a = m.M
b:
	return l0
}
func Fn47786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, k, l, n, o, q, r, s, c i
	var t, w j
	_ = o
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 11027416
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = e
	b = l1 + 8
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 19, 1))))
	if f < 0 {
		goto c
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = t
	c = 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4))) = g
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = s
a:
	return
c:
	h = *I(p.Add(a, v(u(l2))+8))
	k = *I(p.Add(a, v(u(l2))+12))
	Fn16351(m, b, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto d
	}
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if n == 0 {
		goto e
	}
	m.ExcPending = 1
b:
	return
e:
	m.G0 = d
	o = Fn9042(m, i(w))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e j
	var f, g, h, q, b, r, k, s, l, t, c, w, n, x, o, y i
	var z, A, B i
	_, _ = r, w
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if d == e {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
			q = *I(p.Add(a, v(u(l0))+36))
			b = i(*S(p.Add(a, v(u(l0))+47)))
			r = base.B2i32(b < 0)
			if b < 0 {
				k = q
			} else {
				k = l0 + 36
			}
			s = *I(p.Add(a, v(u(l0))+40))
			if b < 0 {
				l = s
			} else {
				l = b
			}
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
			c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
			w = base.B2i32(c < 0)
			if c < 0 {
				n = t
			} else {
				n = l1 + 36
			}
			x = *I(p.Add(a, v(u(l1))+40))
			if c < 0 {
				o = x
			} else {
				o = c
			}
			y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
			A = m.T0[z].(func(*base.Module, i, i, i, i, i, i) i)(m, h, k, l, n, o, 0)
			a = m.M
			B = m.ExcPending
			if B != 0 {
				return 0
			}
			return i(u(A) >> 31)
		}
		return base.B2i32(u(f) < u(g))
	}
	return base.B2i32(v(d) < v(e))
}
func Fn48502(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o, q j
	d = m.G0
	b = Fn9013(m, 24, 9685386)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 81604378630
	*I(p.Add(a, u(b))) = 11028120
	c = b + 12
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < 0 {
		goto c
	}
	o = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = g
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
func Fn48575(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o, q j
	d = m.G0
	b = Fn9013(m, 24, 9685386)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 51539607558
	*I(p.Add(a, u(b))) = 11028120
	c = b + 12
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < 0 {
		goto c
	}
	o = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = g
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
func Fn48776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r i
	var s j
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	c = Fn48773(m, b, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, u(b)))
	Fn9058(m, r)
	a = m.M
c:
	m.G0 = b + 16
	return c
a:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < n {
		goto d
	}
	o = *I(p.Add(a, u(b)))
	Fn9058(m, o)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	return 0
}
func Fn48777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n, o i
	var q j
	_ = f
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = 0
	c = Fn48773(m, a, l2, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = Fn12400(m, l0+204, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8))) = -1
b:
	n = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 11, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(b, u(a)))
	Fn9058(m, o)
	b = m.M
c:
	m.G0 = a + 16
	return c
a:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 11, 1))))
	if -1 < k {
		goto d
	}
	l = *I(p.Add(b, u(a)))
	Fn9058(m, l)
	b = m.M
d:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	return 0
}
func Fn48780(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o i
	var q j
	_ = g
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn52206(m, 328, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	g = Fn49011(m, c, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	n = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = (l-n)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46048(m, l0+92, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = b + 16
	return c + 32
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
	k = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn48924(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11061292
	*I(p.Add(a, u(l0))) = 11061100
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+68))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+63)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+52))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+51)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+40))
		Fn9058(m, g)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11061592
	*I(p.Add(a, u(l0))) = 11061464
	h = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, j)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn49856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, e, a, f, g, h, k, l, n, o, q, d, r, s i
	var t j
	c = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = 0
	f = Fn48773(m, a, l2, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = c
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 184, 4)))
	k = Fn46687(m, h, 2, a, l1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
b:
	r = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 11, 1))))
	if -1 < r {
		goto c
	}
	s = *I(p.Add(b, u(a)))
	Fn9058(m, s)
	b = m.M
c:
	m.G0 = a + 16
	return d
a:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 11, 1))))
	if -1 < o {
		goto d
	}
	q = *I(p.Add(b, u(a)))
	Fn9058(m, q)
	b = m.M
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return 0
}
func Fn50424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, f, c, e, k, l, n, g, o, h i
	d = Fn9012(m, 1032)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = -9223367604448525312
	base.MemoryFill(m, d, i(48), i(1024))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 1))) = b(f)
	c = f
	e = 1023
	for {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(u(c)>>3)&536870908)), 0, 4)))
		if i(u(k)>>(uint(c)%32))&1 == 0 {
		} else {
			l = *I(p.Add(a, u(l0)))
			n = i(*S(p.Add(a, v(u(l0))+11)))
			if n < 0 {
				g = l
			} else {
				g = l0
			}
			o = 49
			*B(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 1))) = b(o)
		}
		h = c + 1
		if h != 1024 {
			c = h
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn50487(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o i
	var q j
	_ = g
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn52206(m, 168, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	g = Fn49981(m, c, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	n = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = (l-n)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46081(m, l0+156, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = b + 16
	return c + 32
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
	k = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn50500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, h, b, k, l, n, o, q, r, s, t i
	var w j
	_ = l
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 24521)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn27109(m, g, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	Fn9058(m, t)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(b)))
	Fn9058(m, r)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
e:
	return
a:
	goto e
}
func Fn50635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, k, l, n, o, q, r, s, t i
	var w, x j
	c = 0
	e = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(c)
	*B(p.Add(a, u(l0))) = b(c)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if f != 1 {
		goto b
	}
	g = i(*S(p.Add(a, v(u(l1))+11)))
	if g < 0 {
		goto c
	}
	w = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = w
	d = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = h
d:
	t = 1
	*B(p.Add(a, v(u(l0))+12)) = b(t)
b:
	return l0
c:
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	Fn16351(m, l0, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto d
	}
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if q != 1 {
		goto a
	}
	r = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < r {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	Fn9058(m, s)
	a = m.M
a:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
}
func Fn50713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A, B, C d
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
	if j != 1041 {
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
	if base.F64_ne(x, y) != 0 {
		b = c
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	if base.F64_ne(z, A) != 0 {
		b = c
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	b = base.F64_eq(B, C)
a:
	return b
b:
	return 0
}
func Fn50720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y, z, A, B, C d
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
	if j != 1051 {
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
	if base.F64_ne(x, y) != 0 {
		b = c
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	if base.F64_ne(z, A) != 0 {
		b = c
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	b = base.F64_eq(B, C)
a:
	return b
b:
	return 0
}
func Fn50843(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11084452
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50846(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11084584
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50849(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11084716
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50852(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11084832
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11086032
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50885(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11086144
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50900(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11086736
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50912(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11087228
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50918(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11087464
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50924(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11087676
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50936(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11088176
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50939(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11088292
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50942(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11088416
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50945(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11088540
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50948(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11088648
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50951(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11088772
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50954(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11088892
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn50958(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, l, e, f, g i
	var n, o, q, r, s j
	b = Fn9012(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11089028
	d = 120
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(l)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = o
	e = 136
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = q
	f = 144
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = r
	g = 152
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
	return b
}
func Fn51259(m *base.Module, l0 int32) {
	a := m.M
	var c, e, d, b, h, j, k, l, n, o, f, q, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == e {
		g = c
	} else {
		d = c
		for {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if b == 0 {
			} else {
				h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
				if -1 < h {
				} else {
					j = *I(p.Add(a, v(u(b))+24))
					Fn9058(m, j)
					a = m.M
				}
				k = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < k {
				} else {
					l = *I(p.Add(a, v(u(b))+12))
					Fn9058(m, l)
					a = m.M
				}
				n = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < n {
				} else {
					o = *I(p.Add(a, u(b)))
					Fn9058(m, o)
					a = m.M
				}
				Fn9018(m, b, 44)
				a = m.M
			}
			f = d + 4
			if f != e {
				d = f
				continue
			}
			break
			break
		}
		q = *I(p.Add(a, u(l0)))
		g = q
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	return
}
func Fn51301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, n, o, h, q, r, d, s, t, w, j, x i
	var y, k, z, A, B, C, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 4)))
	if e == f {
		goto b
	}
	b = e
c:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-48)), 0, 4)))
	h = c + o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	d = m.T0[r].(func(*base.Module, i) i)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if w < 0 {
		goto d
	}
	j = d
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if y < 0 {
		goto f
	}
	k = l1
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, g, j, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto h
	}
	l = b + 4
	if l != f {
		b = l
		goto c
	}
b:
	return 0
h:
	return c
a:
	return 0
d:
	j = t
	goto e
f:
	k = x
	goto g
}
func Fn52086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var t u
	a := m.M
	var d, h, f, o, b, w, x, g, q, y, z, A, B, C, D, E i
	var F, G, H, K, L, N, c, O, P, e, Q, k, R, S, T, l i
	var n, V, W, X, r i
	var s, Y, Z, aa j
	_, _, _, _, _, _, _, _, _ = w, y, A, F, L, N, S, W, X
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	h = l1
	f = l2
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	s = *J(p.Add(a, u(l0)))
	b = *I(p.Add(a, v(u(l0))+84))
	w = Fn9546(m, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	g = x + -1
	*I(p.Add(a, v(u(b))+156)) = g
	q = *I(p.Add(a, v(u(b))+144))
	if q == 0 {
		goto f
	}
	if l0 != q {
		goto g
	}
	if g == 0 {
		goto a
	}
h:
	y = Fn9522(m, b+80, b)
	a = m.M
	z = *I(p.Add(a, v(u(b))+156))
	if z != 0 {
		goto h
	}
a:
	if u(o) < u(f) {
		goto i
	}
	c = f
j:
	if c == 0 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	base.MemoryCopy(m, O, h, c)
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4))) = 0
	aa = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(d))+136)) = aa
	P = *I(p.Add(a, v(u(d))+148))
	*I(p.Add(a, v(u(d))+152)) = P + c
	e = *I(p.Add(a, v(u(l0))+84))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	*I(p.Add(a, v(u(e))+156)) = Q
	k = e + 28
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if R != 0 {
		goto l
	}
	S = Fn9521(m, k, -1)
	a = m.M
m:
	X = Fn9550(m, e)
	a = m.M
	r = f - c
	if r != 0 {
		h = h + c
		f = r
		goto e
	}
	return
b:
	N = Fn9550(m, b)
	a = m.M
	goto a
f:
	if g == 0 {
		goto a
	}
n:
	G = *I(p.Add(a, v(u(b))+152))
	if G == 0 {
		goto o
	}
	Z = *J(p.Add(a, v(u(b))+136))
	if v(s) <= v(Z) {
		goto b
	}
	H = *I(p.Add(a, v(u(b))+156))
	if H == 0 {
		goto a
	}
p:
	L = Fn9522(m, b+28, b)
	a = m.M
	goto n
g:
	if g != 0 {
		goto c
	}
	A = Fn9517(m, b+80)
	a = m.M
c:
	B = *I(p.Add(a, v(u(b))+152))
	if B == 0 {
		goto q
	}
	Y = *J(p.Add(a, v(u(b))+136))
	if v(s) <= v(Y) {
		goto b
	}
	C = *I(p.Add(a, v(u(b))+144))
	if C == 0 {
		goto d
	}
r:
	F = Fn9522(m, b+28, b)
	a = m.M
	goto c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = 0
	E = *I(p.Add(a, v(u(b))+148))
	*I(p.Add(a, v(u(b))+152)) = E
	goto b
q:
	D = *I(p.Add(a, v(u(b))+144))
	if D != 0 {
		goto r
	}
	goto d
o:
	K = *I(p.Add(a, v(u(b))+156))
	if K == 0 {
		goto a
	}
	goto p
i:
	c = o
	goto j
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if T == 0 {
		goto s
	}
	l = e + 36
t:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != V {
		goto t
	}
	W = Fn9368(m, l, 2147483647)
	a = m.M
s:
	goto m
}
func Fn52175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, l, w, x, y, f, d, z, n, A, g, h, j, o, q i
	var C, D, E, F, e, r, G, s, H, J i
	_ = D
	t = m.G0
	c = t - 144
	m.G0 = c
	l = Fn9216(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != -1 {
		goto b
	}
	x = m.G1
	y = m.G4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+496)), 0, 4))) = f
	if l1&24 == 0 {
		goto b
	}
	d = c + 16
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(z)
	n = f + -120
	if 89 < u(n) {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11141184, 4)))
	g = d
	h = A
	j = 127
f:
	if j == 0 {
		goto g
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(o)
	q = 1
	if o != 0 {
		g = g + q
		h = h + q
		j = j + -1
		goto f
	}
c:
	E = i(*B(p.Add(a, u(d))))
	if E == 0 {
		goto h
	}
	F = Fn9471(m, d, 276951)
	a = m.M
	if F != 0 {
		goto d
	}
h:
	e = 0
i:
	r = d + e
	if 127 == e {
		goto j
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[45]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(G)
	s = e + 1
	if s != 14 {
		e = s
		goto i
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 6, 0, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	return l
a:
	return 0
e:
	D = Fn9475(m, f, d, 128)
	a = m.M
	goto c
g:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(C)
	goto c
j:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(H)
	goto d
}
func Fn52324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, r, j, k, d, l, c, e, s, n, t, w, x, f, o, q i
	var g i
	h = 1
	if (l1-l0)&h == 0 {
		d = l0
		l = l2
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 11141584, 4)))
	if 255 < j {
		g = h
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(j)
	k = 1
	d = l0 + k
	l = l2 + k
b:
	if d != l1 {
		goto c
	}
	return 0
a:
	return g
c:
	c = d
	e = l
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	n = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s<<(uint(n)%32))), 11141584, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w<<(uint(n)%32))), 11142608, 4)))
	f = t | x
	o = base.B2i32(255 < f)
	if 255 < f {
		g = o
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(f)
	q = c + 2
	if q != l1 {
		c = q
		e = e + 1
		goto d
	}
	g = o
	goto a
}
func Fn52339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, H, h, r, s, c, e, n, f, t, K, w, L, x, y, l i
	var g, z, d, N, o, A, O, q, P, Q, C, R, S, T, D, E i
	var U, F j
	_ = R
	G = 0
	H = m.G0
	h = H - 16
	m.G0 = h
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18401016, 4)))
	if r != 0 {
		goto c
	}
	s = 18401016
	l = s
	g = s
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z != 0 {
		D = z
		E = G
		goto d
	}
	d = Fn9012(m, 32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = U
	A = o + 8
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = O
	F = 0
	*J(p.Add(a, u(o))) = F
	q = 0
	*I(p.Add(a, u(A))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = q
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = F
	*I(p.Add(a, u(g))) = d
	*I(p.Add(a, v(u(d))+8)) = P
	Q = *I(p.Add(a, k[46]))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if C == q {
		goto f
	}
	*I(p.Add(a, k[46])) = C
f:
	R = 0
	S = *I(p.Add(a, k[47]))
	Fn13373(m, S, d)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18401020, 4)))
	*I(p.Add(a, k[48])) = T + 1
	D = d
	E = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(E)
	*I(p.Add(a, u(l0))) = D
	m.G0 = h + 16
	return
c:
	e = r
	f = 18401016
	c = e
	n = f
b:
	t = c + 16
	K = Fn15126(m, l1, t)
	a = m.M
	if -1 < base.I32_extend8_s(K) {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if w != 0 {
		e = w
		f = c
		c = e
		n = f
		goto b
	}
	l = c
	g = c
	goto a
h:
	l = c
	g = x
	goto a
g:
	L = Fn15126(m, t, l1)
	a = m.M
	if -1 < base.I32_extend8_s(L) {
		l = c
		g = n
		goto a
	}
	x = c + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if y != 0 {
		e = y
		f = x
		c = e
		n = f
		goto b
	}
	goto h
e:
	return
}
func Fn52495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, e, g, h, j, l, n, o, c, q, r, s, t, w i
	var x i
	_, _, _, _, _ = h, n, q, s, w
	f = m.G0
	b = f - 1040
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	d = b + 16
	e = Fn9423(m, d, 1024, 1528923, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9444(m, d+e, 1024-e, 202486, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 9720784, 4)))
	n = Fn9376(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *I(p.Add(a, k[49]))
	q = Fn9391(m, b+16, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9389(m, 10, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9376(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 1040
		return
	}
a:
	return
}
func Fn52759(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, b, j, d, k, l, n, o, e, q, r, s i
	_ = g
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11148780
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = Fn65750(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
	*I(p.Add(a, v(u(l0))+12)) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d == b {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+56))
	m.T0[d].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	o = *I(p.Add(a, v(u(l0))+52))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if e == 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+40))
	m.T0[e].(func(*base.Module, i))(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
d:
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var g, a, e, h, f, j, c, k i
	g = m.G0
	a = g - 672
	m.G0 = a
	if 321 <= u(l3) {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, a+336, l2, l3)
c:
	e = a + 336
	h = 0
	*B(p.Add(d, base.MemoryEA(m, v(u(e+l3)), 0, 1))) = b(h)
	f = Fn26987(m, l4, e, a, 321, 2)
	d = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if u(f) < u(l1) {
		goto d
	}
	c = l1
e:
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, l0, a, c)
f:
	m.G0 = a + 672
	return l0 + c
b:
	Fn58989(m, 861642, 518332, 3068)
	d = m.M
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
	c = f
	goto e
}
func Fn52855(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, n, o, c, g, q, r, s i
	var b, h, k, d, l j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if f != 0 {
		c = f
		goto b
	}
a:
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	c = o
b:
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	g = *I(p.Add(a, v(u(l0))+4))
	if g != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6456, 4)))
	if q != 0 {
		goto d
	}
	h = b
e:
	d = h
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6228, 4)))
	if u(s) < 2 {
		goto g
	}
	l = d | 34359738368
h:
	return l
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if r == 1 {
		goto i
	}
	k = b
j:
	d = k
	goto f
d:
	h = b & -824635818257
	goto e
i:
	k = b | 8192
	goto j
g:
	l = d
	goto h
}
func Fn53327(m *base.Module, l0 int32) int32 {
	q := m.M
	var r, b, d, e, f, g, c, h, j, a, k, l, n, o i
	r = 0
	b = *I(p.Add(q, base.MemoryEA(m, 0, 14870640, 4)))
	if u(b) < 32769 {
		goto a
	}
	d = 4194304
b:
	if u(b) < 16385 {
		goto c
	}
	e = d
d:
	f = base.I32_div_u_s(e, b)
	if u(f) < 2 {
		goto e
	}
	g = i(u(f) >> 1)
	c = r
f:
	h = -1
	j = g + (c ^ h)
	a = *I(p.Add(q, base.MemoryEA(m, v(u(l0+64+j<<2)), 0, 4)))
	k = 24
	l = 65280
	n = 8
	if a<<(uint(k)%32)|a&l<<(uint(n)%32)|(i(u(a)>>(uint(n)%32))&l|i(u(a)>>(uint(k)%32))) != h {
		goto g
	}
	o = c + 1
	if !(u(g) <= u(o)) {
		c = o
		goto f
	}
e:
	return -1
a:
	d = 2097152
	goto b
c:
	e = 1048576
	goto d
g:
	return j
}
func Fn53453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, b, q, d, e, g, h, r, j, k, l, n, f, s, t i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		b = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
		if b != 0 {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			e = *I(p.Add(a, u(b)))
			if d != e {
				g = Fn9494(m, e, l0, (d-e)>>2)
				a = m.M
				if g != 0 {
					h = g
				} else {
					h = d
				}
				r = *I(p.Add(a, v(u(b))+4))
				j = base.B2i32(h != r)
			} else {
				j = 0
			}
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			l = 2
			if j != 0 {
				n = k + l0&3<<(uint(l)%32) + 256
			} else {
				n = k + l0&63<<(uint(l)%32)
			}
			f = n
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			f = q + l0&63<<2
		}
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		f = o + l0&3<<2 + 256
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = Fn53447(m, s, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	return t
}
func Fn53455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, b, q, d, e, g, h, r, j, k, l, n, f, s, t i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		b = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
		if b != 0 {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			e = *I(p.Add(a, u(b)))
			if d != e {
				g = Fn9494(m, e, l0, (d-e)>>2)
				a = m.M
				if g != 0 {
					h = g
				} else {
					h = d
				}
				r = *I(p.Add(a, v(u(b))+4))
				j = base.B2i32(h != r)
			} else {
				j = 0
			}
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			l = 2
			if j != 0 {
				n = k + l0&3<<(uint(l)%32) + 256
			} else {
				n = k + l0&63<<(uint(l)%32)
			}
			f = n
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			f = q + l0&63<<2
		}
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		f = o + l0&3<<2 + 256
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = Fn53454(m, s, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	return t
}
func Fn53905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, k, l, b, n, o, f, g, q, c, d, h, r i
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if j&64 != 0 {
		return 1
	}
	e = *I(p.Add(a, v(u(l0))+20))
	if l2 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	b = k + l1*40
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if o&4 != 0 {
		goto c
	}
	f = 10
d:
	g = i(u(n)>>(uint(f)%32)) & 1023
	if g != 0 {
		goto e
	}
	return 0
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	b = l + l1*24
	goto b
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = q
	d = g + -1
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = base.B2i32(b == h)
	if b == h {
		goto g
	}
	if d != 0 {
		c = c + 12
		d = d + -1
		goto f
	}
g:
	return r
c:
	f = 20
	goto d
}
func Fn54115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = 0
	Fn54118(m, l0, 1, l1, l2, a, a+15)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		f = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 11, 1))))
		if -1 < f {
		} else {
			g = *I(p.Add(b, u(a)))
			h = *I(p.Add(b, v(u(a))+8))
			Fn9018(m, g, h&2147483647)
			b = m.M
		}
		{
			m.ExcTag = u(e)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return
	}
	k = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 11, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(b, u(a)))
		n = *I(p.Add(b, v(u(a))+8))
		Fn9018(m, l, n&2147483647)
		b = m.M
	}
	m.G0 = a + 16
	return
}
func Fn54121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, h, b, k, l, n, o, q, r, s, t i
	var w j
	_ = l
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 196, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 443252)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn27109(m, g, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	Fn9058(m, t)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(b)))
	Fn9058(m, r)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
e:
	return
a:
	goto e
}
func Fn54223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, h, b, k, l, n, o, q, r, s, t i
	var w j
	_ = l
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 459957)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn46345(m, g, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	Fn9058(m, t)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(b)))
	Fn9058(m, r)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
e:
	return
a:
	goto e
}
func Fn54225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, h, b, k, l, n, o, q, r, s, t i
	var w j
	_ = l
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 443252)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn27109(m, g, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	Fn9058(m, t)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(b)))
	Fn9058(m, r)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
e:
	return
a:
	goto e
}
func Fn54404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, g, h, j, k, d, e, b, q, r, s, l, t, c, w, x i
	var n, f i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = *I(p.Add(a, u(g)))
	if h == j {
		return 0
	}
	k = 5
	d = (h - j) >> (uint(k) % 32)
	e = d<<(uint(k)%32) + -24
	b = 0
b:
	q = *I(p.Add(a, v(u(l1))+76))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	l = s + e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if u(l3) < u(t) {
		f = b
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = 3
	w = *I(p.Add(a, v(u(c))+16))
	if w != l0 {
		f = b
		goto a
	}
	Fn54330(m, c, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	n = b + 1
	if d != n {
		e = e + -32
		b = n
		goto b
	}
	f = d
a:
	return f
c:
	return 0
}
func Fn54408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	r = Fn54409(m, 0, b, l0, l1, l2, l3, l4)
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
func Fn54619(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, h, d, k, l, n i
	var c j
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == 0 {
		goto c
	}
	Fn58989(m, 203680, 507107, 3588)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*I(p.Add(a, u(l0))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	return
a:
	m.ExcPending = 0
	m.G0 = e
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
	b = Fn9055(m, 24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	d = Fn9036(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
b:
	return
}
func Fn54643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, j, e, c, f, g, k, h, a, l i
	if l0 == l1 {
		a = l0
		goto a
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d&248 == 48 {
		goto b
	}
	if d&254 != 56 {
		a = l0
		goto a
	}
b:
	j = d + -48
	*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
	e = l0 + 1
	if e == l1 {
		a = e
		goto a
	}
	c = e
	f = j
c:
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g&248 == 48 {
		goto d
	}
	if g&254 != 56 {
		a = c
		goto a
	}
d:
	if 214748364 <= f {
		goto e
	}
	k = f*10 + g + -48
	*I(p.Add(b, u(l2))) = k
	h = c + 1
	if h != l1 {
		c = h
		f = k
		goto c
	}
	a = h
a:
	return a
e:
	Fn17779(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn54677(m *base.Module, l0 int64) {
	a := m.M
	var f, b, g, d, c, h, j, k, l, e, n, o, q i
	_ = n
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	g = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	c = Fn54112(m, l0, d, b+12, 0, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))))
	if j&4 == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	if l == 0 {
		goto b
	}
	e = 1
	n = Fn54792(m, c, e, 0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	Fn54131(m, c, d, b+12, 0)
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
}
func Fn54980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, k, l, n, o, e, q, r, s, f i
	var g, d j
	h = m.G0
	c = h - 48
	m.G0 = c
	if l2 != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	g = base.I64_extend_i32_u(l3)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = Fn57619(m, k, g, l, g, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = n
c:
	m.G0 = c + 48
	return f
a:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = e
	*J(p.Add(a, v(u(c))+36)) = d
	*B(p.Add(a, v(u(c))+16)) = b(e)
	*J(p.Add(a, v(u(c))+8)) = 2207613190656
	*J(p.Add(a, v(u(c))+20)) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = Fn57613(m, c+8, 412242, q, l2, base.I64_extend_i32_u(l3), l4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto c
	}
b:
	return 0
}
func Fn54981(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, d, g, e, h, k, l, n, o, c i
	var q j
	_ = n
	f = m.G0
	b = f - 80
	m.G0 = b
	d = 10
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 0 {
		c = d
		goto b
	}
	e = Fn9055(m, 160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = e
	if e != 0 {
		goto c
	}
	c = 13
b:
	m.G0 = b + 80
	return c
a:
	return 0
c:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	Fn55075(m, l0+88, q, b+16, 58)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11157600
	*I(p.Add(a, v(u(b))+4)) = 47
	*I(p.Add(a, u(b))) = b + 16
	n = Fn9423(m, l, 160, 172942, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn55837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, j, c, k, f, l, g, n, o, q, d i
	e = 0
	if u(l2+-337) < 4294966960 {
		d = e
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if h == 37 {
		d = e
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-1)), 0, 1))))
	if j == 37 {
		d = e
		goto b
	}
	c = Fn9060(m, 1, 56)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 2
	f = Fn9055(m, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = Fn9055(m, l2+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l2
	*I(p.Add(a, u(f))) = g
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, g, l1, l2)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+l2)), 0, 1))) = b(o)
	Fn55834(m, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = c
b:
	return d
a:
	return 0
}
func Fn55867(m *base.Module, l0 int32) {
	a := m.M
	var g, o, c, h, q, j, r, s, t, k, e, l, n, d, w, f i
	var x, y i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
	} else {
		o = *I(p.Add(a, v(u(l0))+12))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g+o<<2)), 0, 4)))
		if c == 0 {
		} else {
			if c == 0 {
			} else {
				h = *I(p.Add(a, v(u(l0))+20))
				if h == 0 {
				} else {
					q = *I(p.Add(a, v(u(l0))+12))
					j = h + q<<2
					r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
					if c != r {
					} else {
						*I(p.Add(a, u(j))) = 0
					}
				}
				s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
				if s == 0 {
				} else {
					t = *I(p.Add(a, v(u(c))+4))
					Fn9058(m, t)
					a = m.M
				}
				Fn9058(m, c)
				a = m.M
			}
			k = *I(p.Add(a, v(u(l0))+20))
			e = *I(p.Add(a, v(u(l0))+12))
			l = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(k+e<<2)), 0, 4))) = l
			if e == l {
			} else {
				n = e + -1
				*I(p.Add(a, v(u(l0))+12)) = n
				d = *I(p.Add(a, base.MemoryEA(m, v(u(k+n<<2)), 0, 4)))
				if d == 0 {
				} else {
					w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = w
					f = *I(p.Add(a, v(u(d))+8))
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = f
					*I(p.Add(a, v(u(l0))+36)) = f
					x = *I(p.Add(a, u(d)))
					*I(p.Add(a, v(u(l0))+4)) = x
					y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
					*B(p.Add(a, v(u(l0))+24)) = b(y)
					*I(p.Add(a, v(u(l0))+48)) = 1
				}
			}
		}
	}
	return
}
func Fn55880(m *base.Module, l0 int32) {
	a := m.M
	var g, o, c, h, q, j, r, s, t, k, e, l, n, d, w, f i
	var x, y i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
	} else {
		o = *I(p.Add(a, v(u(l0))+12))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g+o<<2)), 0, 4)))
		if c == 0 {
		} else {
			if c == 0 {
			} else {
				h = *I(p.Add(a, v(u(l0))+20))
				if h == 0 {
				} else {
					q = *I(p.Add(a, v(u(l0))+12))
					j = h + q<<2
					r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
					if c != r {
					} else {
						*I(p.Add(a, u(j))) = 0
					}
				}
				s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
				if s == 0 {
				} else {
					t = *I(p.Add(a, v(u(c))+4))
					Fn9058(m, t)
					a = m.M
				}
				Fn9058(m, c)
				a = m.M
			}
			k = *I(p.Add(a, v(u(l0))+20))
			e = *I(p.Add(a, v(u(l0))+12))
			l = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(k+e<<2)), 0, 4))) = l
			if e == l {
			} else {
				n = e + -1
				*I(p.Add(a, v(u(l0))+12)) = n
				d = *I(p.Add(a, base.MemoryEA(m, v(u(k+n<<2)), 0, 4)))
				if d == 0 {
				} else {
					w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = w
					f = *I(p.Add(a, v(u(d))+8))
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = f
					*I(p.Add(a, v(u(l0))+36)) = f
					x = *I(p.Add(a, u(d)))
					*I(p.Add(a, v(u(l0))+4)) = x
					y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
					*B(p.Add(a, v(u(l0))+24)) = b(y)
					*I(p.Add(a, v(u(l0))+48)) = 1
				}
			}
		}
	}
	return
}
func Fn56167(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, h, k, l, n, o, q, r, s i
	var t j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = Fn9646(m, c, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn54129(m, b, 0, c+12)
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
	return g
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
func Fn56321(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_, _ = h, k
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36+c)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 9686584
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+72))
	g = *I(p.Add(a, v(u(l0))+80))
	Fn9018(m, f, g&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+40)) = 9686480
	h = Fn8423(m, l0+44)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn8075(m, l0+92)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
b:
	return
}
func Fn57211(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var e, b, f, g, h, c, k, l, n, o i
	var d j
	_ = l
	e = m.G0
	b = e - 160
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	switch f {
	case 0:
		goto a
	case 1:
		goto c
	default:
	}
	Fn58989(m, 0, 502953, 385)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 160
	return
c:
	g = Fn57205(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = 0
	d = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(l0))+40)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = j(v(d) >> 20)
	c = Fn53203(m, b+8, 3, 13887, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	l = Fn59015(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
}
func Fn57707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, j, k, l, e, n, o, c, q, f, r, s, t, g, w i
	if l2 != 0 {
		b = l2 - l0
	} else {
		b = 0
	}
	d = 8
	j = b<<(uint(d)%32) | i(u(b&65280)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(j)
	if l1 == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
		e = l0 + 44
		n = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(k+(l+-1)&e)), 0, 2))) = h(n)
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 46, 1))))
	c = 8
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	f = o<<(uint(c)%32) | q - l3
	r = f<<(uint(c)%32) | i(u(f&65280)>>(uint(c)%32))
	*H(p.Add(a, v(u(l0))+46)) = h(r)
	if l1 == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
		g = l0 + 46
		w = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(s+(t+-1)&g)), 0, 2))) = h(w)
	}
	return
}
func Fn57879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, k, l, d, e, b, h i
	var n j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	n = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(f)+112) <= v(n) {
		d = c
		e = f
		goto a
	}
	g = Fn59052(m, l3, 108)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	d = g
	e = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 112
	b = d + e
	base.MemoryFill(m, b+8, i(0), i(96))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, v(u(b))+52)) = 2
	*I(p.Add(a, u(b))) = 8
	*J(p.Add(a, v(u(b))+60)) = 0
	if l0 != 0 {
		goto c
	}
	h = b
d:
	*I(p.Add(a, v(u(b))+36)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = 0
	return b
b:
	return 0
c:
	h = l0
	goto d
}
func Fn57913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, g, k, c, h, e, l, n, o, q, j i
	_ = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = f & -2
	if l2 != 0 {
		goto a
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))) = b(g)
	j = f | g
b:
	*I(p.Add(a, u(l1))) = j
	return
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = -1
	*I(p.Add(a, u(l1))) = d
	Fn57908(m, l0+12, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = *I(p.Add(a, u(l1)))
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(c))+108)) = e
	if e == h {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4))) = c
d:
	*I(p.Add(a, v(u(l0))+4)) = c
	l = *I(p.Add(a, u(l0)))
	if l != 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = c
e:
	n = 8
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	q = o + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(q))
	j = 0
	goto b
c:
	return
}
func Fn57935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, d, j, e, f, g, k, l, n, o, c i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	if l1 == 0 {
		e = l1
		f = l3
		goto b
	}
	switch l1 + -1 {
	case 0:
		goto d
	case 1, 2:
		goto e
	default:
	}
	Fn58989(m, 0, 518078, 552)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return c
b:
	g = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 1))))
	n = Fn57934(m, l0, l2, f, g, l4, b+12, g, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = n + e
	goto a
d:
	e = 4
	f = l3 + -1
	goto b
e:
	d = 13
	if l4 == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 5
	c = d
	goto a
c:
	return 0
}
func Fn58204(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q i
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if d&(e+-1)&-5 == 112 {
		goto b
	}
	Fn58989(m, 1469836, 517356, 434)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
a:
	m.ExcPending = 0
	m.G0 = c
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
	g = *I(p.Add(a, u(l0)))
	Fn54330(m, b, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	if k == 3 {
		goto f
	}
	Fn58989(m, 826495, 517356, 437)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
f:
	n = *I(p.Add(a, u(l0)))
	Fn57561(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	return
}
func Fn59053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, b, k, q, c, l, n, d, r, s, e, f, g, t, w i
	var x j
	_ = t
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	k = Fn59054(m, h, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	n = (k + 7) & -8
	x = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(l)+base.I64_extend_i32_u(n)) <= v(x) {
		e = c
		f = l
		goto b
	}
	d = Fn59052(m, l0, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		g = h
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = s
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + n
	g = e + f
c:
	*I(p.Add(a, v(u(b))+12)) = l2
	t = Fn59054(m, g, l1, l2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 16
		return g
	}
a:
	return 0
}
func Fn59057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	Fn59056(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn59058(m, l0+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*J(p.Add(a, u(l1))) = -4923954431178418876
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l0))+32)) = f - c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if g == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(i(u(h)>>1)) <= u(c) {
		goto c
	}
b:
	Fn9058(m, l1)
	a = m.M
	return
a:
	return
c:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 21, 1))))
	if j == 5 {
		goto d
	}
	Fn53643(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
d:
	Fn58989(m, 946559, 501420, 692)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59125(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, d, j, k, l, n i
	_ = l
	e = m.G0
	a = e - 128
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = 0
	base.MemoryFill(m, a+8, i(0), i(112))
	*I(p.Add(b, v(u(a))+20)) = 112
	*I(p.Add(b, v(u(a))+8)) = 878368812
	c = Fn60590(m, a+8, l1, a+124)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, v(u(a))+124))
	if 0 < g {
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = 8
	*I(p.Add(b, v(u(c))+8)) = h | d
	j = Fn59126(m, l0, a+d, a+124)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn60589(m, j)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = a + 128
	return l1
a:
	return 0
}
func Fn59205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, b, h, c, j, k, l, n, o, q, f, d i
	e = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e < h {
		d = e
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = l1
	k = m.T0[j].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(b))) = n
	o = Fn60056(m, c, b, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if f != 0 {
		d = f
		goto a
	}
c:
	*I(p.Add(a, u(l2))) = 66325
	d = 0
a:
	m.G0 = b + 16
	return d
b:
	return 0
}
func Fn59223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, j, k, l, d, n, o, q, r, s, t i
	var w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if 0 < f {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c < -1 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if c < h {
		d = c
		goto d
	}
c:
	j = Fn60656(m, b, c+1, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(b))+4))
	d = l
d:
	*I(p.Add(a, v(u(b))+4)) = d + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+d<<3)), 0, 8))) = base.I64_extend_i32_s(l1)
e:
	o = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r < 16777201 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if 0 < t {
		goto a
	}
	Fn59216(m, l0, 66324)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn59323(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, j, k, l, e, f, n, o, q, c, r, s, t i
	var w, x i
	_ = n
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11206272
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = 1
	h = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(d)))
	if d < h {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = 0
	*I(p.Add(a, v(u(l0))+16)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == e {
		goto c
	}
	n = Fn60589(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
c:
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
		goto e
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
	w = Fn59267(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = g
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
func Fn59328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, d, n, o, f, q, r, e, s, c i
	g = m.G0
	b = g - 16
	m.G0 = b
	if u(l1+1) < 2 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if j == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	Fn59325(m, l0, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+12))
	if 0 < l {
		c = -1
		goto b
	}
	d = l1
d:
	n = Fn59326(m, l0, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	e = m.T0[r].(func(*base.Module, i) i)(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if u(e+-1) < 4294967294 {
		d = e
		goto d
	}
	c = e
b:
	m.G0 = b + 16
	return c
c:
	c = l1
	goto b
a:
	return 0
}
func Fn59459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, c, d, h i
	if 80 < l1 {
		if 107 < u(l1) {
			if 125 < u(l1) {
				b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
				c = i(*B(p.Add(a, v(u(l0))+1)))
				d = i(*B(p.Add(a, u(l0))))
				if l1 != 126 {
					h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
					return c<<16 | d<<24 | b<<8 | h
				}
				return c<<8 | d<<16 | b
			}
			f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
			g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
			return l1<<16 | f<<8 | g + -7077888
		}
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
		return l1<<8 | e + -20736
	}
	return l1 + -16
}
func Fn59464(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, f, g, l, h, e, j, n, k, o, a i
	c = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if 9 < u((c+-48)&255) {
		goto b
	}
	d = 0
	f = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if u((f+-58)&255) < 246 {
		a = d
		goto a
	}
	g = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if u((g+-58)&255) < 246 {
		a = d
		goto a
	}
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if l != 0 {
		a = d
		goto a
	}
	h = 10
	return (c*h+f)*h + g + -5327
a:
	return a
b:
	e = 0
	j = c + -65
	if 25 < u(j) {
		a = e
		goto a
	}
	n = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	k = n + -65
	if 25 < u(k) {
		a = e
		goto a
	}
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if o != 0 {
		a = e
		goto a
	}
	a = j*26 + k + 1001
	goto a
}
func Fn59503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, j, d, k, g, e, l, n, f, o, q, r, s, t, b i
	if l1 < 1 {
		goto c
	}
	c = l1
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	d = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if u(c) < 2 {
		b = d
		goto a
	}
	g = -1
	if d != g {
		c = c + g
		goto d
	}
	b = d
a:
	return b
c:
	if -1 < l1 {
		goto e
	}
	e = l1 + 1
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	f = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e == 0 {
		b = f
		goto a
	}
	if f != -1 {
		e = e + 1
		goto f
	}
	b = f
	goto a
b:
	return 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = s
	goto a
}
func Fn59648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, c, d, q, e, f, r, s, t, w, x i
	var g, h, y i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn59649(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	c = 0
	d = Fn60027(m, o, c, 24597, c, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d < 0 {
		goto b
	}
	e = d
	f = 0
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[s].(func(*base.Module, i, i))(m, r, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+52))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	g = e + 1
	h = Fn60027(m, x, g, 24597, 0, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if -1 < h {
		e = h
		f = g
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn59798(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, k, l, n, c, o, q, r, s, t i
	var w i
	_ = r
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11294872
	Fn60173(m, 18525888)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if b == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*I(p.Add(a, v(u(l0))+76)) = c
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(18525912), 4)))))
	Fn8040(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn60353(m, l0+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn59869(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
b:
	m.ExcPending = 0
	m.G0 = d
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
func Fn59805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, c, k, l, n, o, q, r i
	var s j
	_ = n
	d = l3
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < f {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if g&1 != 0 {
		goto c
	}
	c = Fn60392(m, 76)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	l = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(l)
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = 11294840
	*I(p.Add(a, v(u(c))+8)) = 11515044
	n = Fn60348(m, c+8, l2, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(d)
	return c
a:
	return 0
c:
	*I(p.Add(a, u(l4))) = 1
	goto a
b:
	return 0
d:
	q = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn60393(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto b
}
func Fn59879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, k, l, n, o, q i
	var r j
	_, _, _ = f, l, o
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = l4
	b = 2
	*H(p.Add(a, v(u(l0))+8)) = h(b)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = l3
	*H(p.Add(a, v(u(l0))+80)) = h(b)
	*I(p.Add(a, v(u(l0))+72)) = l1
	c = 11515044
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, v(u(l0))+76)) = c
	*I(p.Add(a, u(l0))) = 11295976
	d = l0 + 76
	f = Fn59827(m, l2, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		k = i(m.ExcTag)
		r = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		l = Fn60353(m, d)
		a = m.M
		n = m.ExcPending
		if n != 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11295156
			o = Fn60353(m, l0+4)
			a = m.M
			q = m.ExcPending
			if q != 0 {
			} else {
				{
					m.ExcTag = u(k)
					m.ExcVals[0] = v(r)
					m.ExcPending = 1
				}
			}
		}
		return 0
	}
	return l0
}
func Fn59918(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, j, l, n, o, q, r i
	_ = n
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11475872
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if c == 0 {
		goto c
	}
	Fn60395(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if b == 11206224 {
		goto b
	}
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == g {
		goto d
	}
	h = *I(p.Add(a, k[50]))
	m.T0[d].(func(*base.Module, i, i))(m, h, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
b:
	n = Fn60353(m, l0+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn59946(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
d:
	Fn9058(m, b)
	a = m.M
	goto b
e:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, f, g, d, h, c, k, l, n, o, q, r, s i
	var t j
	_, _ = o, r
	e = m.G0
	a = e - 64
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn59917(m, a, f+l1<<3, l0+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 2))))
	if d&17 != 0 {
		c = 0
		goto b
	}
	if d&2 == 0 {
		goto c
	}
	c = a + 6
b:
	k = Fn59933(m, l0, c+l2<<1, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	r = Fn60353(m, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 64
		return k
	}
a:
	return 0
c:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	c = h
	goto b
d:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn60353(m, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn60123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, c, e, f, g, h, j, k, s, d, l, n, o i
	if -1 < l1 {
		b = l1
		goto d
	}
	q = Fn9478(m, l0)
	a = m.M
	b = q
d:
	if -1 < b {
		c = b
		goto e
	}
	r = Fn9478(m, l0)
	a = m.M
	c = r
e:
	if c < 5 {
		goto a
	}
	if 8 < c {
		goto a
	}
	e = l0
	f = c + -1
f:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	h = 255
	j = base.B2i32(u((g+-48)&h) < 10) | base.B2i32(u((g&223+-65)&h) < 26)
	if j != 1 {
		goto g
	}
	if f != 0 {
		e = e + 1
		f = f + -1
		goto f
	}
g:
	if j != 0 {
		k = 1
		goto h
	}
a:
	k = 0
h:
	if k != 0 {
		goto b
	}
	if b != 4 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if 9 < u((s+-48)&255) {
		goto c
	}
	d = 0
i:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+1+d)), 0, 1))))
	n = 255
	o = base.B2i32(u((l+-48)&n) < 10) | base.B2i32(u((l&223+-65)&n) < 26)
	if o != 1 {
		goto j
	}
	if d != 2 {
		d = d + 1
		goto i
	}
j:
	if o != 0 {
		goto b
	}
c:
	return 0
b:
	return 1
}
func Fn60126(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var F, e, a, b, G, q, r, H, f, h, j, s, t, w, x, y i
	var d, k, z, I, g, l, n, A, C, D, E, o i
	if -1 < l1 {
		e = l1
		goto f
	}
	F = Fn9478(m, l0)
	c = m.M
	e = F
f:
	if e < 1 {
		goto a
	}
	a = 0
	b = l0
b:
	G = i(*B(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 1))))
	if G != 45 {
		goto g
	}
	if a == 0 {
		goto a
	}
	q = 0
	r = b - a
	if -1 < r {
		f = r
		goto h
	}
	H = Fn9478(m, a)
	c = m.M
	f = H
h:
	if f < 2 {
		goto c
	}
	if 8 < f {
		goto c
	}
	h = a
	j = f + -1
i:
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))))
	t = 255
	w = base.B2i32(u((s+-48)&t) < 10) | base.B2i32(u((s&223+-65)&t) < 26)
	if w != 1 {
		goto j
	}
	if j != 0 {
		h = h + 1
		j = j + -1
		goto i
	}
j:
	if w != 0 {
		x = 1
		goto k
	}
c:
	x = 0
k:
	if x == 0 {
		o = q
		goto d
	}
	y = b + 1
	if y-l0 < e {
		a = 0
		b = y
		goto b
	}
	o = q
d:
	return o
a:
	return 0
l:
	z = k - d
	if -1 < z {
		g = z
		goto m
	}
	I = Fn9478(m, d)
	c = m.M
	g = I
m:
	if g < 2 {
		goto e
	}
	if 8 < g {
		goto e
	}
	l = d
	n = g + -1
n:
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))))
	C = 255
	D = base.B2i32(u((A+-48)&C) < 10) | base.B2i32(u((A&223+-65)&C) < 26)
	if D != 1 {
		goto o
	}
	if n != 0 {
		l = l + 1
		n = n + -1
		goto n
	}
o:
	if D != 0 {
		E = 1
		goto p
	}
e:
	E = 0
p:
	o = E
	goto d
g:
	if a != 0 {
		goto q
	}
	d = b
r:
	k = b + 1
	if k-l0 < e {
		a = d
		b = k
		goto b
	}
	goto l
q:
	d = a
	goto r
}
func Fn60127(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var F, e, a, b, G, q, r, H, f, h, j, s, t, w, x, y i
	var d, k, z, I, g, l, n, A, C, D, E, o i
	if -1 < l1 {
		e = l1
		goto f
	}
	F = Fn9478(m, l0)
	c = m.M
	e = F
f:
	if e < 1 {
		goto a
	}
	a = 0
	b = l0
b:
	G = i(*B(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 1))))
	if G != 45 {
		goto g
	}
	if a == 0 {
		goto a
	}
	q = 0
	r = b - a
	if -1 < r {
		f = r
		goto h
	}
	H = Fn9478(m, a)
	c = m.M
	f = H
h:
	if f < 1 {
		goto c
	}
	if 8 < f {
		goto c
	}
	h = a
	j = f + -1
i:
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))))
	t = 255
	w = base.B2i32(u((s+-48)&t) < 10) | base.B2i32(u((s&223+-65)&t) < 26)
	if w != 1 {
		goto j
	}
	if j != 0 {
		h = h + 1
		j = j + -1
		goto i
	}
j:
	if w != 0 {
		x = 1
		goto k
	}
c:
	x = 0
k:
	if x == 0 {
		o = q
		goto d
	}
	y = b + 1
	if y-l0 < e {
		a = 0
		b = y
		goto b
	}
	o = q
d:
	return o
a:
	return 0
l:
	z = k - d
	if -1 < z {
		g = z
		goto m
	}
	I = Fn9478(m, d)
	c = m.M
	g = I
m:
	if g < 1 {
		goto e
	}
	if 8 < g {
		goto e
	}
	l = d
	n = g + -1
n:
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))))
	C = 255
	D = base.B2i32(u((A+-48)&C) < 10) | base.B2i32(u((A&223+-65)&C) < 26)
	if D != 1 {
		goto o
	}
	if n != 0 {
		l = l + 1
		n = n + -1
		goto n
	}
o:
	if D != 0 {
		E = 1
		goto p
	}
e:
	E = 0
p:
	o = E
	goto d
g:
	if a != 0 {
		goto q
	}
	d = b
r:
	k = b + 1
	if k-l0 < e {
		a = d
		b = k
		goto b
	}
	goto l
q:
	d = a
	goto r
}
func Fn60128(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var F, e, a, b, G, q, r, H, f, h, j, s, t, w, x, y i
	var d, k, z, I, g, l, n, A, C, D, E, o i
	if -1 < l1 {
		e = l1
		goto f
	}
	F = Fn9478(m, l0)
	c = m.M
	e = F
f:
	if e < 1 {
		goto a
	}
	a = 0
	b = l0
b:
	G = i(*B(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 1))))
	if G != 45 {
		goto g
	}
	if a == 0 {
		goto a
	}
	q = 0
	r = b - a
	if -1 < r {
		f = r
		goto h
	}
	H = Fn9478(m, a)
	c = m.M
	f = H
h:
	if f < 3 {
		goto c
	}
	if 8 < f {
		goto c
	}
	h = a
	j = f + -1
i:
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))))
	t = 255
	w = base.B2i32(u((s+-48)&t) < 10) | base.B2i32(u((s&223+-65)&t) < 26)
	if w != 1 {
		goto j
	}
	if j != 0 {
		h = h + 1
		j = j + -1
		goto i
	}
j:
	if w != 0 {
		x = 1
		goto k
	}
c:
	x = 0
k:
	if x == 0 {
		o = q
		goto d
	}
	y = b + 1
	if y-l0 < e {
		a = 0
		b = y
		goto b
	}
	o = q
d:
	return o
a:
	return 0
l:
	z = k - d
	if -1 < z {
		g = z
		goto m
	}
	I = Fn9478(m, d)
	c = m.M
	g = I
m:
	if g < 3 {
		goto e
	}
	if 8 < g {
		goto e
	}
	l = d
	n = g + -1
n:
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))))
	C = 255
	D = base.B2i32(u((A+-48)&C) < 10) | base.B2i32(u((A&223+-65)&C) < 26)
	if D != 1 {
		goto o
	}
	if n != 0 {
		l = l + 1
		n = n + -1
		goto n
	}
o:
	if D != 0 {
		E = 1
		goto p
	}
e:
	E = 0
p:
	o = E
	goto d
g:
	if a != 0 {
		goto q
	}
	d = b
r:
	k = b + 1
	if k-l0 < e {
		a = d
		b = k
		goto b
	}
	goto l
q:
	d = a
	goto r
}
func Fn60130(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var F, e, a, b, G, q, r, H, f, h, j, s, t, w, x, y i
	var d, k, z, I, g, l, n, A, C, D, E, o i
	if -1 < l1 {
		e = l1
		goto f
	}
	F = Fn9478(m, l0)
	c = m.M
	e = F
f:
	if e < 1 {
		goto a
	}
	a = 0
	b = l0
b:
	G = i(*B(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 1))))
	if G != 45 {
		goto g
	}
	if a == 0 {
		goto a
	}
	q = 0
	r = b - a
	if -1 < r {
		f = r
		goto h
	}
	H = Fn9478(m, a)
	c = m.M
	f = H
h:
	if f < 3 {
		goto c
	}
	if 8 < f {
		goto c
	}
	h = a
	j = f + -1
i:
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))))
	t = 255
	w = base.B2i32(u((s+-48)&t) < 10) | base.B2i32(u((s&223+-65)&t) < 26)
	if w != 1 {
		goto j
	}
	if j != 0 {
		h = h + 1
		j = j + -1
		goto i
	}
j:
	if w != 0 {
		x = 1
		goto k
	}
c:
	x = 0
k:
	if x == 0 {
		o = q
		goto d
	}
	y = b + 1
	if y-l0 < e {
		a = 0
		b = y
		goto b
	}
	o = q
d:
	return o
a:
	return 0
l:
	z = k - d
	if -1 < z {
		g = z
		goto m
	}
	I = Fn9478(m, d)
	c = m.M
	g = I
m:
	if g < 3 {
		goto e
	}
	if 8 < g {
		goto e
	}
	l = d
	n = g + -1
n:
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))))
	C = 255
	D = base.B2i32(u((A+-48)&C) < 10) | base.B2i32(u((A&223+-65)&C) < 26)
	if D != 1 {
		goto o
	}
	if n != 0 {
		l = l + 1
		n = n + -1
		goto n
	}
o:
	if D != 0 {
		E = 1
		goto p
	}
e:
	E = 0
p:
	o = E
	goto d
g:
	if a != 0 {
		goto q
	}
	d = b
r:
	k = b + 1
	if k-l0 < e {
		a = d
		b = k
		goto b
	}
	goto l
q:
	d = a
	goto r
}
func Fn60243(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, c, j, d, l, n, e, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if f|g != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 1114112
	*I(p.Add(a, v(u(l0))+16)) = 1
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
		goto d
	}
	if c == 11206224 {
		goto a
	}
	j = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == j {
		goto e
	}
	l = *I(p.Add(a, k[50]))
	m.T0[d].(func(*base.Module, i, i))(m, l, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	*J(p.Add(a, v(u(l0))+36)) = 0
d:
	e = *I(p.Add(a, v(u(l0))+44))
	if e == 0 {
		goto f
	}
	Fn60623(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
f:
	q = 0
	*B(p.Add(a, v(u(l0))+20)) = b(q)
c:
	return l0
e:
	Fn9058(m, c)
	a = m.M
	goto a
b:
	return 0
}
func Fn60322(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var f, a, c, e, g, l, h, n, j, o, k i
	f = l1
	a = 0
c:
	c = f
a:
	e = i(*B(p.Add(d, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e == 32 {
		goto d
	}
	if e != 0 {
		goto b
	}
	g = 0
	if a == g {
		h = g
		goto e
	}
	l = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0+a+-1)), 0, 1))))
	h = a - base.B2i32(l == 32)
e:
	n = 0
	*B(p.Add(d, base.MemoryEA(m, v(u(l0+h)), 0, 1))) = b(n)
	return 1
b:
	if a != 127 {
		goto f
	}
	return 0
d:
	j = c + 1
	if a == 0 {
		c = j
		goto a
	}
	o = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0+-1+a)), 0, 1))))
	if o == 32 {
		c = j
		goto a
	}
	goto b
f:
	k = 1
	*B(p.Add(d, base.MemoryEA(m, v(u(l0+a)), 0, 1))) = b(e)
	f = c + k
	a = a + k
	goto c
}
func Fn60389(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, s, g, c, h, t, j, d, w, k, f, l, x, n, o, e i
	var q, r i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a != 0 {
		s = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
		g = i(*H(p.Add(b, v(u(a))+4)))
		if g&2 != 0 {
			c = a + 6
		} else {
			c = s
		}
		if c != 0 {
			h = 0
			t = *I(p.Add(b, v(u(a))+8))
			j = base.I32_extend16_s(g)
			if j < h {
				d = t
			} else {
				d = j >> 5
			}
			w = base.I32_div_s(d+-32, i(32))
			if d < 1 {
				e = h
			} else {
				k = 1
				f = c
				l = 0
				for {
					x = i(*H(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 2))))
					n = l*37 + x
					o = f + (w<<(uint(k)%32) + 2)
					if u(o) < u(c+d<<(uint(k)%32)) {
						f = o
						l = n
						continue
					}
					break
					break
				}
				e = n
			}
		} else {
			e = 0
		}
		q = 1
		if u(q) < u(e) {
			r = e
		} else {
			r = q
		}
		return r
	}
	return 0
}
func Fn60511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, c, l, d, o, q, e, f, n, g, h i
	if l2 < 1 {
		goto a
	}
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = l2
	c = j
b:
	l = c + b
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+l&-2)), 0, 2))))
	if k <= d {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+4))
	e = o + d
d:
	f = i(u(l) >> 1)
	n = Fn9471(m, l3, e)
	a = m.M
	if 0 <= n {
		goto e
	}
	g = f
	h = c
f:
	if h < g {
		b = g
		c = h
		goto b
	}
a:
	return -1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = e
	return f
c:
	q = *I(p.Add(a, v(u(l0))+12))
	e = q + d + (j - k)
	goto d
e:
	if n == 0 {
		goto g
	}
	g = b
	h = f + 1
	goto f
}
func Fn60650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, h, j, k, l, c, e, d, f, n, g, o i
	if l2 < 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < l2 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b < h {
		c = b
		goto b
	}
	j = Fn60648(m, l0, b+1, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	c = l
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c <= l2 {
		goto d
	}
	d = c<<2 + e + -4
	f = c
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = n
	g = f + -1
	if u(l2) < u(g) {
		d = d + -4
		f = g
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+l2<<2)), 0, 4))) = l1
	o = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o + 1
a:
	return
c:
	return
}
func Fn60658(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var c, h, k, l, n, b, e, d, f, g i
	var o j
	if l2 < 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c < l2 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c < h {
		b = c
		goto b
	}
	k = Fn60656(m, l0, c+1, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	b = n
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b <= l2 {
		goto d
	}
	d = b<<3 + e + -8
	f = b
e:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = o
	g = f + -1
	if u(l2) < u(g) {
		d = d + -8
		f = g
		goto e
	}
d:
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e+l2<<3)), 0, 8))) = l1
a:
	return
c:
	return
}
func Fn60728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, l, n, f, o, q, g, r, s, h, k, t, e, w, x i
	var c i
	var y j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if d == 0 {
		goto b
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 2136, 8)))
	*J(p.Add(a, v(u(d))+2136)) = y + 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+56))
	if l1 != n {
		goto c
	}
	f = Fn14727(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if f != 0 {
		c = f
		goto a
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	g = Fn60815(m, q, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if g != 0 {
		c = g
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4)))
	h = s + 1
	*I(p.Add(a, v(u(l0))+480)) = h
	k = 0
	t = *I(p.Add(a, v(u(l0))+472))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	if u(h*10) <= u(w) {
		c = k
		goto a
	}
	x = *I(p.Add(a, v(u(e))+120))
	*I(p.Add(a, v(u(e))+120)) = x + 1
	c = k
a:
	return c
d:
	return 0
}
func Fn60967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	b := m.M
	var k, a, c, e, f, g, j, l, n, o i
	var q d
	k = m.G0
	a = k - 352
	m.G0 = a
	if l4 != -1 {
		q = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 8, 8)))
		c = base.I32_reinterpret_f32(base.F32_demote_f64(q))
	} else {
		c = 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 2))) = h(e)
	f = 24
	g = 65280
	j = 8
	*I(p.Add(b, u(a))) = c<<(uint(f)%32) | c&g<<(uint(j)%32) | (i(u(c)>>(uint(j)%32))&g | i(u(c)>>(uint(f)%32)))
	if e == 0 {
	} else {
		l = *I(p.Add(b, u(l3)))
		base.MemoryCopy(m, a|6, l, e)
	}
	n = Fn61062(m, l0, l1, l2, a, l4)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	m.G0 = a + 352
	return n
}
func Fn61132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, l, n, j, o, q, A, e, c, r, s, k, t, B, C i
	var D, f, w, E, x, F, g, y, G, z, I i
	d = l1
	b = l2
	for {
		l = d + 2
		n = d << 1
		j = l0 + n
		o = i(*T(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
		if o < 0 {
			*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))) = h(o)
			g = l
		} else {
			q = 2
			*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))) = h(q)
			A = i(*H(p.Add(a, u(b))))
			e = l
			c = b + A<<1
			for {
				r = e + 2
				s = e << 1
				k = l0 + s
				t = i(*T(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
				if t < 0 {
					*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(t)
					f = r
				} else {
					B = 2
					*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(B)
					C = i(*H(p.Add(a, u(c))))
					D = Fn61132(m, l0, r, c+C<<1)
					a = m.M
					f = D
				}
				w = i(*T(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
				if w < 0 {
					break
				}
				E = f + (e ^ -1)
				*H(p.Add(a, base.MemoryEA(m, v(u(l0+q+s)), 0, 2))) = h(E)
				x = c + 2
				F = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
				e = f
				c = x + F<<1
				continue
				break
			}
			*H(p.Add(a, base.MemoryEA(m, v(u(k+2)), 0, 2))) = h(w)
			g = f
		}
		y = i(*T(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
		if y < 0 {
			break
		}
		G = g + (d ^ -1)
		*H(p.Add(a, base.MemoryEA(m, v(u(l0+2+n)), 0, 2))) = h(G)
		z = b + 2
		I = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
		d = g
		b = z + I<<1
		continue
		break
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(j+2)), 0, 2))) = h(y)
	return g
}
func Fn61349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, n, o, q, e, c, f, r, s, g, t, w, h, x, y i
	var z, b i
	var A j
	d = 137
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if l != 1 {
		b = d
		goto a
	}
	n = i(*B(p.Add(a, k[51])))
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 1))))
	if q != 1 {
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
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2096, 8)))
	*J(p.Add(a, v(u(c))+2096)) = A + 1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	g = m.T0[s].(func(*base.Module, i, i) i)(m, f, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if g != 0 {
		b = g
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+512))
	h = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	y = Fn61661(m, w, h, l1, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	b = y
a:
	return b
c:
	return 0
}
func Fn61363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, l, n, o, q, e, c, f, r, s, g, t, w, h, x, y i
	var z, b i
	var A j
	d = 137
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if l != 1 {
		b = d
		goto a
	}
	n = i(*B(p.Add(a, k[51])))
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 1))))
	if q != 1 {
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
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2080, 8)))
	*J(p.Add(a, v(u(c))+2080)) = A + 1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	g = m.T0[s].(func(*base.Module, i, i, i) i)(m, f, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if g != 0 {
		b = g
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+512))
	h = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	y = Fn61661(m, w, h, l1, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	b = y
a:
	return b
c:
	return 0
}
func Fn61648(m *base.Module) {
	a := m.M
	var b, s, t, o, e, v, w, f, x, y, z, A, B, C, c, D i
	var E, F, q, g, G, H, h, J, K, L, N, O, P, d, Q, R i
	var S, r, j, T, V, l, W, X, Y, Z, aa, ab, n i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v, w, x, y, A, G, H, J, K, N, T, V, W, X, Z
	b = 18659456
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18666880, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18666888, 4)))
	if o == s {
	} else {
		Fn9058(m, o)
		a = m.M
		e = 1
		base.AtomicStore32_8(m, b, i(192), e)
		v = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
		w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
		f = 4160 * t
		x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(f)))
		y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(f)))
		z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
		if z != 0 {
		} else {
			A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		B = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(f)))
		if u(f) <= u(B) {
		} else {
			C = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(C))
		}
	}
	c = 18659712
	D = 0
	E = *I(p.Add(a, k[52]))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4)))
	q = *I(p.Add(a, k[53]))
	if q == D {
	} else {
		Fn9058(m, q)
		a = m.M
		g = 1
		base.AtomicStore32_8(m, c, i(192), g)
		G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(200), 4))), base.Ui32(g)))
		H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), base.Ui32(g)))
		h = F * E
		J = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(208), 4))), base.Ui32(h)))
		K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), base.Ui32(h)))
		L = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(g)))
		if L != 0 {
		} else {
			N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(i(1))))
		}
		O = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), base.Ui32(h)))
		if u(h) <= u(O) {
		} else {
			P = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), u(P))
		}
	}
	d = 18659968
	Q = 0
	R = *I(p.Add(a, k[52]))
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4)))
	r = *I(p.Add(a, k[54]))
	if r == Q {
	} else {
		Fn9058(m, r)
		a = m.M
		j = 1
		base.AtomicStore32_8(m, d, i(192), j)
		T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(200), 4))), base.Ui32(j)))
		V = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(212), 4))), base.Ui32(j)))
		l = S * R
		W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(208), 4))), base.Ui32(l)))
		X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(220), 4))), base.Ui32(l)))
		Y = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(j)))
		if Y != 0 {
		} else {
			Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(i(1))))
		}
		aa = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), base.Ui32(l)))
		if u(l) <= u(aa) {
		} else {
			ab = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), u(ab))
		}
	}
	n = 0
	*I(p.Add(a, k[53])) = n
	*I(p.Add(a, k[55])) = n
	*I(p.Add(a, k[54])) = n
	*I(p.Add(a, k[52])) = n
	return
}
func Fn61730(m *base.Module) {
	var h u
	a := m.M
	var k, e, N, n, O, P, o, b, Q, R, f, q, S, r, g, c i
	var d, s, t, w, x, y, z, A, C, D, E, F, G i
	var H, T, V, W, X, K, Y, L, l j
	_ = N
	k = 0
	for {
		h++
		if h&2047 == 0 {
			base.SpinRelax()
		}
		e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k<<2, i(18542488), 4)))))
		if e == 0 {
		} else {
			N = 68
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
			O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
			P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
			o = O + P*768
			if u(o) <= u(n) {
			} else {
				b = n
				for {
					h++
					if h&2047 == 0 {
						base.SpinRelax()
					}
					Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+436, i(0), 4)))))
					if Q&3 != 2 {
					} else {
						R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
						if R != 1 {
						} else {
							f = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
							if f == 0 {
							} else {
								q = 0
								S = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
								r = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
								if r == q {
								} else {
									g = q
									for {
										c = f + g
										H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
										if H == 0 {
										} else {
											d = S + g
											T = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
											*J(p.Add(a, u(d))) = T + H
											s = 8
											t = d + s
											V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
											w = c + s
											W = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
											*J(p.Add(a, u(t))) = V + W
											x = 16
											y = d + x
											X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
											z = c + x
											K = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
											if v(X) <= v(K) {
											} else {
												*J(p.Add(a, u(y))) = K
											}
											A = 24
											C = d + A
											Y = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
											D = c + A
											L = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
											if v(L) <= v(Y) {
											} else {
												*J(p.Add(a, u(C))) = L
											}
											l = 0
											*J(p.Add(a, u(c))) = l
											*J(p.Add(a, u(w))) = l
											*J(p.Add(a, u(z))) = -1
											*J(p.Add(a, u(D))) = l
										}
										E = g + 32
										if u(f+E) < u(f+r<<5) {
											g = E
											continue
										}
										break
										break
									}
								}
							}
						}
					}
					F = b + 768
					if u(F) < u(o) {
						b = F
						continue
					}
					break
					break
				}
			}
		}
		G = k + 1
		if G != 128 {
			k = G
			continue
		}
		break
		break
	}
	return
}
func Fn61732(m *base.Module) {
	a := m.M
	var b, s, t, o, e, v, w, f, x, y, z, A, B, C, c, D i
	var E, F, q, g, G, H, h, J, K, L, N, O, P, d, Q, R i
	var S, r, j, T, V, l, W, X, Y, Z, aa, ab, n i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v, w, x, y, A, G, H, J, K, N, T, V, W, X, Z
	b = 18660480
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18690432, 4)))
	o = *I(p.Add(a, k[56]))
	if o == s {
	} else {
		Fn9058(m, o)
		a = m.M
		e = 1
		base.AtomicStore32_8(m, b, i(192), e)
		v = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
		w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
		f = 1456 * t
		x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(f)))
		y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(f)))
		z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
		if z != 0 {
		} else {
			A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		B = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(f)))
		if u(f) <= u(B) {
		} else {
			C = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(C))
		}
	}
	c = 18660736
	D = 0
	E = *I(p.Add(a, k[57]))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18695428, 4)))
	q = *I(p.Add(a, k[58]))
	if q == D {
	} else {
		Fn9058(m, q)
		a = m.M
		g = 1
		base.AtomicStore32_8(m, c, i(192), g)
		G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(200), 4))), base.Ui32(g)))
		H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), base.Ui32(g)))
		h = F * E
		J = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(208), 4))), base.Ui32(h)))
		K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), base.Ui32(h)))
		L = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(g)))
		if L != 0 {
		} else {
			N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(i(1))))
		}
		O = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), base.Ui32(h)))
		if u(h) <= u(O) {
		} else {
			P = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), u(P))
		}
	}
	d = 18660992
	Q = 0
	R = *I(p.Add(a, k[57]))
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4)))
	r = *I(p.Add(a, k[59]))
	if r == Q {
	} else {
		Fn9058(m, r)
		a = m.M
		j = 1
		base.AtomicStore32_8(m, d, i(192), j)
		T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(200), 4))), base.Ui32(j)))
		V = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(212), 4))), base.Ui32(j)))
		l = S * R
		W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(208), 4))), base.Ui32(l)))
		X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(220), 4))), base.Ui32(l)))
		Y = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(j)))
		if Y != 0 {
		} else {
			Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(i(1))))
		}
		aa = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), base.Ui32(l)))
		if u(l) <= u(aa) {
		} else {
			ab = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), u(ab))
		}
	}
	n = 0
	*I(p.Add(a, k[58])) = n
	*I(p.Add(a, k[56])) = n
	*I(p.Add(a, k[59])) = n
	*I(p.Add(a, k[57])) = n
	return
}
func Fn61735(m *base.Module) {
	var o u
	a := m.M
	var c, b, q, f, r, s, g, h, d, j, e, k, l, n i
	_ = q
	c = 0
	for {
		o++
		if o&4095 == 0 {
			base.SpinRelax()
		}
		b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c<<2, i(18574988), 4)))))
		if b == 0 {
		} else {
			q = 68
			f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
			g = r + s*3904
			if u(g) <= u(f) {
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, 0, 18695440, 4)))
				d = f
				for {
					if h == 0 {
					} else {
						j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 3348, 4)))
						e = j
						for {
							*I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4))) = 0
							k = e + 1456
							if u(k) < u(j+h*1456) {
								e = k
								continue
							}
							break
							break
						}
					}
					l = d + 3904
					if u(l) < u(g) {
						d = l
						continue
					}
					break
					break
				}
			}
		}
		n = c + 1
		if n != 256 {
			c = n
			continue
		}
		break
		break
	}
	return
}
func Fn61742(m *base.Module) {
	a := m.M
	var e, d, t, h, w, x, k, c, y, z, f, A, C, l, b, g i
	var n, o, q, r i
	var D, s j
	_ = t
	e = 0
	for {
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18542488), 4)))))
		if d == 0 {
		} else {
			t = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			k = w + x*768
			if u(k) <= u(h) {
			} else {
				c = h
				for {
					y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
					if y&3 != 2 {
					} else {
						z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
						if z != 1 {
						} else {
							f = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
							if f == 0 {
							} else {
								A = 0
								C = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
								l = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
								if l == A {
								} else {
									b = f
									g = C
									for {
										D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
										if D == 0 {
										} else {
											Fn61867(m, g, b)
											a = m.M
											s = 0
											*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = s
											*J(p.Add(a, u(b))) = s
											*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
											base.MemoryFill(m, b+24, i(0), i(192))
										}
										n = 216
										o = b + n
										if u(o) < u(f+l*216) {
											b = o
											g = g + n
											continue
										}
										break
										break
									}
								}
							}
						}
					}
					q = c + 768
					if u(q) < u(k) {
						c = q
						continue
					}
					break
					break
				}
			}
		}
		r = e + 1
		if r != 128 {
			e = r
			continue
		}
		break
		break
	}
	return
}
func Fn61874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, d, e, E, F, G, H, K, L, N, O, P, Q, R, S i
	var T, V, W, X, Y, Z, aa, o, q, c, f, ab, ac, r, s, g i
	var ad, ae, af, ag, t, w, h, ah, ai, aj, ak, x, al, y, am, z i
	var an, A, ao, C, D i
	var k j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, L, O, Q, S, V, X, Z, ad, ae, ah, ai, al, am, an, ao
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	n = l1 + l*36
	if l0 != 0 {
		if l == 0 {
		} else {
			c = l1
			f = l2
			for {
				ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
				if ab != 1 {
				} else {
					ac = 1
					base.AtomicStore32_8(m, f, i(0), ac)
					r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
					s = *I(p.Add(a, v(u(c))+4))
					if u(r) < u(s) {
						g = r
					} else {
						g = s
					}
					if g == 0 {
					} else {
						ad = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g)))
						ae = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(g)))
						af = *I(p.Add(a, v(u(c))+4))
						*I(p.Add(a, v(u(c))+4)) = af - g
						ag = *I(p.Add(a, v(u(c))+8))
						*I(p.Add(a, v(u(c))+8)) = ag - g
					}
					t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					w = *I(p.Add(a, v(u(c))+12))
					if u(t) < u(w) {
						h = t
					} else {
						h = w
					}
					if h == 0 {
					} else {
						ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), base.Ui32(h)))
						ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(16), 4))), base.Ui32(h)))
						aj = *I(p.Add(a, v(u(c))+12))
						*I(p.Add(a, v(u(c))+12)) = aj - h
						ak = *I(p.Add(a, v(u(c))+16))
						*I(p.Add(a, v(u(c))+16)) = ak - h
					}
					x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
					if x == 0 {
					} else {
						al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), base.Ui32(x)))
						*I(p.Add(a, v(u(c))+20)) = 0
					}
					y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
					if y == 0 {
					} else {
						am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4))), base.Ui32(y)))
						*I(p.Add(a, v(u(c))+24)) = 0
					}
					z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
					if z == 0 {
					} else {
						an = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(28), 4))), base.Ui32(z)))
						*I(p.Add(a, v(u(c))+28)) = 0
					}
					A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
					if A == 0 {
					} else {
						ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4))), base.Ui32(A)))
						*I(p.Add(a, v(u(c))+32)) = 0
					}
				}
				C = 36
				D = c + C
				if u(D) < u(n) {
					c = D
					f = f + C
					continue
				}
				break
				break
			}
		}
	} else {
		if l == 0 {
		} else {
			d = l1
			e = l2
			for {
				E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
				if E != 1 {
				} else {
					F = 1
					base.AtomicStore32_8(m, e, i(0), F)
					G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
					H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(G)))
					K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(K)))
					N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
					O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(N)))
					P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
					Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4))), base.Ui32(P)))
					R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
					S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(R)))
					T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
					V = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), base.Ui32(T)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
					X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4))), base.Ui32(W)))
					Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
					Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), base.Ui32(Y)))
				}
				k = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 8))) = k
				aa = 0
				*B(p.Add(a, u(d))) = b(aa)
				*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = k
				*J(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 8))) = k
				*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = k
				o = 36
				q = d + o
				if u(q) < u(n) {
					d = q
					e = e + o
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn61918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	r = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, 112, 15996320, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	m.T0[f].(func(*base.Module, i, i, i, i, i))(m, 15996320, l1+4, d, b+8, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 392, 4)))
	l = *I(p.Add(a, k[60]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	m.T0[n].(func(*base.Module, i, i, i, i, i))(m, 15996320, l1+200, h, b+8, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		q = *I(p.Add(a, v(u(b))+8))
		m.G0 = b + 16
		return q
	}
a:
	return 0
}
func Fn62074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o i
	var q j
	c = m.G0
	b = c - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	q = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, 112, 15996320, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	m.T0[f].(func(*base.Module, i, i, i, i, i))(m, 15996320, l1+4, d, b+8, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 392, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 112, 16005200, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	m.T0[l].(func(*base.Module, i, i, i, i, i))(m, 16005200, l1+200, h, b+8, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *I(p.Add(a, v(u(b))+8))
		m.G0 = b + 16
		return o
	}
a:
	return 0
}
func Fn62183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, l, g, n, o, q, r, e, b, s, t, h, j, k i
	_ = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = l
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	n = Fn62167(m, l0, d<<1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		goto g
	}
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+4))
	e = q
	b = r
e:
	s = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
i:
	t = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto j
	}
	h = l0 + 8
k:
	if b < 0 {
		goto l
	}
	j = b
m:
	k = 4592
	base.MemoryCopy(m, h+j*k, l1, k)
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
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto i
j:
	h = t
	goto k
l:
	j = e
	goto m
}
func Fn63057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, h, a, f, e, j, k, l, n, d i
	g = 0
	h = m.G0
	a = h - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 60, 4))) = 1048576
	*B(p.Add(c, v(u(a))+12)) = b(g)
	*I(p.Add(c, v(u(a))+56)) = l0 + 1784
	base.MemoryFill(m, a+16, i(0), i(40))
	f = i(atomic.LoadUint32(U(p.Add(c, base.AtomicEA(m, l1, i(464), 4)))))
	e = 134
	j = Fn63044(m, l0, l2, a+12)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		d = e
		goto a
	}
	if f&3 != 2 {
		d = e
		goto a
	}
	l = i(atomic.LoadUint32(U(p.Add(c, base.AtomicEA(m, l1, i(464), 4)))))
	if f != l {
		d = e
		goto a
	}
	Fn63045(m, l0, a+12)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = a + 64
	return d
b:
	return 0
}
func Fn63284(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, s, t, w, n, b, e, x, f, g, o, y, z, A, q i
	var h, C, D, r, j, k, E, F, G, H, J, K, L, N, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	*I(p.Add(a, v(u(l0))+224)) = c
	if c == 0 {
		goto a
	}
	d = c
c:
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(s) < u(d) {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	n = w + d*320
	b = n + -320
	if b == t {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if x == 0 {
		goto d
	}
	f = e + 36
	g = n + -296
	o = 128
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if y != 0 {
		goto e
	}
	j = o
	k = g
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 656, 4)))
	G = i(*B(p.Add(a, v(u(f))+12)))
	H = *I(p.Add(a, v(u(f))+8))
	J = Fn63386(m, 0, k, E, e+49, F, G, H)
	a = m.M
	if J == 0 {
		goto f
	}
d:
	Fn63280(m, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	L = *I(p.Add(a, v(u(l0))+224))
	*I(p.Add(a, v(u(l0))+228)) = L + 1
	return 0
a:
	return 137
f:
	N = *I(p.Add(a, v(u(l0))+224))
	l = N + 1
	*I(p.Add(a, v(u(l0))+224)) = l
	if l != 0 {
		d = l
		goto c
	}
	goto a
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	A = Fn27273(m)
	a = m.M
	q = *I(p.Add(a, v(u(b))+156))
	if u(A+-1) < u(z) {
		goto h
	}
	h = g
i:
	if q == 0 {
		j = o
		k = h
		goto b
	}
	C = *I(p.Add(a, v(u(b))+164))
	D = Fn27273(m)
	a = m.M
	if u(D+-1) < u(C) {
		goto j
	}
	r = 128
k:
	j = r
	k = h
	goto b
h:
	h = q
	goto i
j:
	r = 136
	goto k
g:
	return 0
}
func Fn63477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, k, e, l, b, c, n, f, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4)))
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 360, 4)))
	if h == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 364, 4)))
	if j == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = Fn9012(m, 12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = d
	*I(p.Add(a, u(e))) = 10212808
	*I(p.Add(a, v(u(e))+4)) = k
	b = *I(p.Add(a, u(l2)))
	c = Fn9012(m, 12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(c))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = c
	*I(p.Add(a, u(b))) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = o + 1
a:
	return 0
b:
	return 0
}
func Fn63848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var e, k, c, g, b, h, l, n, o, q, r, d, j, s, t, w i
	var f i
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+4)) = e
	g = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(h) {
		goto c
	}
	*I(p.Add(a, u(l0))) = b + 1
	l = i(*B(p.Add(a, u(b))))
	d = l
a:
	if d == -1 {
		f = g
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	if u(l5) < u(d-l4+j) {
		f = g
		goto b
	}
	s = Fn28777(m, 16044116, l1, l2, l6, j, d, l7, c+12, c+8, c+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = s
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = w + d
	f = 0
b:
	m.G0 = c + 16
	return f
c:
	switch h + -251 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	*I(p.Add(a, u(l0))) = b + 9
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
	d = r
	goto a
g:
	*I(p.Add(a, u(l0))) = b + 4
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	d = o | q<<16
	goto a
f:
	*I(p.Add(a, u(l0))) = b + 3
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	d = n
	goto a
e:
	*I(p.Add(a, u(l0))) = b + 1
	d = -1
	goto a
d:
	return 0
}
func Fn64029(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, s, t, w, n, b, e, x, f, g, o, y, z, A, q i
	var h, C, D, r, j, k, E, F, G, H, J, K, L, N, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	*I(p.Add(a, v(u(l0))+224)) = c
	if c == 0 {
		goto a
	}
	d = c
c:
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(s) < u(d) {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	n = w + d*320
	b = n + -320
	if b == t {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if x == 0 {
		goto d
	}
	f = e + 36
	g = n + -296
	o = 128
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if y != 0 {
		goto e
	}
	j = o
	k = g
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 656, 4)))
	G = i(*B(p.Add(a, v(u(f))+12)))
	H = *I(p.Add(a, v(u(f))+8))
	J = Fn63386(m, 0, k, E, e+49, F, G, H)
	a = m.M
	if J == 0 {
		goto f
	}
d:
	Fn64025(m, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	L = *I(p.Add(a, v(u(l0))+224))
	*I(p.Add(a, v(u(l0))+228)) = L + 1
	return 0
a:
	return 137
f:
	N = *I(p.Add(a, v(u(l0))+224))
	l = N + 1
	*I(p.Add(a, v(u(l0))+224)) = l
	if l != 0 {
		d = l
		goto c
	}
	goto a
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	A = Fn27273(m)
	a = m.M
	q = *I(p.Add(a, v(u(b))+156))
	if u(A+-1) < u(z) {
		goto h
	}
	h = g
i:
	if q == 0 {
		j = o
		k = h
		goto b
	}
	C = *I(p.Add(a, v(u(b))+164))
	D = Fn27273(m)
	a = m.M
	if u(D+-1) < u(C) {
		goto j
	}
	r = 128
k:
	j = r
	k = h
	goto b
h:
	h = q
	goto i
j:
	r = 136
	goto k
g:
	return 0
}
func Fn64334(m *base.Module) int64 {
	var r u
	a := m.M
	var f, s, g, t, w, x, y, z, A, C, D, h, b, E, j, c i
	var l, d, F, G, H, n, o, q, J, K, e i
	_, _, _, _ = w, x, G, H
	f = 17905996
	s = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if s&15 != 0 {
		goto c
	}
	g = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if t == g {
		goto d
	}
c:
	w = Fn9547(m, f, 0)
	a = m.M
d:
	x = Fn9559(m, 17820816, 0)
	a = m.M
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	C = *I(p.Add(a, k[61]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	h = 17820816
e:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	j = 0
	c = b & 2147483647
	if c == 1 {
		goto f
	}
	l = b + -1
g:
	if c == 2147483647 {
		goto h
	}
	d = l
i:
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != F {
		goto e
	}
	if d != 0 {
		goto a
	}
	if E != 0 {
		goto j
	}
	if -1 < b {
		goto a
	}
j:
	G = Fn9368(m, h, c)
	a = m.M
a:
	H = Fn9550(m, 17905996)
	a = m.M
	n = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18574916), 4)))))
	if o == n {
		e = y
		goto b
	}
	q = o << 8
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
	if J == 256 {
		e = q
		goto b
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
	e = q + K + -256
b:
	return base.I64_extend_i32_u(e * (A + D))
f:
	l = j
	goto g
h:
	d = j
	goto i
}
func Fn64455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, a, f, g, d, c, e, n, o, h, q, j, k i
	l = m.G0
	a = l - 32
	m.G0 = a
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 1, 1))))
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if u(f) < u(g) {
		goto b
	}
	d = g
c:
	if d == 0 {
		goto d
	}
	c = 0
	e = l2 + 20
e:
	Fn64450(m, a+20, l0, c, l2)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn64450(m, a+8, l1, c, l2)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = Fn64456(m, e, a+20, a+8)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		k = h
		goto f
	}
	j = c + 1
	if d != j {
		c = j
		e = e + 24
		goto e
	}
d:
	k = 0
f:
	m.G0 = a + 32
	return k
b:
	d = f
	goto c
a:
	return 0
}
func Fn64627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d, j, k, l, n, o, q, r, s, t i
	var w i
	_, _, _, _ = k, n, r, t
	e = m.G0
	b = e - 16
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		goto c
	}
b:
	Fn16061(m, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return 0
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = l0 + 4
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if h&15 != 0 {
		goto f
	}
	d = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if j == d {
		goto g
	}
f:
	k = Fn9547(m, c, 0)
	a = m.M
g:
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	*I(p.Add(a, u(b))) = l2
	n = Fn9386(m, l, 1561181, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = Fn9376(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9550(m, c)
	a = m.M
	goto d
e:
	return 0
}
func Fn64789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, c, n, d, f, o, q, r, s, t, w, l, g i
	var e, x j
	_ = q
	h = m.G0
	k = 1
	if l1 == 0 {
		g = k
		goto b
	}
	c = Fn9012(m, 876)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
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
	if l0 != 0 {
		goto d
	}
	l = c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	g = base.B2i32(l0 == 0)
b:
	return g
a:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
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
	m.G0 = h
	q = Fn9042(m, i(x))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn52473(m, 23421)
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
	g = k
	goto b
f:
	return 0
d:
	l = l0
	goto e
}
func Fn64983(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var A, c, C, g, D, e, o, f, q, E, k, r, l, F, G, J i
	var K, L, s i
	var d, t, w, x, n, y, z j
	A = m.G0
	c = A - 32
	m.G0 = c
	if l0 == 0 {
		s = 1
		goto a
	}
	C = m.G0
	g = C - 16
	m.G0 = g
	if -1 < l1 {
		d = l1
		e = c
		goto b
	}
	D = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(D)
	d = 0 - l1
	e = c + 1
b:
	o = Fn65655(m, g+15, d)
	a = m.M
	f = e + o
	if o&1 != 0 {
		goto c
	}
	k = f
	x = d
d:
	if u(k) <= u(e) {
		goto e
	}
	r = k
	n = x
f:
	l = r + -2
	y = 100
	z = base.I64_div_u_s(n, y)
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(n-z*y)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(F)
	if u(e) < u(l) {
		r = l
		n = z
		goto f
	}
e:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(G)
	m.G0 = g + 16
	J = Fn64982(m, l0, c, f-c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = L + 1
	s = J
a:
	m.G0 = c + 32
	return s
c:
	q = f + -1
	t = 10
	w = base.I64_div_u_s(d, t)
	E = base.I32_wrap_i64(d-w*t) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(E)
	k = q
	x = w
	goto d
g:
	return 0
}
func Fn65530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, n, b, e, o, f, g, j, c, k, q, l i
	if u(l2) < 2 {
		goto a
	}
	d = l1 + l2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	b = l1
b:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o+f<<2)), 0, 4)))
	if g != 0 {
		goto c
	}
	c = f<<8 | e
d:
	k = 8
	q = c<<(uint(k)%32) | i(u(c&65280)>>(uint(k)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(q)
	l = b + 2
	if u(d) <= u(l) {
		goto a
	}
	if u(b+4) <= u(d) {
		b = l
		goto b
	}
a:
	return l2
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g+e*12)), 0, 4)))
	if 65535 < u(j) {
		goto a
	}
	c = j
	goto d
}
func Fn65531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, n, b, e, o, f, g, j, c, k, q, l i
	if u(l2) < 2 {
		goto a
	}
	d = l1 + l2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	b = l1
b:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o+f<<2)), 0, 4)))
	if g != 0 {
		goto c
	}
	c = f<<8 | e
d:
	k = 8
	q = c<<(uint(k)%32) | i(u(c&65280)>>(uint(k)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(q)
	l = b + 2
	if u(d) <= u(l) {
		goto a
	}
	if u(b+4) <= u(d) {
		b = l
		goto b
	}
a:
	return l2
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g+e*12)), 4, 4)))
	if 65535 < u(j) {
		goto a
	}
	c = j
	goto d
}
func Fn65592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, e, l, d, f, n, g, h, j i
	if u(l0) < 128 {
		g = l0
		h = 1
		goto a
	}
	if u(l0) < 2048 {
		d = l0
		f = 2
		goto b
	}
	if u(l0) < 65536 {
		c = l0
		e = 3
		goto c
	}
	if 2097151 < u(l0) {
		j = 0
		goto d
	}
	k = l0&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(k)
	c = i(u(l0)>>6) | 65536
	e = 4
c:
	l = c&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(l)
	d = i(u(c)>>6) | 2048
	f = e
b:
	n = d&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(n)
	g = i(u(d)>>6) | 192
	h = f
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(g)
	j = h
d:
	return j
}
func Fn65624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var j, k, l, n, d, a, e, f, g, o, q, h i
	j = *I(p.Add(c, base.MemoryEA(m, v(u(l5)), 12, 4)))
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if (j|k)&8192 == 0 {
		goto b
	}
	l = Fn65625(m, l0, l1, l2, l3, l4, l5, l6)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	return l
b:
	if u(l4) < u(l1) {
		goto d
	}
	d = l1
e:
	if d == 0 {
		goto a
	}
	a = 0
f:
	e = l0 + a
	f = l3 + a
	g = i(*S(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))))
	if -1 < g {
		goto g
	}
	o = Fn65625(m, e, l1-a, l2, f, l4-a, l5, l6)
	c = m.M
	q = m.ExcPending
	if q == 0 {
		return o + a
	}
c:
	return 0
a:
	*I(p.Add(c, base.MemoryEA(m, v(u(l6)), 0, 4))) = 0
	return d
d:
	d = l4
	goto e
g:
	*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))) = b(g)
	h = a + 1
	if d != h {
		a = h
		goto f
	}
	goto a
	goto a
}
func Fn65684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, d, e, q, r, f, s, t, g, j, w, k, l, n, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = base.I32_div_u_s(c, i(100))
	if 9999 < u(c) {
		d = 0
	} else {
		d = o
	}
	e = 1
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<(uint(e)%32))), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(q)
	r = *I(p.Add(a, u(l0)))
	f = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(f)
	s = base.I32_rem_u_s(r, i(100))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s<<(uint(e)%32))), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+2)) = h(t)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))) = b(f)
	if 99 < u(g) {
		j = 0
	} else {
		j = g
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(j<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+5)) = h(w)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 1))) = b(l)
	if 99 < u(k) {
		n = l
	} else {
		n = k
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(n<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+8)) = h(x)
	return 10
}
func Fn65746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, e, c, f, o, g, q, h, j, r, s, t, w, k, l, d i
	if l0 < 1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = l0
	c = n
c:
	f = 1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 14721360, 4)))
	if g == -1 {
		d = f
		goto a
	}
	*I(p.Add(a, u(l1))) = c + 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 14721360, 4)))
	if h == -1 {
		d = f
		goto a
	}
	j = c + 2
	*I(p.Add(a, u(l1))) = j
	if l2 == 0 {
		k = j
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = h + g<<4
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(s)
	t = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = t + 1
	w = *I(p.Add(a, u(l1)))
	k = w
d:
	l = e + -1
	if l != 0 {
		e = l
		c = k
		goto c
	}
b:
	d = 0
a:
	return d
}
func Fn66016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, n, f, g, a, h, k, d i
	var o, l, q j
	e = 0
	n = m.G0
	f = n - 16
	if l1 == e {
		d = e
		goto a
	}
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	a = base.I32_ctz(g ^ -1)
	if u(l1) <= u(a) {
		d = e
		goto a
	}
	h = a + 1
	k = i(u(g) >> (uint(h) % 32))
	if a != 0 {
		goto b
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	return 1
a:
	return d
b:
	*J(p.Add(c, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	if a == 0 {
		goto c
	}
	base.MemoryCopy(m, f+8, l0+1, a)
c:
	o = *J(p.Add(c, v(u(f))+8))
	l = o << (uint(base.I64_extend_i32_u(i(u(a+8)>>4)-a+7)) % 64)
	if 255 < v(l) {
		d = 0
		goto a
	}
	q = l | base.I64_extend_i32_u(k)
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(q)
	d = h
	goto a
}
func Fn66041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, f, b, k, l, n, o, q, r, s, g, t, w, c i
	var h, x i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = l0 + d>>1
	f = *I(p.Add(a, u(l2)))
	b = *I(p.Add(a, v(u(l1))+4))
	k = Fn66307(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	if d&1 == 0 {
		g = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+f)), 0, 4)))
	g = s
b:
	m.T0[g].(func(*base.Module, i, i, i, i, i))(m, e, k, j+4, b, o-q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	c = w + b
	*I(p.Add(a, v(u(l0))+4)) = c
	h = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c <= x {
		goto c
	}
	*I(p.Add(a, u(h))) = c
c:
	return
a:
	return
}
func Fn66153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, c, j, o, k, d, q, e, b, r, s, t, w, f i
	var x, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	g = n + l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	c = l0 + h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	if j != k {
		l = j
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d&1 == 0 {
		e = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
	e = q
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if e != 0 {
		goto c
	}
	r = Fn9012(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	f = r
e:
	*I(p.Add(a, u(c))) = f
	if b == 0 {
		goto f
	}
	base.MemoryCopy(m, f, k, b)
f:
	x = *I(p.Add(a, u(c)))
	l = x
a:
	return l
c:
	t = Fn66126(m, e, (b+7)&-8)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = t
		goto e
	}
d:
	return 0
}
func Fn66290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var h, a, d, k, l, e, n, o, q, b, t, r, s, f, g i
	_ = t
	h = l2
	a = l1 + 2
	d = 7
b:
	k = -1
	l = i(*S(p.Add(c, base.MemoryEA(m, v(u(a+k)), 0, 1))))
	e = i(j((l&255+k)<<(uint(d)%32)) + j(h))
	if 0 <= l {
		f = e
		g = a
		goto a
	}
	n = d + 7
	if n != 28 {
		h = e
		a = a + 1
		d = n
		goto b
	}
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if u(o) <= 7 {
		goto c
	}
	q = 0
	f = q
	g = q
a:
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(c, u(l0))) = g
	return
c:
	b = e + o<<28 + -268435456
	t = base.B2i32(2147483631 < u(b))
	if 2147483631 < u(b) {
		goto d
	}
	r = b
e:
	if 2147483631 < u(b) {
		goto f
	}
	s = l1 + 5
g:
	f = r
	g = s
	goto a
d:
	r = 0
	goto e
f:
	s = 0
	goto g
}
func Fn66297(m *base.Module, l0 int32, l1 int64, l2 int32) {
	var c, k, l, n, o i
	var d, a, e, f, b, g, h j
	c = l0 << 3
	d = base.I64_extend_i32_u(c)
	if 128 <= u(c) {
		goto b
	}
	f = d
c:
	Fn7959(m, l2, base.I32_wrap_i64(f))
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 128 <= v(l1) {
		goto d
	}
	h = l1
e:
	Fn7959(m, l2, base.I32_wrap_i64(h))
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	a = d
f:
	Fn7959(m, l2, base.I32_wrap_i64(a)|-128)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j(v(a) >> 7)
	if 16383 < v(a) {
		a = e
		goto f
	}
	f = e
	goto c
a:
	return
d:
	b = l1
g:
	Fn7959(m, l2, base.I32_wrap_i64(b)|-128)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = j(v(b) >> 7)
	if 16383 < v(b) {
		b = g
		goto g
	}
	h = g
	goto e
}
func Fn66302(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var l, b, d, e, n, o, q, f, r, s i
	var g, c, h, k j
	_ = r
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto b
	}
	e = l1 << 3
	g = base.I64_extend_i32_u(e | 1)
	if 128 <= u(e) {
		goto c
	}
	k = g
d:
	Fn7959(m, d, base.I32_wrap_i64(k))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l2
	q = *I(p.Add(a, u(l0)))
	f = 8
	r = Fn7953(m, q, b+f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	c = g
e:
	Fn7959(m, d, base.I32_wrap_i64(c)|-128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = j(v(c) >> 7)
	if 16383 < v(c) {
		c = h
		goto e
	}
	k = h
	goto d
a:
	return
}
func Fn66306(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, d, e, l, n, o, q, r i
	var f, c, g, h j
	_ = q
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto b
	}
	e = l1 << 3
	f = base.I64_extend_i32_u(e | 5)
	if 128 <= u(e) {
		goto c
	}
	h = f
d:
	Fn7959(m, d, base.I32_wrap_i64(h))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	o = *I(p.Add(a, u(l0)))
	q = Fn7953(m, o, b+12, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	c = f
e:
	Fn7959(m, d, base.I32_wrap_i64(c)|-128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = j(v(c) >> 7)
	if 16383 < v(c) {
		c = g
		goto e
	}
	h = g
	goto d
a:
	return
}
func Fn66385(m *base.Module, l0 int32) int32 {
	b := m.M
	var k, a, c, l, n, f, d, g, h, j, e i
	k = m.G0
	a = k - 64
	m.G0 = a
	c = Fn9012(m, 36)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 4))) = 3
	*J(p.Add(b, u(c))) = 17179869184
	base.MemoryFill(m, a, i(0), i(52))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = c
	Fn66392(m, a, l0, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *I(p.Add(b, u(a)))
	if f == 0 {
		e = c
		goto b
	}
	d = 4
	g = f
c:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 4)))
	if h == 0 {
		e = g
		goto b
	}
	j = d + 4
	if j != 52 {
		d = j
		g = h
		goto c
	}
	e = 0
b:
	m.G0 = a + 64
	return e
a:
	return 0
}
