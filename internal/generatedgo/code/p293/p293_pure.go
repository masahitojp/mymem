package p293

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p292"
	"sync/atomic"
	p "unsafe"
)

func Fn429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, d, h, j, k, l, n, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		c = b
		goto a
	}
	if l1 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn2573(m, 531860, 163, 30277)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = 0
	Fn2574(m, 20, 786690, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return 0
a:
	return c
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn430(m, j, l1, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto a
	}
b:
	return 0
}
func Fn441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, j, k, b, h, d i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 2 {
		d = e
	} else {
		g = f + -2
		c = *I(p.Add(a, u(l0)))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		b = j<<8 | k
		if u(g) < u(b) {
			d = e
		} else {
			*I(p.Add(a, v(u(l0))+4)) = g - b
			h = c + 2
			*I(p.Add(a, u(l0))) = h + b
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = b
			*I(p.Add(a, u(l1))) = h
			d = 1
		}
	}
	return d
}
func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, h, j, k, l, n, o, q, r, d, e, f, g i
	c = 0
	b = c
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = Fn4483(m, j, l1, k, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 1 {
		g = c
		goto c
	}
	o = *I(p.Add(a, u(l2)))
	q = Fn268(m, l0, l1, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	f = b
e:
	g = base.B2i32(u(f) < 10)
c:
	return g
a:
	return 0
d:
	d = 10
	e = b + 1
	if e != d {
		b = e
		goto b
	}
	f = d
	goto e
}
func Fn536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, j, k, l, n, o, q, b i
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	c = 2
	f = *I(p.Add(a, v(u(l0))+36))
	if f < 769 {
		b = c
		goto a
	}
	g = Fn532(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 616, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4)))
	if j == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, v(u(d))+144))
	l = *I(p.Add(a, v(u(d))+148))
	n = *I(p.Add(a, v(u(l1))+40))
	o = Fn537(m, l0, k, l, l1+44, n, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = o
a:
	return b
b:
	return 0
}
func Fn680(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, g, h, j, a, c, d, k, l i
	e = 0
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 2428, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 2432, 4)))
	h = f - g
	if u(f) < u(h) {
		j = e
	} else {
		j = h
	}
	a = g*44 + l0 + 1028
	c = e
	d = j
	for {
		if d == 0 {
			break
		}
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
		if k != 23 {
			break
		}
		l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
		a = a + 44
		c = l + c
		d = d + -1
		continue
		break
	}
	return c
}
func Fn825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, j, k, b, h, d i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 2 {
		d = e
	} else {
		g = f + -2
		c = *I(p.Add(a, u(l0)))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		b = j<<8 | k
		if u(g) < u(b) {
			d = e
		} else {
			*I(p.Add(a, v(u(l0))+4)) = g - b
			h = c + 2
			*I(p.Add(a, u(l0))) = h + b
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = b
			*I(p.Add(a, u(l1))) = h
			d = 1
		}
	}
	return d
}
func Fn903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, j, k, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 3 {
		e = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		c = g << 16
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = h<<8 | c
		*I(p.Add(a, u(l1))) = d
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		*I(p.Add(a, u(l1))) = d | j
		*I(p.Add(a, u(l0))) = b + 3
		k = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = k + -3
		e = 1
	}
	return e
}
func Fn904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, j, k, b, h, d i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 2 {
		d = e
	} else {
		g = f + -2
		c = *I(p.Add(a, u(l0)))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		b = j<<8 | k
		if u(g) < u(b) {
			d = e
		} else {
			*I(p.Add(a, v(u(l0))+4)) = g - b
			h = c + 2
			*I(p.Add(a, u(l0))) = h + b
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = b
			*I(p.Add(a, u(l1))) = h
			d = 1
		}
	}
	return d
}
func Fn950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, j, k, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 3 {
		e = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		c = g << 16
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = h<<8 | c
		*I(p.Add(a, u(l1))) = d
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		*I(p.Add(a, u(l1))) = d | j
		*I(p.Add(a, u(l0))) = b + 3
		k = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = k + -3
		e = 1
	}
	return e
}
func Fn1002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, j, k, b, h, d i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 2 {
		d = e
	} else {
		g = f + -2
		c = *I(p.Add(a, u(l0)))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		b = j<<8 | k
		if u(g) < u(b) {
			d = e
		} else {
			*I(p.Add(a, v(u(l0))+4)) = g - b
			h = c + 2
			*I(p.Add(a, u(l0))) = h + b
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = b
			*I(p.Add(a, u(l1))) = h
			d = 1
		}
	}
	return d
}
func Fn1005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, j, k, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 3 {
		e = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		c = g << 16
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = h<<8 | c
		*I(p.Add(a, u(l1))) = d
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		*I(p.Add(a, u(l1))) = d | j
		*I(p.Add(a, u(l0))) = b + 3
		k = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = k + -3
		e = 1
	}
	return e
}
func Fn1006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if b == 22 {
		goto b
	}
	if b == 32 {
		goto c
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 523954, 1338, 425833)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
c:
	j = Fn1008(m, l0, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
b:
	g = Fn1007(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, j, k, d, e, l, f, n, o, c i
	switch l0 + -2 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	}
a:
	c = 1
b:
	return c
d:
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = Fn1024(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if 1 < u(f) {
		c = d
		goto b
	}
	if f != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if o != 0 {
		c = d
		goto b
	}
	goto a
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if b == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = *I(p.Add(a, u(b)))
	Fn3737(m, h, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
e:
	return 0
}
func Fn1141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, j, c i
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if e == 0 {
		goto c
	}
	m.T0[e].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	return
b:
	g = i(*B(p.Add(a, u(l1))))
	if g == 5 {
		c = b
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h != 1 {
		c = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = j
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	return
d:
	return
}
func Fn1249(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b i
	if l0 == 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn3734(m, d, 528684, 78)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn3734(m, f, 528684, 79)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+40))
	Fn3734(m, h, 528684, 80)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = 0
		*I(p.Add(a, v(u(l0))+28)) = b
		*I(p.Add(a, v(u(l0))+20)) = b
		*I(p.Add(a, v(u(l0))+40)) = b
		return 1
	}
a:
	return 0
}
func Fn1376(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, d, h, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		f = b
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	c = b
	d = b<<2 + g + -4
b:
	if 1 <= c {
		goto c
	}
	e = 0
d:
	*I(p.Add(a, v(u(l0))+4)) = e
	f = e
a:
	if f != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
e:
	return
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h != 0 {
		e = c
		goto d
	}
	c = c + -1
	d = d + -4
	goto b
}
func Fn1394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, k, e, f, l, g, n, h, d i
	c = 0
	if l1 < c {
		d = c
		goto a
	}
	b = i(u(l1) >> 5)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k <= b {
		d = c
		goto a
	}
	e = l1 & 31
	if e != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	return 1
a:
	return d
b:
	f = 1
	*I(p.Add(a, v(u(l0))+4)) = b + f
	l = *I(p.Add(a, u(l0)))
	g = l + b<<2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = -1
	*I(p.Add(a, u(g))) = n & i(j(h<<(uint(e)%32))^j(h))
	d = f
	goto a
}
func Fn1446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	if l0 != l3 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 530033, 194, 320581)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 3, 524550, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	f = Fn1439(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
		return 1
	}
	j = Fn1436(m, l0, l0, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn1490(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l0 == 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if d&1 == 0 {
		goto d
	}
	Fn3742(m, b, c, 524304, 47)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	Fn3734(m, l0, 524304, 51)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	return
d:
	Fn3736(m, b, c, 524304, 49)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
b:
	return
}
func Fn1671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var f, c, g, h, d, e, a, j, k i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 < f {
		c = l1
	} else {
		c = f
	}
	g = 0
	if g < c {
		h = c
	} else {
		h = g
	}
	d = 2
	e = l2 + l3<<(uint(d)%32)
	a = 0
	for {
		if h<<(uint(d)%32) == a {
			break
		}
		j = *I(p.Add(b, u(l0)))
		k = *I(p.Add(b, base.MemoryEA(m, v(u(j+a)), 0, 4)))
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4))) = k
		e = e + i(1)<<(uint(l4)%32)<<(uint(d)%32)
		a = a + 4
		continue
		break
	}
	return
}
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, c i
	if l0 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch d + -1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		c = 0
	}
d:
	return c
a:
	return 1
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, l1, l2, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	c = h
	goto d
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	m.T0[b].(func(*base.Module, i, i, i))(m, l1, l2, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
e:
	return 0
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, g, s, h, b, t, w, x, y, z, A, c, j, B, k, C i
	var d, l, n, o, e, f, D, E, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if r == 0 {
		g = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = g
		return 1
	}
	Fn1421(m, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	b = Fn1423(m, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	w = *I(p.Add(a, u(l2)))
	x = Fn1391(m, b, w+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = h
		goto b
	}
	z = Fn1948(m, l0, l1, b, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
b:
	if l3 == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if j == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l3))+36)) = j + -1
f:
	return c
a:
	return 0
c:
	goto f
e:
	B = *I(p.Add(a, v(u(l3))+24))
	k = B + -1
	*I(p.Add(a, v(u(l3))+24)) = k
	C = *I(p.Add(a, v(u(l3))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(C+k<<2)), 0, 4)))
	l = *I(p.Add(a, v(u(l3))+32))
	if u(l) <= u(d) {
		goto d
	}
	n = *I(p.Add(a, v(u(l3))+12))
	o = d - l
	*I(p.Add(a, v(u(l3))+12)) = n + o
	e = o
	f = (n + -1) & 15
g:
	if e == 0 {
		goto d
	}
	if f != 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(l3))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = E
	q = 15
i:
	e = e + 1
	f = q
	goto g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = d
	goto c
h:
	q = f + -1
	goto i
}
func Fn1968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, k, c, l, e, n, o, f, q, r, s, b i
	d = 1
	g = Fn2069(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		b = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == 0 {
		b = d
		goto a
	}
	c = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if e == c {
		b = c
		goto a
	}
	n = m.T0[e].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+12))
	q = *I(p.Add(a, v(u(l1))+8))
	r = Fn1938(m, f, q, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = r
a:
	return b
b:
	return 0
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, j, k, l, d, b, e, n, f, c, o, q, r, s i
	g = Fn1388(m, 9417504, l0)
	a = m.M
	if g != 0 {
		goto d
	}
	b = 576
a:
	if b == 0 {
		goto e
	}
	e = 9419272
f:
	if l3 != 0 {
		goto g
	}
	f = 0
h:
	c = Fn2030(m, f, 0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	q = Fn2056(m, c, l0, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	return c
e:
	e = 9419044
	goto f
d:
	h = Fn1388(m, 9417524, l0)
	a = m.M
	if h == 0 {
		b = 577
		goto a
	}
	j = Fn1388(m, 9417544, l0)
	a = m.M
	if j == 0 {
		b = 578
		goto a
	}
	k = Fn1388(m, 9417564, l0)
	a = m.M
	if k == 0 {
		b = 579
		goto a
	}
	l = Fn1388(m, 9417584, l0)
	a = m.M
	if l != 0 {
		goto j
	}
	d = 580
k:
	b = d
	goto a
j:
	d = 0
	goto k
c:
	return 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	f = n
	goto h
b:
	return 0
i:
	Fn2032(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, g, c, h, f, j, k, e i
	b = 0
	d = Fn2020(m, l0, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		e = b
		goto b
	}
	c = Fn3730(m, d, 520677, 1020)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		e = b
		goto b
	}
	f = Fn2020(m, l0, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	Fn3734(m, c, 520677, 1024)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	return e
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	e = f
	goto b
}
func Fn2214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, f, g, h, b, l, n, o, s, w, c, t i
	var q, x, y j
	r = 0
	d = r
	e = r
	for {
		if d == 14 {
			break
		}
		f = 0
		h = f
		l = f
		o = f
		g = h
		b = l
		n = o
		for {
			s = e + b
			if 3 < u(b) {
				break
			}
			if 56 <= u(s) {
				break
			}
			w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e+b)), 0, 1))))
			h = g + 8
			l = b + 1
			o = i(j(w<<(uint(g)%32)) | j(n))
			g = h
			b = l
			n = o
			continue
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+d<<2)), 0, 4))) = n
		d = d + 1
		e = s
		continue
		break
	}
	c = 0
	q = 0
	for {
		if c == 56 {
			break
		}
		x = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))))
		y = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4))))
		c = c + 4
		q = (q + x - y) >> 32
		continue
		break
	}
	Fn2210(m, l0, l0, 9451632)
	a = m.M
	Fn2210(m, l0, l0, 9451760)
	a = m.M
	if base.I32_wrap_i64(q) != 0 {
		t = -1
	} else {
		t = 0
	}
	return t
}
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, k, e, f, g, l, n, h, o, q, r, s, t, j i
	_ = s
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if c == b {
		f = b
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if d != 0 {
		goto c
	}
	e = 0
d:
	f = e
b:
	g = 0
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	h = Fn2263(m, g, l1, l2, n, 1, f, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		j = b
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = Fn3238(m, l0, r, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 1
e:
	return j
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = k
	goto d
a:
	return 0
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, k, f, g, c, l, n, h, o, q, r, s, t, j i
	_ = s
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d == b {
		g = b
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if e != 0 {
		goto c
	}
	f = 0
d:
	g = f
b:
	c = 0
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	h = Fn2263(m, c, l1, l2, n, c, g, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		j = b
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = Fn3238(m, l0, r, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 1
e:
	return j
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	f = k
	goto d
a:
	return 0
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, j, k, l, c i
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	f = Fn2306(m, l0, a+12, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	if l1 == 0 {
		goto c
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	j = *I(p.Add(b, v(u(a))+8))
	k = Fn2191(m, l1, h, j)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = 32
	c = 1
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, j, k, l, c i
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	f = Fn2306(m, l0, a+12, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	if l1 == 0 {
		goto c
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	j = *I(p.Add(b, v(u(a))+8))
	k = Fn2244(m, l1, h, j)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = 56
	c = 1
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn2317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, e, b, h, j, f, k, c i
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = g + l1
	if 2147479552 < u(e) {
		c = d
		goto a
	}
	b = (e + 4095) & 2147479552
	h = *I(p.Add(a, u(l0)))
	if u(b) <= u(h) {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+8))
	f = Fn3733(m, j, b, 528659, 105)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if f == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, v(u(l0))+8)) = f
b:
	c = 1
a:
	return c
c:
	return 0
}
func Fn2579(m *base.Module) int32 {
	d := m.M
	var b, g, h, j, a, c, k, f, e i
	b = Fn2550(m)
	d = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if b != 0 {
		h = *I(p.Add(d, base.MemoryEA(m, v(u(b)), 580, 4)))
		j = *I(p.Add(d, v(u(b))+576))
		a = j
		c = 0
		for {
			if h == a {
				e = c
				break
			}
			k = *I(p.Add(d, base.MemoryEA(m, v(u(b+64+a<<2)), 0, 4)))
			if k != 0 {
				e = c
				break
			}
			if 0 < a {
				f = a + -1
			} else {
				f = 15
			}
			a = f
			c = c + 1
			continue
			break
		}
	} else {
		e = 0
	}
	return e
}
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j, k, l i
	_ = k
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	e = Fn2811(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	Fn4107(m, l2, l1, l3, c, l0+32, b+12, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+12))
	k = Fn2812(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 16
		return 1
	}
a:
	return 0
}
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, d, e, f, b, g, h, j, k, c i
	a = Fn1198(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	Fn2571(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 529988, 97, 37720)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 13, 524299, b, b)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = Fn3105(m, a, l0, l1, l2, l3, l4)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = a
		goto c
	}
	Fn1199(m, a)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
c:
	return c
a:
	return 0
}
func Fn3142(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, e, f, g, d i
	a = -48
b:
	if a == 0 {
		d = -1
		goto c
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[1]))), 0, 4)))
	if c == -1 {
		goto d
	}
	if l1 != c {
		goto a
	}
d:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[2]))), 0, 4)))
	f = Fn9471(m, e, l0)
	b = m.M
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[3]))), 0, 4)))
	d = g
c:
	return d
a:
	a = a + 12
	goto b
}
func Fn3227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, c, d, e, n, o, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if g == 0 {
		goto d
	}
c:
	h = Fn3234(m, l0, l1, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return h
d:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, u(l1)))
	if k != l {
		b = -1
		goto a
	}
	c = -2
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if e == 0 {
		b = c
		goto a
	}
	n = m.T0[e].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = n
a:
	return b
b:
	return 0
}
func Fn3412(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1363(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn1363(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1363(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn1363(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn3734(m, l, 523554, 41)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		base.MemoryFill(m, l0, i(0), i(56))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 3
		b = -1
		*I(p.Add(a, v(u(l0))+32)) = b
		*I(p.Add(a, v(u(l0))+24)) = b
		return
	}
a:
	return
}
func Fn3674(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, j, l, n, c, d, e, o, q, r, s, t, f i
	g = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638192, 1))))
	if h != 0 {
		f = 1
		goto b
	}
	if l0 != 0 {
		goto c
	}
	c = 0
	d = g
	e = 50
d:
	o = Fn3494(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn1580(m, o, c, d, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 1
	*B(p.Add(a, k[4])) = b(t)
	f = r
b:
	return f
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, u(l0)))
	c = n
	d = l
	e = j
	goto d
a:
	return 0
}
func Fn3778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, l, e, f, g, h, n, o, d i
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	l = k & 254
	*B(p.Add(a, v(u(l0))+24)) = b(l)
	e = -1
	f = l3 + i(j(e<<(uint(l3<<3)%32))^j(e))
	if u(f) < u(l2) {
		goto b
	}
	g = l2
c:
	if u(l3+-4) < 4294967293 {
		goto d
	}
	h = g
e:
	*I(p.Add(a, v(u(l0))+16)) = h
	n = Fn3779(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	d = n
a:
	return d
b:
	g = f
	goto c
d:
	h = l2
	goto e
f:
	return 0
}
func Fn3867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, b, h, d, j, k i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 523578, 1518, 207432)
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
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	if l1 == b {
		d = b
		goto c
	}
	h = Fn9478(m, l1)
	a = m.M
	d = h
c:
	j = Fn3868(m, l0, l1, 6, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn3910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, k, l, n, o, q, c i
	d = 0
	e = Fn3499(m, l1, 18)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = Fn3936(m, l1, h, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	Fn3930(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 1))))
	if n&1 == 0 {
		goto c
	}
	o = Fn3929(m, b, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto b
	}
c:
	c = 1
b:
	return c
a:
	return 0
}
func Fn4067(m *base.Module, l0 int32, l1 int32) {
	l := m.M
	var a, d, c, f, n, e, g, h, j, k i
	a = l1
	d = 0
	c = 15
a:
	f = l0 + c
	n = i(*B(p.Add(l, base.MemoryEA(m, v(u(f)), 0, 1))))
	e = d + a&255 + n
	*B(p.Add(l, u(f))) = b(e)
	if c == 8 {
		goto b
	}
	g = c + -1
	h = 8
	j = i(u(e) >> (uint(h) % 32))
	k = i(u(a) >> (uint(h) % 32))
	if 255 < u(a) {
		a = k
		d = j
		c = g
		goto a
	}
	if 255 < u(e) {
		a = k
		d = j
		c = g
		goto a
	}
b:
	return
}
func Fn4282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, e, j, k i
	f = m.G0
	a = f - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	if l4 != 0 {
		c = l4
	} else {
		c = 14759172
	}
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 1, 1))))
	if g&1 != 0 {
		d = 0
	} else {
		h = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 24, 4)))
		d = h
	}
	e = 0
	j = Fn4283(m, l0, a+12, l2, l3, e, d, e, c)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = a + 16
	return j
}
func Fn4371(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g, h, j, k, l i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != 0 {
		goto c
	}
	c = 0
d:
	Fn4355(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn4029(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn4029(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, l0, 520256, 268)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
c:
	Fn4360(m, b, 1279, l0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		e = *I(p.Add(a, v(u(l0))+4))
		c = e
		goto d
	}
a:
	return
}
func Fn4426(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, h, k, l, n, o i
	var c j
	if l0 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn4029(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn4427(m, l0+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn4427(m, l0+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = l0 + 20
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn4778(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn4778(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, v(u(l0))+12)) = c
	Fn3734(m, l0, 528139, 93)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn4454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, c, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = m.T0[b].(func(*base.Module, i) i)(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		return 0
	}
b:
	h = Fn4455(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	if c == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[c].(func(*base.Module, i))(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	return h
a:
	return 0
}
func Fn4514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u(l1) <= u(d-b) {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 526336, 395, 446907)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 36, 125, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	if l1 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = b + l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = h + l2
c:
	return 1
a:
	return 0
}
func Fn4523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, f, g, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if e&61440 == 4096 {
		goto b
	}
	b = 5
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return 1
c:
	return 0
b:
	d = *I(p.Add(a, v(u(c))+72))
	if d == 0 {
		b = -1
		goto a
	}
	f = Fn1092(m, d, 9587172, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if f == 0 {
		goto c
	}
	b = 16
	goto a
d:
	return 0
}
func Fn4524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, S, T, y, z, U, V, A, B, W, b, X, c, C, r, f i
	var Y, g, D, E, h, F, G, Z, H, aa, J, j, s, ab, d, ac i
	var e, K, t, k, ad, l, L, N, n, O, P, ae, Q, af, R, o i
	var w, q i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if x != 0 {
		goto h
	}
	y = 0
i:
	if y&1 != 0 {
		q = 1
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if z != 0 {
		goto j
	}
	A = 0
k:
	if A&1 != 0 {
		q = 1
		goto c
	}
	B = 0
	W = *I(p.Add(a, v(u(l1))+20))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	X = *I(p.Add(a, v(u(l0))+20))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	if b == B {
		goto l
	}
	if c != 0 {
		goto m
	}
l:
	if b != 0 {
		goto n
	}
	C = base.B2i32(c != 0)
o:
	s = C
e:
	if s != 0 {
		q = B
		goto c
	}
	ab = *I(p.Add(a, v(u(l1))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	ac = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	if d == 0 {
		goto p
	}
	if e != 0 {
		goto q
	}
p:
	if d != 0 {
		goto r
	}
	K = base.B2i32(e != 0)
s:
	w = K
f:
	q = base.B2i32(w == 0)
c:
	return q
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 36, 4)))
	y = T
	goto i
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 36, 4)))
	A = V
	goto k
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if r != 0 {
		goto t
	}
	f = 1
u:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if r != Y {
		j = f
		goto a
	}
	g = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(c))+4))
	if D < g {
		j = f
		goto a
	}
	if r != 0 {
		goto v
	}
	E = -1
w:
	if g < D {
		goto g
	}
	h = g<<2 + -4
	F = g + 1
x:
	G = F + -1
	if 1 <= G {
		goto y
	}
	s = 0
	goto e
n:
	C = -1
	goto o
t:
	f = -1
	goto u
a:
	s = j
	goto e
v:
	E = 1
	goto w
g:
	j = E
	goto a
y:
	Z = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(Z+h)), 0, 4)))
	aa = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(aa+h)), 0, 4)))
	if u(J) < u(H) {
		j = f
		goto a
	}
	if u(J) <= u(H) {
		h = h + -4
		F = G
		goto x
	}
	goto g
q:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if t != 0 {
		goto z
	}
	k = 1
A:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if t != ad {
		o = k
		goto b
	}
	l = *I(p.Add(a, v(u(d))+4))
	L = *I(p.Add(a, v(u(e))+4))
	if L < l {
		o = k
		goto b
	}
	if t != 0 {
		goto B
	}
	N = -1
C:
	if l < L {
		goto d
	}
	n = l<<2 + -4
	O = l + 1
D:
	P = O + -1
	if 1 <= P {
		goto E
	}
	w = 0
	goto f
r:
	K = -1
	goto s
z:
	k = -1
	goto A
b:
	w = o
	goto f
B:
	N = 1
	goto C
d:
	o = N
	goto b
E:
	ae = *I(p.Add(a, u(d)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ae+n)), 0, 4)))
	af = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(af+n)), 0, 4)))
	if u(R) < u(Q) {
		o = k
		goto b
	}
	if u(R) <= u(Q) {
		n = n + -4
		O = P
		goto D
	}
	goto d
	goto d
}
func Fn4761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, e, f i
	g = l1
	c = 1600 - l2<<1
	if 1351 < u(c) {
		f = 0
	} else {
		base.MemoryFill(m, l0, i(0), i(200))
		d = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 396, 4))) = d
		*I(p.Add(a, v(u(l0))+376)) = d
		*B(p.Add(a, v(u(l0))+380)) = b(g)
		e = 3
		*I(p.Add(a, v(u(l0))+372)) = i(u(l2) >> (uint(e) % 32))
		*I(p.Add(a, v(u(l0))+368)) = i(u(c) >> (uint(e) % 32))
		f = 1
	}
	return f
}
func Fn4945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, d, b, e i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 528577, 485, 33779)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 34, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	*J(p.Add(a, v(u(l0))+20)) = 0
	*I(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l5
	return
a:
	return
}
func Fn4952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, g, e, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 528577, 430, 269236)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 34, 148, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	j = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 9359917
	*I(p.Add(b, u(a))) = l3
	e = Fn1302(m, l2, 172469, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if 1 <= e {
		goto b
	}
	c = 0
c:
	m.G0 = a + 16
	return c
b:
	g = Fn1037(m, l2, l1)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = base.B2i32(g != 0)
		goto c
	}
a:
	return 0
}
func Fn5019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 9359917
	*I(p.Add(b, u(a))) = l3
	e = Fn1302(m, l2, 172469, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if 1 <= e {
		goto b
	}
	c = 0
c:
	m.G0 = a + 16
	return c
b:
	g = Fn1106(m, l2, l1)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = base.B2i32(0 < g)
		goto c
	}
a:
	return 0
}
func Fn5207(m *base.Module, l0 int32) int32 {
	c := m.M
	var j, a, d, k, e, f, l, g, h, b i
	j = m.G0
	a = j - 32
	m.G0 = a
	d = l0 + -1
	if u(d) < 10 {
		b = d
		goto a
	}
	k = 0
	e = *I(p.Add(c, base.MemoryEA(m, 0, 17638564, 4)))
	if e == k {
		b = -1
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 4, 4))) = l0
	f = Fn4789(m, e, a+4)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = -1
	if g < f {
		goto c
	}
	h = g
d:
	b = h
a:
	m.G0 = a + 32
	return b
b:
	return 0
c:
	h = f + 10
	goto d
}
func Fn5211(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, g, c, d, h, j, k, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	if l0 != 0 {
		goto b
	}
	c = 0
c:
	d = Fn4149(m, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	if d != 0 {
		goto d
	}
	e = 0
e:
	m.G0 = a + 16
	return e
b:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = g
	goto c
a:
	return 0
d:
	j = Fn4146(m, a+12, 9598576, 15, 4, 1575)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = base.B2i32(j != 0)
	goto e
}
func Fn5216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, c, j, k, l, n, o, d, q, r, s, t, w i
	var b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	g = Fn5335(m, e, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = 29
		goto b
	}
	c = 1
	j = Fn5206(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = c
		goto b
	}
	l = Fn5206(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
	d = Fn5209(m, l0, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	r = Fn5349(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn5210(m, r, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = t
b:
	return b
a:
	return 0
}
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, d, e, f, b, g, h, j, k, c i
	a = Fn5299(m, 0, l1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	Fn2571(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 523031, 125, 498072)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 34, 131, b, b)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = Fn5268(m, l0, a, l2, l3)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = 1
		goto c
	}
	Fn1151(m, a)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
c:
	return c
a:
	return 0
}
func Fn5311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, b, k, l, e, n, A, c, d, o, q, C, D, f, g, h i
	var r, s, t, w, x, j, y i
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	k = b + 12
	l = b + 8
	if l4&32768 == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if u(e) < u(l3) {
		goto e
	}
	n = l3
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c = e
	d = A
g:
	if u(c) <= u(l3) {
		q = n
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if o == 0 {
		goto c
	}
	if base.B2i32(l4&16 != 0)&base.B2i32(o == 46) != 0 {
		goto c
	}
	c = c + -1
	d = d + 1
	goto g
h:
	C = *I(p.Add(a, v(u(b))+8))
	if C != l3 {
		y = 0
		goto i
	}
	D = *I(p.Add(a, v(u(b))+12))
	f = 0
	if l3 == f {
		j = f
		goto d
	}
	g = D
	h = l2
	r = l3
j:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if s != t {
		goto k
	}
	w = 1
	x = r + -1
	if x != 0 {
		g = g + w
		h = h + w
		r = x
		goto j
	}
	j = f
d:
	y = base.B2i32(j == 0)
i:
	m.G0 = b + 16
	return y
a:
	goto h
e:
	n = e
	goto f
b:
	if q != l3 {
		goto a
	}
	*I(p.Add(a, u(l))) = l3
	*I(p.Add(a, u(k))) = d
	goto a
l:
	q = c
	goto b
c:
	goto l
k:
	j = s - t
	goto d
}
func Fn5319(m *base.Module, l0 int32) int32 {
	var d, f, a, e, g, b, h, j, k, l, c i
	d = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	e = Fn5315(m, a, l0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	b = Fn1145(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	j = Fn1864(m, b, a, e)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	c = b
b:
	m.G0 = a + 16
	return c
a:
	return 0
c:
	Fn1146(m, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn5442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, j, k, l, d, n, o, e, c, q, r, s i
	if l1 != 0 {
		goto c
	}
	f = Fn5443(m, 910, l0, l2|8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
c:
	b = Fn5444(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if -1 < b {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14760552, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l1, l0, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
d:
	d = 0
	if b < d {
		e = d
		goto b
	}
	if 7 < u(b) {
		goto e
	}
	c = b*24 + 14760560
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, c, l0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
b:
	c = e
	goto f
e:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17638568, 4)))
	o = Fn4798(m, n, b+-8)
	a = m.M
	e = o
	goto b
}
func Fn5519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, j, e, f, k, l, n, d, h, o, b i
	c = 3
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if g == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if j&5 == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+80))
	f = 0
	if e == f {
		d = f
		goto b
	}
	if l1 < 0 {
		d = f
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if k <= l1 {
		d = 0
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	d = n
b:
	if d == 0 {
		b = c
		goto a
	}
	h = Fn5478(m, l0, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if 0 <= h {
		goto d
	}
	return -1
a:
	return b
d:
	if h == 0 {
		b = c
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = l1 + -1
	b = 1
	goto a
c:
	return 0
}
func Fn5577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, j, k, l, n, o i
	d = Fn4136(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	b = Fn5575(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	c = Fn1173(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	j = Fn4792(m, h, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	Fn1095(m, c, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return b
b:
	return 0
a:
	return 0
c:
	Fn5576(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn1174(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn3731(m, 24, 520594, 71)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	if c != 0 {
		goto b
	}
	d = 0
c:
	m.G0 = a + 16
	return d
a:
	return 0
b:
	g = Fn1115(m, a+12, l0, l1, 9604104, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = g
	goto c
}
func Fn5626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn1199(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn1157(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn3229(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn3734(m, j, 520594, 93)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, b, 520594, 94)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
b:
	return
a:
	return
}
func Fn5701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, c, b, h, j, f, k, l, n, o, d i
	_ = n
	e = 0
	if l0 != 0 {
		goto c
	}
	c = 0
d:
	if c == 0 {
		d = e
		goto a
	}
	b = Fn1259(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b == 0 {
		d = e
		goto a
	}
	j = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17639724, 4)))
	if f == j {
		goto e
	}
	k = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto f
	}
e:
	n = Fn1260(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return 0
a:
	return d
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = g
	goto d
b:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	d = b
	goto a
}
func Fn5702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, s, e, t, j, k, w, l, f, n, x, y, c, g, z i
	var h, A, o, q, C, r i
	b = l1
	d = 834080
a:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	e = Fn3556(m, s)
	a = m.M
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = Fn3556(m, t)
	a = m.M
	if e != j {
		l = j
		goto b
	}
	k = 1
	w = i(*B(p.Add(a, u(b))))
	if w != 0 {
		b = b + k
		d = d + k
		goto a
	}
	l = e
b:
	if e-l != 0 {
		goto c
	}
	f = 0
d:
	n = f + 220
	if n != 11880 {
		goto e
	}
	return 1
c:
	c = l1
	g = 902413
f:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	h = Fn3556(m, z)
	a = m.M
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	o = Fn3556(m, A)
	a = m.M
	if h != o {
		r = o
		goto g
	}
	q = 1
	C = i(*B(p.Add(a, u(c))))
	if C != 0 {
		c = c + q
		g = g + q
		goto f
	}
	r = h
g:
	return base.B2i32(h-r == 0)
h:
	return 0
e:
	x = m.T0[l2].(func(*base.Module, i, i) i)(m, f+9613712, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	if x != 0 {
		f = n
		goto d
	}
	goto h
i:
	return 0
}
func Fn5886(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, f, c, d i
	a = Fn3731(m, 88, 521724, 38)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a == 0 {
		d = 0
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 65540
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 16
		*I(p.Add(b, v(u(a))+8)) = i(u(l1) >> 3)
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 80, 4))) = 9633440
		if l0 != 0 {
			f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
			c = f
		} else {
			c = 0
		}
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 84, 4))) = c
		d = a
	}
	return d
}
func Fn5913(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b, k i
	if l0 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn2714(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn3067(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
	g = *I(p.Add(a, v(u(l0))+36))
	Fn3085(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
	Fn3737(m, l0, 16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 16
	Fn3737(m, l0+b, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = 8589934591
b:
	return 1
a:
	return 0
}
func Fn6005(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, g, c, h, j, k, l, f, n, o, q i
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	b = l0
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
		c = d
		goto b
	}
	g = Fn9471(m, 24531, e)
	a = m.M
	if g != 0 {
		goto e
	}
	c = b
b:
	if c == 0 {
		goto c
	}
	h = Fn3825(m, c, 0)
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
	Fn2573(m, 525147, 197, 133530)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 104, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = Fn6047(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
e:
	b = b + 20
	goto d
a:
	return 0
}
func Fn6038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, n, e, c, s, o, t, d, f, g, q, w, h, x, r i
	var y, z, A, C i
	var D j
	if u(l3) < 8 {
	} else {
		k = l0 + 384
		l = l0 + 256
		n = l0 + 128
		e = 0
		for {
			if u(l3+-8) < u(e) {
				break
			}
			c = l1 + e
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
			o = 1
			t = m.G0
			d = t - 16
			m.G0 = d
			D = *J(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = D
			if i(u(s)>>(uint(o)%32))&o == 0 {
				Fn3609(m, d+8, n, l, k)
				a = m.M
			} else {
				Fn3608(m, d+8, n, l, k)
				a = m.M
			}
			f = *I(p.Add(a, v(u(d))+12))
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
			g = *I(p.Add(a, v(u(d))+8))
			*B(p.Add(a, u(c))) = b(g)
			q = 24
			w = i(u(f) >> (uint(q) % 32))
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(w)
			h = 16
			x = i(u(f) >> (uint(h) % 32))
			*B(p.Add(a, v(u(c))+6)) = b(x)
			r = 8
			y = i(u(f) >> (uint(r) % 32))
			*B(p.Add(a, v(u(c))+5)) = b(y)
			z = i(u(g) >> (uint(q) % 32))
			*B(p.Add(a, v(u(c))+3)) = b(z)
			A = i(u(g) >> (uint(h) % 32))
			*B(p.Add(a, v(u(c))+2)) = b(A)
			C = i(u(g) >> (uint(r) % 32))
			*B(p.Add(a, v(u(c))+1)) = b(C)
			m.G0 = d + h
			e = e + 8
			continue
			break
		}
	}
	return 1
}
func Fn6207(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	var h j
	_ = f
	b = Fn3731(m, 400, 521562, 700)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b == 0 {
		c = 0
	} else {
		e = Fn4761(m, b, 4, 128)
		a = m.M
		if e == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = 32
		}
		f = 0
		g = *I(p.Add(a, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+392)), 0, 4))) = g
		h = *J(p.Add(a, k[5]))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 8))) = h
		c = b
	}
	return c
}
func Fn6209(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	var h j
	_ = f
	b = Fn3731(m, 400, 521562, 702)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b == 0 {
		c = 0
	} else {
		e = Fn4761(m, b, 4, 256)
		a = m.M
		if e == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = 64
		}
		f = 0
		g = *I(p.Add(a, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+392)), 0, 4))) = g
		h = *J(p.Add(a, k[5]))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 8))) = h
		c = b
	}
	return c
}
func Fn6336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, d, e, h, j, k, l, f, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = -1
	if l3 == 0 {
		c = d
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		c = d
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 4, 4)))
	j = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, a+12, 0, h)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	if j != 0 {
		goto c
	}
	f = -1
d:
	c = f
a:
	m.G0 = a + 16
	return c
b:
	return 0
c:
	f = l
	goto d
}
func Fn6840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c i
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	if l0 == 0 {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d == 0 {
		c = b
		goto a
	}
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < e) == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn1987(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 4294967295
	*I(p.Add(a, v(u(l0))+4)) = l1
	h = Fn6841(m, l0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = h
a:
	return c
b:
	return 0
}
func Fn7063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, e, o, h, d, f, q, g, r, j, k, s, l, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n == 0 {
		goto b
	}
	e = Fn3819(m, l1, 276267)
	a = m.M
	if e == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if o != 4 {
		c = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if h == 0 {
		c = b
		goto a
	}
	d = 910875
	f = h
c:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	g = Fn3556(m, q)
	a = m.M
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	j = Fn3556(m, r)
	a = m.M
	if g != j {
		l = j
		goto d
	}
	k = 1
	s = i(*B(p.Add(a, u(d))))
	if s != 0 {
		d = d + k
		f = f + k
		goto c
	}
	l = g
d:
	if g-l != 0 {
		c = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
b:
	c = 1
a:
	return c
}
func Fn7296(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 120, 521343, 83)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn3447(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = c
	if c != 0 {
		goto c
	}
b:
	Fn3734(m, a, 521343, 85)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
d:
	return a
c:
	*I(p.Add(b, u(a))) = l0
	goto d
a:
	return 0
}
func Fn7308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, j, d, k, e, l, n, o, f, q, g, h, r i
	c = 0
	b = Fn7310(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		g = c
		goto c
	}
	d = b + 8
	if l0 != 0 {
		goto d
	}
	e = 0
e:
	l = Fn5717(m, d, l1, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		h = c
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = Fn2821(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f <= 0 {
		h = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = f
	g = b
c:
	return g
b:
	Fn7311(m, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return h
	}
a:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = k
	goto e
}
func Fn7320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, h, k, c, l, n, o, g, d, j, q, e, r, s, t i
	var w, x i
	f = 0
	if l1 == f {
		c = f
		goto b
	}
	b = l1
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h == 0 {
		c = f
		goto b
	}
	k = Fn9471(m, 366773, h)
	a = m.M
	if k != 0 {
		goto f
	}
	c = b
b:
	if c == 0 {
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = Fn3848(m, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
g:
	g = 0
	if l1 == g {
		e = g
		goto d
	}
	d = l1
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j == 0 {
		e = g
		goto d
	}
	q = Fn9471(m, 365897, j)
	a = m.M
	if q != 0 {
		goto i
	}
	e = d
d:
	if e == 0 {
		goto j
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	s = Fn2820(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn3825(m, e, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
j:
	return 1
c:
	return 0
f:
	b = b + 20
	goto e
a:
	return 0
i:
	d = d + 20
	goto h
}
func Fn7348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h i
	if l1 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == 0 {
		goto a
	}
	b = Fn3819(m, l1, 105213)
	a = m.M
	if b == 0 {
		goto d
	}
	e = Fn3829(m, b, l0+100)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
d:
	c = Fn3819(m, l1, 312078)
	a = m.M
	if c == 0 {
		goto a
	}
	g = Fn3850(m, c, l0+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
a:
	return 1
c:
	return 0
b:
	return 0
}
func Fn7357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, c, d, k i
	_ = k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	e = Fn9564(m, b)
	a = m.M
	if e != 0 {
		return 0
	}
b:
	f = Fn7358(m, l0, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = 0
		goto c
	}
	h = Fn7334(m, l0, l1, l2, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = h
c:
	d = *I(p.Add(a, u(l0)))
	if d != 0 {
		k = Fn9562(m, d)
		a = m.M
	}
	return c
a:
	return 0
}
func Fn7381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, c, d, k i
	_ = k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	e = Fn9564(m, b)
	a = m.M
	if e != 0 {
		return 0
	}
b:
	f = Fn7382(m, l0, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = 0
		goto c
	}
	h = Fn7334(m, l0, l1, l2, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = h
c:
	d = *I(p.Add(a, u(l0)))
	if d != 0 {
		k = Fn9562(m, d)
		a = m.M
	}
	return c
a:
	return 0
}
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, c, d, k i
	_ = k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	e = Fn9564(m, b)
	a = m.M
	if e != 0 {
		return 0
	}
b:
	f = Fn7407(m, l0, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = 0
		goto c
	}
	h = Fn7334(m, l0, l1, l2, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = h
c:
	d = *I(p.Add(a, u(l0)))
	if d != 0 {
		k = Fn9562(m, d)
		a = m.M
	}
	return c
a:
	return 0
}
func Fn7857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = l2 - d
	if u(c) < u(e) {
		b = c
	} else {
		b = e
	}
	if b == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		base.MemoryCopy(m, l0+d, f, b)
	}
	g = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = g - b
	h = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = h + b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = j + b
	k = *I(p.Add(a, u(l4)))
	return k & (0 - l2)
}
func Fn7865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, k, l, n, o, b, f, g, q, h, j, c i
	d = l0 + 56
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if e == 0 {
		goto b
	}
	k = Fn4066(m, d, l1, l2, l3, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	b = k
d:
	f = 0
	g = base.B2i32(b == f)
	if l4 == f {
		c = g
		goto a
	}
	if b != 0 {
		c = g
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 1))))
	h = 2
	if l5 != i(u(q)>>(uint(h)%32))&14+h {
		j = 0
		goto e
	}
	if l5 == 0 {
		goto f
	}
	base.MemoryCopy(m, l4, l0+72, l5)
f:
	j = l5
e:
	c = base.B2i32(j != 0)
a:
	return c
b:
	n = Fn4063(m, d, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto d
	}
c:
	return 0
}
func Fn7968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, d, g, h, j, k, e, l i
	_ = g
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < 0 {
		d = f
	} else {
		d = c
	}
	if u(l1) <= u(d) {
		if -1 < c {
			k = l1 & 127
			*B(p.Add(a, v(u(l0))+11)) = b(k)
			e = l0
		} else {
			*I(p.Add(a, v(u(l0))+4)) = l1
			j = *I(p.Add(a, u(l0)))
			e = j
		}
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e+l1)), 0, 1))) = b(l)
		return
	}
	g = Fn7960(m, l0, l1-d, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	return
}
func Fn8070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	var b j
	_ = d
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	*I(p.Add(a, v(u(l0))+12)) = c
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = b
	*J(p.Add(a, v(u(l0))+4)) = 25769807874
	*I(p.Add(a, v(u(l0))+16)) = base.B2i32(l1 == c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = b
	d = Fn8421(m, l0+28)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8146(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, f, k, g, h, j, l, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = *I(p.Add(a, v(u(l0))+24))
	if u(c) <= u(e) {
		b = e
	} else {
		*I(p.Add(a, v(u(l0))+44)) = c
		b = c
	}
	f = -1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if k&8 == 0 {
		d = f
	} else {
		g = *I(p.Add(a, v(u(l0))+16))
		if u(b) <= u(g) {
			h = g
		} else {
			*I(p.Add(a, v(u(l0))+16)) = b
			h = b
		}
		j = *I(p.Add(a, v(u(l0))+12))
		if u(h) <= u(j) {
			d = f
		} else {
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
			d = l
		}
	}
	return d
}
func Fn8188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	k := m.M
	var a, b, d, e, f, g, h, j, c i
	if l3 == l4 {
		j = l1
		goto b
	}
	a = l1
	b = l3
d:
	d = -1
	if a == l2 {
		c = d
		goto a
	}
	e = i(*S(p.Add(k, base.MemoryEA(m, v(u(a)), 0, 1))))
	f = i(*S(p.Add(k, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e < f {
		c = d
		goto a
	}
	if e <= f {
		goto e
	}
	return 1
a:
	return c
b:
	c = base.B2i32(j != l2)
	goto a
c:
	j = l1 + (l4 - l3)
	goto b
e:
	g = 1
	h = b + g
	if h != l4 {
		a = a + g
		b = h
		goto d
	}
	goto c
	goto c
}
func Fn8424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j i
	_ = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 17640232 {
		goto b
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 17640232 {
		goto a
	}
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	m.T0[g].(func(*base.Module, i))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	j = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = j
	return l0
c:
	return 0
}
func Fn8589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if b == c {
		goto b
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	switch d + -10 {
	case 0, 3:
		goto c
	default:
	}
	*I(p.Add(a, u(l1))) = -995
	*I(p.Add(a, v(u(l1))+8)) = b + 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = e
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 0
	return
b:
	*I(p.Add(a, u(l1))) = -993
	goto a
c:
	*I(p.Add(a, u(l1))) = -993
	goto a
}
func Fn8783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, j, k, c, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if g&192 == 64 {
		goto b
	}
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	m.T0[j].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
}
func Fn9012(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, h, f, j, k i
	b = 1
	if u(b) < u(l0) {
		goto c
	}
	c = b
b:
	d = Fn9055(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17642036), 4)))))
	if e == 0 {
		goto e
	}
	m.T0[e].(func(*base.Module))(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
c:
	c = l0
	goto b
e:
	f = Fn9036(m, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4))) = 9706628
	Fn9040(m, f, 9706744, 3542)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return d
a:
	return 0
}
func Fn9032(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, d, h, j, k, l i
	_, _ = h, k
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn9025(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = l0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	h = Fn9386(m, d, 1555858, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9376(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn9546(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, g, D, n, h, E, F, d, o, b, q, G, H, J, K, L i
	var N, r, O, s, e, t, w, P, Q, j, R, x, S, T, k, l i
	var V, y, c, z, A i
	_, _, _ = J, N, T
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if C&15 != 0 {
		goto e
	}
	g = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if D == g {
		A = g
		goto f
	}
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n&15 != 0 {
		d = n
		goto g
	}
	h = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if E == h {
		c = h
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	d = F
g:
	o = Fn9549(m, l0)
	a = m.M
	if o != 10 {
		c = o
		goto a
	}
	b = l0 + 4
	q = -100
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if G == 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if H != 0 {
		goto b
	}
	J = base.AtomicFence(m)
	K = *I(p.Add(a, u(b)))
	if K == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+8))
	if L != 0 {
		goto b
	}
	N = base.AtomicFence(m)
	r = q + 2
	if r != 0 {
		q = r
		goto h
	}
b:
	O = m.G1
	s = Fn9549(m, l0)
	a = m.M
	if s != 10 {
		c = s
		goto a
	}
i:
	e = *I(p.Add(a, u(b)))
	t = e & 1073741823
	if t != 0 {
		goto j
	}
	w = 0
	if base.B2i32(e != w)&base.B2i32(d&4 == 0) == w {
		goto c
	}
j:
	if d&3 != 2 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+376)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	if t != Q {
		goto d
	}
	z = 16
k:
	A = z
f:
	return A
a:
	z = c
	goto k
l:
	c = y
	goto a
c:
	y = Fn9549(m, l0)
	a = m.M
	if y == 10 {
		goto i
	}
	goto l
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(j), base.Ui32(j+1)))
	if j != R {
		goto d
	}
	x = e | -2147483648
	S = 0
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(e), base.Ui32(x)))
	k = Fn9519(m, b, x, S, 0, (d^-1)&128)
	a = m.M
m:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, v(u(l0))+8))
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(l), base.Ui32(l+-1)))
	if l != V {
		goto m
	}
	if k == 27 {
		goto c
	}
	if k != 0 {
		c = k
		goto a
	}
	goto c
	goto c
}
func Fn9594(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var a, b, c, d j
	var e, f i
	a = l1 & 9223372036854775807
	b = 9223090561878065152
	if a == b {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(v(b) < v(a))
	}
	c = l3 & 9223372036854775807
	d = 9223090561878065152
	if c == d {
		f = base.B2i32(l2 != 0)
	} else {
		f = base.B2i32(v(d) < v(c))
	}
	return e | f
}
func Fn9845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, e, f, g, h, d, b i
	a = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 4))) = a
	if l1 == l2 {
		b = a
		goto a
	}
	if l2 == 0 {
		b = a
		goto a
	}
	if l2 == 15060140 {
		b = a
		goto a
	}
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 16, 4)))
	g = Fn9471(m, e, f)
	c = m.M
	if g == 0 {
		b = a
		goto a
	}
	if l1 != 15060140 {
		goto b
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 84, 4)))
	d = base.I32_rem_u_s(l0, h)
	*I(p.Add(c, u(l3))) = d
	if d == 0 {
		b = a
		goto a
	}
b:
	b = 1
a:
	return b
}
func Fn9936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, j, k, l, n, o, e, c, q, r, f, s, g, t i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 156, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	if l != 0 {
		goto b
	}
	e = 8
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 232, 4)))
	f = m.T0[r].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	g = c + 106
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	return f
a:
	return 0
b:
	e = 4
	goto c
d:
	g = l0 + 105
	goto e
}
func Fn9937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, j, k, l, n, o, e, c, q, r, f, s, g, t i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 156, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	if l != 0 {
		goto b
	}
	e = 8
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 236, 4)))
	f = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	g = c + 106
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	return f
a:
	return 0
b:
	e = 4
	goto c
d:
	g = l0 + 105
	goto e
}
func Fn9974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, k, f, c, g, l, n, h, j, o, q, r, s, d i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if e == b {
		d = b
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+116))
	f = e
	c = k
	g = 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
	h = base.B2i32(n == 243) & g
	j = f + -1
	if j != 0 {
		f = j
		c = c + 4
		g = h
		goto b
	}
	if h != 0 {
		d = b
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 688, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	d = r
a:
	return d
c:
	return 0
}
func Fn10164(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, e, b, g, c, h, j, k, l, n, o, q, r i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	e = l0 + 164
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = base.B2i32(b == d)
	if b == d {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 2 {
		goto a
	}
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 724, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		e = b
		goto c
	}
a:
	return g
b:
	return 0
}
func Fn10633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
		if h != 1 {
		} else {
			j = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(j)
			k = m.G1
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6244, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = n
		}
		return
	}
	d = c + l1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	g = e | f
	*B(p.Add(a, u(d))) = b(g)
	return
}
func Fn10642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, k, l, n, o, q, r, d i
	var s j
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(e)
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	s = Fn10641(m, l0, l1, g, c+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+144)))
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	o = m.T0[n].(func(*base.Module, i, j, i) i)(m, l0, s, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(c))+15)))
	m.G0 = c + 16
	if r != 0 {
		goto b
	}
	d = o
c:
	return d
a:
	return 0
b:
	d = 3
	goto c
}
func Fn10643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, C, D, n, o, c, d, e, E, h, q, r, s, F i
	var G i
	var f, t, H, w, g, k, J, l, x, K j
	_ = F
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	f = m.T0[z].(func(*base.Module, i) j)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if C != 1 {
		goto b
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(D)
	g = f
c:
	if base.B2i32(g == 0) == 0 {
		goto d
	}
	c = 1
e:
	*I(p.Add(a, v(u(l1))+4)) = 0
	d = *I(p.Add(a, v(u(l1))+8))
	if c < d {
		goto f
	}
	e = d
g:
	*I(p.Add(a, u(l1))) = e * 9
	if d == 0 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = g
	h = e<<2 + E + -4
	q = e
i:
	x = base.I64_div_u_s(l, j(1000000000))
	K = x*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = u(K)
	r = q + -1
	if r != 0 {
		l = x
		h = h + -4
		q = r
		goto i
	}
h:
	if d < c {
		goto j
	}
	s = 0
k:
	F = Fn28811(m, l1, 30, s)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return l1
	}
a:
	return 0
b:
	t = 63
	H = j(v(f) >> (uint(t) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(H)
	w = f >> (uint(t) % 64)
	g = f ^ w - w
	goto c
d:
	n = 0
	k = g
l:
	o = n + 1
	J = base.I64_div_u_s(k, j(1000000000))
	if 999999999 < v(k) {
		n = o
		k = J
		goto l
	}
	c = o
	goto e
f:
	e = c
	goto g
j:
	s = 2
	goto k
}
func Fn10646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, l, d, c, n, e, o, q, r, s, t i
	var f, g j
	k = l4
	l = l5
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = f
	d = 0
	*H(p.Add(a, v(u(l0))+16)) = h(d)
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l6
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = d
	base.MemoryFill(m, l0+56, i(0), i(40))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	n = 1
	*B(p.Add(a, v(u(l0))+136)) = b(n)
	*J(p.Add(a, v(u(l0))+128)) = 0
	g = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = g
	*J(p.Add(a, v(u(l0))+112)) = g
	*H(p.Add(a, v(u(l0))+108)) = h(c)
	*B(p.Add(a, v(u(l0))+107)) = b(l)
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	*I(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, v(u(l0))+96)) = l2
	if l3 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	e = 0
	*H(p.Add(a, v(u(l0))+104)) = h(e)
	*I(p.Add(a, v(u(l0))+48)) = e
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = l7
	*I(p.Add(a, u(l0))) = 9767332
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 12, 1))))
	if o&16 == 0 {
	} else {
		q = *I(p.Add(a, v(u(l0))+100))
		*I(p.Add(a, v(u(l0))+100)) = q | 128
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = 2
	r = *I(p.Add(a, v(u(l0))+96))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 88, 4)))
	t = base.I32_div_u_s(r, s)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))) = t
	return l0
}
func Fn10663(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, f, g, h, c, k, l i
	var n j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 108, 15060140, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if h != 0 {
		c = 88
	} else {
		c = 84
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 4)))
	n = m.T0[k].(func(*base.Module, i, i, i, i, i, i) j)(m, 15060140, e, f, 10, 0, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 16
	return n
}
func Fn10965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	if c == 0 {
		goto a
	}
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1636, 4)))
	g = Fn10961(m, l0, l1, l2, l3, f, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return g
a:
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 392, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
b:
	return 0
}
func Fn11060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, b i
	c = 0
	d = Fn11054(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 1))))
	if f != g {
		b = c
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if h != 1 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 146, 1))))
	if j != 0 {
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = c
		goto a
	}
c:
	q = i(*B(p.Add(a, v(u(l0))+145)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 145, 1))))
	b = base.B2i32(q == r)
a:
	return b
b:
	return 0
}
func Fn11079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, z, h, k, l, A, n, o, q, b, c, d, r, s, t i
	var w, x, e, y i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+144))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	h = i(*B(p.Add(a, v(u(l0))+148)))
	k = -1
	l = i(j(k<<(uint(f)%32))^j(k)) & 255
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+l1)), 0, 2))))
	n = i(u(z)>>(uint(h)%32))&l - i(u(A)>>(uint(h)%32))&l
	if n != 0 {
		y = n
		goto c
	}
b:
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	b = 0
	if q == b {
		e = b
		goto a
	}
	c = o
	d = o + l1
	r = q
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if s != t {
		goto e
	}
	w = 1
	x = r + -1
	if x != 0 {
		c = c + w
		d = d + w
		r = x
		goto d
	}
	e = b
a:
	y = e
c:
	return y
e:
	e = s - t
	goto a
}
func Fn11084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, j, k, l i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = j
	k = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, c, f, e, 1441913, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = k
	m.G0 = b + 16
	return
}
func Fn11091(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, j, k, l i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = j
	k = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, c, f, e, 1441913, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = k
	m.G0 = b + 16
	return
}
func Fn11436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, o, q, r, c, h, k, s, d, f, t, w i
	var x, g j
	l = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, v(u(l1))+4))
	if u(n-e) < 224 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = e + 224
	c = e
b:
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9766920
		h = 4
		base.MemoryCopy(m, c+h, l0+h, i(140))
		*I(p.Add(a, u(c))) = 9767332
		k = 152
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4))) = s
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = x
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
	}
	return c
a:
	o = Fn52150(m, l1, 224)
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
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn11521(m *base.Module, l0 int32) int64 {
	b := m.M
	var d, a, e, f, g, h, k, l, n i
	var c j
	d = m.G0
	a = d - 48
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 232, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, a+8, 1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g != 0 {
		c = 0
	} else {
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
		l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
		n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
		c = base.I64_extend_i32_u((k*13+l)<<5|n) << 41
	}
	m.G0 = a + 48
	return c
}
func Fn11583(m *base.Module, l0 int32) float64 {
	b := m.M
	var e, a, f, g, h, k i
	var l, n j
	var c d
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 732, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, l0, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		return d(0)
	}
	if h != 0 {
		c = d(0)
	} else {
		l = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
		n = *J(p.Add(b, u(a)))
		c = base.F64_add(base.F64_div(base.F64_convert_i64_s(l), d(1e+06)), base.F64_convert_i64_s(n))
	}
	m.G0 = a + 16
	return c
}
func Fn11597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, g, t, w, x, j, l, y, z, e, h, n, A, d, f, C i
	var o, D, q, r, b, c i
	s = m.G0
	g = s - 16
	m.G0 = g
	base.MemoryCopy(m, l1, l0, i(40))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if t|w != 0 {
		j = 1
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = base.B2i32(x != 0)
c:
	if j == 0 {
		goto d
	}
	if l2&17 == 1 {
		goto e
	}
	l = 32
	y = *I(p.Add(a, v(u(l1))+4))
	if y == 0 {
		b = l
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if z == 0 {
		b = l
		goto a
	}
e:
	e = 0
	if l2&64 != 0 {
		c = e
		goto b
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h == 0 {
		c = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[6]))), 0, 1))))
	if u(n) <= u(A) {
		c = e
		goto b
	}
	d = 2
	if h != d {
		b = d
		goto a
	}
	f = *I(p.Add(a, u(l1)))
	if f&3 != 0 {
		b = d
		goto a
	}
	C = base.I32_rem_u_s(f, i(100))
	if C != 0 {
		q = 1
		goto f
	}
	o = 0
	D = base.I32_rem_u_s(f, i(400))
	q = base.B2i32(f != o) & base.B2i32(D == o)
f:
	if n != 29 {
		b = d
		goto a
	}
	if q == 0 {
		b = d
		goto a
	}
	c = e
b:
	m.G0 = g + 16
	return c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = b
	c = 1
	goto b
d:
	r = 0
	if l2&32 == r {
		c = r
		goto b
	}
	b = 8
	goto a
}
func Fn11653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q i
	_, _, _, _ = c, j, l, o
	c = Fn28764(m, l2, 1475751, 5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn28764(m, l2, 1514027, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn28764(m, l2, 378184, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9813(m, l2, 41)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn11812(m *base.Module, l0 int32) int64 {
	b := m.M
	var d, a, e, f, g, h, k, l, n i
	var c j
	d = m.G0
	a = d - 48
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 232, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, a+8, 1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g != 0 {
		c = 0
	} else {
		k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
		l = *I(p.Add(b, v(u(a))+8))
		n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
		c = base.I64_extend_i32_u(k*100 + l*10000 + n)
	}
	m.G0 = a + 48
	return c
}
func Fn11991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, c, g, w, r, s, d, f, t, x, A, C, D, y, E, F i
	var G, e, j, l, n, o, q, J, K, L, N i
	z = m.G0
	c = z - 48
	m.G0 = c
	g = c + 16
	w = 6
	if l1 == 0 {
		goto b
	}
	if u(w) < u(l2) {
		goto d
	}
	r = l2
e:
	if r == 0 {
		n = g
		o = l1
		q = g
		goto a
	}
	s = c + 47
	d = g
	f = l1
	t = g
f:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if x < 32 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	if A != 1 {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(x)
	e = d + 1
g:
	if 2 < s-e {
		goto h
	}
	j = t
i:
	l = f + 1
	if u(s) <= u(e) {
		n = e
		o = l
		q = j
		goto a
	}
	if u(l) < u(l1+r) {
		d = e
		f = l
		t = j
		goto f
	}
	n = e
	o = l
	q = j
a:
	if u(l1+l2) <= u(o) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 3026478
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = L
	*I(p.Add(a, v(u(c))+4)) = K
	*I(p.Add(a, u(c))) = c + 16
	Fn52178(m, 3854, 0, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto k
	}
	m.G0 = c + 48
	return
d:
	r = w
	goto e
c:
	if s-d < 4 {
		n = d
		o = f
		q = t
		goto a
	}
	C = 30812
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(C)
	D = i(*B(p.Add(a, u(f))))
	y = 4
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(D)>>(uint(y)%32)))), 10836856, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(E)
	F = i(*B(p.Add(a, u(f))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F&15+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(G)
	e = d + y
	goto g
h:
	j = e
	goto i
j:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(J)
	goto b
k:
	return
}
func Fn12215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g i
	var h, k j
	if l1 == l0 {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
		if d != 1 {
		} else {
			c = 0
			*I(p.Add(a, v(u(l0))+12)) = c
			*B(p.Add(a, v(u(l0))+16)) = b(c)
			e = *I(p.Add(a, u(l0)))
			Fn9058(m, e)
			a = m.M
			*J(p.Add(a, u(l0))) = 0
		}
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
		*B(p.Add(a, v(u(l0))+16)) = b(f)
		h = *J(p.Add(a, u(l1)))
		*J(p.Add(a, u(l0))) = h
		k = *J(p.Add(a, v(u(l1))+8))
		*J(p.Add(a, v(u(l0))+8)) = k
		g = 0
		*B(p.Add(a, v(u(l1))+16)) = b(g)
	}
	return l0
}
func Fn12342(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, h, d, k, l, n, o, q, r, s i
	var t, w j
	Fn12015(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 224, 4)))
	m.T0[g].(func(*base.Module, i))(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 188, 4)))
	t = m.T0[l].(func(*base.Module, i) j)(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		w = *J(p.Add(a, v(u(l0))+144))
		*J(p.Add(a, v(u(l0))+144)) = t | w
		o = i(*B(p.Add(a, v(u(l0))+111)))
		q = *I(p.Add(a, v(u(l0))+160))
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 111, 1))))
		s = o | r
		*B(p.Add(a, v(u(l0))+111)) = b(s)
		return
	}
a:
	return
}
func Fn12369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, d, j, e, k, l, n, o i
	f = Fn12363(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(c)
	if c == 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		d = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
		*B(p.Add(a, v(u(l1))+12)) = b(d)
		*J(p.Add(a, u(l1))) = 1
		return l1
	}
c:
	return 0
b:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if j != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
}
func Fn12623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l i
	var n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if b != 2 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	n = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, v(u(l0))+106)))
	if f != 1 {
		goto c
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
b:
	k = Fn13073(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
c:
	g = Fn27290(m, n, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn12962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, f, d, g i
	a = l2
	if 10 < u(a) {
		f = i(*B(p.Add(c, base.MemoryEA32(m, u(l0), 11, 12))))
		d = f & 127
		Fn12958(m, l0, 10, a+-10, d, 0, d, a, l1)
		c = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return l0
	}
	*B(p.Add(c, base.MemoryEA32(m, u(l0), 11, 12))) = b(a)
	if a == 0 {
	} else {
		if a == 0 {
		} else {
			base.MemoryCopy(m, l0, l1, a)
		}
	}
	e = 0
	*B(p.Add(c, base.MemoryEA32(m, u(l0+a), 0, 1))) = b(e)
	return l0
}
func Fn13174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, c, h, k, d i
	var l, n, e j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = Fn28755(m, l0+24, l1, l2, l3, g, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c != 0 {
	} else {
		l = j(*U(p.Add(a, v(u(l0))+28)))
		k = *I(p.Add(a, v(u(l0))+44))
		n = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 88, 4))))
		e = l * n
		if base.I32_wrap_i64(j(v(e)>>32)) != 0 {
			d = -1
		} else {
			d = base.I32_wrap_i64(e)
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = d
	}
	m.G0 = b + 16
	return c
}
func Fn13328(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var c, e, b f
	var g, h, k, l, n, d, o, q i
	var r j
	c = f(1)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	r = m.T0[h].(func(*base.Module, i) j)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if r != l2 {
		b = c
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(d)>>3))), 0, 1))))
	if i(u(o)>>(uint(d&7)%32))&1 != 0 {
		b = c
		goto b
	}
	e = Fn13329(m, l0, l5, f(0.1))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = base.F32_sub(f(1), e)
b:
	return b
a:
	return f(0)
}
func Fn13351(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, g, h, k, d, l, n, o, q, r, s, e i
	var t, f j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1690, 1))))
	if h == 0 {
		goto a
	}
	e = 1
	f = 0
b:
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	return f
a:
	k = *I(p.Add(a, v(u(l0))+160))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	t = m.T0[n].(func(*base.Module, i) j)(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		q = *I(p.Add(a, v(u(l0))+160))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
		e = s
		f = t
		goto b
	}
	return 0
}
func Fn13353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, d, k, l, n, o, q, r, s, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1690, 1))))
	if h == 0 {
		goto a
	}
	e = 0
	f = 1
b:
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	return e
a:
	j = *I(p.Add(a, v(u(l0))+160))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 152, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		q = *I(p.Add(a, v(u(l0))+160))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
		e = n
		f = s
		goto b
	}
	return 0
}
func Fn13354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, d, k, l, n, o, q, r, s, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1690, 1))))
	if h == 0 {
		goto a
	}
	e = 0
	f = 1
b:
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	return e
a:
	j = *I(p.Add(a, v(u(l0))+160))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 144, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		q = *I(p.Add(a, v(u(l0))+160))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
		e = n
		f = s
		goto b
	}
	return 0
}
func Fn13356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, d, k, l, n, o, q, r, s, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1690, 1))))
	if h == 0 {
		goto a
	}
	e = 0
	f = 1
b:
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	return e
a:
	j = *I(p.Add(a, v(u(l0))+160))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 160, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		q = *I(p.Add(a, v(u(l0))+160))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
		e = n
		f = s
		goto b
	}
	return 0
}
func Fn13423(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if c != 0 {
		goto d
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 672, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(l0))+106)))
	if h&1 == 0 {
		goto c
	}
a:
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	l = Fn28892(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 7 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+144))
	Fn28930(m, o, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 1))) = b(r)
	goto a
d:
	j = i(*B(p.Add(a, v(u(l0))+106)))
	if j != 0 {
		goto a
	}
	goto c
b:
	return
}
func Fn13429(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, c, l, n, d, o, q, g, r, s, f, t, h i
	var w j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if e == 0 {
		goto a
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(k)
	c = l0 + 144
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 152, 4)))
	d = m.T0[n].(func(*base.Module, i, i) i)(m, e, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+120))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if d == c {
		goto a
	}
	if g&1 != 0 {
		goto a
	}
	if c == d {
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = w
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = r
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(s)
	f = 20
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = t
	h = f + 4
	if h != 56 {
		f = h
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0 + 164
a:
	return base.B2i32(e != 0)
b:
	return 0
}
func Fn13723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, k, d, l, n, o, q, r i
	var e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 520, 4)))
	b = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 56
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if k != 0 {
		goto b
	}
	d = l0 + 112
c:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13055(m, b+c, base.I32_wrap_i64(e), base.I32_wrap_i64(j(v(e)>>32)), l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
b:
	d = l0 + c
	goto c
}
func Fn13796(m *base.Module) {
	a := m.M
	var c, d, e, f i
	_ = e
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17820964, 4))) = 4
	*I(p.Add(a, k[8])) = 878768
	d = *I(p.Add(a, k[9]))
	*I(p.Add(a, base.MemoryEA(m, 0, 17820968, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, 0, 17820976, 1))) = b(c)
	*I(p.Add(a, k[10])) = c
	e = Fn9255(m, 7155, c, 1024)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8))) = 0
	return
}
func Fn13976(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn13999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14107(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14325(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, g, h, j, c, e, k, l, n, o i
	_, _ = h, n
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+76)) = d
	if b == d {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+72))
	e = 0
	*I(p.Add(a, v(u(l0))+72)) = e
	if c == e {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn14337(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, g, h, j, c, e, k, l, n, o i
	_, _ = h, n
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = d
	if b == d {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+68))
	e = 0
	*I(p.Add(a, v(u(l0))+68)) = e
	if c == e {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn14339(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h j
	var k, c, l, n, d, o, q, r, s i
	e = Fn7923(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	d = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(q)
b:
	f = Fn7923(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 1
		*B(p.Add(a, v(u(l0))+32)) = b(s)
		g = *J(p.Add(a, v(u(l0))+40))
		*J(p.Add(a, v(u(l0))+40)) = f - e + g
		h = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = h + 1
		return d
	}
a:
	return 0
}
func Fn14432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn14537(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, j, k i
	_ = j
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 1))))
	if -1 < d {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+88))
	f = *I(p.Add(a, v(u(l0))+96))
	Fn9018(m, e, f&2147483647)
	a = m.M
a:
	b = *I(p.Add(a, v(u(l0))+72))
	c = 0
	*I(p.Add(a, v(u(l0))+72)) = c
	if b == c {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	Fn9018(m, l0, 104)
	a = m.M
	return
c:
	return
}
func Fn14538(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h j
	var k, c, l, n, o, q, r, s i
	d = Fn7923(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	*J(p.Add(a, v(u(l0))+80)) = e + 1
	c = *I(p.Add(a, v(u(l0))+72))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = Fn7923(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 1
		*B(p.Add(a, v(u(l0))+32)) = b(s)
		g = *J(p.Add(a, v(u(l0))+40))
		*J(p.Add(a, v(u(l0))+40)) = f - d + g
		h = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = h + 1
		return o
	}
a:
	return 0
}
func Fn14553(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, j, k i
	_ = j
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < d {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+24))
	f = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, e, f&2147483647)
	a = m.M
a:
	b = *I(p.Add(a, v(u(l0))+8))
	c = 0
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	Fn9018(m, l0, 40)
	a = m.M
	return
c:
	return
}
func Fn14554(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j, k i
	_ = j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+152)) = 0
b:
	e = *I(p.Add(a, v(u(l0))+136))
	if e == 0 {
		goto c
	}
	Fn14555(m, l0+128, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, v(u(l0))+72))
	c = 0
	*I(p.Add(a, v(u(l0))+72)) = c
	if b == c {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	return l0
a:
	return 0
}
func Fn14658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, j, k, e i
	f = m.G0
	b = Fn26321(m, l0, l1, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		e = 1
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if c != 0 {
		goto c
	}
	d = 0
d:
	Fn26325(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = d
b:
	return e
a:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 194, 1))))
	d = i(u(h&8) >> 3)
	goto d
e:
	return 0
}
func Fn14663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, g, h, j, f, k, d, l, c i
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	if l1 != 127 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1724, 4)))
	if e != 0 {
		d = e
		goto b
	}
	g = Fn26320(m, l0, 17710116)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	d = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	c = l
a:
	return c
d:
	if 125 < u(l1+-1) {
		c = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 17821104, 4)))
	f = Fn14662(m, l0, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if f == 0 {
		c = b
		goto a
	}
	d = f
	goto b
c:
	return 0
}
func Fn14676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, j, d, l, n, o i
	_ = l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	g = *I(p.Add(a, v(u(l0))+v(k[11])))
	if g < 0 {
		goto c
	}
	c = l0 + 4604
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+h*36)), 0, 4)))
	if j == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if d == 0 {
		goto e
	}
	l = m.T0[d].(func(*base.Module, i, i) i)(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
e:
	Fn27270(m, l0, b, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	return 0
c:
	c = f
	goto d
b:
	return 0
}
func Fn14765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, k, l, n, o, d i
	var q, r, s j
	_, _ = h, l
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if e != 0 {
		d = 0
		goto a
	}
	b = 17820852
	f = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if f&15 != 0 {
		goto b
	}
	c = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if g == c {
		goto c
	}
b:
	h = Fn9547(m, b, 0)
	a = m.M
c:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1208, 8)))
	r = *J(p.Add(a, v(u(l1))+1200))
	s = *J(p.Add(a, v(u(l1))+1192))
	k = *I(p.Add(a, v(u(l1))+1184))
	l = Fn9550(m, 17820852)
	a = m.M
	n = Fn52095(m, l1, s, k, r, q)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	d = base.B2i32(n == 0)
a:
	return d
d:
	return 0
}
func Fn14835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, s, c, t, g, h, E, F, j, w, k, x, G, d, l, b i
	var y, z, n, o, H, J, q, A, r, B, K, e, C, D i
	f = l0 + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto c
	}
	c = s
	t = f
d:
	g = c + 16
	h = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if E < F {
		d = h
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j < w {
		d = h
		goto a
	}
	if j <= w {
		goto e
	}
	l = 0
f:
	if l != 0 {
		goto g
	}
	b = c
h:
	if l != 0 {
		goto i
	}
	y = 0
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4)))
	if z != 0 {
		c = z
		t = b
		goto d
	}
	if b == f {
		goto c
	}
	n = b + 16
	o = 1
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if H < J {
		e = o
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if q < A {
		e = o
		goto b
	}
	if q <= A {
		goto k
	}
	C = 0
l:
	if C == 0 {
		D = b
		goto m
	}
c:
	D = f
m:
	return D
a:
	l = d
	goto f
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if k < x {
		d = h
		goto a
	}
	if x < k {
		d = 0
		goto a
	}
	G = Fn9463(m, c+28, l1+12, k+j)
	a = m.M
	d = i(u(G) >> 31)
	goto a
g:
	b = t
	goto h
i:
	y = 4
	goto j
b:
	C = e
	goto l
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if r < B {
		e = o
		goto b
	}
	if B < r {
		e = 0
		goto b
	}
	K = Fn9463(m, l1+12, b+28, r+q)
	a = m.M
	e = i(u(K) >> 31)
	goto b
}
func Fn14958(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == c {
	} else {
		a = c + -12
		for {
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+11)), 0, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				f = *I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4)))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			if a != l1 {
				a = a + -12
				continue
			}
			break
			break
		}
	}
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
}
func Fn15019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, e, j, k, l, n, d, o, q, r, s, f, t, w, x i
	var y, z, g, A, C, D i
	_, _, _, _, _ = k, n, y, C, D
	c = l0 + 132
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if h&15 != 0 {
		goto c
	}
	e = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if j == e {
		goto d
	}
c:
	k = Fn9547(m, c, 0)
	a = m.M
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	*I(p.Add(a, v(u(l0))+204)) = l + 1
	n = Fn9550(m, c)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if d != 0 {
		goto e
	}
	f = 0
f:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))))
	if t != 1 {
		goto g
	}
	w = 0
	*B(p.Add(a, v(u(c))+80)) = b(w)
	x = *I(p.Add(a, v(u(c))+76))
	if x != 0 {
		goto a
	}
b:
	D = Fn9550(m, c)
	a = m.M
	return f
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto f
	}
	return 0
a:
	C = Fn9517(m, l0+156)
	a = m.M
	goto b
g:
	y = Fn9546(m, c)
	a = m.M
	z = *I(p.Add(a, v(u(c))+72))
	g = z + -1
	*I(p.Add(a, v(u(c))+72)) = g
	if g != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(c))+76))
	if A == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15282(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, e, c, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		b = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		h = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if b == l0 {
		} else {
			c = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				Fn9018(m, c, 24)
				a = m.M
				if f != l0 {
					c = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn15466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 9964328
	*I(p.Add(a, u(l0))) = 9962936
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = -1
	*J(p.Add(a, v(u(l0))+28)) = -4294967296
	*J(p.Add(a, v(u(l0))+20)) = 0
	*J(p.Add(a, v(u(l0))+8)) = b
	*I(p.Add(a, v(u(l0))+16)) = 9964312
	*I(p.Add(a, v(u(l0))+4)) = 9964292
	*I(p.Add(a, u(l0))) = 9964268
	return l0
}
func Fn15663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == c {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
		if g != 1 {
		} else {
			d = 0
			*I(p.Add(a, v(u(l0))+12)) = d
			*B(p.Add(a, v(u(l0))+16)) = b(d)
			Fn9058(m, c)
			a = m.M
		}
		e = 0
		*B(p.Add(a, v(u(l0))+16)) = b(e)
		*I(p.Add(a, v(u(l0))+12)) = e
		*I(p.Add(a, v(u(l0))+4)) = l2
		*I(p.Add(a, u(l0))) = l1
		*I(p.Add(a, v(u(l0))+8)) = f
	}
	return
}
func Fn15664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l1 == c {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
		if g != 1 {
		} else {
			d = 0
			*I(p.Add(a, v(u(l0))+32)) = d
			*B(p.Add(a, v(u(l0))+36)) = b(d)
			Fn9058(m, c)
			a = m.M
		}
		e = 0
		*B(p.Add(a, v(u(l0))+36)) = b(e)
		*I(p.Add(a, v(u(l0))+32)) = e
		*I(p.Add(a, v(u(l0))+24)) = l2
		*I(p.Add(a, v(u(l0))+20)) = l1
		*I(p.Add(a, v(u(l0))+28)) = f
	}
	return
}
func Fn15665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l1 == c {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
		if g != 1 {
		} else {
			d = 0
			*I(p.Add(a, v(u(l0))+52)) = d
			*B(p.Add(a, v(u(l0))+56)) = b(d)
			Fn9058(m, c)
			a = m.M
		}
		e = 0
		*B(p.Add(a, v(u(l0))+56)) = b(e)
		*I(p.Add(a, v(u(l0))+52)) = e
		*I(p.Add(a, v(u(l0))+44)) = l2
		*I(p.Add(a, v(u(l0))+40)) = l1
		*I(p.Add(a, v(u(l0))+48)) = f
	}
	return
}
func Fn15676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, d, g, h, k, l i
	var n j
	e = m.G0
	if l0 == l1 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto c
	}
	f = Fn15674(m, b)
	a = m.M
	Fn9018(m, f, 20)
	a = m.M
c:
	*I(p.Add(a, v(u(l0))+4)) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto a
	}
	d = Fn9012(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn15671(m, d, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = h
a:
	return l0
d:
	l = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, d, 20)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
b:
	return 0
	goto b
}
func Fn15749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, y, r, e, j, s, z, b, k, A, C, f, l, D, E, F i
	var g, n, G, H, J, t, o, w, K, L, c, N, q, x, h i
	d = 0
	y = m.G0
	r = 16
	e = y - r
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = d
	j = 1
	s = 12
	z = m.G0
	b = z - r
	m.G0 = b
	k = Fn52295(m, l0, 10, d, 255, b+s)
	a = m.M
	if k == d {
		c = d
	} else {
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
		if A != 46 {
			c = d
		} else {
			C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			*I(p.Add(a, v(u(b))+12)) = C << 24
			f = 0
			l = Fn52295(m, k+1, 10, f, 255, b+8)
			a = m.M
			if l == f {
				c = f
			} else {
				D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
				if D != 46 {
					c = f
				} else {
					E = *I(p.Add(a, v(u(b))+12))
					F = *I(p.Add(a, v(u(b))+8))
					*I(p.Add(a, v(u(b))+12)) = E + F<<16
					g = 0
					n = Fn52295(m, l+1, 10, g, 255, b+8)
					a = m.M
					if n == g {
						c = g
					} else {
						G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
						if G != 46 {
							c = g
						} else {
							H = *I(p.Add(a, v(u(b))+12))
							J = *I(p.Add(a, v(u(b))+8))
							t = 8
							*I(p.Add(a, v(u(b))+12)) = H + J<<(uint(t)%32)
							o = 0
							w = Fn52295(m, n+1, 10, o, 255, b+t)
							a = m.M
							if w == o {
								c = o
							} else {
								K = *I(p.Add(a, v(u(b))+8))
								L = *I(p.Add(a, v(u(b))+12))
								*I(p.Add(a, base.MemoryEA(m, v(u(e+s)), 0, 4))) = K + L
								c = w
							}
						}
					}
				}
			}
		}
	}
	m.G0 = b + 16
	if c == 0 {
		h = j
	} else {
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		if N != 0 {
			h = j
		} else {
			q = *I(p.Add(a, v(u(e))+12))
			x = -1
			if q+x|q != x {
				h = j
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
				h = 0
			}
		}
	}
	m.G0 = e + 16
	return h
}
func Fn15785(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, e, c, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		b = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		h = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if b == l0 {
		} else {
			c = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				Fn9018(m, c, 12)
				a = m.M
				if f != l0 {
					c = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn16197(m *base.Module, l0 int32, l1 int32) int32 {
	var c, a, b, d, e, f, g, h, k, l, n i
	var o j
	_, _ = h, l
	c = m.G0
	a = c - 80
	m.G0 = a
	b = Fn16184(m, a+4, l0, l1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn16188(m, b)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn16185(m, b)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = a + 80
	return e
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn16185(m, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn16507(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, g, h, j, c, e, k, l, n, o i
	_, _ = h, n
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = d
	if b == d {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+12))
	e = 0
	*I(p.Add(a, v(u(l0))+12)) = e
	if c == e {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn16547(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, g, h, j, c, e, k, l, n, o i
	_, _ = h, n
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = d
	if b == d {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+8))
	e = 0
	*I(p.Add(a, v(u(l0))+8)) = e
	if c == e {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn16574(m *base.Module, l0 int32) {
	a := m.M
	var c, h, b, d, e, j, k, l, f, g, n, o, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+16))
	b = h
	d = c * 56
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	m.T0[k].(func(*base.Module, i))(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = d + -56
	if f != 0 {
		b = b + 56
		d = f
		goto b
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	m.T0[o].(func(*base.Module, i))(m, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
c:
	return
}
func Fn16626(m *base.Module, l0 int32) {
	a := m.M
	var c, h, b, d, e, j, k, l, f, g, n, o, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+16))
	b = h
	d = c * 56
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	m.T0[k].(func(*base.Module, i))(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = d + -56
	if f != 0 {
		b = b + 56
		d = f
		goto b
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	m.T0[o].(func(*base.Module, i))(m, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
c:
	return
}
func Fn16639(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, g, h, j, c, e, k, l, n, o i
	_, _ = h, n
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = d
	if b == d {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+12))
	e = 0
	*I(p.Add(a, v(u(l0))+12)) = e
	if c == e {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn16649(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, g, h, j, c, e, k, l, n, o i
	_, _ = h, n
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = d
	if b == d {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l0))+12))
	e = 0
	*I(p.Add(a, v(u(l0))+12)) = e
	if c == e {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn16768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k i
	var d j
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*J(p.Add(a, u(b))) = d
	c = Fn16687(m, l0, l1, b, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 764, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, l0, l1)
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
}
func Fn16778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l i
	var n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if b != 2 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	n = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, v(u(l0))+106)))
	if f != 1 {
		goto c
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
b:
	k = Fn13073(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
c:
	g = Fn27290(m, n, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn16896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k i
	var d j
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*J(p.Add(a, u(b))) = d
	c = Fn16687(m, l0, l1, b, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 764, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, l0, l1)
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
}
func Fn16909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k i
	var d j
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*J(p.Add(a, u(b))) = d
	c = Fn16687(m, l0, l1, b, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 764, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, l0, l1)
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
}
func Fn16993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, b, d, j, e, k, l, f, n, g, o i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if h < 1 {
		goto a
	}
	c = 0
	b = c
	d = c
b:
	j = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 772, 4)))
	f = m.T0[l].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if f != 0 {
		goto d
	}
	g = d + 1
	o = *I(p.Add(a, v(u(l0))+212))
	if !(o <= g) {
		b = b + 4
		d = g
		goto b
	}
a:
	return 0
d:
	return f
c:
	return 0
}
func Fn17126(m *base.Module, l0 int32) int64 {
	a := m.M
	var aI, k, F, aJ, n, aK, o, s, aL, ad, q, t, G, w, H, ae i
	var c, r, f, b, af, ag, ah, J, ai, aj, ak, aM, K, x, al, L i
	var y, N, z, aN, am, O, P, A, Q, R, C, aO, an, ao, S, d i
	var e, ap, T, aq, V, W, ar, aP, as, g, D, E, X, at, aQ, Y i
	var au, Z, aR, av, aa, aS, aw, l, ax, ay, ab, az i
	var aT, aA, aB, aC, aD, ac, aE, aF, aG, h, aH j
	aI = m.G0
	k = aI - 16
	m.G0 = k
	F = Fn16855(m, l0, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto l
	}
	if F != 0 {
		goto m
	}
	aH = 0
n:
	m.G0 = k + 16
	return aH
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = n + aK
	o = k + 8
	s = k + 12
	aL = m.G0
	ad = aL - 16
	if o != 0 {
		goto o
	}
	q = n
p:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t == 9 {
		goto d
	}
	if t == 32 {
		goto d
	}
	if t == 0 {
		goto q
	}
	c = ad + 12
	r = q
	f = t
	b = q + 65535
r:
	if f != 45 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	af = r + 1
	if af == b {
		l = c
		goto a
	}
	J = af
	ai = 8
	aj = 368547758
	ak = 92233720
t:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	K = aM
	x = J
	al = ai
	L = aj
	y = ak
u:
	if K&255 != 48 {
		goto v
	}
	N = x
w:
	z = N + 1
	if z != b {
		goto x
	}
	ab = 0
	az = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = az
	if f == 45 {
		goto z
	}
	aG = base.I64_extend_i32_u(ab)
A:
	h = aG
b:
	aH = h
	goto n
l:
	return 0
e:
	ab = ax
	az = ay
	goto y
c:
	*I(p.Add(a, u(s))) = 34
	if f == 45 {
		goto B
	}
	aF = -1
C:
	h = aF
	goto b
f:
	h = aE
	goto b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 33
	aE = 0
	goto f
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n == G {
		l = o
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
	ae = w + 1
	if ae != G {
		w = ae
		goto D
	}
	l = o
	goto a
q:
	l = ad + 12
	goto a
d:
	q = q + 1
	goto p
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 0
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ag != 43 {
		K = ag
		x = r
		al = 15
		L = 737095516
		y = 184467440
		goto u
	}
	ah = r + 1
	if ah == b {
		l = c
		goto a
	}
	J = ah
	ai = 15
	aj = 737095516
	ak = 184467440
	goto t
g:
	if u(b) < u(P) {
		goto F
	}
	Q = P
G:
	if A == Q {
		d = O
		e = A
		goto H
	}
	R = O
	C = A
I:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	an = (aO + -48) & 255
	if 9 < u(an) {
		ax = R
		ay = C
		goto e
	}
	ao = R*10 + an
	S = C + 1
	if S != Q {
		R = ao
		C = S
		goto I
	}
	d = ao
	e = S
H:
	if e == b {
		ax = d
		ay = e
		goto e
	}
	ap = e + 9
	if u(b) < u(ap) {
		goto J
	}
	T = ap
K:
	aq = 0
	V = aq
	W = aq
L:
	ar = e + V
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	as = (aP + -48) & 255
	if 9 < u(as) {
		X = ar
		at = W
		goto M
	}
	g = W*10 + as
	D = V + 1
	E = e + D
	if E != T {
		V = D
		W = g
		goto L
	}
	if T != b {
		goto N
	}
	if D == 9 {
		goto h
	}
	X = E
	at = g
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = X
	aT = j(*U(p.Add(a, base.MemoryEA(m, v(u((X-e)<<2)), 14720672, 4))))
	aA = aT*base.I64_extend_i32_u(d) + base.I64_extend_i32_u(at)
	if f == 45 {
		goto O
	}
	aB = aA
P:
	h = aB
	goto b
v:
	am = K + -48
	if 9 < u(am&255) {
		l = c
		goto a
	}
	O = am & 255
	P = x + 9
	A = x + 1
	goto g
Q:
	O = 0
	P = N + 10
	A = z
	goto g
x:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aN == 48 {
		N = z
		goto w
	}
	goto Q
F:
	Q = b
	goto G
J:
	T = b
	goto K
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Z
	ac = base.I64_extend_i32_u(g)*10 + base.I64_extend_i32_u(d)*10000000000 + base.I64_extend_i32_u(Y)&255
	if f != 45 {
		aE = ac
		goto f
	}
	if 9223372036854775808 < v(ac) {
		goto c
	}
	h = 0 - ac
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = E
	aC = base.I64_extend_i32_u(d)*1000000000 + base.I64_extend_i32_u(g)
	if f == 45 {
		goto R
	}
	aD = aC
S:
	h = aD
	goto b
N:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Y = aQ + -48
	if 9 < u(Y&255) {
		goto h
	}
	au = e + D
	Z = au + 1
	if Z == b {
		goto i
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	av = aR + -48
	if 9 < u(av&255) {
		goto i
	}
	aa = au + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aa
	if aa == b {
		goto T
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if u((aS+-48)&255) < 10 {
		goto c
	}
	if u(d) <= u(y) {
		goto j
	}
	goto c
O:
	aB = 0 - aA
	goto P
j:
	aw = av + Y*10
	if d != y {
		goto k
	}
	if u(L) < u(g) {
		goto c
	}
	if g != L {
		goto k
	}
	if u(al) < u(aw&255) {
		goto c
	}
k:
	h = base.I64_extend_i32_u(g)*100 + base.I64_extend_i32_u(d)*100000000000 + base.I64_extend_i32_u(aw)&255
	goto b
T:
	if u(y) < u(d) {
		goto c
	}
	goto j
R:
	aD = 0 - aC
	goto S
B:
	aF = j(-9223372036854775807 - 1)
	goto C
z:
	aG = base.I64_extend_i32_s(0 - ab)
	goto A
}
func Fn17165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, k, l, d i
	var n, e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = Fn9863(m, g, l1, 8, 1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c != 0 {
	} else {
		k = 0
		*B(p.Add(a, v(u(l0))+104)) = b(k)
		*J(p.Add(a, v(u(l0))+48)) = 4294967301
		*I(p.Add(a, v(u(l0))+44)) = 15078284
		l = 8
		*B(p.Add(a, v(u(l0))+98)) = b(l)
		n = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
		e = n * 21
		if base.I32_wrap_i64(j(v(e)>>32)) != 0 {
			d = -1
		} else {
			d = base.I32_wrap_i64(e)
		}
		*I(p.Add(a, v(u(l0))+80)) = d
	}
	return c
}
func Fn17272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, b, l, n, o, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	if j == 3 {
		c = 1
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if k != 1 {
		goto c
	}
	b = 0
	Fn52178(m, 3158, b, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 1
	}
a:
	return 0
b:
	return c
c:
	n = Fn17267(m, f, l3, l4, l5, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn17342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q i
	_, _, _, _ = c, j, l, o
	c = Fn28764(m, l2, 1475751, 5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn28764(m, l2, 1514027, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn28764(m, l2, 262054, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9813(m, l2, 41)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn17584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, e, f, c, j, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	if l2 != 0 {
		e = l2
		f = 0
		goto a
	}
	d = Fn9012(m, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = d
	f = d
a:
	c = Fn9055(m, 32)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
		*I(p.Add(a, v(u(l0))+4)) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
		*J(p.Add(a, v(u(c))+16)) = 0
		g = 1
		*B(p.Add(a, v(u(c))+12)) = b(g)
		*I(p.Add(a, v(u(c))+8)) = g
		*I(p.Add(a, u(c))) = c + 16
		return l0
	}
b:
	return 0
}
func Fn17611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, j, k i
	_ = j
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if u(e-c) < 200 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 200
	b = c
c:
	if b == 0 {
		goto d
	}
	j = Fn17581(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	return b
b:
	f = Fn52150(m, l0, 200)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto c
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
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
}
func Fn17622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, k, b, d i
	var e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = *I(p.Add(a, v(u(l0))+44))
	if 23 < f-c {
		b = c
		goto a
	}
	Fn17616(m, l0+32, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+44))
	b = k
a:
	*I(p.Add(a, v(u(l0))+44)) = b + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	*J(p.Add(a, u(b))) = base.I64_extend_i32_s(l1)
	if -1 < l1 {
		goto c
	}
	d = 182
d:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(d)
	return 1
b:
	return 0
c:
	d = 502
	goto d
}
func Fn17623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, k, b, d i
	var e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = *I(p.Add(a, v(u(l0))+44))
	if 23 < f-c {
		b = c
		goto a
	}
	Fn17616(m, l0+32, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+44))
	b = k
a:
	*I(p.Add(a, v(u(l0))+44)) = b + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	*J(p.Add(a, u(b))) = base.I64_extend_i32_u(l1)
	if -1 < l1 {
		goto c
	}
	d = 470
d:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(d)
	return 1
b:
	return 0
c:
	d = 502
	goto d
}
func Fn17681(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var aJ, d, c, r, X, Y, Z, aa, ab, aK, A, aL, C, aM, D, aN i
	var ac, ad, ae, E, F, af, x, aO, ag, aP, ah, aQ, G, aR, K, aS i
	var s, aT, aU, aV, L, y, ai, aj, l, n, ak, f, al, N, am, an i
	var ao, ap, aq, aW, ar, aX, aY, as, aZ, a0, O, a1, P, a2, Q, a3 i
	var R, a4, S, a5, T, a6, k, a7, a8, a9, ba, bb, t, bc, bd, U i
	var be, bf, bg, at, bh, bi, e, V, au, bj, g, bk, W, bl, bm, z i
	var av, o, q, bn, bo, aw, bp, bq, ax, ay, br, az, aA, bs, bt, bu i
	var w, bv, aB, bw i
	var aC, aD, aE, aF, aG, aH, aI j
	aJ = m.G0
	d = aJ - 64
	m.G0 = d
	c = d + 32
	if 99999999 < v(l2) {
		goto c
	}
	r = base.I32_wrap_i64(l2)
	if 9999 < v(l2) {
		goto d
	}
	X = 100
	Y = base.I32_div_u_s(r, X)
	Z = 1
	aa = Y << (uint(Z) % 32)
	ab = (r - Y*X) << (uint(Z) % 32)
	if v(l2) < 1000 {
		goto e
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aK)
	A = d + 33
f:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aL)
	C = A + 1
g:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aM)
	D = C + 1
h:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aN)
	w = D + 1
a:
	bv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(bv)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = l2
	aB = d + 32
	*J(p.Add(a, v(u(d))+16)) = base.I64_extend_i32_s(w - aB)
	*I(p.Add(a, v(u(d))+8)) = aB
	Fn17725(m, l0, l1, d+8, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto i
	}
	m.G0 = d + 64
	return
c:
	if 9999999999999999 < v(l2) {
		goto j
	}
	aC = 100000000
	aD = base.I64_div_u_s(l2, aC)
	L = base.I32_wrap_i64(aD)
	y = 10000
	ai = base.I32_div_u_s(L, y)
	aj = L - ai*y
	l = 65535
	n = 100
	ak = base.I32_div_u_s(aj&l, n)
	f = 1
	al = (aj - ak*n) & l << (uint(f) % 32)
	N = base.I32_wrap_i64(l2 - aD*aC)
	am = base.I32_div_u_s(N, y)
	an = N - am*y
	ao = base.I32_div_u_s(an&l, n)
	ap = ak << (uint(f) % 32)
	aq = 1000000
	aW = base.I32_div_u_s(L, aq)
	ar = aW << (uint(f) % 32)
	aX = base.I32_div_u_s(N, aq)
	aY = base.I32_rem_u_s(ai&l, n)
	as = aY << (uint(f) % 32)
	aZ = base.I32_rem_u_s(am&l, n)
	if v(l2) < 1000000000000000 {
		goto k
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a0)
	O = d + 33
l:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(a1)
	P = O + 1
m:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(a2)
	Q = P + 1
n:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(a3)
	R = Q + 1
o:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(a4)
	S = R + 1
p:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(a5)
	T = S + 1
q:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(a6)
	k = T + 1
r:
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u((an-ao*n)&l<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 7, 2))) = h(a7)
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(k))+5)) = h(a8)
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aZ<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(k))+3)) = h(a9)
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(k))+1)) = h(ba)
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 10039569, 1))))
	*B(p.Add(a, u(k))) = b(bb)
	w = k + 9
	goto a
d:
	ac = 10000
	ad = base.I32_div_u_s(r, ac)
	ae = r - ad*ac
	E = 65535
	F = 100
	af = base.I32_div_u_s(ae&E, F)
	x = 1
	aO = base.I32_div_u_s(r, i(1000000))
	ag = aO << (uint(x) % 32)
	aP = base.I32_rem_u_s(ad&E, F)
	ah = aP << (uint(x) % 32)
	if v(l2) < 10000000 {
		goto s
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aQ)
	G = d + 33
t:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aR)
	K = G + 1
u:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aS)
	s = K + 1
v:
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u((ae-af*F)&E<<(uint(x)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 3, 2))) = h(aT)
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(af<<(uint(x)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(s))+1)) = h(aU)
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 10039569, 1))))
	*B(p.Add(a, u(s))) = b(aV)
	w = s + 5
	goto a
w:
	if v(l2) < 10 {
		D = c
		goto h
	}
	C = c
	goto g
e:
	if v(l2) < 100 {
		goto w
	}
	A = c
	goto f
x:
	if v(l2) < 100000 {
		s = c
		goto v
	}
	K = c
	goto u
s:
	if v(l2) < 1000000 {
		goto x
	}
	G = c
	goto t
j:
	aE = 10000000000000000
	aF = base.I64_div_u_s(l2, aE)
	aG = l2 - aF*aE
	t = base.I32_wrap_i64(aF)
	if 99999999999999999 < v(l2) {
		goto y
	}
	bc = t | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bc)
	e = d + 33
b:
	aH = 100000000
	aI = base.I64_div_u_s(aG, aH)
	V = base.I32_wrap_i64(aI)
	au = 1000000
	bj = base.I32_div_u_s(V, au)
	g = 1
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(bk)
	W = base.I32_wrap_i64(aG - aI*aH)
	bl = base.I32_div_u_s(W, au)
	bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(bl<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 2))) = h(bm)
	z = 10000
	av = base.I32_div_u_s(V, z)
	o = 65535
	q = 100
	bn = base.I32_rem_u_s(av&o, q)
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(bn<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(e))+2)) = h(bo)
	aw = base.I32_div_u_s(W, z)
	bp = base.I32_rem_u_s(aw&o, q)
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 2))) = h(bq)
	ax = V - av*z
	ay = base.I32_div_u_s(ax&o, q)
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(e))+4)) = h(br)
	az = W - aw*z
	aA = base.I32_div_u_s(az&o, q)
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 2))) = h(bs)
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u((ax-ay*q)&o<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(e))+6)) = h(bt)
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u((az-aA*q)&o<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))) = h(bu)
	w = e + 16
	goto a
z:
	if v(l2) < 1000000000 {
		k = c
		goto r
	}
	T = c
	goto q
A:
	if v(l2) < 10000000000 {
		goto z
	}
	S = c
	goto p
B:
	if v(l2) < 100000000000 {
		goto A
	}
	R = c
	goto o
C:
	if v(l2) < 1000000000000 {
		goto B
	}
	Q = c
	goto n
D:
	if v(l2) < 10000000000000 {
		goto C
	}
	P = c
	goto m
k:
	if v(l2) < 100000000000000 {
		goto D
	}
	O = c
	goto l
y:
	if !(999999999999999999 < v(l2)) {
		bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(t<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bd)
		e = d + 34
		goto b
	}
	U = base.I32_div_u_s(t, i(100))
	if !(9999999999999999999 < v(l2)) {
		be = U + 48
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(be)
		bf = base.I32_rem_u_s(t, i(100))
		bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(bf<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(bg)
		e = d + 35
		goto b
	}
	at = 1
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(U<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bh)
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u((t-U*100)&65535<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(bi)
	e = d + 36
	goto b
i:
	return
}
func Fn17789(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g, h, j i
	_, _ = c, e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038224
	c = Fn17566(m, l0+36)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8423(m, l0+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	Fn9018(m, l0, 56)
	a = m.M
	return
a:
	return
}
func Fn17793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, f, g i
	var h j
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = l3
	*I(p.Add(a, v(u(l0))+12)) = l3
	Fn17791(m, l0, l1, l0+12)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+28)) = l2
	*I(p.Add(a, v(u(l0))+24)) = l2
	h = *J(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = h
	f = i(*B(p.Add(a, v(u(l0))+20)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(f)
	if l4 != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l2
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(g)
	return
}
func Fn17878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if l1 <= -1 {
		goto c
	}
	f = Fn9012(m, l1<<1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 1
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
c:
	Fn9770(m)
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
}
func Fn17892(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10039220
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	*I(p.Add(a, u(l0))) = 10037968
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn17989(m *base.Module, l0 int32, l1 int32, l2 int64) {
	b := m.M
	var c, d j
	var e, f, g, a, k, h i
	if l2 == 0 {
		goto a
	}
	c = 0
b:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1+base.I32_wrap_i64(c)<<2)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 76, 4)))
	if f == 0 {
		goto c
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 92, 4)))
	a = g
d:
	Fn17990(m, l0, a, a+24)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	h = a + 48
	if h != g+f*48 {
		a = h
		goto d
	}
c:
	d = c + 1
	if d != l2 {
		c = d
		goto b
	}
a:
	return
e:
	return
}
func Fn18175(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
		*I(p.Add(a, u(l0))) = 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 12884901889
	return
}
func Fn18509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, j, k, d i
	e = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(e)
	f = *I(p.Add(a, v(u(l0))+44))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	c = g << 8
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			k = 251
			*B(p.Add(a, v(u(l0))+98)) = b(k)
		} else {
			j = 250
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		}
	} else {
		h = 15
		*B(p.Add(a, v(u(l0))+98)) = b(h)
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return d
}
func Fn18513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, j, k, d i
	e = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(e)
	f = *I(p.Add(a, v(u(l0))+44))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	c = g << 8
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			k = 251
			*B(p.Add(a, v(u(l0))+98)) = b(k)
		} else {
			j = 250
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		}
	} else {
		h = 15
		*B(p.Add(a, v(u(l0))+98)) = b(h)
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return d
}
func Fn18623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(c))+1689)))
	g = f | 32
	*B(p.Add(a, v(u(c))+1689)) = b(g)
	h = *I(p.Add(a, u(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	if d == 0 {
		goto a
	}
	if d != 0 {
		j = *I(p.Add(a, v(u(c))+236))
		base.MemoryFill(m, j, i(255), d)
		return
	}
a:
	return
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(k)
	l = i(*B(p.Add(a, v(u(c))+1689)))
	n = l & 223
	*B(p.Add(a, v(u(c))+1689)) = b(n)
	goto a
}
func Fn18666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, t, w, x, y, f, g, b, z, A, C, k, E, F i
	var l, n, G, H i
	var e, K, L, N, o, O, P, Q, q, R, S, h, T, U, V d
	var W j
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 4)))
	m.T0[w].(func(*base.Module, i, i, i))(m, c, l0, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if y != 1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	z = i(*B(p.Add(a, v(u(c))+4)))
	switch z {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
a:
	m.G0 = c + 16
	return 0
b:
	return 0
e:
	H = *I(p.Add(a, u(c)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 64, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(h, T)
	U = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(b))) = base.F64_add(h, U)
	V = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(h, V)
	goto a
d:
	G = *I(p.Add(a, u(c)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 64, 8)))
	q = base.F64_mul(e, Q)
	R = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, u(b))) = base.F64_add(q, R)
	S = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(q, S)
	goto a
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 97, 1))))
	if C != 0 {
		goto f
	}
	k = 8988
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+k)), 8, 4)))
	F = *I(p.Add(a, v(u(c))+8))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 1360, 8)))
	if base.F64_lt(base.F64_mul(e, base.F64_convert_i32_s(F)), base.F64_convert_i64_u(W)) != 0 {
		goto h
	}
	l = 40
i:
	K = *D(p.Add(a, base.MemoryEA(m, v(u(E+l)), 0, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	n = *I(p.Add(a, u(c)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_add(L, base.F64_add(base.F64_mul(N, d(0.1)), o))
	O = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(b))) = base.F64_add(base.F64_mul(e, o), O)
	P = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(P, base.F64_mul(K, base.F64_add(e, d(0))))
	goto a
f:
	k = 9000
	goto g
h:
	l = 24
	goto i
}
func Fn18998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, C, D, E, F, G, H, J, K, l, L, N, e, f, g, n i
	var o, b, O, P, Q, R, S, T, V, W, q, X, Y, Z, h, k i
	var r i
	var aa, ab, s, t, w, c, ac, ad, x, y, z, d j
	_ = Z
	if l1 == l0 {
		r = l0
		goto c
	}
	A = base.I32_div_s(l1-l0, i(96))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	switch C {
	case 0:
		goto d
	case 1, 3:
		goto e
	case 2:
		goto f
	default:
		w = 0
	}
g:
	c = w
a:
	e = l0
	f = A
h:
	g = i(u(f) >> 1)
	n = 96
	o = e + g*n
	b = o + 40
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	switch O {
	case 0:
		goto i
	case 1, 3:
		goto j
	case 2:
		goto k
	default:
		z = 0
	}
l:
	d = z
b:
	Z = base.B2i32(c < d)
	if c < d {
		goto m
	}
	h = o + n
n:
	if c < d {
		goto o
	}
	k = f + (g ^ -1)
p:
	if k != 0 {
		e = h
		f = k
		goto h
	}
	r = h
c:
	return r
f:
	G = *I(p.Add(a, v(u(l2))+20))
	H = *I(p.Add(a, v(u(l2))+16))
	J = *I(p.Add(a, v(u(l2))+8))
	K = *I(p.Add(a, v(u(l2))+4))
	if K != 0 {
		goto q
	}
	l = J * 24
r:
	L = *I(p.Add(a, v(u(l2))+12))
	ab = j(*U(p.Add(a, v(u(l2))+24)))
	s = base.I64_extend_i32_s(G|H<<6|(l+L)<<12)<<24 + ab
	N = i(*B(p.Add(a, v(u(l2))+28)))
	if N != 0 {
		goto s
	}
	t = s
t:
	w = t
	goto g
e:
	aa = Fn65699(m, l2)
	a = m.M
	c = aa
	goto a
d:
	D = *I(p.Add(a, u(l2)))
	E = *I(p.Add(a, v(u(l2))+4))
	F = *I(p.Add(a, v(u(l2))+8))
	c = base.I64_extend_i32_u((D*13+E)<<5|F) << 41
	goto a
q:
	l = 0
	goto r
s:
	t = 0 - s
	goto t
k:
	S = *I(p.Add(a, v(u(b))+20))
	T = *I(p.Add(a, v(u(b))+16))
	V = *I(p.Add(a, v(u(b))+8))
	W = *I(p.Add(a, v(u(b))+4))
	if W != 0 {
		goto u
	}
	q = V * 24
v:
	X = *I(p.Add(a, v(u(b))+12))
	ad = j(*U(p.Add(a, v(u(b))+24)))
	x = base.I64_extend_i32_s(S|T<<6|(q+X)<<12)<<24 + ad
	Y = i(*B(p.Add(a, v(u(b))+28)))
	if Y != 0 {
		goto w
	}
	y = x
x:
	z = y
	goto l
j:
	ac = Fn65699(m, b)
	a = m.M
	d = ac
	goto b
i:
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, v(u(b))+4))
	R = *I(p.Add(a, v(u(b))+8))
	d = base.I64_extend_i32_u((P*13+Q)<<5|R) << 41
	goto b
u:
	q = 0
	goto v
w:
	y = 0 - x
	goto x
m:
	h = e
	goto n
o:
	k = g
	goto p
}
func Fn19153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, a, g, d, e i
	if l0 == 0 {
		e = l1
		goto a
	}
	c = Fn9798(m, 200)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	return e
c:
	a = Fn10092(m, c, l0, l1)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 196, 4))) = d
		*I(p.Add(b, u(a))) = 9761284
		*I(p.Add(b, v(u(a))+188)) = 14814388
		*I(p.Add(b, v(u(a))+184)) = d
		*I(p.Add(b, v(u(a))+192)) = a + 188
		e = a
		goto a
	}
b:
	return 0
}
func Fn19186(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, c, d, j, k, l, n i
	_, _ = g, l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	d = 0
	*I(p.Add(a, v(u(l0))+124)) = d
	if c == d {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	Fn9018(m, l0, 136)
	a = m.M
	return
a:
	return
}
func Fn19349(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, g, h, d, e, k i
	var f j
	if l1 == -1 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
		c = b + l1<<3
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if g == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
			if h == l1 {
			} else {
				f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
				d = base.I32_wrap_i64(f)
				if d == 0 {
				} else {
					e = base.I32_wrap_i64(j(v(f)>>30)) & -4
					if e == 0 {
					} else {
						k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
						base.MemoryCopy(m, k, d, e)
					}
				}
				*I(p.Add(a, v(u(l0))+560)) = l1
			}
		}
	}
	return
}
func Fn20229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h i
	d = m.G0
	b = d - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1032, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	f = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1 + l2
	g = *I(p.Add(a, v(u(c))+4))
	Fn20227(m, g, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 32
	return 0
}
func Fn20271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, g, b, h, z, q, j, c, k, l, d, n, A, C, r, s i
	var t, w, e, f, D, E, F, x, G, H, y i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o == 0 {
		goto b
	}
	g = l3 - l2
	b = l1
	h = o
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if g != z {
		goto c
	}
	if g != 0 {
		goto e
	}
	x = 0
f:
	if x != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	return H
b:
	return 105
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	if y != 0 {
		b = b + 16
		h = y
		goto d
	}
	goto b
e:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if q == 0 {
		w = h
		goto g
	}
	j = l2 + 1
	c = h
	k = g + -1
	l = q
h:
	d = l & 255
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if n == 0 {
		e = c
		f = d
		goto a
	}
	if k == 0 {
		e = c
		f = d
		goto a
	}
	if l&255 == n {
		goto i
	}
	A = Fn9245(m, d)
	a = m.M
	C = Fn9245(m, n)
	a = m.M
	if A != C {
		e = c
		f = d
		goto a
	}
i:
	r = 1
	s = c + r
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if t != 0 {
		j = j + r
		c = s
		k = k + -1
		l = t
		goto h
	}
	w = s
g:
	e = w
	f = 0
a:
	D = Fn9245(m, f)
	a = m.M
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	F = Fn9245(m, E)
	a = m.M
	x = D - F
	goto f
}
func Fn20519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j, k i
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	c = Fn24044(m, 17827392, b+12, e, f, l0+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(b))+12))
	j = Fn7950(m, l1, 17827392, h)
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
}
func Fn20787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, k, l, n, o, d i
	var q j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 1
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
	*J(p.Add(a, v(u(c))+136)) = q | 128
	k = *I(p.Add(a, v(u(l1))+48))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = Fn20786(m, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn20895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, b, l, n, c, o, q, d i
	e = 1
	f = Fn20891(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = e
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	j = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4))) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 340, 4)))
	n = *I(p.Add(a, v(u(b))+336))
	c = Fn26140(m, k, b, l, n, 2, 1427773)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	if c == 0 {
		d = e
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = q
	d = 0
b:
	return d
a:
	return 0
}
func Fn21865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, j, k, l, c, e, n, o, q, r, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if l1 == 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	c = b
	e = d
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g != 0 {
		c = g
		e = f
		goto b
	}
	return q
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, b, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
c:
	return 0
}
func Fn21954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i, i, i))(m, b, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn9813(m, l2, 32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn26873(m, l1, l2, n, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
}
func Fn22375(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, h, j, k, c, l, n, o, q, r, e i
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(d)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if f&4 == d {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, 16777216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6216, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8964, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 628, 4)))
	q = Fn22358(m, c, c+5216, l, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		e = 1
		goto c
	}
a:
	e = 0
c:
	return e
b:
	return 0
}
func Fn22667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, d, g, j, k, l, e, n i
	_ = g
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < 0 {
		d = f
	} else {
		d = c
	}
	if u(l1) <= u(d) {
		if -1 < c {
			l = l1 & 127
			*B(p.Add(a, v(u(l0))+11)) = b(l)
			e = l0
		} else {
			*I(p.Add(a, v(u(l0))+4)) = l1
			k = *I(p.Add(a, u(l0)))
			e = k
		}
		n = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(e+l1<<1)), 0, 2))) = h(n)
		return
	}
	g = Fn22677(m, l0, l1-d, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	return
}
func Fn22701(m *base.Module, l0 int32, l1 int64) {
	b := m.M
	var d, a, c, e, f, g, h, k i
	var l j
	d = m.G0
	a = d - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = l1
	c = l0 + 48
	Fn8039(m, c)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn18596(m, a+8, l0+36, a, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn8040(m, c)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8040(m, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	goto a
}
func Fn22908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, d, b, o, q, e, f, g, r, h, s, t, k, w, x i
	var l j
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		if o == 0 {
		} else {
			q = *I(p.Add(a, v(u(b))+12))
			Fn22864(m, b, q)
			a = m.M
			e = 0
			*I(p.Add(a, v(u(b))+12)) = e
			f = *I(p.Add(a, v(u(b))+4))
			if f == e {
			} else {
				g = f << 2
				if g == 0 {
				} else {
					r = *I(p.Add(a, u(b)))
					base.MemoryFill(m, r, i(0), g)
				}
			}
			*I(p.Add(a, v(u(b))+20)) = 0
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if h == 0 {
	} else {
		Fn9058(m, h)
		a = m.M
		*I(p.Add(a, v(u(d))+4)) = 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 4)))
	t = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, u(c))) = l
	k = 1
	w = Fn22872(m, t, l1, c, k, s, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	m.G0 = c + 16
	return w
}
func Fn23101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, j i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != 2 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1604, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	*I(p.Add(a, u(b))) = f
	Fn52178(m, 1456, 0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	c = 0
	Fn52178(m, 1424, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
b:
	return
}
func Fn23171(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, f, k, g, h, j, l, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = *I(p.Add(a, v(u(l0))+24))
	if u(c) <= u(e) {
		b = e
	} else {
		*I(p.Add(a, v(u(l0))+44)) = c
		b = c
	}
	f = -1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if k&8 == 0 {
		d = f
	} else {
		g = *I(p.Add(a, v(u(l0))+16))
		if u(b) <= u(g) {
			h = g
		} else {
			*I(p.Add(a, v(u(l0))+16)) = b
			h = b
		}
		j = *I(p.Add(a, v(u(l0))+12))
		if u(h) <= u(j) {
			d = f
		} else {
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
			d = l
		}
	}
	return d
}
func Fn23175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, d, g, h, j, k, e, l i
	_ = g
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < 0 {
		d = f
	} else {
		d = c
	}
	if u(l1) <= u(d) {
		if -1 < c {
			k = l1 & 127
			*B(p.Add(a, v(u(l0))+11)) = b(k)
			e = l0
		} else {
			*I(p.Add(a, v(u(l0))+4)) = l1
			j = *I(p.Add(a, u(l0)))
			e = j
		}
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e+l1)), 0, 1))) = b(l)
		return
	}
	g = Fn23177(m, l0, l1-d, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	return
}
func Fn23265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if k != 3 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = l0 + 96
d:
	return
c:
	return
}
func Fn23279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, k, l, n, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	c = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
	h = *I(p.Add(a, v(u(l0))+28))
	if c == h+1 {
	} else {
		j = 1
		*B(p.Add(a, v(u(l0))+24)) = b(j)
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1352, 4)))
	if u(k) <= u(c) {
		d = 0
	} else {
		l = *I(p.Add(a, v(u(l1))+1348))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l+c<<2)), 0, 4)))
		d = n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = d
	return c
}
func Fn23360(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, j i
	d = l0 + -36
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10223168
	e = l0 + -28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto a
	}
	b = f
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*I(p.Add(a, u(e))) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, d, 48)
	a = m.M
	return
c:
	return
}
func Fn23420(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, j i
	d = l0 + -36
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10223168
	e = l0 + -28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto a
	}
	b = f
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*I(p.Add(a, u(e))) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, d, 52)
	a = m.M
	return
c:
	return
}
func Fn23830(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = h
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6588, 4)))
	*I(p.Add(a, v(u(b))+v(k[12]))) = c & -2
	if c&2 == 0 {
		goto a
	}
	Fn23831(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+v(k[12])))
	*I(p.Add(a, v(u(b))+v(k[12]))) = g & -3
a:
	h = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17902484), 4))), base.Ui32(i(1))))
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn23882(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 1 {
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10281964
	Fn15035(m, e+776, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return l0
b:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn23983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, g, h, l, n, o, q, r, s, j, k, e i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c == b {
		e = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f == 0 {
		e = b
		goto a
	}
	d = c
	g = f
b:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, h, l, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	return s
a:
	return e
e:
	e = 0
	goto a
d:
	j = d + 4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if k != 0 {
		d = j
		g = k
		goto b
	}
	goto e
c:
	return 0
}
func Fn24101(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, j, k, l, e, f, n, o, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
			if -1 < j {
			} else {
				k = *I(p.Add(a, v(u(b))+8))
				l = *I(p.Add(a, v(u(b))+16))
				Fn9018(m, k, l&2147483647)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, v(u(l0))+28))
	f = 0
	*I(p.Add(a, v(u(l0))+28)) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	n = *I(p.Add(a, v(u(l0))+12))
	Fn24139(m, l0, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	g = *I(p.Add(a, u(l0)))
	h = 0
	*I(p.Add(a, u(l0))) = h
	if g == h {
	} else {
		Fn9058(m, g)
		a = m.M
	}
	return l0
}
func Fn24124(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, d, l, n, o, q, r, e i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4288, 4)))
	if c == b {
		e = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.AtomicStore32_8(m, l0, i(3296), h)
	d = *I(p.Add(a, v(u(l0))+v(k[13])))
	if d == 0 {
		e = b
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(o))
	r = *I(p.Add(a, v(u(l0))+v(k[13])))
	e = r
a:
	return e
b:
	return 0
}
func Fn24176(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, d, l, n, o, q, r, e i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4288, 4)))
	if c == b {
		e = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.AtomicStore32_8(m, l0, i(3296), h)
	d = *I(p.Add(a, v(u(l0))+v(k[13])))
	if d == 0 {
		e = b
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(o))
	r = *I(p.Add(a, v(u(l0))+v(k[13])))
	e = r
a:
	return e
b:
	return 0
}
func Fn24581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, k, l, d i
	var n, o j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 1
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(c))+136)) = n | o
	k = Fn20765(m, l0+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn24586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, k, l, n, d i
	var o, q j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 1
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(c))+136)) = o | q
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	l = Fn20765(m, k, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn24594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, d, l, e i
	var n, o j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if h != 0 {
		c = 1
	} else {
		c = 2
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4))) = c
	k = *I(p.Add(a, v(u(l1))+4))
	d = Fn16390(m, k, 20000, b+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if d != 0 {
	} else {
		e = *I(p.Add(a, v(u(l1))+52))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		o = *J(p.Add(a, v(u(l0))+24))
		*J(p.Add(a, v(u(e))+136)) = n | o
	}
	m.G0 = b + 16
	return d
}
func Fn24912(m *base.Module, l0 int32, l1 int32, l2 int64) {
	b := m.M
	var c, d j
	var e, f, g, a, k, h i
	if l2 == 0 {
		goto a
	}
	c = 0
b:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1+base.I32_wrap_i64(c)<<2)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 76, 4)))
	if f == 0 {
		goto c
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 92, 4)))
	a = g
d:
	Fn24913(m, l0, a, a+24)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	h = a + 48
	if h != g+f*48 {
		a = h
		goto d
	}
c:
	d = c + 1
	if d != l2 {
		c = d
		goto b
	}
a:
	return
e:
	return
}
func Fn25105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, e, f, k, l, c, n, o, g, h, q, r i
	d = Fn25103(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if l2 == 0 {
	} else {
		if d != 0 {
		} else {
			e = 0
			f = e
			for {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				c = f + -1
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 364, 4)))
				g = c + o
				h = l + i(u(g)>>3)
				q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
				r = q & base.I32_rotl(i(-2), g&7)
				*B(p.Add(a, u(h))) = b(r)
				if e-l2 != c {
					f = c
					continue
				}
				break
				break
			}
		}
	}
	return d
}
func Fn25149(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j, k i
	_ = j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+88)) = 0
b:
	e = *I(p.Add(a, v(u(l0))+72))
	if e == 0 {
		goto c
	}
	Fn14555(m, l0+64, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, v(u(l0))+8))
	c = 0
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	return l0
a:
	return 0
}
func Fn25218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, j, g, c, k, h, l, n i
	_ = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if f == g {
		goto c
	}
	c = f
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == k {
		goto e
	}
	h = *I(p.Add(a, u(c)))
	if h != g {
		c = h
		goto d
	}
c:
	l = Fn25215(m, l0, l1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
e:
	if e != 0 {
		b = e
		goto b
	}
a:
	return
f:
	return
}
func Fn25219(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, a, d, g, h, j, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 600, 4)))
	a = c
c:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 236, 4)))
	g = *I(p.Add(b, v(u(a))+220))
	if g != f {
		goto a
	}
	h = *I(p.Add(b, v(u(a))+232))
	if h != 2 {
		goto a
	}
	j = Fn9471(m, a+224, l0+592)
	b = m.M
	if j == 0 {
		e = a
		goto d
	}
a:
	if d != 0 {
		a = d
		goto c
	}
b:
	e = 0
d:
	return e
}
func Fn25475(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, A, l, b, B, C, n, D, o, E, F, G, q, H, r, J i
	var K, L, h, s, N, c, O, P, t, Q, w, R, S, T, x, U i
	var y, V, W, X, j, z, e, Y, Z, f, g i
	_, _, _, _, _, _, _, _ = D, F, H, K, Q, S, U, W
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 228, 4))) = l0
	Fn25472(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = l0 + i(k[14])
	l = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17901400, 4)))
	if b == l {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if B != 0 {
		goto b
	}
	switch l {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	C = *I(p.Add(a, v(u(f))+4))
	s = C
h:
	*I(p.Add(a, v(u(f))+8)) = s + 8
b:
	g = l0 + i(k[15])
	N = 0
	c = *I(p.Add(a, k[16]))
	if c == N {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if O != 0 {
		goto c
	}
	switch i(1) {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	P = *I(p.Add(a, v(u(g))+4))
	z = P
k:
	*I(p.Add(a, v(u(g))+8)) = z + 8
c:
	e = Fn25476(m, d, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+68)) = e
	if e == 0 {
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4)))
	*I(p.Add(a, v(u(d))+64)) = Z
l:
	*I(p.Add(a, v(u(d))+76)) = e
	return base.B2i32(e == 0)
a:
	return 0
d:
	*I(p.Add(a, v(u(f))+4)) = h
	s = h
	goto h
g:
	q = b + 8
	H = Fn9546(m, q)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 124, 4)))
	*I(p.Add(a, v(u(r))+124)) = J + 1
	K = Fn9550(m, q)
	a = m.M
	L = *I(p.Add(a, v(u(b))+4))
	h = L
	goto d
f:
	n = b + 8
	D = Fn9546(m, n)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 124, 4)))
	*I(p.Add(a, v(u(o))+124)) = E + 1
	F = Fn9550(m, n)
	a = m.M
	G = *I(p.Add(a, u(b)))
	h = G
	goto d
e:
	*I(p.Add(a, v(u(g))+4)) = j
	z = j
	goto k
j:
	x = c + 8
	U = Fn9546(m, x)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 124, 4)))
	*I(p.Add(a, v(u(y))+124)) = V + 1
	W = Fn9550(m, x)
	a = m.M
	X = *I(p.Add(a, v(u(c))+4))
	j = X
	goto e
i:
	t = c + 8
	Q = Fn9546(m, t)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 124, 4)))
	*I(p.Add(a, v(u(w))+124)) = R + 1
	S = Fn9550(m, t)
	a = m.M
	T = *I(p.Add(a, u(c)))
	j = T
	goto e
}
func Fn25663(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, o, f, g j
	var a, k, d, q, l, r, s, n i
	e = 0
	a = Fn12990(m, l0)
	c = m.M
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = e
	k = 1
	*I(p.Add(c, v(u(a))+136)) = k
	*B(p.Add(c, v(u(a))+132)) = b(k)
	d = 0
	*I(p.Add(c, v(u(a))+128)) = d
	*I(p.Add(c, v(u(a))+112)) = d
	q = 8
	*B(p.Add(c, v(u(a))+98)) = b(q)
	*I(p.Add(c, u(a))) = 9918340
	*B(p.Add(c, v(u(a))+104)) = b(d)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = e
	o = j(*U(p.Add(c, base.MemoryEA(m, 88, 15078284, 4))))
	f = o * 21
	if base.I32_wrap_i64(j(v(f)>>32)) != 0 {
		l = -1
	} else {
		l = base.I32_wrap_i64(f)
	}
	*I(p.Add(c, v(u(a))+80)) = l
	r = 8
	*B(p.Add(c, v(u(a))+98)) = b(r)
	s = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 1))) = b(s)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	g = 0
	*J(p.Add(c, v(u(a))+144)) = g
	n = 1
	*I(p.Add(c, v(u(a))+80)) = n
	*H(p.Add(c, v(u(a))+103)) = h(n)
	*I(p.Add(c, u(a))) = 9756752
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = g
	return a
}
func Fn25700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, f, g, k, l, n, o, q, r, h, s, c i
	d = 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if j != 12 {
		c = d
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 1))))
		if e&16 != 0 {
			c = d
		} else {
			f = e | 32
			*B(p.Add(a, v(u(l1))+124)) = b(f)
			g = 0
			k = *I(p.Add(a, v(u(l1))+96))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 4)))
			q = *I(p.Add(a, v(u(l1))+116))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(o+q*112)), 12, 4)))
			if u(r) < u(l0) {
				h = 64
			} else {
				h = g
			}
			s = h | f&175
			*B(p.Add(a, v(u(l1))+124)) = b(s)
			c = g
		}
	}
	return c
}
func Fn25780(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, e, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	if u(f-c) < 64 {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = c + 64
	d = c
c:
	if d != 0 {
		goto d
	}
	e = Fn9036(m, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706628
	Fn9040(m, e, 9706744, 3542)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = Fn52150(m, b, 64)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = g
		goto c
	}
a:
	return 0
d:
	return d
}
func Fn25970(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != j {
		c = b
		goto a
	}
	d = 1
	e = b << (uint(d) % 32)
	f = 20
	if u(f) < u(e) {
		goto b
	}
	g = f
c:
	k = Fn25883(m, l0, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k != 0 {
		h = d
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+8))
	c = n
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	o = *I(p.Add(a, v(u(l0))+4))
	base.MemoryFill(m, o+c<<6, i(0), i(64))
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn25988(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, b, g, d, e, h i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		b = Fn25997(m, l2, c)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
		*I(p.Add(a, u(l0))) = b
		if b == 0 {
		} else {
			d = *I(p.Add(a, v(u(l1))+4))
			if d == 0 {
			} else {
				e = d << 3
				if e == 0 {
				} else {
					h = *I(p.Add(a, u(l1)))
					base.MemoryCopy(m, b, h, e)
				}
			}
		}
		return
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	return
}
func Fn25990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, b, g, d, e, h i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		b = Fn25991(m, l2, c)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
		*I(p.Add(a, u(l0))) = b
		if b == 0 {
		} else {
			d = *I(p.Add(a, v(u(l1))+4))
			if d == 0 {
			} else {
				e = d << 2
				if e == 0 {
				} else {
					h = *I(p.Add(a, u(l1)))
					base.MemoryCopy(m, b, h, e)
				}
			}
		}
		return
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	return
}
func Fn26221(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, h, r, f, s, d, e, g, j, k, l, n, t, o, w i
	var x, y i
	q = m.G0
	c = q - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1555618
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	h = 16
	r = m.G0
	f = r - h
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c
	s = *I(p.Add(a, v(u(f))+12))
	d = c + h
	e = 847808
	g = s
	for {
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(j)
		if j == 0 {
		} else {
			k = 1
			d = d + k
			e = e + k
			continue
		}
		l = g + 4
		*I(p.Add(a, v(u(f))+12)) = l
		n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		if n != 0 {
			e = n
			g = l
			continue
		}
		break
		break
	}
	t = 0
	*B(p.Add(a, u(d))) = b(t)
	o = c + 16
	w = Fn9478(m, o)
	a = m.M
	x = Fn52246(m, l0, o, w, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		return 0
	}
	m.G0 = c + 48
	return base.B2i32(x != 0)
}
func Fn26298(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, w, x, y, k, l, n, f, z, c, o, A, q i
	var C, D, d, E, r, F, g, e, s, h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 398, 1))))
	if t != 1 {
	} else {
		w = *I(p.Add(a, v(u(b))+68))
		if l1 == w {
			h = 0
		} else {
			x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
			if x != 1 {
				D = *J(p.Add(a, v(u(l0))+32))
				k = *I(p.Add(a, v(u(b))+68))
				if u(k) <= u(l1) {
					s = 0
				} else {
					l = *I(p.Add(a, v(u(b))+16))
					n = 2
					f = l + l1<<(uint(n)%32)
					d = 0
					for {
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						c = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
						if c == 0 {
							e = d
						} else {
							E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
							if E&(D^-1) == 0 {
								e = d
							} else {
								r = 0
								o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
								if o == 0 {
									g = r
								} else {
									A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
									if A != 0 {
										g = r
									} else {
										F = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 8)))
										g = F
									}
								}
								e = g | d
							}
						}
						q = f + 4
						if u(q) < u(l+k<<(uint(n)%32)) {
							f = q
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				h = s
			} else {
				y = *I(p.Add(a, v(u(b))+176))
				C = *J(p.Add(a, base.MemoryEA(m, v(u(y+l1*176)), 168, 8)))
				h = C
			}
		}
		*J(p.Add(a, v(u(b))+120)) = h
	}
	return
}
func Fn26558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, a, g, d, e i
	if l0 == 0 {
		e = l1
		goto a
	}
	c = Fn9798(m, 200)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	return e
c:
	a = Fn10092(m, c, l0, l1)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 196, 4))) = d
		*I(p.Add(b, u(a))) = 9761284
		*I(p.Add(b, v(u(a))+188)) = 14814388
		*I(p.Add(b, v(u(a))+184)) = d
		*I(p.Add(b, v(u(a))+192)) = a + 188
		e = a
		goto a
	}
b:
	return 0
}
func Fn26710(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, h, j, e, k, f, l, n, o, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		goto a
	}
	b = c
b:
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = 2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+j<<(uint(e)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k+b&255<<(uint(e)%32))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	m.T0[n].(func(*base.Module, i))(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	g = b + 1
	if d != g {
		b = g
		goto b
	}
a:
	return
c:
	return
}
func Fn26744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, l, n, o, q, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, l1, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 1 {
		c = 0
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l2, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
c:
	return c
a:
	return 0
}
func Fn26755(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, j, k, e, b, l, n, o, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		h = 0
	} else {
		j = *I(p.Add(a, u(l0)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		e = 0
		b = c
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2+i(u(b)>>6)&67108860)), 0, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l+b&255<<2)), 0, 4)))
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 109, 1))))
			f = e + o
			g = b + 1
			if d != g {
				e = f
				b = g
				continue
			}
			break
			break
		}
		h = f
	}
	return h
}
func Fn26779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, e, h i
	var f j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	g = base.B2i32(d == 3)
	if d == 3 {
	} else {
		*J(p.Add(a, v(u(l1))+v(k[17]))) = 0
		if u(d+-3) < 2 {
		} else {
			f = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = f
			e = 0
			*I(p.Add(a, v(u(c))+588)) = e
			*B(p.Add(a, v(u(c))+76)) = b(e)
			*I(p.Add(a, v(u(c))+72)) = 1
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
			*I(p.Add(a, v(u(c))+624)) = h
			*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = f
		}
	}
	return g
}
func Fn26825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, k i
	var d, e j
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1088, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = d
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = d
	*J(p.Add(a, u(b))) = e
	*J(p.Add(a, v(u(b))+16)) = e
	h = Fn29059(m, l1, b+8, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = b + 32
	return h
}
func Fn26834(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j, k, l, n, o i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 4)))
	Fn18603(m, e, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	Fn25478(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1084, 4)))
	Fn23201(m, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, v(u(b))+1084)) = 0
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 4))) = o
		return l0
	}
a:
	m.ExcPending = 0
	m.G0 = c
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
func Fn27044(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, l, e, n, c, f, g, h i
	var o, k j
	d = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(d)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	l = 246
	*B(p.Add(a, v(u(l0))+98)) = b(l)
	e = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	c = 1
	f = base.B2i32(d != e) + l1 + base.B2i32(l1 != e)&(n^c)
	if u(c) < u(f) {
		g = f
	} else {
		g = c
	}
	o = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	k = base.I64_extend_i32_u(g) * o
	if base.I32_wrap_i64(j(v(k)>>32)) != 0 {
		h = -1
	} else {
		h = base.I32_wrap_i64(k)
	}
	*I(p.Add(a, v(u(l0))+80)) = h
	return
}
func Fn27159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, l, n, o, q, r, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto a
	}
	b = d
	e = c
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if f == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, g, l, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if q == 0 {
		k = b
		goto e
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j != 0 {
		b = j
		e = h
		goto b
	}
a:
	k = 0
e:
	return k
d:
	return 0
}
func Fn27609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, j, b, d, k, e, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if u(g-c) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 8
	b = c
b:
	if b != 0 {
		goto c
	}
	return 0
a:
	h = Fn52150(m, l0, 8)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = h
		goto b
	}
d:
	return 0
c:
	d = Fn52155(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	if d != 0 {
		goto e
	}
	e = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	if d != 0 {
		goto g
	}
	f = 0
h:
	return f
e:
	e = l2
	goto f
g:
	f = b
	goto h
}
func Fn28122(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l i
	_ = k
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1697, 1))))
	if l1 == 0 {
		goto b
	}
	if c&1 != 0 {
		goto a
	}
	e = 1
	*B(p.Add(a, v(u(l0))+1697)) = b(e)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1706, 1))))
	if f == 0 {
		goto a
	}
	d = 7
c:
	j = *I(p.Add(a, v(u(l0))+4))
	k = Fn14790(m, j, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
a:
	return
b:
	if c&1 == 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, v(u(l0))+1697)) = b(g)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1706, 1))))
	if h != 1 {
		goto a
	}
	d = 8
	goto c
d:
	return
}
func Fn28565(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, u(l0)))
			base.MemoryFill(m, d, i(0), b)
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if c == 0 {
		} else {
			e = *I(p.Add(a, v(u(l0))+4))
			base.MemoryFill(m, e, i(0), c)
		}
		f = *I(p.Add(a, u(l0)))
		Fn9058(m, f)
		a = m.M
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, g)
		a = m.M
		Fn9018(m, l0, 16)
		a = m.M
	}
	return 0
}
func Fn28580(m *base.Module, l0 int32) {
	a := m.M
	var g, c, d, b, h, j, k, l, n, e, o, f i
	_ = l
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == d {
		f = c
		goto b
	}
	b = c
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*I(p.Add(a, u(b))) = 0
	e = b + 4
	if e != d {
		b = e
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+36))
	f = o
b:
	*I(p.Add(a, v(u(l0))+40)) = f
a:
	return
d:
	return
}
func Fn28594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, b i
	var l j
	_ = f
	c = m.G0
	if u(l1) < 12 {
		goto c
	}
	Fn12960(m, 100376)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<2)), 0, 4)))
	b = k
	goto a
d:
	e = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	if e == 0 {
		goto e
	}
	m.ExcPending = 1
b:
	return 0
e:
	m.G0 = c
	f = Fn9042(m, i(l))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = 13
	goto a
}
func Fn28688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.M
	var g, a, c, h, b, d, e, j, k, l, n i
	g = 0
	a = l0
	c = l1
	h = l2<<2 + 4
	b = g
	d = g
	for {
		e = *I(p.Add(f, base.MemoryEA(m, v(u(c)), 0, 4)))
		if e != 0 {
			if b == 0 {
			} else {
				*I(p.Add(f, base.MemoryEA(m, v(u(d)), 0, 4))) = e + (b ^ -1)
			}
			j = e
			k = a
		} else {
			*I(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
			j = b
			k = d
		}
		l = 4
		n = h + -4
		if n != 0 {
			a = a + l
			c = c + l
			h = n
			b = j
			d = k
			continue
		}
		break
		break
	}
	return
}
func Fn28763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, e, j, k, l, n, o, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d == c {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = Fn28752(m, l0, f+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		b = 1
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+4))
	if e == 0 {
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, j+k, l, e)
c:
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = n + o
	b = 0
a:
	return b
b:
	return 0
}
func Fn28937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, d, h, k, e, f, b i
	var l j
	c = Fn28892(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	if c != 13 {
		b = c
	} else {
		d = 15
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
		if k != 0 {
			e = h + 8
		} else {
			e = l1 + 16
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if u(f+-249) < 6 {
			b = d
		} else {
			switch f + -15 {
			case 0:
				b = d
			case 1:
				b = 16
			default:
				b = 13
			}
		}
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b<<3)), 10837924, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l
	return
}
func Fn28965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, d, h, j, b i
	e = Fn28964(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		b = 0
		goto b
	}
	c = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = g + c
	*I(p.Add(a, v(u(l0))+12)) = d
	if u(d) < 101 {
		b = c
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, l0+28)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
	return b
a:
	return 0
}
func Fn29003(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, e, c, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		b = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		h = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if b == l0 {
		} else {
			c = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				Fn9018(m, c, 12)
				a = m.M
				if f != l0 {
					c = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn29124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, w, x, y, d, z, A, B, C, D, E j
	var f, g, F, e, k, l, G, b, n, o, q, r, s, t i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = c
	f = 0
	*H(p.Add(a, v(u(l0))+108)) = h(f)
	g = 544362
	*I(p.Add(a, v(u(l0))+104)) = g
	*I(p.Add(a, v(u(l0))+100)) = g
	*J(p.Add(a, v(u(l0))+92)) = c
	*I(p.Add(a, v(u(l0))+88)) = l1
	*I(p.Add(a, v(u(l0))+32)) = f
	*J(p.Add(a, v(u(l0))+24)) = c
	F = m.G0
	e = F - 32
	t = 16
	k = e + t
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = c
	l = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = c
	w = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(l0))) = w
	x = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = x
	y = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = y
	*I(p.Add(a, v(u(l0))+84)) = 0
	G = m.G0
	b = G - 48
	n = b + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = d
	o = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = d
	q = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	r = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = d
	s = b + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	z = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = z
	A = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = A
	B = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = B
	C = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = C
	D = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = D
	E = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 8))) = E
	return l0
}
func Fn29175(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, j, l, n, o, b, c, d i
	_, _ = e, n
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17709924, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17709932, 4)))
	Fn28746(m, l0, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17709944, 4)))
	Fn28747(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *I(p.Add(a, k[18]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = o
	b = *I(p.Add(a, k[19]))
	c = *I(p.Add(a, k[20]))
	if u(c) < u(b) {
		goto b
	}
	d = c
c:
	*I(p.Add(a, v(u(l0))+44)) = d
	return
a:
	return
b:
	d = b
	goto c
}
func Fn29192(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, e, c, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		b = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		h = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if b == l0 {
		} else {
			c = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				Fn9018(m, c, 12)
				a = m.M
				if f != l0 {
					c = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn29196(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, e, c, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		b = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		h = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if b == l0 {
		} else {
			c = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				Fn9018(m, c, 12)
				a = m.M
				if f != l0 {
					c = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn29289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, c, g, d, h, j, k i
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == g {
		m.G0 = b + 16
		return
	}
	d = c + 24
	Fn29492(m, l1, d)
	a = m.M
	Fn29493(m, l1, d)
	a = m.M
	h = Fn29478(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 88
		goto a
	}
	return
}
func Fn29301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn29964(m, l1, c+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn29965(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 88
		goto a
	}
b:
	return
}
func Fn29564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	var d, e j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	b = Fn29653(m, l0+4, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, u(l0))) = 10840908
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10840932
	*I(p.Add(a, v(u(l0))+20)) = 10840956
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = d
	e = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(l0))+28)) = base.I64_rotl(e, j(32))
	return l0
}
func Fn29578(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, h, c, i, g d
	e = d(0)
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_lt(b, e) == 0 {
		c = b
	} else {
		f = base.F64_neg(b)
		*D(p.Add(a, v(u(l0))+8)) = f
		h = *D(p.Add(a, u(l0)))
		*D(p.Add(a, u(l0))) = base.F64_neg(h)
		c = f
	}
	if base.F64_eq(c, d(0)) != 0 {
		g = e
	} else {
		i = *D(p.Add(a, u(l0)))
		g = base.F64_div(base.F64_mul(i, d(1e+06)), c)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	return
}
func Fn29593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t, w, x, y, z d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = r
	k = m.G0
	f = k - e
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if l == 0 {
		y = *D(p.Add(a, v(u(b))+8))
		z = *D(p.Add(a, u(b)))
		h = base.F64_lt(y, z)
	} else {
		n = m.G0
		g = 16
		c = n - g
		m.G0 = c
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
		*D(p.Add(a, u(c))) = t
		o = Fn29370(m, c+8, c)
		a = m.M
		w = *D(p.Add(a, u(c)))
		x = *D(p.Add(a, v(u(c))+8))
		m.G0 = c + g
		h = (o ^ -1) & base.F64_lt(x, w)
	}
	m.G0 = b + 16
	return h
}
func Fn29609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, c, d, k, e, f i
	var l, n j
	_ = k
	g = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l4
	*I(p.Add(a, v(u(l0))+4)) = l3
	h = 0
	*B(p.Add(a, v(u(l0))+1)) = b(h)
	*B(p.Add(a, u(l0))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l4
	*I(p.Add(a, v(u(l0))+36)) = l3
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+20)) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = n
	c = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = base.B2i32(d == c)
	if d == c {
		e = c
	} else {
		e = -1
	}
	*I(p.Add(a, v(u(l0))+16)) = e
	if d == c {
		f = -1
	} else {
		f = 1
	}
	*I(p.Add(a, v(u(l0))+12)) = f
	return
}
func Fn29647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, c, o i
	var q, e, f, g, r, h, j, k, s, t d
	l = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(l)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	f = base.F64_sub(q, e)
	*D(p.Add(a, v(u(c))+8)) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	h = base.F64_sub(g, r)
	*D(p.Add(a, u(c))) = h
	*D(p.Add(a, v(u(c))+16)) = base.F64_sub(base.F64_mul(e, base.F64_neg(h)), base.F64_mul(f, g))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(o)
	j = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l0))) = j
	k = *D(p.Add(a, u(c)))
	*D(p.Add(a, v(u(l0))+8)) = base.F64_neg(k)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	t = *D(p.Add(a, v(u(l3))+8))
	*D(p.Add(a, v(u(l0))+16)) = base.F64_sub(base.F64_mul(k, s), base.F64_mul(j, t))
	m.G0 = c + 32
	return
}
func Fn29759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t, w, x, y, z d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = r
	k = m.G0
	f = k - e
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if l == 0 {
		y = *D(p.Add(a, v(u(b))+8))
		z = *D(p.Add(a, u(b)))
		h = base.F64_lt(y, z)
	} else {
		n = m.G0
		g = 16
		c = n - g
		m.G0 = c
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, u(c))) = t
		o = Fn29370(m, c+8, c)
		a = m.M
		w = *D(p.Add(a, u(c)))
		x = *D(p.Add(a, v(u(c))+8))
		m.G0 = c + g
		h = (o ^ -1) & base.F64_lt(x, w)
	}
	m.G0 = b + 16
	return h
}
func Fn29863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, e, g i
	var h, j, k, l d
	f = m.G0
	b = f - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = l
	Fn29875(m, b, b+16, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn29927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, c, f, g, h, k, l i
	var n j
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn29928(m, l0, l1, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == f {
		goto c
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn29932(m, g, h)
	a = m.M
	k = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = k + -8
	Fn29930(m, l3, b+8, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
c:
	m.G0 = b + 16
	return
}
func Fn30084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var A, h, g, k, r, B, s, n, C i
	var E, e, f, a, o, b, t, w, F, G, x, y, q, l, H d
	var z j
	A = m.G0
	h = A - 16
	m.G0 = h
	*J(p.Add(c, base.MemoryEA(m, v(u(h)), 8, 8))) = 0
	E = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = *D(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(j(v(z)>>32)) & 2147483647
	if u(g) < 1141899264 {
		goto d
	}
	if base.F64_ne(e, e) != 0 {
		q = e
		goto b
	}
	l = base.F64_copysign(d(1.5707963267948966), e)
c:
	*D(p.Add(c, u(l1))) = l
	H = *D(p.Add(c, u(l2)))
	*D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8))) = H
	*D(p.Add(c, u(h))) = base.F64_sub(l, E)
	B = m.G0
	s = 16
	n = B - s
	m.G0 = n
	C = Fn29441(m, h, h+8, n+15)
	c = m.M
	m.G0 = n + s
	m.G0 = h + 16
	return C
b:
	l = q
	goto c
d:
	if 1071382527 < u(g) {
		goto e
	}
	if 1044381696 <= u(g) {
		a = e
		k = -1
		goto a
	}
	q = e
	goto b
a:
	o = base.F64_mul(a, a)
	b = base.F64_mul(o, o)
	t = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	w = base.F64_mul(o, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(g) {
		goto f
	}
	l = base.F64_sub(a, base.F64_mul(a, base.F64_add(t, w)))
	goto c
e:
	f = base.F64_abs(e)
	if 1072889855 < u(g) {
		goto g
	}
	if 1072037887 < u(g) {
		goto h
	}
	a = base.F64_div(base.F64_add(base.F64_add(f, f), d(-1)), base.F64_add(f, d(2)))
	k = 0
	goto a
g:
	if 1073971199 < u(g) {
		goto i
	}
	a = base.F64_div(base.F64_add(f, d(-1.5)), base.F64_add(base.F64_mul(f, d(1.5)), d(1)))
	k = 2
	goto a
h:
	a = base.F64_div(base.F64_add(f, d(-1)), base.F64_add(f, d(1)))
	k = 1
	goto a
i:
	a = base.F64_div(d(-1), f)
	k = 3
	goto a
f:
	r = k << 3
	F = *D(p.Add(c, base.MemoryEA(m, v(u(r)), 9826080, 8)))
	G = *D(p.Add(c, base.MemoryEA(m, v(u(r)), 9826112, 8)))
	x = base.F64_sub(F, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(t, w)), G), a))
	if z < 0 {
		goto j
	}
	y = x
k:
	q = y
	goto b
j:
	y = base.F64_neg(x)
	goto k
}
func Fn30238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn30704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, q, r, s, t, f, g, w, c, x, y, e, h, z, A i
	var C, k, l, n i
	var D j
	o = m.G0
	d = o - 16
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if u(s) < 4 {
		n = -1
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.I64_rotl(D, j(32))
	f = d + 8
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(g)
	*I(p.Add(a, v(u(c))+8)) = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	e = x + -48
c:
	h = e + 24
	if h == y {
		goto d
	}
	z = Fn30696(m, l0, h, e, c+8)
	a = m.M
	if z != 0 {
		e = e + -24
		goto c
	}
d:
	A = *I(p.Add(a, v(u(c))+8))
	C = i(*B(p.Add(a, v(u(c))+12)))
	m.G0 = c + 16
	if A != 0 {
		goto e
	}
	k = -1
f:
	if C != 0 {
		goto g
	}
	l = k
h:
	n = l
b:
	m.G0 = d + 16
	return n
a:
	return 0
e:
	k = 1
	goto f
g:
	l = 0
	goto h
}
func Fn30835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, c, g, d, h, j, k i
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == g {
		m.G0 = b + 16
		return
	}
	d = c + 24
	Fn30850(m, l1, d)
	a = m.M
	Fn30851(m, l1, d)
	a = m.M
	h = Fn30840(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 104
		goto a
	}
	return
}
func Fn30892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, e, q, d, r, s, h, j, t, k, w, x, y, z, c i
	var l, n, A, C, f i
	g = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch o + -2 {
	case 0, 2:
		goto c
	default:
		f = g
	}
b:
	return f
c:
	e = 0
	q = Fn30917(m, l1)
	a = m.M
	if q != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	r = Fn30916(m, d)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	s = Fn30918(m, l1)
	a = m.M
	if s == 0 {
		c = e
		goto a
	}
	h = 0
	j = Fn30888(m, d)
	a = m.M
	t = Fn30919(m, d)
	a = m.M
	if j != h-t {
		c = h
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	y = Fn30920(m, d)
	a = m.M
	z = Fn29555(m, w, x, y)
	a = m.M
	c = base.B2i32(z == -1)
a:
	if c == 0 {
		f = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 4
	l = 3
	*I(p.Add(a, v(u(l0))+40)) = l
	*I(p.Add(a, v(u(l0))+24)) = l
	n = 1
	*B(p.Add(a, v(u(l0))+100)) = b(n)
	Fn30884(m, l2, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+40)) = 4
	Fn30884(m, l2, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = n
		goto b
	}
d:
	return 0
}
func Fn31126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, g, B, C, D, E, F, G, h, H, K, L, N, O, e, k i
	var l, P, b, c, d, Q, n, o, q, r, s, f, t, w, x, y i
	var R, S, z, T, U, V, W, X, Y, Z, aa, ab j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if A != -1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn29558(m, B, C, E)
	a = m.M
	e = base.B2i32(F == -1)
c:
	if e != 0 {
		goto d
	}
	k = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = k
	if e != 0 {
		goto f
	}
	l = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = l
h:
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 7
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = S
	c = l2 + 64
	d = 0
i:
	if d == 8 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+d)), 0, 4)))
	switch Q + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if d != 0 {
		goto m
	}
	s = 56
n:
	f = l3 + s
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Z
	t = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = aa
	w = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ab
a:
	c = c + 104
	d = d + 4
	goto i
b:
	G = *I(p.Add(a, v(u(l4))+4))
	if G != -1 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	L = *I(p.Add(a, v(u(l5))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn29558(m, H, K, N)
	a = m.M
	e = base.B2i32(O == 1)
	goto c
d:
	k = 2
	goto e
f:
	l = 1
	goto g
o:
	return 1
j:
	m.G0 = b + 32
	goto o
k:
	q = 8
	x = 16
	r = b + x
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	Fn29578(m, b+q)
	a = m.M
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = W
	X = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
	goto a
l:
	n = 8
	y = 16
	o = b + y
	z = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	Fn29578(m, b+n)
	a = m.M
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = T
	U = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = U
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	goto a
m:
	s = 80
	goto n
}
func Fn31127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn31129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn31139(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e j
	var g, f, c, l, k i
	d = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	g = 0
	*I(p.Add(a, u(l0))) = g
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = 4607182418800017408
	*J(p.Add(a, v(u(l0))+24)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = d
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = e
	c = l0 + 56
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(g)
	*I(p.Add(a, v(u(c))+32)) = f
	*J(p.Add(a, v(u(c))+24)) = d
	*J(p.Add(a, v(u(c))+16)) = e
	l = 257
	*H(p.Add(a, v(u(c))+12)) = h(l)
	*I(p.Add(a, v(u(c))+8)) = f
	*J(p.Add(a, u(c))) = d
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 2))) = h(k)
	*I(p.Add(a, v(u(l0))+96)) = k
	return l0
}
func Fn31218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, g, B, C, D, E, F, G, h, H, K, L, N, O, e, k i
	var l, P, b, c, d, Q, n, o, q, r, s, f, t, w, x, y i
	var R, S, z, T, U, V, W, X, Y, Z, aa, ab j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if A != -1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn29558(m, B, C, E)
	a = m.M
	e = base.B2i32(F == -1)
c:
	if e != 0 {
		goto d
	}
	k = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = k
	if e != 0 {
		goto f
	}
	l = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = l
h:
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 7
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = S
	c = l2 + 64
	d = 0
i:
	if d == 8 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+d)), 0, 4)))
	switch Q + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if d != 0 {
		goto m
	}
	s = 56
n:
	f = l3 + s
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Z
	t = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = aa
	w = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ab
a:
	c = c + 104
	d = d + 4
	goto i
b:
	G = *I(p.Add(a, v(u(l4))+4))
	if G != -1 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	L = *I(p.Add(a, v(u(l5))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn29558(m, H, K, N)
	a = m.M
	e = base.B2i32(O == 1)
	goto c
d:
	k = 2
	goto e
f:
	l = 1
	goto g
o:
	return 1
j:
	m.G0 = b + 32
	goto o
k:
	q = 8
	x = 16
	r = b + x
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	Fn29578(m, b+q)
	a = m.M
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = W
	X = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
	goto a
l:
	n = 8
	y = 16
	o = b + y
	z = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	Fn29578(m, b+n)
	a = m.M
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = T
	U = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = U
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	goto a
m:
	s = 80
	goto n
}
func Fn31266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, g, B, C, D, E, F, G, h, H, K, L, N, O, e, k i
	var l, P, b, c, d, Q, n, o, q, r, s, f, t, w, x, y i
	var R, S, z, T, U, V, W, X, Y, Z, aa, ab j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if A != -1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn29558(m, B, C, E)
	a = m.M
	e = base.B2i32(F == -1)
c:
	if e != 0 {
		goto d
	}
	k = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = k
	if e != 0 {
		goto f
	}
	l = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = l
h:
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 7
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = S
	c = l2 + 64
	d = 0
i:
	if d == 8 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+d)), 0, 4)))
	switch Q + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if d != 0 {
		goto m
	}
	s = 56
n:
	f = l3 + s
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Z
	t = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = aa
	w = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ab
a:
	c = c + 104
	d = d + 4
	goto i
b:
	G = *I(p.Add(a, v(u(l4))+4))
	if G != -1 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	L = *I(p.Add(a, v(u(l5))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn29558(m, H, K, N)
	a = m.M
	e = base.B2i32(O == 1)
	goto c
d:
	k = 2
	goto e
f:
	l = 1
	goto g
o:
	return 1
j:
	m.G0 = b + 32
	goto o
k:
	q = 8
	x = 16
	r = b + x
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	Fn29578(m, b+q)
	a = m.M
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = W
	X = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
	goto a
l:
	n = 8
	y = 16
	o = b + y
	z = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	Fn29578(m, b+n)
	a = m.M
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = T
	U = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = U
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	goto a
m:
	s = 80
	goto n
}
func Fn31371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, h, e, f, g i
	var k, l j
	b = l1
	c = l3
	for {
		if b == l2 {
			break
		}
		d = c + 8
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
		e = 16
		k = *J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = k
		f = 24
		l = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = l
		*I(p.Add(a, u(d))) = 10841320
		g = 32
		b = b + g
		c = c + g
		continue
		break
	}
	return
}
func Fn31583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	*I(p.Add(a, v(u(c))+28)) = -1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn31733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn31829(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, f, d, a, g i
	var h, c j
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = l1 * 80
	d = f
	a = e
	for {
		if d == 0 {
			break
		}
		h = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = h
		*I(p.Add(b, v(u(a))+8)) = -1
		*J(p.Add(b, u(a))) = -1
		c = 9221120237041090560
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8))) = c
		*J(p.Add(b, v(u(a))+40)) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8))) = c
		*J(p.Add(b, v(u(a))+64)) = c
		g = 10841320
		*I(p.Add(b, v(u(a))+32)) = g
		*I(p.Add(b, v(u(a))+56)) = g
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = h
		d = d + -80
		a = a + 80
		continue
		break
	}
	*I(p.Add(b, v(u(l0))+4)) = e + f
	return
}
func Fn31846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, c, g, d, h, j, k i
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == g {
		m.G0 = b + 16
		return
	}
	d = c + 32
	Fn30850(m, l1, d)
	a = m.M
	Fn30851(m, l1, d)
	a = m.M
	h = Fn31850(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 80
		goto a
	}
	return
}
func Fn31981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, j, k, l, n, o, q, e, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != f {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g != h {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l1))+4))
	if j != k {
		b = c
		goto a
	}
	if d != 0 {
		goto b
	}
	l = Fn31338(m, l2, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = l
d:
	b = base.B2i32(e < 2)
a:
	return b
b:
	o = Fn31982(m, l3, l0, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = o
		goto d
	}
c:
	return 0
}
func Fn32036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	*I(p.Add(a, v(u(c))+28)) = -1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn32429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, g, B, C, D, E, F, G, h, H, K, L, N, O, e, k i
	var l, P, b, c, d, Q, n, o, q, r, s, f, t, w, x, y i
	var R, S, z, T, U, V, W, X, Y, Z, aa, ab j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if A != -1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn29558(m, B, C, E)
	a = m.M
	e = base.B2i32(F == -1)
c:
	if e != 0 {
		goto d
	}
	k = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = k
	if e != 0 {
		goto f
	}
	l = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = l
h:
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 7
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = S
	c = l2 + 64
	d = 0
i:
	if d == 8 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+d)), 0, 4)))
	switch Q + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if d != 0 {
		goto m
	}
	s = 56
n:
	f = l3 + s
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Z
	t = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = aa
	w = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ab
a:
	c = c + 104
	d = d + 4
	goto i
b:
	G = *I(p.Add(a, v(u(l4))+4))
	if G != -1 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	L = *I(p.Add(a, v(u(l5))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn29558(m, H, K, N)
	a = m.M
	e = base.B2i32(O == 1)
	goto c
d:
	k = 2
	goto e
f:
	l = 1
	goto g
o:
	return 1
j:
	m.G0 = b + 32
	goto o
k:
	q = 8
	x = 16
	r = b + x
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	Fn29578(m, b+q)
	a = m.M
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = W
	X = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
	goto a
l:
	n = 8
	y = 16
	o = b + y
	z = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	Fn29578(m, b+n)
	a = m.M
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = T
	U = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = U
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	goto a
m:
	s = 80
	goto n
}
func Fn32474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, j, k, l, n, o, q, e, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != f {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g != h {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l1))+4))
	if j != k {
		b = c
		goto a
	}
	if d != 0 {
		goto b
	}
	l = Fn31982(m, l2, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = l
d:
	b = base.B2i32(e < 2)
a:
	return b
b:
	o = Fn31338(m, l3, l0, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = o
		goto d
	}
c:
	return 0
}
func Fn32527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	*I(p.Add(a, v(u(c))+28)) = -1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn32673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	*I(p.Add(a, v(u(c))+28)) = -1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn32890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn32894(m, l1, c+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn32895(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 104
		goto a
	}
b:
	return
}
func Fn32941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, e, f, k, l, c i
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch g + -2 {
	case 0, 2:
		goto c
	default:
		c = d
	}
a:
	return c
c:
	h = Fn32936(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 4
	e = 3
	*I(p.Add(a, v(u(l0))+40)) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	f = 1
	*B(p.Add(a, v(u(l0))+100)) = b(f)
	Fn32933(m, l2, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+40)) = 4
	Fn32933(m, l2, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = f
		goto a
	}
b:
	return 0
}
func Fn33157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, g, B, C, D, E, F, G, h, H, K, L, N, O, e, k i
	var l, P, b, c, d, Q, n, o, q, r, s, f, t, w, x, y i
	var R, S, z, T, U, V, W, X, Y, Z, aa, ab j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if A != -1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn30039(m, l5, B, C, E)
	a = m.M
	e = base.B2i32(F == -1)
c:
	if e != 0 {
		goto d
	}
	k = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = k
	if e != 0 {
		goto f
	}
	l = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = l
h:
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 7
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = S
	c = l2 + 64
	d = 0
i:
	if d == 8 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+d)), 0, 4)))
	switch Q + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if d != 0 {
		goto m
	}
	s = 56
n:
	f = l3 + s
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Z
	t = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = aa
	w = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ab
a:
	c = c + 104
	d = d + 4
	goto i
b:
	G = *I(p.Add(a, v(u(l4))+4))
	if G != -1 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	L = *I(p.Add(a, v(u(l5))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn30039(m, l5, H, K, N)
	a = m.M
	e = base.B2i32(O == 1)
	goto c
d:
	k = 2
	goto e
f:
	l = 1
	goto g
o:
	return 1
j:
	m.G0 = b + 32
	goto o
k:
	q = 8
	x = 16
	r = b + x
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	Fn29578(m, b+q)
	a = m.M
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = W
	X = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
	goto a
l:
	n = 8
	y = 16
	o = b + y
	z = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	Fn29578(m, b+n)
	a = m.M
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = T
	U = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = U
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	goto a
m:
	s = 80
	goto n
}
func Fn33159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn33161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn33170(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e j
	var g, f, c, l, k i
	d = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	g = 0
	*I(p.Add(a, u(l0))) = g
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = 4607182418800017408
	*J(p.Add(a, v(u(l0))+24)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = d
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = e
	c = l0 + 56
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(g)
	*I(p.Add(a, v(u(c))+32)) = f
	*J(p.Add(a, v(u(c))+24)) = d
	*J(p.Add(a, v(u(c))+16)) = e
	l = 257
	*H(p.Add(a, v(u(c))+12)) = h(l)
	*I(p.Add(a, v(u(c))+8)) = f
	*J(p.Add(a, u(c))) = d
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 2))) = h(k)
	*I(p.Add(a, v(u(l0))+96)) = k
	return l0
}
func Fn33245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, g, B, C, D, E, F, G, h, H, K, L, N, O, e, k i
	var l, P, b, c, d, Q, n, o, q, r, s, f, t, w, x, y i
	var R, S, z, T, U, V, W, X, Y, Z, aa, ab j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if A != -1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn30039(m, l5, B, C, E)
	a = m.M
	e = base.B2i32(F == -1)
c:
	if e != 0 {
		goto d
	}
	k = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = k
	if e != 0 {
		goto f
	}
	l = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = l
h:
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 7
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = S
	c = l2 + 64
	d = 0
i:
	if d == 8 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+d)), 0, 4)))
	switch Q + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if d != 0 {
		goto m
	}
	s = 56
n:
	f = l3 + s
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Z
	t = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = aa
	w = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ab
a:
	c = c + 104
	d = d + 4
	goto i
b:
	G = *I(p.Add(a, v(u(l4))+4))
	if G != -1 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	L = *I(p.Add(a, v(u(l5))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn30039(m, l5, H, K, N)
	a = m.M
	e = base.B2i32(O == 1)
	goto c
d:
	k = 2
	goto e
f:
	l = 1
	goto g
o:
	return 1
j:
	m.G0 = b + 32
	goto o
k:
	q = 8
	x = 16
	r = b + x
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	Fn29578(m, b+q)
	a = m.M
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = W
	X = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
	goto a
l:
	n = 8
	y = 16
	o = b + y
	z = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	Fn29578(m, b+n)
	a = m.M
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = T
	U = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = U
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	goto a
m:
	s = 80
	goto n
}
func Fn33290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, g, B, C, D, E, F, G, h, H, K, L, N, O, e, k i
	var l, P, b, c, d, Q, n, o, q, r, s, f, t, w, x, y i
	var R, S, z, T, U, V, W, X, Y, Z, aa, ab j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if A != -1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn30039(m, l5, B, C, E)
	a = m.M
	e = base.B2i32(F == -1)
c:
	if e != 0 {
		goto d
	}
	k = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = k
	if e != 0 {
		goto f
	}
	l = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = l
h:
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 7
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = S
	c = l2 + 64
	d = 0
i:
	if d == 8 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+d)), 0, 4)))
	switch Q + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if d != 0 {
		goto m
	}
	s = 56
n:
	f = l3 + s
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Z
	t = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = aa
	w = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ab
a:
	c = c + 104
	d = d + 4
	goto i
b:
	G = *I(p.Add(a, v(u(l4))+4))
	if G != -1 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	L = *I(p.Add(a, v(u(l5))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn30039(m, l5, H, K, N)
	a = m.M
	e = base.B2i32(O == 1)
	goto c
d:
	k = 2
	goto e
f:
	l = 1
	goto g
o:
	return 1
j:
	m.G0 = b + 32
	goto o
k:
	q = 8
	x = 16
	r = b + x
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	Fn29578(m, b+q)
	a = m.M
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = W
	X = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
	goto a
l:
	n = 8
	y = 16
	o = b + y
	z = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	Fn29578(m, b+n)
	a = m.M
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = T
	U = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = U
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	goto a
m:
	s = 80
	goto n
}
func Fn33356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, h, e, f, g i
	var k, l j
	b = l1
	c = l3
	for {
		if b == l2 {
			break
		}
		d = c + 8
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
		e = 16
		k = *J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = k
		f = 24
		l = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = l
		*I(p.Add(a, u(d))) = 10841392
		g = 32
		b = b + g
		c = c + g
		continue
		break
	}
	return
}
func Fn33519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	*I(p.Add(a, v(u(c))+28)) = -1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn33659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn33786(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, f, d, a, g i
	var h, c j
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = l1 * 80
	d = f
	a = e
	for {
		if d == 0 {
			break
		}
		h = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = h
		*I(p.Add(b, v(u(a))+8)) = -1
		*J(p.Add(b, u(a))) = -1
		c = 9221120237041090560
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8))) = c
		*J(p.Add(b, v(u(a))+40)) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8))) = c
		*J(p.Add(b, v(u(a))+64)) = c
		g = 10841392
		*I(p.Add(b, v(u(a))+32)) = g
		*I(p.Add(b, v(u(a))+56)) = g
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = h
		d = d + -80
		a = a + 80
		continue
		break
	}
	*I(p.Add(b, v(u(l0))+4)) = e + f
	return
}
func Fn33817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn32894(m, l1, c+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn33821(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 80
		goto a
	}
b:
	return
}
func Fn33931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, j, k, l, n, o, q, e, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != f {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g != h {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l1))+4))
	if j != k {
		b = c
		goto a
	}
	if d != 0 {
		goto b
	}
	l = Fn33336(m, l2, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = l
d:
	b = base.B2i32(e < 2)
a:
	return b
b:
	o = Fn33932(m, l3, l0, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = o
		goto d
	}
c:
	return 0
}
func Fn33986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	*I(p.Add(a, v(u(c))+28)) = -1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn34417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, g, B, C, D, E, F, G, h, H, K, L, N, O, e, k i
	var l, P, b, c, d, Q, n, o, q, r, s, f, t, w, x, y i
	var R, S, z, T, U, V, W, X, Y, Z, aa, ab j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if A != -1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = Fn30039(m, l5, B, C, E)
	a = m.M
	e = base.B2i32(F == -1)
c:
	if e != 0 {
		goto d
	}
	k = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4))) = k
	if e != 0 {
		goto f
	}
	l = 2
g:
	*I(p.Add(a, v(u(l2))+40)) = l
h:
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 7
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l2))+8)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = S
	c = l2 + 64
	d = 0
i:
	if d == 8 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+d)), 0, 4)))
	switch Q + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	if d != 0 {
		goto m
	}
	s = 56
n:
	f = l3 + s
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Z
	t = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = aa
	w = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ab
a:
	c = c + 104
	d = d + 4
	goto i
b:
	G = *I(p.Add(a, v(u(l4))+4))
	if G != -1 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	L = *I(p.Add(a, v(u(l5))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn30039(m, l5, H, K, N)
	a = m.M
	e = base.B2i32(O == 1)
	goto c
d:
	k = 2
	goto e
f:
	l = 1
	goto g
o:
	return 1
j:
	m.G0 = b + 32
	goto o
k:
	q = 8
	x = 16
	r = b + x
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	Fn29578(m, b+q)
	a = m.M
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = W
	X = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
	goto a
l:
	n = 8
	y = 16
	o = b + y
	z = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	Fn29578(m, b+n)
	a = m.M
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = T
	U = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = U
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	goto a
m:
	s = 80
	goto n
}
func Fn34458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, j, k, l, n, o, q, e, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != f {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g != h {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l1))+4))
	if j != k {
		b = c
		goto a
	}
	if d != 0 {
		goto b
	}
	l = Fn33932(m, l2, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = l
d:
	b = base.B2i32(e < 2)
a:
	return b
b:
	o = Fn33336(m, l3, l0, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = o
		goto d
	}
c:
	return 0
}
func Fn34511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	*I(p.Add(a, v(u(c))+28)) = -1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn34657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	*I(p.Add(a, v(u(c))+28)) = -1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn34741(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, d, e, f i
	var g, h j
	b = Fn9012(m, 44)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if l0 != 0 {
		e = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10843832
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
		h = 0
		*J(p.Add(a, v(u(b))+8)) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = e
		*J(p.Add(a, v(u(b))+28)) = h
		*I(p.Add(a, v(u(b))+24)) = 10843528
		*I(p.Add(a, v(u(b))+4)) = 10843444
		f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
		*I(p.Add(a, v(u(b))+20)) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = f
	} else {
		c = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10843676
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
		g = 0
		*J(p.Add(a, v(u(b))+8)) = g
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = c
		*J(p.Add(a, v(u(b))+28)) = g
		*I(p.Add(a, v(u(b))+24)) = 10843264
		*I(p.Add(a, v(u(b))+4)) = 10843180
		d = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
		*I(p.Add(a, v(u(b))+20)) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = d
	}
	return b
}
func Fn34957(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, h, j, k, l, e, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10842616
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	b = g
a:
	if b == f {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	b = b + 4
	goto a
b:
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 4
	Fn34769(m, c+12)
	a = m.M
	m.G0 = c + e
	return l0
d:
	return 0
}
func Fn34973(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, h, j, k, l, e, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10842696
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	b = g
a:
	if b == f {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	b = b + 4
	goto a
b:
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 4
	Fn34769(m, c+12)
	a = m.M
	m.G0 = c + e
	return l0
d:
	return 0
}
func Fn35140(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		A = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
		return base.F64_eq(x, y) ^ base.F64_eq(z, A)
	}
a:
	return 0
}
func Fn35219(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		A = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
		return base.F64_mul(base.F64_sub(x, y), base.F64_sub(z, A))
	}
a:
	return d(0)
}
func Fn35345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, c, d, q, r, e, f, g, s, t, h i
	var w, x i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn35363(m, l0)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k-(l+n) != 0 {
		goto a
	}
	Fn35362(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = b + 8
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, v(u(l0))+20))
	e = q + r
	f = base.I32_div_u_s(e, i(25))
	g = d + f<<2
	s = *I(p.Add(a, v(u(l0))+8))
	if s != d {
		goto c
	}
	h = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	*I(p.Add(a, u(c))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	base.MemoryCopy(m, w, l1, i(160))
	x = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	m.G0 = b + 16
	return
b:
	return
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = t + (e-f*25)*160
	goto d
}
func Fn35415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, e, q, d, r, s, h, j, t, k, w, x, y, z, c i
	var l, n, A, C, f i
	g = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch o + -2 {
	case 0, 2:
		goto c
	default:
		f = g
	}
b:
	return f
c:
	e = 0
	q = Fn35437(m, l1)
	a = m.M
	if q != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	r = Fn35436(m, d)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	s = Fn35438(m, l1)
	a = m.M
	if s == 0 {
		c = e
		goto a
	}
	h = 0
	j = Fn35411(m, d)
	a = m.M
	t = Fn35439(m, d)
	a = m.M
	if j != h-t {
		c = h
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	y = Fn35440(m, d)
	a = m.M
	z = Fn29555(m, w, x, y)
	a = m.M
	c = base.B2i32(z == -1)
a:
	if c == 0 {
		f = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 4
	l = 3
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+16)) = l
	n = 1
	*B(p.Add(a, v(u(l0))+92)) = b(n)
	Fn35345(m, l2, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn35345(m, l2, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = n
		goto b
	}
d:
	return 0
}
func Fn35450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, q, r, s, t, f, g, w, c, x, y, e, h, z, A i
	var C, k, l, n i
	var D j
	o = m.G0
	d = o - 16
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if u(s) < 4 {
		n = -1
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.I64_rotl(D, j(32))
	f = d + 8
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(g)
	*I(p.Add(a, v(u(c))+8)) = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	e = x + -48
c:
	h = e + 24
	if h == y {
		goto d
	}
	z = Fn35452(m, l0, h, e, c+8)
	a = m.M
	if z != 0 {
		e = e + -24
		goto c
	}
d:
	A = *I(p.Add(a, v(u(c))+8))
	C = i(*B(p.Add(a, v(u(c))+12)))
	m.G0 = c + 16
	if A != 0 {
		goto e
	}
	k = -1
f:
	if C != 0 {
		goto g
	}
	l = k
h:
	n = l
b:
	m.G0 = d + 16
	return n
a:
	return 0
e:
	k = 1
	goto f
g:
	l = 0
	goto h
}
func Fn35459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t, w, x, y, z d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = r
	k = m.G0
	f = k - e
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if l == 0 {
		y = *D(p.Add(a, v(u(b))+8))
		z = *D(p.Add(a, u(b)))
		h = base.F64_lt(y, z)
	} else {
		n = m.G0
		g = 16
		c = n - g
		m.G0 = c
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
		*D(p.Add(a, u(c))) = t
		o = Fn29370(m, c+8, c)
		a = m.M
		w = *D(p.Add(a, u(c)))
		x = *D(p.Add(a, v(u(c))+8))
		m.G0 = c + g
		h = (o ^ -1) & base.F64_lt(x, w)
	}
	m.G0 = b + 16
	return h
}
func Fn35545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn35547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, c, d, q, r, e, f, g, s, t, h i
	var w, x i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn35583(m, l0)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k-(l+n) != 0 {
		goto a
	}
	Fn35582(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = b + 8
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, v(u(l0))+20))
	e = q + r
	f = base.I32_div_u_s(e, i(28))
	g = d + f<<2
	s = *I(p.Add(a, v(u(l0))+8))
	if s != d {
		goto c
	}
	h = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	*I(p.Add(a, u(c))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	base.MemoryCopy(m, w, l1, i(144))
	x = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	m.G0 = b + 16
	return
b:
	return
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = t + (e-f*28)*144
	goto d
}
func Fn35744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, c, d, q, r, e, f, g, s, t, h i
	var w, x i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn35762(m, l0)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k-(l+n) != 0 {
		goto a
	}
	Fn35761(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = b + 8
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, v(u(l0))+20))
	e = q + r
	f = base.I32_div_u_s(e, i(25))
	g = d + f<<2
	s = *I(p.Add(a, v(u(l0))+8))
	if s != d {
		goto c
	}
	h = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	*I(p.Add(a, u(c))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	base.MemoryCopy(m, w, l1, i(160))
	x = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	m.G0 = b + 16
	return
b:
	return
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = t + (e-f*25)*160
	goto d
}
func Fn35809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, e, f, k, l, c i
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch g + -2 {
	case 0, 2:
		goto c
	default:
		c = d
	}
a:
	return c
c:
	h = Fn35804(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 4
	e = 3
	*I(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+16)) = e
	f = 1
	*B(p.Add(a, v(u(l0))+92)) = b(f)
	Fn35744(m, l2, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn35744(m, l2, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = f
		goto a
	}
b:
	return 0
}
func Fn35915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, c, d, q, r, e, f, g, s, t, h i
	var w, x i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn35923(m, l0)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k-(l+n) != 0 {
		goto a
	}
	Fn35922(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = b + 8
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, v(u(l0))+20))
	e = q + r
	f = base.I32_div_u_s(e, i(28))
	g = d + f<<2
	s = *I(p.Add(a, v(u(l0))+8))
	if s != d {
		goto c
	}
	h = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	*I(p.Add(a, u(c))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	base.MemoryCopy(m, w, l1, i(144))
	x = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	m.G0 = b + 16
	return
b:
	return
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = t + (e-f*28)*144
	goto d
}
func Fn36727(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, l, c, h, k i
	var n j
	d = -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e < d {
		k = d
	} else {
		f = e + 1
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		*J(p.Add(a, v(u(b))+16)) = n | 2199023255552
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		if g != 0 {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
			c = l
		} else {
			c = 0
		}
		if f < c {
			h = f
		} else {
			h = c
		}
		k = h
	}
	*I(p.Add(a, u(l0))) = k
	return l0
}
func Fn36758(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, l, c, h, k i
	var n j
	d = -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e < d {
		k = d
	} else {
		f = e + 1
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		*J(p.Add(a, v(u(b))+16)) = n | 2199023255552
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		if g != 0 {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
			c = l
		} else {
			c = 0
		}
		if f < c {
			h = f
		} else {
			h = c
		}
		k = h
	}
	*I(p.Add(a, u(l0))) = k
	return l0
}
func Fn36763(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, l, c, h, k i
	var n j
	d = -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e < d {
		k = d
	} else {
		f = e + 1
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		*J(p.Add(a, v(u(b))+16)) = n | 2199023255552
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		if g != 0 {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
			c = l
		} else {
			c = 0
		}
		if f < c {
			h = f
		} else {
			h = c
		}
		k = h
	}
	*I(p.Add(a, u(l0))) = k
	return l0
}
func Fn36847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, e, l, n, o, f, q, g, r, s, h, t, w, c i
	d = 1
	j = Fn36686(m, l0, l1, 0, d, 255)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
	e = 1
	l = Fn36686(m, l0, l1, e, 2, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	o = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(o)
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = -1
	q = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if q&4096 != 0 {
		goto c
	}
	g = 3
d:
	*I(p.Add(a, v(u(l0))+52)) = g
	r = 251
	*B(p.Add(a, v(u(l0))+98)) = b(r)
	s = 31
	*B(p.Add(a, v(u(l0))+104)) = b(s)
	h = 0
	t = *I(p.Add(a, v(u(l0))+44))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	*I(p.Add(a, v(u(l0))+80)) = h - w
	c = h
b:
	return c
a:
	return 0
c:
	g = f
	goto d
}
func Fn37054(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, b, f, g, h, j, c, k i
	_ = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == d {
		goto b
	}
	b = d + -32
	*I(p.Add(a, v(u(l0))+8)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	goto a
b:
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, c, k-c)
	a = m.M
d:
	return l0
c:
	return 0
}
func Fn37607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn37682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn38096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, e, q, d, r, s, h, j, t, k, w, x, y, z, c i
	var l, n, A, C, D, E, f i
	_, _ = A, D
	g = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch o + -2 {
	case 0, 2:
		goto c
	default:
		f = g
	}
b:
	return f
c:
	e = 0
	q = Fn35437(m, l1)
	a = m.M
	if q != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	r = Fn35436(m, d)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	s = Fn35438(m, l1)
	a = m.M
	if s == 0 {
		c = e
		goto a
	}
	h = 0
	j = Fn35411(m, d)
	a = m.M
	t = Fn35439(m, d)
	a = m.M
	if j != h-t {
		c = h
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	y = Fn35440(m, d)
	a = m.M
	z = Fn29555(m, w, x, y)
	a = m.M
	c = base.B2i32(z == -1)
a:
	if c == 0 {
		f = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 4
	l = 3
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+16)) = l
	n = 1
	*B(p.Add(a, v(u(l0))+92)) = b(n)
	A = Fn38093(m, l2, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	D = Fn38093(m, l2, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		f = n
		goto b
	}
d:
	return 0
}
func Fn38171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, h, f, j, k, s, b, t, w, l, n, o, x, c, y i
	var z, q, r i
	var A, B, C, E d
	e = l1 + -24
	g = l1
c:
	h = g + -24
	if h != l2 {
		goto d
	}
	f = l0
e:
	if f != l1 {
		goto f
	}
	return l1
a:
	return r
g:
	r = h
	goto a
d:
	n = g + -48
	o = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(c))) = E
	y = Fn29370(m, c+8, c)
	a = m.M
	if y == o {
		q = o
		goto h
	}
	z = Fn29440(m, e, n)
	a = m.M
	q = z
h:
	m.G0 = c + 16
	if q != 0 {
		g = h
		goto c
	}
	goto g
b:
	r = f + 0
	goto a
f:
	j = f + -24
	k = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	A = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(b))) = B
	t = Fn29370(m, b+8, b)
	a = m.M
	if t == k {
		l = k
		goto i
	}
	w = Fn29440(m, e, j)
	a = m.M
	l = w
i:
	m.G0 = b + 16
	if l != 0 {
		f = j
		goto e
	}
	goto b
	goto b
}
func Fn38178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t, w, x, y, z d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = r
	k = m.G0
	f = k - e
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if l == 0 {
		y = *D(p.Add(a, v(u(b))+8))
		z = *D(p.Add(a, u(b)))
		h = base.F64_lt(y, z)
	} else {
		n = m.G0
		g = 16
		c = n - g
		m.G0 = c
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, u(c))) = t
		o = Fn29370(m, c+8, c)
		a = m.M
		w = *D(p.Add(a, u(c)))
		x = *D(p.Add(a, v(u(c))+8))
		m.G0 = c + g
		h = (o ^ -1) & base.F64_lt(x, w)
	}
	m.G0 = b + 16
	return h
}
func Fn38296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, r, s, t, w, d, x, y, z, A, C, e, D, j i
	var E, F, G, f, H, J, k, K, L, N, g, O, l, P, Q, R i
	var h, S, T, n, U, V, W i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch o + -1 {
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
g:
	return
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 1))))
	if l == 70 {
		goto h
	}
	if l != 48 {
		goto i
	}
h:
	P = 1
	*B(p.Add(a, v(u(g))+9)) = b(P)
j:
	h = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 2, 1))))
	n = T + -48
	if 22 < u(n) {
		goto a
	}
	if i(1)<<(uint(n)%32)&4194307 == 0 {
		goto a
	}
	U = 1
	*B(p.Add(a, v(u(h))+9)) = b(U)
k:
	goto g
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 1))))
	if j == 70 {
		goto l
	}
	if j != 48 {
		goto m
	}
l:
	E = 1
	*B(p.Add(a, v(u(e))+9)) = b(E)
n:
	f = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	k = J + -48
	if 22 < u(k) {
		goto b
	}
	if i(1)<<(uint(k)%32)&4194307 == 0 {
		goto b
	}
	K = 1
	*B(p.Add(a, v(u(f))+9)) = b(K)
o:
	return
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))))
	if y != 70 {
		goto p
	}
	z = 1
	*B(p.Add(a, v(u(d))+9)) = b(z)
q:
	return
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))))
	if r != 70 {
		goto r
	}
	s = 1
	*B(p.Add(a, v(u(c))+9)) = b(s)
s:
	return
r:
	t = i(*B(p.Add(a, v(u(c))+4)))
	if 245 < u((t+-58)&255) {
		goto t
	}
	w = 48
	*B(p.Add(a, v(u(c))+4)) = b(w)
t:
	goto s
p:
	A = i(*B(p.Add(a, v(u(d))+4)))
	if 245 < u((A+-58)&255) {
		goto u
	}
	C = 48
	*B(p.Add(a, v(u(d))+4)) = b(C)
u:
	goto q
m:
	F = i(*B(p.Add(a, v(u(e))+4)))
	if 246 < u((F+-58)&255) {
		goto v
	}
	G = 49
	*B(p.Add(a, v(u(e))+4)) = b(G)
v:
	goto n
b:
	L = i(*B(p.Add(a, u(f))))
	if 247 < u((L+-58)&255) {
		goto w
	}
	N = 50
	*B(p.Add(a, u(f))) = b(N)
w:
	goto o
i:
	Q = i(*B(p.Add(a, v(u(g))+4)))
	if 246 < u((Q+-58)&255) {
		goto x
	}
	R = 49
	*B(p.Add(a, v(u(g))+4)) = b(R)
x:
	goto j
a:
	V = i(*B(p.Add(a, v(u(h))+2)))
	if 247 < u((V+-58)&255) {
		goto y
	}
	W = 50
	*B(p.Add(a, v(u(h))+2)) = b(W)
y:
	goto k
}
func Fn38297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, r, s, t, w, d, x, y, z, A, C, e, D, j i
	var E, F, G, f, H, J, k, K, L, N, g, O, l, P, Q, R i
	var h, S, T, n, U, V, W i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	switch o + -1 {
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
g:
	return
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 1))))
	if l == 70 {
		goto h
	}
	if l != 48 {
		goto i
	}
h:
	P = 1
	*B(p.Add(a, v(u(g))+9)) = b(P)
j:
	h = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 6, 1))))
	n = T + -48
	if 22 < u(n) {
		goto a
	}
	if i(1)<<(uint(n)%32)&4194307 == 0 {
		goto a
	}
	U = 1
	*B(p.Add(a, v(u(h))+9)) = b(U)
k:
	goto g
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 1))))
	if j == 70 {
		goto l
	}
	if j != 48 {
		goto m
	}
l:
	E = 1
	*B(p.Add(a, v(u(e))+9)) = b(E)
n:
	f = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	k = J + -48
	if 22 < u(k) {
		goto b
	}
	if i(1)<<(uint(k)%32)&4194307 == 0 {
		goto b
	}
	K = 1
	*B(p.Add(a, v(u(f))+9)) = b(K)
o:
	return
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))))
	if y != 70 {
		goto p
	}
	z = 1
	*B(p.Add(a, v(u(d))+9)) = b(z)
q:
	return
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))))
	if r != 70 {
		goto r
	}
	s = 1
	*B(p.Add(a, v(u(c))+9)) = b(s)
s:
	return
r:
	t = i(*B(p.Add(a, v(u(c))+4)))
	if 245 < u((t+-58)&255) {
		goto t
	}
	w = 48
	*B(p.Add(a, v(u(c))+4)) = b(w)
t:
	goto s
p:
	A = i(*B(p.Add(a, v(u(d))+4)))
	if 245 < u((A+-58)&255) {
		goto u
	}
	C = 48
	*B(p.Add(a, v(u(d))+4)) = b(C)
u:
	goto q
m:
	F = i(*B(p.Add(a, v(u(e))+4)))
	if 246 < u((F+-58)&255) {
		goto v
	}
	G = 49
	*B(p.Add(a, v(u(e))+4)) = b(G)
v:
	goto n
b:
	L = i(*B(p.Add(a, u(f))))
	if 247 < u((L+-58)&255) {
		goto w
	}
	N = 50
	*B(p.Add(a, u(f))) = b(N)
w:
	goto o
i:
	Q = i(*B(p.Add(a, v(u(g))+4)))
	if 246 < u((Q+-58)&255) {
		goto x
	}
	R = 49
	*B(p.Add(a, v(u(g))+4)) = b(R)
x:
	goto j
a:
	V = i(*B(p.Add(a, v(u(h))+6)))
	if 247 < u((V+-58)&255) {
		goto y
	}
	W = 50
	*B(p.Add(a, v(u(h))+6)) = b(W)
y:
	goto k
}
func Fn38404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, e, f, k, l, n, o, c i
	_, _ = k, n
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch g + -2 {
	case 0, 2:
		goto c
	default:
		c = d
	}
a:
	return c
c:
	h = Fn35804(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 4
	e = 3
	*I(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+16)) = e
	f = 1
	*B(p.Add(a, v(u(l0))+92)) = b(f)
	k = Fn38401(m, l2, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	n = Fn38401(m, l2, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = f
		goto a
	}
b:
	return 0
}
func Fn38477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var f, d, e, c, g, o, h, a, j, q, r, k, b, l, s, n i
	f = l1 + -24
	d = l1
c:
	e = d + -24
	if e != l2 {
		goto d
	}
	c = l0
e:
	if c != l1 {
		goto f
	}
	return l1
a:
	return n
g:
	n = e
	goto a
d:
	r = m.G0
	k = 32
	b = r - k
	m.G0 = b
	l = b + 16
	Fn29839(m, f, l)
	Fn29839(m, d+-48, b)
	s = Fn29840(m, l, b)
	m.G0 = b + k
	if s != 0 {
		d = e
		goto c
	}
	goto g
b:
	n = c + 0
	goto a
f:
	g = c + -24
	o = m.G0
	h = 32
	a = o - h
	m.G0 = a
	j = a + 16
	Fn29839(m, f, j)
	Fn29839(m, g, a)
	q = Fn29840(m, j, a)
	m.G0 = a + h
	if q != 0 {
		c = g
		goto e
	}
	goto b
	goto b
}
func Fn38609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, r, s, t, w, d, x, y, z, A, C, e, D, j i
	var E, F, G, f, H, J, k, K, L, N, g, O, l, P, Q, R i
	var h, S, T, n, U, V, W i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch o + -1 {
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
g:
	return
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 1))))
	if l == 70 {
		goto h
	}
	if l != 48 {
		goto i
	}
h:
	P = 1
	*B(p.Add(a, v(u(g))+9)) = b(P)
j:
	h = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 2, 1))))
	n = T + -48
	if 22 < u(n) {
		goto a
	}
	if i(1)<<(uint(n)%32)&4194307 == 0 {
		goto a
	}
	U = 1
	*B(p.Add(a, v(u(h))+9)) = b(U)
k:
	goto g
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 1))))
	if j == 70 {
		goto l
	}
	if j != 48 {
		goto m
	}
l:
	E = 1
	*B(p.Add(a, v(u(e))+9)) = b(E)
n:
	f = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	k = J + -48
	if 22 < u(k) {
		goto b
	}
	if i(1)<<(uint(k)%32)&4194307 == 0 {
		goto b
	}
	K = 1
	*B(p.Add(a, v(u(f))+9)) = b(K)
o:
	return
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))))
	if y != 70 {
		goto p
	}
	z = 1
	*B(p.Add(a, v(u(d))+9)) = b(z)
q:
	return
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))))
	if r != 70 {
		goto r
	}
	s = 1
	*B(p.Add(a, v(u(c))+9)) = b(s)
s:
	return
r:
	t = i(*B(p.Add(a, v(u(c))+4)))
	if 245 < u((t+-58)&255) {
		goto t
	}
	w = 48
	*B(p.Add(a, v(u(c))+4)) = b(w)
t:
	goto s
p:
	A = i(*B(p.Add(a, v(u(d))+4)))
	if 245 < u((A+-58)&255) {
		goto u
	}
	C = 48
	*B(p.Add(a, v(u(d))+4)) = b(C)
u:
	goto q
m:
	F = i(*B(p.Add(a, v(u(e))+4)))
	if 246 < u((F+-58)&255) {
		goto v
	}
	G = 49
	*B(p.Add(a, v(u(e))+4)) = b(G)
v:
	goto n
b:
	L = i(*B(p.Add(a, u(f))))
	if 247 < u((L+-58)&255) {
		goto w
	}
	N = 50
	*B(p.Add(a, u(f))) = b(N)
w:
	goto o
i:
	Q = i(*B(p.Add(a, v(u(g))+4)))
	if 246 < u((Q+-58)&255) {
		goto x
	}
	R = 49
	*B(p.Add(a, v(u(g))+4)) = b(R)
x:
	goto j
a:
	V = i(*B(p.Add(a, v(u(h))+2)))
	if 247 < u((V+-58)&255) {
		goto y
	}
	W = 50
	*B(p.Add(a, v(u(h))+2)) = b(W)
y:
	goto k
}
func Fn38610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, r, s, t, w, d, x, y, z, A, C, e, D, j i
	var E, F, G, f, H, J, k, K, L, N, g, O, l, P, Q, R i
	var h, S, T, n, U, V, W i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	switch o + -1 {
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
g:
	return
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 1))))
	if l == 70 {
		goto h
	}
	if l != 48 {
		goto i
	}
h:
	P = 1
	*B(p.Add(a, v(u(g))+9)) = b(P)
j:
	h = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 6, 1))))
	n = T + -48
	if 22 < u(n) {
		goto a
	}
	if i(1)<<(uint(n)%32)&4194307 == 0 {
		goto a
	}
	U = 1
	*B(p.Add(a, v(u(h))+9)) = b(U)
k:
	goto g
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 1))))
	if j == 70 {
		goto l
	}
	if j != 48 {
		goto m
	}
l:
	E = 1
	*B(p.Add(a, v(u(e))+9)) = b(E)
n:
	f = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	k = J + -48
	if 22 < u(k) {
		goto b
	}
	if i(1)<<(uint(k)%32)&4194307 == 0 {
		goto b
	}
	K = 1
	*B(p.Add(a, v(u(f))+9)) = b(K)
o:
	return
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))))
	if y != 70 {
		goto p
	}
	z = 1
	*B(p.Add(a, v(u(d))+9)) = b(z)
q:
	return
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))))
	if r != 70 {
		goto r
	}
	s = 1
	*B(p.Add(a, v(u(c))+9)) = b(s)
s:
	return
r:
	t = i(*B(p.Add(a, v(u(c))+4)))
	if 245 < u((t+-58)&255) {
		goto t
	}
	w = 48
	*B(p.Add(a, v(u(c))+4)) = b(w)
t:
	goto s
p:
	A = i(*B(p.Add(a, v(u(d))+4)))
	if 245 < u((A+-58)&255) {
		goto u
	}
	C = 48
	*B(p.Add(a, v(u(d))+4)) = b(C)
u:
	goto q
m:
	F = i(*B(p.Add(a, v(u(e))+4)))
	if 246 < u((F+-58)&255) {
		goto v
	}
	G = 49
	*B(p.Add(a, v(u(e))+4)) = b(G)
v:
	goto n
b:
	L = i(*B(p.Add(a, u(f))))
	if 247 < u((L+-58)&255) {
		goto w
	}
	N = 50
	*B(p.Add(a, u(f))) = b(N)
w:
	goto o
i:
	Q = i(*B(p.Add(a, v(u(g))+4)))
	if 246 < u((Q+-58)&255) {
		goto x
	}
	R = 49
	*B(p.Add(a, v(u(g))+4)) = b(R)
x:
	goto j
a:
	V = i(*B(p.Add(a, v(u(h))+6)))
	if 247 < u((V+-58)&255) {
		goto y
	}
	W = 50
	*B(p.Add(a, v(u(h))+6)) = b(W)
y:
	goto k
}
func Fn38691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, e, q, d, r, s, h, j, t, k, w, x, y, z, c i
	var l, n, A, C, D, E, f i
	_, _ = A, D
	g = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch o + -2 {
	case 0, 2:
		goto c
	default:
		f = g
	}
b:
	return f
c:
	e = 0
	q = Fn35437(m, l1)
	a = m.M
	if q != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	r = Fn35436(m, d)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	s = Fn35438(m, l1)
	a = m.M
	if s == 0 {
		c = e
		goto a
	}
	h = 0
	j = Fn35411(m, d)
	a = m.M
	t = Fn35439(m, d)
	a = m.M
	if j != h-t {
		c = h
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	y = Fn35440(m, d)
	a = m.M
	z = Fn29555(m, w, x, y)
	a = m.M
	c = base.B2i32(z == -1)
a:
	if c == 0 {
		f = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 4
	l = 3
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+16)) = l
	n = 1
	*B(p.Add(a, v(u(l0))+92)) = b(n)
	A = Fn38688(m, l2, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	D = Fn38688(m, l2, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		f = n
		goto b
	}
d:
	return 0
}
func Fn38805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, e, q, d, r, s, h, j, t, k, w, x, y, z, c i
	var l, n, A, C, D, E, f i
	_, _ = A, D
	g = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch o + -2 {
	case 0, 2:
		goto c
	default:
		f = g
	}
b:
	return f
c:
	e = 0
	q = Fn35437(m, l1)
	a = m.M
	if q != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	r = Fn35436(m, d)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	s = Fn35438(m, l1)
	a = m.M
	if s == 0 {
		c = e
		goto a
	}
	h = 0
	j = Fn35411(m, d)
	a = m.M
	t = Fn35439(m, d)
	a = m.M
	if j != h-t {
		c = h
		goto a
	}
	if j != 0 {
		c = 1
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	y = Fn35440(m, d)
	a = m.M
	z = Fn29555(m, w, x, y)
	a = m.M
	c = base.B2i32(z == -1)
a:
	if c == 0 {
		f = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 4
	l = 3
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+16)) = l
	n = 1
	*B(p.Add(a, v(u(l0))+92)) = b(n)
	A = Fn29517(m, l2, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	D = Fn29517(m, l2, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		f = n
		goto b
	}
d:
	return 0
}
func Fn38934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, e, f, k, l, n, o, c i
	_, _ = k, n
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch g + -2 {
	case 0, 2:
		goto c
	default:
		c = d
	}
a:
	return c
c:
	h = Fn35804(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 4
	e = 3
	*I(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+16)) = e
	f = 1
	*B(p.Add(a, v(u(l0))+92)) = b(f)
	k = Fn38931(m, l2, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	n = Fn38931(m, l2, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = f
		goto a
	}
b:
	return 0
}
func Fn39055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, e, f, k, l, n, o, c i
	_, _ = k, n
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch g + -2 {
	case 0, 2:
		goto c
	default:
		c = d
	}
a:
	return c
c:
	h = Fn35804(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 4
	e = 3
	*I(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+16)) = e
	f = 1
	*B(p.Add(a, v(u(l0))+92)) = b(f)
	k = Fn30000(m, l2, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	n = Fn30000(m, l2, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = f
		goto a
	}
b:
	return 0
}
func Fn39354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn29964(m, l1, c+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn29965(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 88
		goto a
	}
b:
	return
}
func Fn39641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, e, g i
	var h, j, k, l d
	f = m.G0
	b = f - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = l
	Fn39643(m, b, b+16, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn39921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn39995(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, b, f, g, h, j, c, k i
	_ = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == d {
		goto b
	}
	b = d + -24
	*I(p.Add(a, v(u(l0))+8)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	goto a
b:
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, c, k-c)
	a = m.M
d:
	return l0
c:
	return 0
}
func Fn40009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, q, r, s, t, f, g, w, c, x, y, e, h, z, A i
	var C, k, l, n i
	var D j
	o = m.G0
	d = o - 16
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if u(s) < 4 {
		n = -1
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.I64_rotl(D, j(32))
	f = d + 8
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(g)
	*I(p.Add(a, v(u(c))+8)) = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	e = x + -48
c:
	h = e + 24
	if h == y {
		goto d
	}
	z = Fn30696(m, l0, h, e, c+8)
	a = m.M
	if z != 0 {
		e = e + -24
		goto c
	}
d:
	A = *I(p.Add(a, v(u(c))+8))
	C = i(*B(p.Add(a, v(u(c))+12)))
	m.G0 = c + 16
	if A != 0 {
		goto e
	}
	k = -1
f:
	if C != 0 {
		goto g
	}
	l = k
h:
	n = l
b:
	m.G0 = d + 16
	return n
a:
	return 0
e:
	k = 1
	goto f
g:
	l = 0
	goto h
}
func Fn40024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g i
	var h, c, j, k, l d
	_ = f
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = base.F64_add(base.F64_mul(h, c), j)
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = base.F64_add(base.F64_mul(c, k), l)
	f = Fn32201(m, l4, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn40151(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, b i
	var k, l, n, o, c, e, q, r, s, t, f, g, h d
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(b))+8)) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = o
	c = *D(p.Add(a, u(b)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	q = Fn11986(m, e)
	a = m.M
	r = Fn11986(m, c)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	f = d(0.5)
	g = Fn11987(m, base.F64_mul(base.F64_sub(s, t), f))
	a = m.M
	h = Fn11987(m, base.F64_mul(base.F64_sub(c, e), f))
	a = m.M
	m.G0 = b + 32
	return base.F64_add(base.F64_mul(base.F64_mul(q, r), base.F64_mul(g, g)), base.F64_mul(h, h))
}
func Fn40156(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, b i
	var k, l, n, o, c, e, q, r, s, t, f, g, h d
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(b))+8)) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = o
	c = *D(p.Add(a, u(b)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	q = Fn11986(m, e)
	a = m.M
	r = Fn11986(m, c)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	f = d(0.5)
	g = Fn11987(m, base.F64_mul(base.F64_sub(s, t), f))
	a = m.M
	h = Fn11987(m, base.F64_mul(base.F64_sub(c, e), f))
	a = m.M
	m.G0 = b + 32
	return base.F64_add(base.F64_mul(base.F64_mul(q, r), base.F64_mul(g, g)), base.F64_mul(h, h))
}
func Fn40175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn40251(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, b, f, g, h, j, c, k i
	_ = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == d {
		goto b
	}
	b = d + -24
	*I(p.Add(a, v(u(l0))+8)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	goto a
b:
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, c, k-c)
	a = m.M
d:
	return l0
c:
	return 0
}
func Fn40288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, t, b, k, l, e, f i
	var w, x, n, y, z, o, g, h, A, B, C, D, q, r, E, F j
	var G d
	s = m.G0
	c = s - 32
	m.G0 = c
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	t = m.G0
	b = t - 48
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if k != l {
		y = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = y
		z = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = z
		o = 0
		e = k
		g = o
		h = o
		for {
			f = e + 24
			if f == l {
				q = g
				r = h
				break
			}
			G = Fn40206(m, b+32, e, f)
			a = m.M
			Fn9596(m, b+16, G)
			a = m.M
			A = *J(p.Add(a, v(u(b))+16))
			B = *J(p.Add(a, v(u(b))+24))
			Fn9591(m, b, g, h, A, B)
			a = m.M
			C = *J(p.Add(a, v(u(b))+8))
			D = *J(p.Add(a, u(b)))
			e = f
			g = D
			h = C
			continue
			break
		}
	} else {
		n = 0
		q = n
		r = n
	}
	*J(p.Add(a, u(c))) = q
	*J(p.Add(a, v(u(c))+8)) = r
	m.G0 = b + 48
	E = *J(p.Add(a, u(c)))
	F = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = F
	*J(p.Add(a, u(l0))) = E
	m.G0 = c + 32
	return
}
func Fn40290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, k, l, e, f, n, o, q, r, s, t j
	var w, h, b, x, c, y, d, z i
	g = 0
	w = m.G0
	h = 32
	b = w - h
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	x = m.G0
	c = x - h
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = y
	e = g
	f = g
	for {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if d != z {
			Fn40297(m, c+16, d, b+16)
			a = m.M
			n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			Fn9591(m, c, e, f, n, o)
			a = m.M
			q = *J(p.Add(a, v(u(c))+8))
			r = *J(p.Add(a, u(c)))
			d = d + 20
			e = r
			f = q
			continue
		}
		break
		break
	}
	*J(p.Add(a, u(b))) = e
	*J(p.Add(a, v(u(b))+8)) = f
	m.G0 = c + 32
	s = *J(p.Add(a, u(b)))
	t = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = t
	*J(p.Add(a, u(l0))) = s
	m.G0 = b + 32
	return
}
func Fn40379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, c, g, d, h, j, k i
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == g {
		m.G0 = b + 16
		return
	}
	d = c + 24
	Fn29492(m, l1, d)
	a = m.M
	Fn29493(m, l1, d)
	a = m.M
	h = Fn29478(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 88
		goto a
	}
	return
}
func Fn40395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l3
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn40836(m, l0, l1, l2, b+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn40835(m, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn40396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn29964(m, l1, c+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn29965(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 88
		goto a
	}
b:
	return
}
func Fn40484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, q, r, s, t, f, g, w, c, x, y, e, h, z, A i
	var C, k, l, n i
	var D j
	o = m.G0
	d = o - 16
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if u(s) < 4 {
		n = -1
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.I64_rotl(D, j(32))
	f = d + 8
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(g)
	*I(p.Add(a, v(u(c))+8)) = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	e = x + -48
c:
	h = e + 24
	if h == y {
		goto d
	}
	z = Fn30696(m, l0, h, e, c+8)
	a = m.M
	if z != 0 {
		e = e + -24
		goto c
	}
d:
	A = *I(p.Add(a, v(u(c))+8))
	C = i(*B(p.Add(a, v(u(c))+12)))
	m.G0 = c + 16
	if A != 0 {
		goto e
	}
	k = -1
f:
	if C != 0 {
		goto g
	}
	l = k
h:
	n = l
b:
	m.G0 = d + 16
	return n
a:
	return 0
e:
	k = 1
	goto f
g:
	l = 0
	goto h
}
func Fn40622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, q, r, s, t, f, g, w, c, x, y, e, h, z, A i
	var C, k, l, n i
	var D j
	o = m.G0
	d = o - 16
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if u(s) < 4 {
		n = -1
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.I64_rotl(D, j(32))
	f = d + 8
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(g)
	*I(p.Add(a, v(u(c))+8)) = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	e = x + -48
c:
	h = e + 24
	if h == y {
		goto d
	}
	z = Fn35452(m, l0, h, e, c+8)
	a = m.M
	if z != 0 {
		e = e + -24
		goto c
	}
d:
	A = *I(p.Add(a, v(u(c))+8))
	C = i(*B(p.Add(a, v(u(c))+12)))
	m.G0 = c + 16
	if A != 0 {
		goto e
	}
	k = -1
f:
	if C != 0 {
		goto g
	}
	l = k
h:
	n = l
b:
	m.G0 = d + 16
	return n
a:
	return 0
e:
	k = 1
	goto f
g:
	l = 0
	goto h
}
func Fn40696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn40950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, f, k, e, l i
	var n, o, g, q, r, h d
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = base.F64_sub(n, o)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = base.F64_sub(q, r)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	e = k - c
	m.G0 = e
	l = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	m.G0 = b + 16
	return l
}
func Fn41006(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, b i
	var k, l, n, o, c, e, q, r, s, t, f, g, h d
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(b))) = o
	c = *D(p.Add(a, u(b)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	q = Fn11986(m, e)
	a = m.M
	r = Fn11986(m, c)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	f = d(0.5)
	g = Fn11987(m, base.F64_mul(base.F64_sub(s, t), f))
	a = m.M
	h = Fn11987(m, base.F64_mul(base.F64_sub(c, e), f))
	a = m.M
	m.G0 = b + 32
	return base.F64_add(base.F64_mul(base.F64_mul(q, r), base.F64_mul(g, g)), base.F64_mul(h, h))
}
func Fn41357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn32894(m, l1, c+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn32895(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 104
		goto a
	}
b:
	return
}
func Fn41638(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, b, f, g, h, j, c, k i
	_ = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == d {
		goto b
	}
	b = d + -44
	*I(p.Add(a, v(u(l0))+8)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	goto a
b:
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, c, k-c)
	a = m.M
d:
	return l0
c:
	return 0
}
func Fn41727(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, b, f, g, h, j, c, k i
	_ = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == d {
		goto b
	}
	b = d + -44
	*I(p.Add(a, v(u(l0))+8)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	goto a
b:
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, c, k-c)
	a = m.M
d:
	return l0
c:
	return 0
}
func Fn41829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f j
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	b = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	d = Fn7941(m, l0+12, l1+8)
	a = m.M
	*I(p.Add(a, u(l0))) = 10891860
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	*I(p.Add(a, u(b))) = 10891884
	*I(p.Add(a, v(u(l0))+20)) = 10891904
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = e
	f = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(l0))+28)) = base.I64_rotl(f, j(32))
	return l0
}
func Fn41906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c, d j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	b = Fn41833(m, l0+4, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10980936
	*I(p.Add(a, u(l0))) = 10980876
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	*I(p.Add(a, u(b))) = 10980900
	*I(p.Add(a, v(u(l0))+20)) = 10980920
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = c
	d = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(l0))+28)) = base.I64_rotl(d, j(32))
	return l0
}
func Fn41908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c, d j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	b = Fn41833(m, l0+4, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10981192
	*I(p.Add(a, u(l0))) = 10981132
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	*I(p.Add(a, u(b))) = 10981156
	*I(p.Add(a, v(u(l0))+20)) = 10981176
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = c
	d = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(l0))+28)) = base.I64_rotl(d, j(32))
	return l0
}
func Fn41974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c, d j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	b = Fn41833(m, l0+4, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10894216
	*I(p.Add(a, u(l0))) = 10894156
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	*I(p.Add(a, u(b))) = 10894180
	*I(p.Add(a, v(u(l0))+20)) = 10894200
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = c
	d = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(l0))+28)) = base.I64_rotl(d, j(32))
	return l0
}
func Fn42118(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var g, b, h i
	var c, e, f, j d
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_div(base.F64_mul(base.F64_sub(base.F64_add(base.F64_mul(c, c), base.F64_mul(e, e)), base.F64_mul(f, f)), d(0.5)), base.F64_mul(c, e))
	j = Fn42122(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return d(0)
	}
	m.G0 = b + 16
	return j
}
func Fn42692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 304)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8))) = 4600972580633197082
		*I(p.Add(a, u(b))) = 10954828
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 304)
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
func Fn42697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 304)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8))) = 4596468981005826586
		*I(p.Add(a, u(b))) = 10955436
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 304)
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
func Fn43610(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, l i
	var n j
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4316, 8))) = n
	c = *I(p.Add(a, v(u(b))+v(k[13])))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(3300), 4))), u(g))
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 6096, 4))) = 0
	return l0
b:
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
func Fn43745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, j, k, l, d, n i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = l4
	f = Fn43746(m, l1, 1, l2, l3, b, b, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l0, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = b
		goto c
	}
b:
	d = 1
c:
	n = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = e
	return d
a:
	return 0
}
func Fn43876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g i
	var h j
	_ = d
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = 10998240
	d = Fn43877(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			Fn9018(m, b, g-b)
			a = m.M
		}
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(h)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn43925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(d) < u(b+l2) {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
		g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0+8, l1, l2)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		if g == 0 {
			c = l2
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
			c = j
		}
		return c
	}
	if l2 == 0 {
	} else {
		base.MemoryCopy(m, l1, b, l2)
	}
	e = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = e + l2
	return l2
}
func Fn43946(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, e, c, f, j, k, l i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < g {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+24)) = d
b:
	c = *I(p.Add(a, v(u(l0))+16))
	f = 0
	*I(p.Add(a, v(u(l0))+16)) = f
	if c == f {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	m.T0[k].(func(*base.Module, i))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	return
a:
	e = 0
	*B(p.Add(a, v(u(l0))+31)) = b(e)
	*B(p.Add(a, v(u(l0))+20)) = b(e)
	goto b
d:
	return
}
func Fn43969(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	*I(p.Add(a, u(l0))) = 11000376
	c = l0 + 16
	Fn52066(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 11000340
	Fn52066(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
c:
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
}
func Fn43978(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, c, f, g, h, k, l, n, o, q, d, r, s, t, w, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	o = m.T0[n].(func(*base.Module, i, j) i)(m, b, l1+base.I64_extend_i32_s(h))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		e = 1
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, j) i)(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = t
b:
	return e
a:
	return 0
}
func Fn43979(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, c, f, g, h, k, l, n, o, q, d, r, s, t, w, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i, j) i)(m, b, l1+base.I64_extend_i32_s(h))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		e = 1
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, j) i)(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = t
b:
	return e
a:
	return 0
}
func Fn44127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, j, k, l, n, d, o i
	e = Fn28312(m, l1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = l1 + 776
	c = 0
	Fn15023(m, b, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15023(m, b, 1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn43617(m, 18376512, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	Fn28309(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = e | j
	if d != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2636, 4)))
	*I(p.Add(a, v(u(l1))+2636)) = o + 1
b:
	return d
a:
	return 0
}
func Fn44170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, e, c, h, j, k, l, n, o, d i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	e = 1
	c = l0 + 104
	h = Fn44033(m, c, l1, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = e
		goto b
	}
	k = Fn44031(m, c, l1, b+12, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	n = Fn44032(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn44174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, j, k, l i
	_ = k
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 16
	f = Fn9423(m, c, 64, 50934, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l1, c, f, 15060140)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 80
		return 0
	}
a:
	return 0
}
func Fn44175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, j, k, l i
	_ = k
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = b + 16
	f = Fn9423(m, c, 64, 50934, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l1, c, f, 15060140)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 80
		return 0
	}
a:
	return 0
}
func Fn44287(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4))) = 11002828
	*I(p.Add(a, u(l0))) = 11002684
	*I(p.Add(a, v(u(l0))+344)) = 11002808
	b = *I(p.Add(a, v(u(l0))+204))
	if b == 0 {
	} else {
		if b == l0+252 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+204)) = 0
	}
	c = Fn44199(m, l0, 11002840)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn44374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l i
	var n j
	_ = k
	d = m.G0
	b = d - 272
	m.G0 = b
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	c = b + 16
	e = Fn9423(m, c, 256, 50946, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	k = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, l1, c, e, 15060140)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 272
		return 0
	}
a:
	return 0
}
func Fn44375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l i
	var n j
	_ = k
	d = m.G0
	b = d - 272
	m.G0 = b
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0+-44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	c = b + 16
	e = Fn9423(m, c, 256, 50946, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	k = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, l1, c, e, 15060140)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 272
		return 0
	}
a:
	return 0
}
func Fn44395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, j, k i
	_ = j
	d = m.G0
	a = d - 272
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l0 + 92
	c = a + 16
	e = Fn9423(m, c, 256, 173699, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 48, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, l1, c, e, 15060140)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 272
		return 0
	}
a:
	return 0
}
func Fn44396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, j, k i
	_ = j
	d = m.G0
	a = d - 272
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l0 + -68
	c = a + 16
	e = Fn9423(m, c, 256, 173699, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 48, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, l1, c, e, 15060140)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 272
		return 0
	}
a:
	return 0
}
func Fn44401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	var g j
	c = m.G0
	a = c - 64
	m.G0 = a
	base.MemoryCopy(m, a, l0+92, i(40))
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 136, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = g
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 152, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 4))) = d
	e = Fn44031(m, l0+160, l1, a, 52)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 64
	return e
}
func Fn44402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	var g j
	c = m.G0
	a = c - 64
	m.G0 = a
	base.MemoryCopy(m, a, l0+-68, i(40))
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l0+-24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = g
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0+-8)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 4))) = d
	e = Fn44031(m, l0, l1, a, 52)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 64
	return e
}
func Fn44521(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+116)) = 0
	}
	*I(p.Add(a, u(l0))) = 10997512
	d = i(*B(p.Add(a, v(u(l0))+100)))
	if d&2 == 0 {
	} else {
		e = *I(p.Add(a, v(u(l0))+92))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn44631(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if b == 0 {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
		if d != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+108)) = 0
	}
	*I(p.Add(a, u(l0))) = 11010180
	c = *I(p.Add(a, v(u(l0))+92))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = 11012784
	b = base.AtomicLoad32_8u(m, i(0), i(18380616))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18380616)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn44744(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18380612, 4))) = e
	Fn8949(m, 18380616)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18380612, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	return l0
a:
	return 0
}
func Fn44892(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, e, c, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		b = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		h = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if b == l0 {
		} else {
			c = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				Fn9018(m, c, 32)
				a = m.M
				if f != l0 {
					c = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn44915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, k, b, l, c, n, o, q, r, s, d i
	var t j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn44950(m, e, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if !(1 <= b) {
		return 2
	}
	c = Fn44908(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		d = c
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	t = m.T0[q].(func(*base.Module, i) j)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn43718(m, l0, b, t)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
b:
	return d
a:
	return 0
}
func Fn44948(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, k, l, n, o, q, f, c, g, r, s, t, h, j, d i
	e = l0 + 48
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if b == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn44942(m, e, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn44942(m, e, l)
		a = m.M
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(b))+32))
			q = *I(p.Add(a, v(u(b))+40))
			Fn9018(m, o, q&2147483647)
			a = m.M
		}
		Fn9058(m, b)
		a = m.M
	}
	f = *I(p.Add(a, v(u(l0))+32))
	if f == 0 {
	} else {
		c = f
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
			if -1 < r {
			} else {
				s = *I(p.Add(a, v(u(c))+24))
				t = *I(p.Add(a, v(u(c))+32))
				Fn9018(m, s, t&2147483647)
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
	h = *I(p.Add(a, v(u(l0))+20))
	j = 0
	*I(p.Add(a, v(u(l0))+20)) = j
	if h == j {
	} else {
		Fn9058(m, h)
		a = m.M
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = d
		Fn9058(m, d)
		a = m.M
	}
	return l0
}
func Fn44990(m *base.Module, l0 int32, l1 int32) {
	var o u
	a := m.M
	var q, r, g, s, t, h, w, x, y, z, j, d, c, A, l, e i
	var n, f, C, D i
	_, _, _ = s, x, D
	q = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if q != 1 {
		goto a
	}
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	s = Fn9563(m, g+4, r)
	a = m.M
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(t)
	h = l0 + 360
	Fn44921(m, l1, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn44920(m, h, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	j = *I(p.Add(a, k[21]))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(z)
	d = j + 4
c:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = 0
	e = c & 2147483647
	if e == 1 {
		goto d
	}
	n = c + -1
e:
	if e == 2147483647 {
		goto f
	}
	f = n
g:
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != C {
		goto c
	}
	if f != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	if -1 < c {
		goto a
	}
h:
	D = Fn9368(m, d, e)
	a = m.M
a:
	return
b:
	return
d:
	n = l
	goto e
f:
	f = l
	goto g
}
func Fn45061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, g, y, z, e, c, f, n, A, k, C, o, q, h, j, D i
	var l, E, r, d, s, t, F, w i
	x = m.G0
	g = x - 16
	m.G0 = g
	y = Fn45059(m, g, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = y
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == e {
		d = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	n = base.I32_popcnt(c)
	if 1 < u(n) {
		goto e
	}
	k = (c + -1) & f
b:
	C = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C+k<<2)), 0, 4)))
	if o == 0 {
		d = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == 0 {
		d = e
		goto a
	}
	h = q
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j == f {
		goto g
	}
	if 1 < u(n) {
		goto h
	}
	l = j & (c + -1)
c:
	if l != k {
		d = e
		goto a
	}
i:
	r = *I(p.Add(a, u(h)))
	if r != 0 {
		h = r
		goto f
	}
	d = e
a:
	if d != 0 {
		goto j
	}
	w = 0
k:
	m.G0 = g + 16
	return w
d:
	return 0
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 1))) = b(F)
	*I(p.Add(a, v(u(t))+4)) = d
	w = s
	goto k
e:
	if u(f) < u(c) {
		k = f
		goto b
	}
	A = base.I32_rem_u_s(f, c)
	k = A
	goto b
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if E != f {
		goto i
	}
	d = h
	goto a
h:
	if u(j) < u(c) {
		l = j
		goto c
	}
	D = base.I32_rem_u_s(j, c)
	l = D
	goto c
}
func Fn45184(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, h, j, k, l, d, n i
	for {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		b = 1
		f = 0
		g = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, e, i(0), 1)), 255, base.Ui32(b)))
		if g&b == f {
			break
		}
		c = Fn9143(m)
		a = m.M
		if c != 0 {
			h = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(h+28)), 0, 4))) = c
		} else {
		}
		continue
		break
	}
	for {
		j = *I(p.Add(a, v(u(l0))+16))
		k = 0
		l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
		if l == k {
			break
		}
		d = Fn9143(m)
		a = m.M
		if d != 0 {
			n = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = d
		} else {
		}
		continue
		break
	}
	return
}
func Fn45360(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, k, l, n, c, d i
	var o j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(f) <= u(b) {
		goto a
	}
	g = Fn45317(m, b, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = g + 56
	*I(p.Add(a, v(u(l0))+4)) = c
	d = c
c:
	*I(p.Add(a, v(u(l0))+4)) = d
	return
a:
	l = Fn45361(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	d = l
	goto c
b:
	k = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
d:
	return
}
func Fn45471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n, o, q, r, s i
	if l2 != 0 {
		goto a
	}
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i, i) i)(m, l0, l1, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return g
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	d = k + i(u(l1)>>3)
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = l & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(d))) = b(n)
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = Fn28756(m, q+l1*20, l2, l3, 15060140)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
b:
	return 0
}
func Fn45479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, f, g, h, e, j, k, l, b i
	c = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(u(l1)>>3))), 0, 1))))
	if i(u(g)>>(uint(l1&7)%32))&c != 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(d))+4))
	e = h + l1*20
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if j != l3 {
		b = 2
		goto a
	}
	k = Fn11009(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, l2, k, l3)
c:
	b = base.B2i32(l2 == 0)
a:
	return b
b:
	return 0
}
func Fn45481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, D, E, F, j, G, H, J, b, d, c, k, l, K, n i
	var o, q, r, e, s, t, w, x, L, y, f, z, A, C i
	g = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(u(l1)>>3))), 0, 1))))
	if i(u(E)>>(uint(l1&7)%32))&g != 0 {
		A = g
		goto a
	}
	F = *I(p.Add(a, v(u(h))+4))
	j = F + l1*20
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if G == 0 {
		goto d
	}
	H = Fn11009(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	b = H
b:
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = b + 1
	k = d & 255
	if k == 32 {
		b = c
		goto b
	}
	if 4294967290 < u(d+-14) {
		b = c
		goto b
	}
	switch k + -43 {
	case 0:
		l = 1
		goto c
	default:
	case 2:
		goto f
	}
	n = d
	o = b + 0
	q = 1
g:
	r = n + -48
	if 9 < u(r) {
		f = 0
		goto h
	}
	e = o + 1
	s = r
	t = 0
i:
	w = 10
	x = t*w - s
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	y = L + -48
	if u(y) < u(w) {
		e = e + 1
		s = y
		t = x
		goto i
	}
	f = x
h:
	if q != 0 {
		goto j
	}
	z = f
k:
	C = z
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = C
	return 0
a:
	return A
d:
	if l3 != 0 {
		C = l3
		goto l
	}
	A = 2
	goto a
e:
	return 0
c:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	n = K
	o = c
	q = l
	goto g
f:
	l = 0
	goto c
j:
	z = 0 - f
	goto k
}
func Fn45520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w i
	_, _, _ = c, f, o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9696(m, b, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn9696(m, e, l1+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = Fn9696(m, n, l1+44)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = s
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = w
		return
	}
a:
	return
}
func Fn45568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, e, h, j, k, c, l, f, n, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= d {
		b = 2
		goto a
	}
	e = 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == e {
		b = e
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
	c = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, d, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	f = 2
	if c == f {
		b = f
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	b = c
a:
	return b
b:
	return 0
}
func Fn45569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, e, h, j, k, c, l, f, n, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= d {
		b = 2
		goto a
	}
	e = 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == e {
		b = e
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 92, 4)))
	c = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, d, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	f = 2
	if c == f {
		b = f
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	b = c
a:
	return b
b:
	return 0
}
func Fn45571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, e, h, j, k, c, l, f, n, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= d {
		b = 2
		goto a
	}
	e = 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == e {
		b = e
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	c = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, d, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	f = 2
	if c == f {
		b = f
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	b = c
a:
	return b
b:
	return 0
}
func Fn45619(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, q, d, r, e, f, c, g, h, j, k, l, s i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if o != 0 {
	} else {
		q = *I(p.Add(a, v(u(l0))+8))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		r = *I(p.Add(a, v(u(l0))+4))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		if d == e {
		} else {
			f = d
			for {
				c = f + -12
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
				g = b + 12
				h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				if j == 0 {
				} else {
					Fn14958(m, h, j)
					a = m.M
					k = *I(p.Add(a, u(g)))
					l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
					s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
					Fn9018(m, l, s-l)
					a = m.M
				}
				if c != e {
					f = c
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
func Fn45659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, e, h, j, k, c, l, f, n, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= d {
		b = 2
		goto a
	}
	e = 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == e {
		b = e
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
	c = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, d, l1, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	f = 2
	if c == f {
		b = f
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	b = c
a:
	return b
b:
	return 0
}
func Fn45685(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, c, g, d, h, j, l, n i
	_, _, _ = h, j, l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11017504
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 1))))
	if e != 0 {
	} else {
		b = *I(p.Add(a, v(u(l0))+892))
		if b == 0 {
		} else {
			f = *I(p.Add(a, v(u(l0))+888))
			if b == f {
			} else {
				c = *I(p.Add(a, v(u(l0))+8))
				g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4260, 4)))
				if b == g {
				} else {
					d = c + 3240
					h = Fn9546(m, d)
					a = m.M
					*I(p.Add(a, v(u(c))+v(k[22]))) = b
					j = Fn9550(m, d)
					a = m.M
				}
			}
		}
	}
	l = Fn15630(m, l0+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	return l0
}
func Fn45881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14932, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+c*56)), 20, 4)))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if 1 < u(e+-3) {
		goto a
	}
	f = base.AtomicLoad32_8u(m, l0, i(0))
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+1492))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1442, 1))))
	if h&4 == 0 {
		goto c
	}
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if j != 1 {
		goto b
	}
c:
	Fn45880(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	return
a:
	return
b:
	Fn45879(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
d:
	return
}
func Fn45925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = 11020256
	b = base.AtomicLoad32_8u(m, i(0), i(18385260))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18385260)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn45927(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385256, 4))) = e
	Fn8949(m, 18385260)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18385256, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	return l0
a:
	return 0
}
func Fn45985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, c, h, j, d, k, e, l, n, o, q, r, s i
	_ = q
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+g*1200)), 100, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	d = Fn14820(m, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	m.T0[n].(func(*base.Module, i, i, i))(m, e, d, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn7950(m, l2, 1287929, 33)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(s)
b:
	return
a:
	return
}
func Fn46436(m *base.Module) int32 {
	a := m.M
	var c, b, e, f, d, g, h, k, l i
	var n j
	c = m.G0
	b = Fn52206(m, 464, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	return 0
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
c:
	d = Fn51257(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-32)), 0, 4)))
		return d + l
	}
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn46846(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn46859(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = 11027536
	c = 1
	*B(p.Add(a, v(u(l0))+80)) = b(c)
	*B(p.Add(a, v(u(l0))+32)) = b(c)
	*B(p.Add(a, v(u(l0))+8)) = b(c)
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+100))
		Fn9058(m, e)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+40)) = 11027476
	f = i(*S(p.Add(a, v(u(l0))+75)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+64))
		Fn9058(m, g)
		a = m.M
	}
	return l0
}
func Fn46876(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn46883(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47137(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47137(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn46897(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47137(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47137(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn46928(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn46937(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn46970(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47137(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47137(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47014(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47031(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47942(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47942(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47057(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47137(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47137(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47118(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g, h, j, k i
	Fn46852(m, l0, 1)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn46904(m, l0, 1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn46980(m, l0, 1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn46872(m, l0, 1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn46890(m, l0, 1)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47116(m, l0, 1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn47008(m, l0, 1)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn47043(m, l0, 1)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47117(m, l0, 1)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn47069(m, l0, 1)
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn47137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, k, e, l, f, n, c, o, g, q, h, r, s, t i
	var w i
	_, _ = k, o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = *I(p.Add(a, v(u(l0))+8))
	b = i(*S(p.Add(a, v(u(l0))+19)))
	k = base.B2i32(b < 0)
	if b < 0 {
		e = j
	} else {
		e = l0 + 8
	}
	l = *I(p.Add(a, v(u(l0))+12))
	if b < 0 {
		f = l
	} else {
		f = b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	o = base.B2i32(c < 0)
	if c < 0 {
		g = n
	} else {
		g = l1 + 8
	}
	q = *I(p.Add(a, v(u(l1))+12))
	if c < 0 {
		h = q
	} else {
		h = c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i, i, i) i)(m, d, e, f, g, h, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	return i(u(t) >> 31)
}
func Fn47289(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47316(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47137(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47137(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47335(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47137(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47137(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47354(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47373(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47392(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47137(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47137(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47411(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47942(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47942(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47430(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47449(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47468(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47137(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47137(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47506(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47485(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47491(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47490(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47490(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47513(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47136(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47136(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47541(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47524(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47530(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47529(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47529(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47546(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47137(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47137(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47568(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47551(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47557(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47556(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47556(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47592(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47575(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47581(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47580(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47580(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47619(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47602(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47608(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47607(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47607(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47646(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47629(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47635(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47634(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47634(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47652(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, g, l, a, h, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
c:
	g = Fn47942(m, b+16, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	a = b
e:
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	if j != 0 {
		b = j
		f = a
		goto c
	}
	if a == d {
		goto a
	}
	n = Fn47942(m, l1, a+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		k = a
		goto h
	}
a:
	k = d
h:
	return k
b:
	return 0
d:
	a = f
	goto e
f:
	h = 4
	goto g
}
func Fn47676(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47659(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47665(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47664(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47664(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47703(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47686(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47692(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47691(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47691(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47729(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47710(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47716(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47715(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47715(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47757(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h, k, l i
	var n j
	_, _, _ = c, g, k
	b = m.G0
	a = b - 48
	m.G0 = a
	c = Fn47740(m, a+12, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn47746(m, l0, l1, a+12)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn47745(m, a+12)
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn47745(m, a+12)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, d, f, g, h, k, l i
	var n j
	e = m.G0
	c = l1 + 8
	d = Fn47776(m, c, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = d
	Fn47777(m, c, d+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	l = 1
	*B(p.Add(a, v(u(l0))+8)) = b(l)
	return
a:
	return
b:
	k = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, d, f, g, h, k, l i
	var n j
	e = m.G0
	c = l1 + 8
	d = Fn47785(m, c, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = d
	Fn47786(m, c, d+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	l = 1
	*B(p.Add(a, v(u(l0))+8)) = b(l)
	return
a:
	return
b:
	k = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, d, f, g, h, k, l i
	var n j
	e = m.G0
	c = l1 + 8
	d = Fn47802(m, c, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = d
	Fn47803(m, c, d+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	l = 1
	*B(p.Add(a, v(u(l0))+8)) = b(l)
	return
a:
	return
b:
	k = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn47816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, f, g, c, h, j, k, l, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	f = Fn47507(m, l0, l2, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		d = 0
		goto b
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	h = Fn47852(m, l1, l2, 1, c, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(b, v(u(a))+12))
	Fn47515(m, l0, l2, k, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = h
b:
	m.G0 = a + 16
	return d
a:
	return 0
}
func Fn47817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, f, g, c, h, j, k, l, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	f = Fn47511(m, l0, l2, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		d = 0
		goto b
	}
	c = 0
	*I(p.Add(b, base.MemoryEA32(m, u(a), 12, 16))) = c
	h = Fn47843(m, l1, l2, 1, c, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(b, v(u(a))+12))
	Fn47522(m, l0, l2, k, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = h
b:
	m.G0 = a + 16
	return d
a:
	return 0
}
func Fn47971(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027784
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
	Fn9018(m, l0, 72)
	a = m.M
	return
}
func Fn47976(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027980
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+44))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, g)
		a = m.M
	}
	Fn9018(m, l0, 56)
	a = m.M
	return
}
func Fn48870(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11060948
	*I(p.Add(a, u(l0))) = 11060784
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 51, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+40))
		Fn9058(m, c)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11060364
	*I(p.Add(a, u(l0))) = 11060236
	d = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn49291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, n, e, f, E, F, G, J, o, K, L, g, j, c, k, q i
	var r, N, s, t, w, x, O, l, d, y, z, A, P, Q, R, C i
	D = m.G0
	n = 128
	e = D - n
	m.G0 = e
	f = Fn46400(m, 16043876, l1, e, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 8
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if J < 0 {
		goto b
	}
	o = l0
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if L < 0 {
		goto d
	}
	g = l1
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))) = b(F)
	j = f + 3
	c = 0
f:
	k = l2 + c
	if c == 192 {
		goto g
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		j = j + r
		c = c + r
		goto f
	}
h:
	*H(p.Add(a, v(u(l2))+2)) = h(c)
	s = f + c + 3
	*H(p.Add(a, u(l2))) = h(s)
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, k+8, e, f)
i:
	t = 0
	w = s & 65535
	x = l2 + 6 + w
	*B(p.Add(a, base.MemoryEA(m, v(u(x+-1)), 0, 1))) = b(t)
	O = Fn9478(m, g)
	a = m.M
	if u(387-w) <= u(O) {
		goto j
	}
	l = g
	d = j & 65535
k:
	y = l2 + d
	if d == 386 {
		goto l
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+6)), 0, 1))) = b(z)
	A = 1
	if z != 0 {
		l = l + A
		d = d + A
		goto k
	}
m:
	Q = i(*H(p.Add(a, u(l2))))
	C = d - Q
n:
	*H(p.Add(a, v(u(l2))+4)) = h(C)
	m.G0 = e + 128
	return
a:
	return
b:
	o = G
	goto c
d:
	g = K
	goto e
g:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(N)
	goto h
j:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(R)
	C = t
	goto n
l:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y+6)), 0, 1))) = b(P)
	goto m
}
func Fn49638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, l, c, n, o, q, r, s, t, w i
	var x i
	var y j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-220)), 0, 4)))
	b = l0 + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	y = m.T0[g].(func(*base.Module, i) j)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-48)), 0, 4)))
	c = l0 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i, i, j, i) i)(m, b, l1, y, q)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
}
func Fn49724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, l, c, n, o, q, r, s, t, w i
	var x i
	var y j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-220)), 0, 4)))
	b = l0 + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	y = m.T0[g].(func(*base.Module, i) j)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-48)), 0, 4)))
	c = l0 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i, i, j, i) i)(m, b, l1, y, q)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
}
func Fn50282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, n, o, q, d, e, r, s, t, w, f, g, x, y, z i
	var h, A, C, j, D, E, F, k, G, J, K, L i
	_ = K
	c = 369642
	l = Fn17637(m, l2, c)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	o = *I(p.Add(a, u(l2)))
	if l == n+o*48 {
	} else {
		q = Fn25611(m, l2, c)
		a = m.M
		d = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 22, 2))))
		if d&8 == 0 {
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 1))) = b(base.B2i32(d == 10))
		}
	}
	e = 369801
	r = Fn17637(m, l2, e)
	a = m.M
	s = *I(p.Add(a, v(u(l2))+16))
	t = *I(p.Add(a, u(l2)))
	if r == s+t*48 {
	} else {
		w = Fn25611(m, l2, e)
		a = m.M
		f = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 22, 2))))
		if f&8 == 0 {
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(l0+9)), 0, 1))) = b(base.B2i32(f == 10))
		}
	}
	g = 298587
	x = Fn17637(m, l2, g)
	a = m.M
	y = *I(p.Add(a, v(u(l2))+16))
	z = *I(p.Add(a, u(l2)))
	if x == y+z*48 {
	} else {
		h = Fn25611(m, l2, g)
		a = m.M
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 22, 1))))
		if A&64 == 0 {
		} else {
			C = *I(p.Add(a, u(h)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 4))) = C
		}
	}
	j = 298596
	D = Fn17637(m, l2, j)
	a = m.M
	E = *I(p.Add(a, v(u(l2))+16))
	F = *I(p.Add(a, u(l2)))
	if D == E+F*48 {
	} else {
		k = Fn25611(m, l2, j)
		a = m.M
		G = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 22, 1))))
		if G&64 == 0 {
		} else {
			J = *I(p.Add(a, u(k)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = J
		}
	}
	K = Fn48773(m, l0+20, l2, 1031895)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		return 0
	}
	return 0
}
func Fn50320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, l, c, n, o, q, r, s, t, w i
	var x i
	var y j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-220)), 0, 4)))
	b = l0 + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	y = m.T0[g].(func(*base.Module, i) j)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-48)), 0, 4)))
	c = l0 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i, i, j, i) i)(m, b, l1, y, q)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
}
func Fn50435(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11080912
	*I(p.Add(a, u(l0))) = 11080740
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+36))
		Fn9058(m, c)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11081208
	*I(p.Add(a, u(l0))) = 11081080
	d = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn50616(m *base.Module, l0 int32) float64 {
	a := m.M
	var h, j, k, l, c i
	var e, f, g, b d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 140, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return d(0)
	}
	if k == 0 {
		b = d(0)
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
		e = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		if base.F64_eq(f, d(0)) != 0 {
			b = e
		} else {
			g = d(1)
			b = base.F64_mul(e, base.F64_sub(g, base.F64_div(g, f)))
		}
	}
	return b
}
func Fn51166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h, c, d, e, f, g, a i
	if 7 < u(l1) {
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = h*10 - l0 + 48
c:
	*I(p.Add(b, u(l2))) = g
	a = 1
a:
	return a
b:
	c = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d < -214748364 {
		a = c
		goto a
	}
	e = d * 10
	f = l0 + -48
	if e < f|-2147483648 {
		a = c
		goto a
	}
	g = e - f
	goto c
}
func Fn51167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, c, d, e, f, a i
	if 7 < u(l1) {
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = l0 + g*10 + -48
c:
	*I(p.Add(b, u(l2))) = f
	a = 1
a:
	return a
b:
	c = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 214748364 < d {
		a = c
		goto a
	}
	e = d * 10
	if -2147483601-l0 < e {
		a = c
		goto a
	}
	f = l0 + e + -48
	goto c
}
func Fn51514(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, g, h, j, e, c, k, l, n, o i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 11021644
	*I(p.Add(a, v(u(l0))+4)) = 11105296
	*I(p.Add(a, u(l0))) = 11105176
	d = l0 + 40
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if b == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, d, f)
		a = m.M
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, d, g)
		a = m.M
		h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < h {
		} else {
			j = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, j)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	e = l0 + 28
	c = *I(p.Add(a, v(u(l0))+32))
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46564(m, e, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46564(m, e, l)
		a = m.M
		Fn46582(m, c+16)
		a = m.M
		Fn9018(m, c, 40)
		a = m.M
	}
	n = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < n {
	} else {
		o = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, o)
		a = m.M
	}
	return l0
}
func Fn51641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, n, e, f, E, F, G, J, o, K, L, g, j, c, k, q i
	var r, N, s, t, w, x, O, l, d, y, z, A, P, Q, R, C i
	D = m.G0
	n = 128
	e = D - n
	m.G0 = e
	f = Fn46400(m, 16043876, l1, e, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 7
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if J < 0 {
		goto b
	}
	o = l0
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if L < 0 {
		goto d
	}
	g = l1
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))) = b(F)
	j = f + 3
	c = 0
f:
	k = l2 + c
	if c == 192 {
		goto g
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		j = j + r
		c = c + r
		goto f
	}
h:
	*H(p.Add(a, v(u(l2))+2)) = h(c)
	s = f + c + 3
	*H(p.Add(a, u(l2))) = h(s)
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, k+8, e, f)
i:
	t = 0
	w = s & 65535
	x = l2 + 6 + w
	*B(p.Add(a, base.MemoryEA(m, v(u(x+-1)), 0, 1))) = b(t)
	O = Fn9478(m, g)
	a = m.M
	if u(387-w) <= u(O) {
		goto j
	}
	l = g
	d = j & 65535
k:
	y = l2 + d
	if d == 386 {
		goto l
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+6)), 0, 1))) = b(z)
	A = 1
	if z != 0 {
		l = l + A
		d = d + A
		goto k
	}
m:
	Q = i(*H(p.Add(a, u(l2))))
	C = d - Q
n:
	*H(p.Add(a, v(u(l2))+4)) = h(C)
	m.G0 = e + 128
	return
a:
	return
b:
	o = G
	goto c
d:
	g = K
	goto e
g:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+7)), 0, 1))) = b(N)
	goto h
j:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(R)
	C = t
	goto n
l:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y+6)), 0, 1))) = b(P)
	goto m
}
func Fn51898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, e, Y, A, Z, aa, c, C, D, E, F, G, J, ab, k, ac i
	var l, ad, n, ae, K, L, N, o, q, O, g, af, P, ag, Q, ah i
	var r, ai, s, aj, f, ak, al, am, R, t, w, an, ao, d, ap, j i
	var aq, S, T, x, y, ar, as, U, V, at, au, z, W, av i
	Fn51894(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	A = *I(p.Add(a, v(u(e))+12))
	if 9 < Y-A {
		c = A
		goto c
	}
	Fn17613(m, e, 10)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(e))+12))
	c = aa
c:
	*I(p.Add(a, v(u(e))+12)) = c + 10
	if 9999 < u(l1) {
		goto d
	}
	C = 65535
	D = 100
	E = base.I32_div_u_s(l1&C, D)
	F = 1
	G = E << (uint(F) % 32)
	J = (l1 - E*D) & C << (uint(F) % 32)
	if u(l1) < 1000 {
		goto e
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ab)
	k = c + 1
f:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(ac)
	l = k + 1
g:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ad)
	n = l + 1
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(ae)
	z = n + 1
b:
	W = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	*I(p.Add(a, v(u(W))+12)) = av + (z - c) + -10
	return
a:
	return
d:
	if 99999999 < u(l1) {
		goto i
	}
	K = 10000
	L = base.I32_div_u_s(l1, K)
	N = l1 - L*K
	o = 65535
	q = 100
	O = base.I32_div_u_s(N&o, q)
	g = 1
	af = base.I32_div_u_s(l1, i(1000000))
	P = af << (uint(g) % 32)
	ag = base.I32_rem_u_s(L&o, q)
	Q = ag << (uint(g) % 32)
	if u(l1) < 10000000 {
		goto j
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ah)
	r = c + 1
k:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ai)
	s = r + 1
l:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aj)
	f = s + 1
m:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u((N-O*q)&o<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 2))) = h(ak)
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(O<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(f))+1)) = h(al)
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 10039569, 1))))
	*B(p.Add(a, u(f))) = b(am)
	z = f + 5
	goto b
n:
	if u(l1) < 10 {
		n = c
		goto h
	}
	l = c
	goto g
e:
	if u(l1) < 100 {
		goto n
	}
	k = c
	goto f
i:
	R = 100000000
	t = base.I32_div_u_s(l1, R)
	w = l1 - t*R
	if u(l1) < 1000000000 {
		goto o
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(t<<1)), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(an)
	d = c + 2
p:
	ap = base.I32_div_u_s(w, i(1000000))
	j = 1
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap<<(uint(j)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(aq)
	S = 10000
	T = base.I32_div_u_s(w, S)
	x = 65535
	y = 100
	ar = base.I32_rem_u_s(T&x, y)
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar<<(uint(j)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))) = h(as)
	U = w - T*S
	V = base.I32_div_u_s(U&x, y)
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(V<<(uint(j)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(at)
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u((U-V*y)&x<<(uint(j)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 2))) = h(au)
	z = d + 8
	goto b
q:
	if u(l1) < 100000 {
		f = c
		goto m
	}
	s = c
	goto l
j:
	if u(l1) < 1000000 {
		goto q
	}
	r = c
	goto k
o:
	ao = t | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ao)
	d = c + 1
	goto p
}
func Fn51900(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var aJ, q, aK, W, aL, aM, c, r, X, Y, Z, aa, ab, aN, A, aO i
	var C, aP, D, aQ, ac, ad, ae, E, F, af, w, aR, ag, aS, ah, aT i
	var G, aU, J, aV, s, aW, aX, aY, K, x, ai, aj, k, l, ak, e i
	var al, L, am, an, ao, ap, aq, aZ, ar, a0, a1, as, a2, a3, N, a4 i
	var O, a5, P, a6, Q, a7, R, a8, S, a9, g, ba, bb, bc, bd, be i
	var t, bf, bg, T, bh, bi, bj, at, bk, bl, d, U, au, bm, f, bn i
	var V, bo, bp, y, av, n, o, bq, br, aw, bs, bt, ax, ay, bu, az i
	var aA, bv, bw, bx, z, aB, by i
	var aC, aD, aE, aF, aG, aH, aI j
	Fn51894(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	W = *I(p.Add(a, v(u(q))+12))
	if 19 < aK-W {
		c = W
		goto d
	}
	Fn17613(m, q, 20)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *I(p.Add(a, v(u(q))+12))
	c = aM
d:
	*I(p.Add(a, v(u(q))+12)) = c + 20
	if 99999999 < v(l1) {
		goto e
	}
	r = base.I32_wrap_i64(l1)
	if 9999 < v(l1) {
		goto f
	}
	X = 100
	Y = base.I32_div_u_s(r, X)
	Z = 1
	aa = Y << (uint(Z) % 32)
	ab = (r - Y*X) << (uint(Z) % 32)
	if v(l1) < 1000 {
		goto g
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aN)
	A = c + 1
h:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aO)
	C = A + 1
i:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aP)
	D = C + 1
j:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aQ)
	z = D + 1
a:
	aB = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	*I(p.Add(a, v(u(aB))+12)) = by + (z - c) + -20
	return
c:
	return
e:
	if 9999999999999999 < v(l1) {
		goto k
	}
	aC = 100000000
	aD = base.I64_div_u_s(l1, aC)
	K = base.I32_wrap_i64(aD)
	x = 10000
	ai = base.I32_div_u_s(K, x)
	aj = K - ai*x
	k = 65535
	l = 100
	ak = base.I32_div_u_s(aj&k, l)
	e = 1
	al = (aj - ak*l) & k << (uint(e) % 32)
	L = base.I32_wrap_i64(l1 - aD*aC)
	am = base.I32_div_u_s(L, x)
	an = L - am*x
	ao = base.I32_div_u_s(an&k, l)
	ap = ak << (uint(e) % 32)
	aq = 1000000
	aZ = base.I32_div_u_s(K, aq)
	ar = aZ << (uint(e) % 32)
	a0 = base.I32_div_u_s(L, aq)
	a1 = base.I32_rem_u_s(ai&k, l)
	as = a1 << (uint(e) % 32)
	a2 = base.I32_rem_u_s(am&k, l)
	if v(l1) < 1000000000000000 {
		goto l
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a3)
	N = c + 1
m:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(a4)
	O = N + 1
n:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(a5)
	P = O + 1
o:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(a6)
	Q = P + 1
p:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(a7)
	R = Q + 1
q:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(a8)
	S = R + 1
r:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(a9)
	g = S + 1
s:
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u((an-ao*l)&k<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 2))) = h(ba)
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(g))+5)) = h(bb)
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(a2<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(g))+3)) = h(bc)
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(a0<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(g))+1)) = h(bd)
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 10039569, 1))))
	*B(p.Add(a, u(g))) = b(be)
	z = g + 9
	goto a
f:
	ac = 10000
	ad = base.I32_div_u_s(r, ac)
	ae = r - ad*ac
	E = 65535
	F = 100
	af = base.I32_div_u_s(ae&E, F)
	w = 1
	aR = base.I32_div_u_s(r, i(1000000))
	ag = aR << (uint(w) % 32)
	aS = base.I32_rem_u_s(ad&E, F)
	ah = aS << (uint(w) % 32)
	if v(l1) < 10000000 {
		goto t
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aT)
	G = c + 1
u:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aU)
	J = G + 1
v:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(aV)
	s = J + 1
w:
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u((ae-af*F)&E<<(uint(w)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 3, 2))) = h(aW)
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(af<<(uint(w)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(s))+1)) = h(aX)
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 10039569, 1))))
	*B(p.Add(a, u(s))) = b(aY)
	z = s + 5
	goto a
x:
	if v(l1) < 10 {
		D = c
		goto j
	}
	C = c
	goto i
g:
	if v(l1) < 100 {
		goto x
	}
	A = c
	goto h
y:
	if v(l1) < 100000 {
		s = c
		goto w
	}
	J = c
	goto v
t:
	if v(l1) < 1000000 {
		goto y
	}
	G = c
	goto u
k:
	aE = 10000000000000000
	aF = base.I64_div_u_s(l1, aE)
	aG = l1 - aF*aE
	t = base.I32_wrap_i64(aF)
	if 99999999999999999 < v(l1) {
		goto z
	}
	bf = t | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bf)
	d = c + 1
b:
	aH = 100000000
	aI = base.I64_div_u_s(aG, aH)
	U = base.I32_wrap_i64(aI)
	au = 1000000
	bm = base.I32_div_u_s(U, au)
	f = 1
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(bm<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(bn)
	V = base.I32_wrap_i64(aG - aI*aH)
	bo = base.I32_div_u_s(V, au)
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(bo<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))) = h(bp)
	y = 10000
	av = base.I32_div_u_s(U, y)
	n = 65535
	o = 100
	bq = base.I32_rem_u_s(av&n, o)
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(bq<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(d))+2)) = h(br)
	aw = base.I32_div_u_s(V, y)
	bs = base.I32_rem_u_s(aw&n, o)
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(bs<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 2))) = h(bt)
	ax = U - av*y
	ay = base.I32_div_u_s(ax&n, o)
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(d))+4)) = h(bu)
	az = V - aw*y
	aA = base.I32_div_u_s(az&n, o)
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(bv)
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u((ax-ay*o)&n<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(d))+6)) = h(bw)
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u((az-aA*o)&n<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))) = h(bx)
	z = d + 16
	goto a
A:
	if v(l1) < 1000000000 {
		g = c
		goto s
	}
	S = c
	goto r
B:
	if v(l1) < 10000000000 {
		goto A
	}
	R = c
	goto q
C:
	if v(l1) < 100000000000 {
		goto B
	}
	Q = c
	goto p
D:
	if v(l1) < 1000000000000 {
		goto C
	}
	P = c
	goto o
E:
	if v(l1) < 10000000000000 {
		goto D
	}
	O = c
	goto n
l:
	if v(l1) < 100000000000000 {
		goto E
	}
	N = c
	goto m
z:
	if !(999999999999999999 < v(l1)) {
		bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(t<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bg)
		d = c + 2
		goto b
	}
	T = base.I32_div_u_s(t, i(100))
	if !(9999999999999999999 < v(l1)) {
		bh = T + 48
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bh)
		bi = base.I32_rem_u_s(t, i(100))
		bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(bj)
		d = c + 3
		goto b
	}
	at = 1
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(T<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bk)
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u((t-T*100)&65535<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(bl)
	d = c + 4
	goto b
}
func Fn51916(m *base.Module) int32 {
	b := m.M
	var e, c, f, d, g, h, j, a i
	_ = e
	e = 0
	c = *I(p.Add(b, base.MemoryEA(m, 0, 18385920, 4)))
	f = i(*B(p.Add(b, k[23])))
	if f != 0 {
		goto b
	}
	if u(c) < 80413 {
		a = 1
		goto a
	}
b:
	d = 1
	g = base.I32_rem_u_s(c, i(100))
	if base.B2i32(u(c+-80500) < 4294967196)|base.B2i32(u(g) < 14) != d {
		a = d
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, 0, 18385928, 4)))
	if h != 0 {
		a = d
		goto a
	}
	j = *I(p.Add(b, k[24]))
	a = base.B2i32(j == 3)
a:
	return a
}
func Fn52067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, d, e, q, r, f, g, h, s, t, w, x, c i
	var j, y, F, z, A, G, C, H, D, E i
	k = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if l == k {
		f = k
		goto b
	}
	n = 0
	o = l
	d = l1
c:
	if o&255 == 47 {
		goto d
	}
	e = n
e:
	q = d + 1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if r != 0 {
		n = e
		o = r
		d = q
		goto c
	}
	f = e
b:
	if f != 0 {
		goto f
	}
	g = 0
g:
	h = l1 + g
	s = 510
	t = l1 + s
	if s < h-l1 {
		goto h
	}
	w = h
i:
	if h != 0 {
		goto j
	}
	x = t
k:
	c = 0
l:
	j = l0 + c
	if x-l1 == c {
		goto m
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(y)
	if y != 0 {
		c = c + 1
		goto l
	}
n:
	if c == 0 {
		D = l0
		goto o
	}
	z = l0 + c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+-1)), 0, 1))))
	if A == 0 {
		goto a
	}
	if A == 47 {
		goto a
	}
	G = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(G)
	C = z + 1
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(H)
	D = C
o:
	E = D
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = E - l0
	return g
d:
	e = d
	goto e
f:
	g = f - l1 + 1
	goto g
h:
	w = t
	goto i
j:
	x = w
	goto k
m:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(F)
	goto n
a:
	E = j
	goto p
}
func Fn52155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var f, d, e, g, h, a, j i
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	e = l2&-8 + 8
	if u(f-d) < u(e) {
		goto b
	}
	*I(p.Add(c, v(u(l0))+4)) = d + e
	a = d
c:
	if a == 0 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, a, l1, l2)
a:
	j = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a+l2)), 0, 1))) = b(j)
d:
	return a
b:
	g = Fn52150(m, l0, e)
	c = m.M
	h = m.ExcPending
	if h == 0 {
		a = g
		goto c
	}
	return 0
}
func Fn52159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, g, d, h, j, c, k, e, o, l, q i
	if l1 != 0 {
		g = l1
		goto b
	}
	f = Fn52206(m, i(u(l2+31)>>3)&536870908, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if f != 0 {
		g = f
		goto b
	}
	return 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = g
	d = *I(p.Add(a, v(u(l0))+4))
	h = 7
	j = d + h
	c = i(-2) << (uint(j&h) % 32)
	k = *I(p.Add(a, u(l0)))
	if d != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
e:
	*I(p.Add(a, v(u(l0))+8)) = 0
	*B(p.Add(a, v(u(l0))+11)) = b(c)
a:
	o = *I(p.Add(a, v(u(l0))+4))
	l = i(u(o+31)>>3) & 536870908
	if l == 0 {
		goto f
	}
	q = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, q, i(0), l)
f:
	return 0
c:
	return 0
d:
	e = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k + i(u(d+31)>>(uint(e)%32))&536870908 + -4
	switch i(u(j)>>(uint(e)%32)) & e {
	default:
		goto e
	case 1:
		goto g
	case 2:
		goto h
	case 3:
	}
	*I(p.Add(a, v(u(l0))+8)) = -16777216
	*B(p.Add(a, v(u(l0))+10)) = b(c)
	goto a
h:
	*I(p.Add(a, v(u(l0))+8)) = -256
	*B(p.Add(a, v(u(l0))+9)) = b(c)
	goto a
g:
	*I(p.Add(a, v(u(l0))+8)) = -1
	*B(p.Add(a, v(u(l0))+8)) = b(c)
	goto a
}
func Fn52181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, f, g, a, c, h, d, l, n, j, o, e i
	k = 0
	f = 1
	g = *I(p.Add(b, base.MemoryEA(m, 0, 14844552, 4)))
	if g == k {
		e = f
		goto a
	}
	c = g
	d = 14844552
	a = c
	h = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	if l != l0 {
		goto c
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	if n == l1 {
		goto d
	}
c:
	j = *I(p.Add(b, u(a)))
	if j != 0 {
		c = j
		d = a
		a = c
		h = d
		goto b
	}
	e = f
a:
	return e
d:
	o = *I(p.Add(b, u(a)))
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 4))) = o
	Fn9058(m, a)
	b = m.M
	e = 0
	goto a
}
func Fn52326(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, j, k, l, n, o, d i
	_ = k
	e = m.G0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if f != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		d = b
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+4))
	d = o
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
a:
	return l0
c:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn52328(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var g, h, e, a, j, d, k, f, l i
	_ = g
	g = Fn4485(m, l0, l1)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = l0 + l1 + -1
	if l1 < 2 {
		goto b
	}
	a = l0
c:
	j = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	d = j & 127
	*B(p.Add(c, u(a))) = b(d)
	if d == 36 {
		goto d
	}
	if d != 0 {
		goto e
	}
d:
	k = d + 1
	*B(p.Add(c, u(a))) = b(k)
e:
	f = a + 1
	if u(f) < u(e) {
		a = f
		goto c
	}
b:
	l = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))) = b(l)
	return
a:
	return
}
func Fn52408(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = Fn9013(m, 24, 9685386)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
		e = m.G4
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 48
		return -1
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	*J(p.Add(a, v(u(b))+8)) = 0
	*I(p.Add(a, u(b))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	return c
}
func Fn52428(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, e, f, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	b = c
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn52464(m, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	Fn9018(m, b, 28)
	a = m.M
	if d != 0 {
		b = d
		goto b
	}
a:
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, e, h<<2)
	a = m.M
d:
	return l0
c:
	return 0
}
func Fn52464(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	_ = f
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	j = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < j {
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, k, l&2147483647)
	a = m.M
c:
	return
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn52627(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, e, c, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		b = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		h = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if b == l0 {
		} else {
			c = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				Fn9018(m, c, 12)
				a = m.M
				if f != l0 {
					c = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn52737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, h, j, k i
	_ = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto c
	}
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = c
	if b == 0 {
		goto a
	}
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn52832(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h i
	var k j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 401
	*I(p.Add(a, v(u(b))+8)) = 338445
	k = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = k
	Fn58611(m, f, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 1
	Fn52833(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn52834(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h i
	var k j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 401
	*I(p.Add(a, v(u(b))+8)) = 338445
	k = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = k
	Fn58611(m, f, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 3
	Fn52833(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn52835(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h i
	var k j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 401
	*I(p.Add(a, v(u(b))+8)) = 338445
	k = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = k
	Fn58611(m, f, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 4
	Fn52833(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn52894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, T, w, x, U, V, g, W, y, X, z, Y, b, h, Z, aa i
	var A, C, ab, ac, D, E, ad, c, j, ae, af, F, d, k, l, G i
	var J, ag, ah, n, ai, K, aj, L, ak, e, o, al, am, N, O, an i
	var ao, P, Q, ap, q, r, aq, R, f, s, S i
	if l0 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if l2 != l1 {
		goto i
	}
	T = *I(p.Add(a, v(u(l0))+4))
	l = T
j:
	if l != -1 {
		S = l
		goto k
	}
	G = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if base.B2i32(t != G) == G {
		goto l
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 68, 4)))
	n = ag + l3*40
m:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if ai&64 == 0 {
		goto n
	}
	K = -1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	L = aj & 1023
	if L == 0 {
		f = K
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	e = ak
	o = 0
o:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 2))))
	if al&4095 != 0 {
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if am != n {
		goto d
	}
	s = o
e:
	S = s
k:
	*I(p.Add(a, v(u(l0))+12)) = S
c:
	return
i:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if base.B2i32(t != w) == w {
		goto p
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 68, 4)))
	g = U + l3*40
q:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if W&64 == 0 {
		goto r
	}
	y = -1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	z = X & 1023
	if z == 0 {
		d = y
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	b = Y
	h = 0
s:
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 2))))
	if Z&4095 != 0 {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aa != g {
		goto f
	}
	k = h
g:
	l = k
	goto j
p:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	g = V + l3*24
	goto q
t:
	k = j
	goto g
b:
	k = d
	goto g
r:
	C = -1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if ac&4 != 0 {
		goto u
	}
	D = 10
v:
	E = i(u(ab)>>(uint(D)%32)) & 1023
	if E == 0 {
		d = C
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	c = ad
	j = 0
w:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g != ae {
		goto x
	}
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 2))))
	if af&4095 == 0 {
		goto t
	}
x:
	F = j + 1
	if E != F {
		c = c + 12
		j = F
		goto w
	}
	d = C
	goto b
f:
	A = h + 1
	if z != A {
		b = b + 12
		h = A
		goto s
	}
	d = y
	goto b
u:
	D = 20
	goto v
l:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 64, 4)))
	n = ah + l3*24
	goto m
y:
	s = r
	goto e
a:
	s = f
	goto e
n:
	O = -1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if ao&4 != 0 {
		goto z
	}
	P = 10
A:
	Q = i(u(an)>>(uint(P)%32)) & 1023
	if Q == 0 {
		f = O
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	q = ap
	r = 0
B:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if n != aq {
		goto C
	}
	goto y
d:
	N = o + 1
	if L != N {
		e = e + 12
		o = N
		goto o
	}
	f = K
	goto a
z:
	P = 20
	goto A
h:
	f = O
	goto a
C:
	R = r + 1
	if Q != R {
		q = q + 12
		r = R
		goto B
	}
	goto h
	goto h
}
func Fn53197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, f, d, g, e, h, k, l i
	var n j
	_ = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	f = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	d = b
c:
	if d != 0 {
		goto d
	}
	Fn53432(m, l0, l1, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
d:
	e = l1 + 12
	if b < 0 {
		goto e
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = n
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = h
	return
b:
	d = c
	goto c
a:
	return
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn7948(m, l0, k, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
}
func Fn53301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, s, n, t, c, o, w, x, q, d, e, f, g, h, r, l i
	var y, z, A, C, D, E, F, G i
	var H, K j
	b = Fn53761(m, l0, l1, l2, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if l4 == l3 {
		goto a
	}
	if l2 != 2 {
		goto e
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(112), 4)))))
	if n == -268435456 {
		goto a
	}
	if n == 0 {
		goto a
	}
d:
	return b
c:
	return 0
a:
	t = *I(p.Add(a, base.MemoryEA32(m, u(b), 64, 68)))
	c = *I(p.Add(a, base.MemoryEA32(m, u(b), 184, 188)))
	o = *I(p.Add(a, u(b)))
	if u(o+51200015) < 399999 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA32(m, 0, 18408332, 18408336)))
	if o == w {
		goto b
	}
	x = 0
	q = *I(p.Add(a, k[25]))
	if q == x {
		goto b
	}
	base.MemoryFill(m, c, i(0), q)
b:
	d = *I(p.Add(a, v(u(b))+4))
	e = 24
	f = 65280
	g = 8
	*I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8))) = d<<(uint(e)%32) | d&f<<(uint(g)%32) | (i(u(d)>>(uint(g)%32))&f | i(u(d)>>(uint(e)%32)))
	h = *I(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 16, 24))) = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 34, 38))) = h<<(uint(e)%32) | h&f<<(uint(g)%32) | (i(u(h)>>(uint(g)%32))&f | i(u(h)>>(uint(e)%32)))
	if t == 0 {
		goto f
	}
	r = i(*B(p.Add(a, v(u(b))+73)))
	if r != 0 {
		goto g
	}
	l = 0
h:
	if l == 0 {
		goto i
	}
	y = *I(p.Add(a, v(u(b))+64))
	base.MemoryFill(m, y, i(0), l)
i:
	z = *I(p.Add(a, v(u(b))+64))
	A = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA32(m, u(z), 4, 8))) = A
	C = *I(p.Add(a, v(u(b))+64))
	D = *I(p.Add(a, v(u(c))+34))
	*I(p.Add(a, base.MemoryEA32(m, u(C), 34, 38))) = D
	E = *I(p.Add(a, v(u(b))+64))
	K = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA32(m, u(E), 16, 24))) = K
f:
	F = *I(p.Add(a, v(u(b))+184))
	Fn57536(m, F, 59, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto d
e:
	H = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, b, i(120), 8)))))
	if base.I32_wrap_i64(H) != 1 {
		goto d
	}
	goto a
g:
	l = i(512) << (uint(r) % 32)
	goto h
}
func Fn53362(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, e, n, c, f, g, h, j, o, k, b i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 73, 1))))
	switch l + -1 {
	case 0, 1:
		b = 1
		goto a
	default:
	case 3:
		goto b
	}
	b = 0
a:
	return b
b:
	d = 0
	e = *I(p.Add(a, v(u(l0))+20))
	if e == d {
		b = d
		goto a
	}
	if u(e+50800016) < 50800000 {
		b = d
		goto a
	}
	n = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == n {
		b = 1
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(c)))
	if f != g {
		goto c
	}
	k = 0
d:
	return k ^ 1
c:
	h = Fn9494(m, g, e, (f-g)>>2)
	a = m.M
	if h != 0 {
		goto e
	}
	j = f
f:
	o = *I(p.Add(a, v(u(c))+4))
	k = base.B2i32(j != o)
	goto d
e:
	j = h
	goto f
}
func Fn53403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, g, h, j, e, k, l, f, b, n, o, q, r, s i
	_ = o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if c == 0 {
		goto c
	}
	d = c + -1
	*I(p.Add(a, v(u(l1))+40)) = d
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if g&2 == 0 {
		e = d
		goto d
	}
	Fn53404(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l1))+40))
	e = j
d:
	if e != 0 {
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	l = Fn53362(m, k)
	a = m.M
	if l == 0 {
		goto b
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4))) = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4))) = b
	if b == f {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = l1
e:
	*I(p.Add(a, v(u(l0))+56)) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if n != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+60)) = l1
f:
	o = 64
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	r = q + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(r))
b:
	return
c:
	Fn58989(m, 1082876, 512239, 7492)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn53610(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == c {
	} else {
		a = c + -28
		for {
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+11)), 0, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				f = *I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4)))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			if a != l1 {
				a = a + -28
				continue
			}
			break
			break
		}
	}
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
}
func Fn53774(m *base.Module) {
	a := m.M
	var f, g, b, d, h, c, l, n, e, o i
	var q j
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if g == f {
		goto b
	}
	b = 4632
	d = 0
c:
	h = *I(p.Add(a, k[26]))
	c = h + b
	q = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[27]))), 0, 8))) = q
	Fn53768(m, c, c+-4184)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = d + 1
	o = *I(p.Add(a, k[28]))
	if u(e) < u(o) {
		b = b + 9120
		d = e
		goto c
	}
b:
	return
a:
	return
}
func Fn54021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if l1 <= -1 {
		goto c
	}
	f = Fn9012(m, l1<<1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 1
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
c:
	Fn9770(m)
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
}
func Fn54144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, l, n, b, f, g, c, o, d, q, h, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	e = k & 1023
	if e != 0 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
		b = n
		f = e
		g = 0
		c = l
		for {
			o = Fn9471(m, b, l1)
			a = m.M
			if o != 0 {
				d = g
			} else {
				d = c
			}
			q = Fn9478(m, b)
			a = m.M
			h = f + -1
			if h != 0 {
				b = b + q + 1
				f = h
				g = d
				c = c + 24
				continue
			}
			break
			break
		}
		j = d
	} else {
		j = 0
	}
	return j
}
func Fn54309(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, k, d, e, b i
	var l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	l = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(f)+48) <= v(l) {
		d = c
		e = f
		goto a
	}
	g = Fn59052(m, l0, 48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	d = g
	e = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 48
	b = d + e
	base.MemoryFill(m, b, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = b + 28
	*I(p.Add(a, v(u(b))+2)) = 65537
	return b
b:
	return 0
}
func Fn54479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, d, j i
	b = l0 + 2
	if u(l1) < u(b) {
		d = 0
		goto b
	}
	if l3 == 0 {
		goto c
	}
	c = 0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 42, 1))))
	if base.B2i32(l2 != c) != base.B2i32(e < c) {
		goto d
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	Fn54480(m, l3+f<<8+g, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	d = b
b:
	return d
d:
	Fn58989(m, 249667, 507366, 2771)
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
func Fn54946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, h, j, k i
	_ = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto c
	}
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = c
	if b == 0 {
		goto a
	}
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn55202(m *base.Module, l0 int32) int32 {
	var g u
	a := m.M
	var b, h, j, k, c, d, l, n, o, q, e, f i
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4)))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h+b&j<<3, i(0), 4)))))
	c = k + (b ^ -1)
	if c < 1 {
		f = c
	} else {
		for {
			g++
			if g&16383 == 0 {
				base.SpinRelax()
			}
			d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4)))))
			l = *I(p.Add(a, v(u(l0))+64))
			n = *I(p.Add(a, v(u(l0))+68))
			o = 0
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l+d&n<<3, i(0), 4)))))
			e = q + (d ^ -1)
			if o < e {
				continue
			}
			break
			break
		}
		f = e
	}
	return base.B2i32(f != 0)
}
func Fn55222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, d, k, l, x, y, c, n, o, q, e, f, r, s, g i
	var z, t, A, h, w, B, C, D, E, F i
	_, _, _ = A, C, E
	if l1 == 0 {
		goto c
	}
	b = l1 + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	j = *I(p.Add(a, v(u(b))+8))
	d = *I(p.Add(a, v(u(b))+4))
	k = (j - d) >> 2
	if u(k) < 3 {
		e = j
		f = d
		r = k
		goto d
	}
	l = d
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	y = *I(p.Add(a, v(u(b))+4))
	c = y + 4
	*I(p.Add(a, v(u(b))+4)) = c
	n = *I(p.Add(a, v(u(b))+8))
	o = 2
	q = (n - c) >> (uint(o) % 32)
	if u(o) < u(q) {
		l = c
		goto e
	}
	e = n
	f = c
	r = q
d:
	switch r + -1 {
	case 0:
		s = 256
		goto a
	case 1:
		goto f
	default:
	}
g:
	if f == e {
		goto h
	}
	g = f
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	t = g + 4
	if t != e {
		g = t
		goto i
	}
h:
	A = Fn55183(m, b)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	w = 0
	*I(p.Add(a, v(u(l1))+64)) = w
	if h == w {
		goto j
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4)))
	Fn9058(m, h-B)
	a = m.M
j:
	C = Fn55184(m, l1+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn55238(m, l1+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn9058(m, l1)
	a = m.M
c:
	return
a:
	*I(p.Add(a, v(u(b))+16)) = s
	goto g
f:
	s = 512
	goto a
b:
	return
}
func Fn55298(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if d == 0 {
	} else {
		Fn9058(m, d+-16)
		a = m.M
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	e = 0
	*I(p.Add(a, v(u(l0))+60)) = e
	if b == e {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
		Fn9058(m, b-f)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+8))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+12)) = c
		Fn9058(m, c)
		a = m.M
	}
	return l0
}
func Fn55321(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, g, h, j, e, k, l, n, o, c, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if f != 1 {
		c = b
		goto a
	}
	d = *I(p.Add(a, v(u(b))+28))
	g = *I(p.Add(a, v(u(b))+32))
	if d == g {
		c = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 356, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 60, 4)))
	if e == 10 {
		c = b
		goto a
	}
	k = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 304, 4))) = 0
	l = *I(p.Add(a, u(l0)))
	Fn55203(m, b, e, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	return q
b:
	return 0
}
func Fn55420(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, t, h, w, x, y, e, k, z, l, A, C, n, o, f i
	var D, E, g, q, d i
	var r j
	s = m.G0
	c = Fn9055(m, 44)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	h = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 9706628
	Fn9040(m, h, 9706744, 3542)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = e
	r = 0
	*J(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
	*J(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+20)) = b(e)
	*I(p.Add(a, u(c))) = 11161460
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = z
	l = 1
	A = Fn55160(m, l0)
	a = m.M
	if A != 0 {
		d = l
		goto a
	}
	C = i(*B(p.Add(a, v(u(k))+49)))
	if C&4 != 0 {
		d = l
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if n != o {
		goto f
	}
	d = 0
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(d)
	return c
b:
	return 0
e:
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto b
f:
	f = n
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 33, 1))))
	g = i(u(E&8) >> 3)
	if g != 0 {
		d = g
		goto a
	}
	q = f + 4
	if q != o {
		f = q
		goto g
	}
	d = g
	goto a
}
func Fn55628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, j, d, e, k, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if f != 3 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = Fn55629(m, l0, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = b
c:
	if c != b {
		goto d
	}
	j = *I(p.Add(a, u(l2)))
	d = j + 1
	*I(p.Add(a, u(l2))) = d
	e = Fn55629(m, l0, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	l = *I(p.Add(a, u(l2)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if i(u(l)>>(uint(n)%32)) == 0 {
		c = e
		goto c
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
d:
	return
b:
	return
}
func Fn55861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, g, q, d, h, r, s, t, w, j, x, e, y, f, z i
	var A, k, l, n, C, D i
	c = Fn9055(m, 48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 16384
	g = Fn9055(m, 16386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = g
	if g == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1
	d = 0
	*I(p.Add(a, v(u(c))+16)) = d
	h = m.G4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(d)
	t = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	*I(p.Add(a, v(u(c))+28)) = 1
	w = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+8)) = w
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if j == d {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+x<<2)), 0, 4)))
	if c != e {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = y
	f = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = f
	*I(p.Add(a, v(u(l1))+36)) = f
	z = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(l1))+4)) = z
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*I(p.Add(a, u(c))) = l0
	*B(p.Add(a, v(u(l1))+24)) = b(A)
	l = 40
	n = 1
e:
	*I(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = n
	*I(p.Add(a, u(h))) = r
	return c
d:
	Fn55863(m, 1467015)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn55863(m, 1467015)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = 1
	*I(p.Add(a, v(u(c))+40)) = k
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, v(u(c))+32)) = k
	l = 36
	n = d
	goto e
}
func Fn55874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, g, q, d, h, r, s, t, w, j, x, e, y, f, z i
	var A, k, l, n, C, D i
	c = Fn9055(m, 48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 16384
	g = Fn9055(m, 16386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = g
	if g == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1
	d = 0
	*I(p.Add(a, v(u(c))+16)) = d
	h = m.G4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(d)
	t = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	*I(p.Add(a, v(u(c))+28)) = 1
	w = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+8)) = w
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if j == d {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+x<<2)), 0, 4)))
	if c != e {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = y
	f = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = f
	*I(p.Add(a, v(u(l1))+36)) = f
	z = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(l1))+4)) = z
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*I(p.Add(a, u(c))) = l0
	*B(p.Add(a, v(u(l1))+24)) = b(A)
	l = 40
	n = 1
e:
	*I(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = n
	*I(p.Add(a, u(h))) = r
	return c
d:
	Fn55876(m, 1466968)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn55876(m, 1466968)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = 1
	*I(p.Add(a, v(u(c))+40)) = k
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, v(u(c))+32)) = k
	l = 36
	n = d
	goto e
}
func Fn55997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, h, c, j, f, k, d i
	if l2 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	if b == 0 {
		goto d
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g != 0 {
		d = b
		goto b
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	if e == 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if h != 0 {
		goto c
	}
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	if c == 0 {
		goto e
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j != 0 {
		d = c
		goto b
	}
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if f == 0 {
		goto f
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if k != 0 {
		goto c
	}
f:
	d = l0
b:
	return d
c:
	return 0
}
func Fn56209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, j, c, k, b, d, l, e, n i
	Fn54054(m, l3, l0, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	if g == 0 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(l0))+49)))
	if h&2 != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 372, 4)))
	if c == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	b = k + 4
	d = c
d:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if l&128 != 0 {
		goto a
	}
	e = d + -1
	if e != 0 {
		b = b + 112
		d = e
		goto d
	}
c:
	Fn54730(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn56484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, h, b, e, j, k, l, n, o, f i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14853856, 4)))
	if c == g {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	b = 14853860
	e = c
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = Fn56519(m, j, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	n = Fn26892(m, l0, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f != 0 {
		b = b + 4
		e = f
		goto d
	}
c:
	return 0
b:
	return 1
a:
	return 0
}
func Fn56567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, k, l, n i
	var o, q, r, s j
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(464), 8)))))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	e = base.B2i32(q == base.I64_extend_i32_u(d)) & base.B2i32(o == r) & base.B2i32(s == base.I64_extend_i32_u(l1))
	if e != 1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	l = Fn56566(m, h, l1, 1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return e
b:
	return 0
}
func Fn56589(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, d, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 74, 4)))
	e = 24
	f = 65280
	d = 8
	g = c<<(uint(e)%32) | c&f<<(uint(d)%32) | (i(u(c)>>(uint(d)%32))&f | i(u(c)>>(uint(e)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = g
	h = i(*B(p.Add(a, v(u(l0))+65)))
	j = i(*B(p.Add(a, v(u(l0))+64)))
	k = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, u(b))) = k + (g ^ -1)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = h | j<<(uint(d)%32) + 1
	return
}
func Fn56662(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, d, g, h, j, k, l, n, e, q, r, s, f, t, w i
	var b, x i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = 11179840
	d = o
	g = 20
b:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h != j {
		goto c
	}
	k = 1
	l = g + -1
	if l != 0 {
		c = c + k
		d = d + k
		g = l
		goto b
	}
	n = 0
d:
	if n == 0 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	q = *I(p.Add(a, v(u(l0))+20))
	if u(q) <= u(e) {
		b = e
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+28))
	if r == -1 {
		b = e
		goto a
	}
f:
	Fn56661(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	f = *I(p.Add(a, v(u(l0))+52))
	t = *I(p.Add(a, v(u(l0))+20))
	if u(t) <= u(f) {
		b = f
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+28))
	if w != -1 {
		goto f
	}
	b = f
a:
	return b
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	return x
c:
	n = h - j
	goto d
g:
	return 0
}
func Fn56864(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, l, n i
	_ = l
	c = 0
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), u(c))
	e = base.AtomicLoad32_8u(m, b, i(28))
	if e != 1 {
		goto a
	}
	f = 0
	base.AtomicStore32_8(m, b, i(28), f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn57688(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[29])) = n + 1
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn56896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, d, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b&24576 == 0 {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
		f = i(*B(p.Add(a, v(u(l1))+42)))
		d = i(u(e|f<<8&32512+64)>>3) + 1
	} else {
		if b&8192 != 0 {
			c = 12
		} else {
			c = 1
		}
		d = c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g != 1 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b & -1537
	}
	return
}
func Fn57055(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, f, k, g, h, j, l, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = *I(p.Add(a, v(u(l0))+24))
	if u(c) <= u(e) {
		b = e
	} else {
		*I(p.Add(a, v(u(l0))+44)) = c
		b = c
	}
	f = -1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if k&8 == 0 {
		d = f
	} else {
		g = *I(p.Add(a, v(u(l0))+16))
		if u(b) <= u(g) {
			h = g
		} else {
			*I(p.Add(a, v(u(l0))+16)) = b
			h = b
		}
		j = *I(p.Add(a, v(u(l0))+12))
		if u(h) <= u(j) {
			d = f
		} else {
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
			d = l
		}
	}
	return d
}
func Fn57263(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, k, l, n, b, o, q, r, s i
	var d, e, t j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = 1
	base.AtomicStore32_8(m, l0, i(1892), g)
	h = base.AtomicLoad32_8u(m, l0, i(1893))
	if h != 0 {
		goto b
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1792, 4)))
	Fn57688(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 10000
	n = m.G0
	b = n - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if d < 1 {
		goto a
	}
	e = base.I64_div_u_s(d, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	t = e*3294967296 + d
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(t)
	o = m.G1
e:
	q = Fn9094(m, b, b)
	a = m.M
	if q != -1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4)))
	if r == 27 {
		goto e
	}
a:
	m.G0 = b + 16
	s = base.AtomicLoad32_8u(m, l0, i(1893))
	if s != 1 {
		goto c
	}
b:
	m.G0 = c + 16
	return
d:
	return
}
func Fn57557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	var d, e, f, g, h j
	_, _, _, _, _ = d, e, f, g, h
	b = l0 + l1<<6&8128 + 64
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8200, 4)))
	switch c + -1 {
	case 0, 1:
		e = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	case 2:
		f = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	case 3:
		g = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	case 4:
		h = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	default:
		d = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	}
}
func Fn57630(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h i
	c = m.G0
	Fn54285(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn57691(m, l0+60)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn57691(m, l0+64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = b
	if b == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn9018(m, b, h-b)
	a = m.M
c:
	return l0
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
}
func Fn58192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, h, j, k i
	_ = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto c
	}
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = c
	if b == 0 {
		goto a
	}
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn58591(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto b
	}
	Fn58989(m, 1086053, 507439, 136)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto d
	}
	Fn9058(m, b+-16)
	a = m.M
d:
	return l0
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn54285(m, l0+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto c
e:
	return 0
}
func Fn58705(m *base.Module, l0 int32) {
	a := m.M
	var q, r, g, s, b, c, d, h, j, t, e, l, w, n, o, f i
	var x, y, z i
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18516456, 4)))
	Fn52827(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, k[30]))
	if 50799999 < u(l0+50800016) {
		b = l0
		goto f
	}
	s = base.I32_rem_u_s(-17-l0, i(127))
	b = s + 1
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if c == d {
		goto b
	}
	h = b + -1
	if u((d-c)>>2) <= u(h) {
		goto g
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+h<<2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if t == b {
		o = j
		goto c
	}
g:
	e = c
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if w == b {
		o = l
		goto c
	}
	n = e + 4
	if n == d {
		goto b
	}
	e = n
	goto h
a:
	return
d:
	y = *I(p.Add(a, k[30]))
	Fn52836(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
e:
	if f == 0 {
		goto d
	}
	Fn52832(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
b:
	f = 0
	goto e
c:
	f = o
	goto e
}
func Fn58761(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, e, c, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		b = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		h = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if b == l0 {
		} else {
			c = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				Fn9018(m, c, 96)
				a = m.M
				if f != l0 {
					c = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn58778(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, k, d, e, b i
	var l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	l = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(f)+64) <= v(l) {
		d = c
		e = f
		goto a
	}
	g = Fn59052(m, l0, 64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	d = g
	e = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 64
	b = d + e
	base.MemoryFill(m, b+4, i(0), i(60))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 1
	return b
b:
	return 0
}
func Fn58792(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, k, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if d != 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if e == 0 {
		goto e
	}
d:
	b = Fn58793(m, l0, l0+384, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		c = b
		goto b
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	if g != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if h != 0 {
		goto c
	}
	return 0
b:
	return c
a:
	return 0
c:
	j = Fn58793(m, l0, l0+396, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn58816(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g i
	var h j
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn58817(m, l0, 128)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = Fn9060(m, 1, 72)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 750
	*I(p.Add(a, v(u(b))+8)) = 513647
	h = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = h
	Fn58606(m, c, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn58823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, j, d, f, k, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	if u((c-b)>>2) <= u(l1) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+l1<<2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j == l1 {
		h = e
		goto a
	}
b:
	if b == c {
		goto c
	}
	d = b
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if k == l1 {
		h = f
		goto a
	}
	g = d + 4
	if g != c {
		d = g
		goto d
	}
c:
	return 0
a:
	return h
}
func Fn58955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var k, K, f, l, a, e, g, n, o, L, q, r, N, O, s, t i
	var P, Q, R, w, x, h, y, z, A, C, D, T, E, F, U, V i
	var G, H, W, X, Y, c, d, J, Z, aa, j i
	k = 0
	K = m.G0
	f = K - 16
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = l0
	l = f + 12
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if u(l1) <= u(a) {
		c = k
		d = k
		goto a
	}
	e = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	g = e & 255
	if e < 0 {
		goto c
	}
	c = a + 1
	d = g
a:
	*I(p.Add(b, u(l))) = c
	J = *I(p.Add(b, v(u(f))+12))
	if J != 0 {
		goto d
	}
	j = 0
b:
	m.G0 = f + 16
	return j
c:
	if 4294967231 < u(e) {
		goto e
	}
	n = 0
	o = a + 2
	if u(l1) < u(o) {
		c = n
		d = n
		goto a
	}
	L = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	c = o
	d = g<<8&16128 | L
	goto a
e:
	if 4294967263 < u(e) {
		goto f
	}
	q = 0
	r = a + 3
	if u(l1) < u(r) {
		c = q
		d = q
		goto a
	}
	N = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	O = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 1))))
	c = r
	d = N<<8 | g<<16&2031616 | O
	goto a
f:
	if 4294967279 < u(e) {
		goto g
	}
	s = 0
	t = a + 4
	if u(l1) < u(t) {
		c = s
		d = s
		goto a
	}
	P = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	Q = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 1))))
	R = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 3, 1))))
	c = t
	d = P<<16 | g<<24&251658240 | Q<<8 | R
	goto a
g:
	if 4294967287 < u(e) {
		goto h
	}
	w = 0
	x = a + 5
	if u(l1) < u(x) {
		c = w
		d = w
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 4)))
	y = 24
	z = 65280
	A = 8
	c = x
	d = h<<(uint(y)%32) | h&z<<(uint(A)%32) | (i(u(h)>>(uint(A)%32))&z | i(u(h)>>(uint(y)%32)))
	goto a
h:
	if 4294967291 < u(e) {
		goto i
	}
	C = 0
	D = a + 2
	if u(l1) < u(D) {
		c = C
		d = C
		goto a
	}
	T = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	c = D
	d = g<<8 | T | -1024
	goto a
i:
	if 4294967293 < u(e) {
		goto j
	}
	E = 0
	F = a + 3
	if u(l1) < u(F) {
		c = E
		d = E
		goto a
	}
	U = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	V = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 1))))
	c = F
	d = g<<16 | U<<8 | V | -131072
	goto a
j:
	G = 0
	H = a + 4
	if u(l1) < u(H) {
		c = G
		d = G
		goto a
	}
	W = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	X = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 1))))
	Y = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 3, 1))))
	c = H
	d = W<<16 | X<<8 | Y | -16777216
	goto a
d:
	if l2 == 0 {
		j = J
		goto b
	}
	Fn58956(m, l2, d, l3)
	b = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = *I(p.Add(b, v(u(f))+12))
		j = aa
		goto b
	}
	return 0
}
func Fn59108(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var n, e, o, q, r, d, b, s, f, t, w, g, x, y, z, A i
	var h i
	var C, k, c, l j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < n {
		l = 0
		goto b
	}
	e = 1
	if l0 == 0 {
		d = e
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o != 1919252592 {
		d = e
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q != 0 {
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if r != 0 {
		goto d
	}
	d = 66306
c:
	*I(p.Add(a, u(l2))) = d
	return 0
b:
	return l
d:
	b = *I(p.Add(a, v(u(l0))+20))
	s = *I(p.Add(a, u(l2)))
	if 0 < s {
		k = -1
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 4)))
	if f < 1 {
		goto f
	}
	*I(p.Add(a, u(l2))) = f
	c = -1
a:
	l = c
	goto b
e:
	c = k
	goto a
f:
	t = i(*B(p.Add(a, v(u(b))+106)))
	if t == 0 {
		*I(p.Add(a, u(l2))) = 66306
		c = -1
		goto a
	}
	if l1 < 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(b))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l1 <= x {
		goto h
	}
g:
	*I(p.Add(a, u(l2))) = 8
	c = -1
	goto a
h:
	if l1 != 0 {
		goto i
	}
	h = b + 112
j:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = C
	goto e
i:
	y = *I(p.Add(a, v(u(b))+152))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+l1<<2+-4)), 0, 4)))
	h = y + A<<3 + 16
	goto j
}
func Fn59109(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var l, e, n, o, q, c, b, r, s, t, f, w, x, y, z, g i
	var A, h, d, k j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < l {
		k = 0
		goto a
	}
	e = 1
	if l0 == 0 {
		c = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 1919252592 {
		c = e
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if o != 0 {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if q != 0 {
		goto c
	}
	c = 66306
b:
	*I(p.Add(a, u(l2))) = c
	return 0
a:
	return k
c:
	b = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, u(l2)))
	if 0 < r {
		h = -1
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	if s != 0 {
		goto f
	}
	*I(p.Add(a, u(l2))) = 66306
	d = -1
e:
	k = d
	goto a
d:
	d = h
	goto e
f:
	if l1 < 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 108, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if l1 <= w {
		goto h
	}
g:
	*I(p.Add(a, u(l2))) = 8
	d = -1
	goto e
h:
	if l1 != 0 {
		goto i
	}
	g = b + 120
j:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	h = A
	goto d
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+l1<<2+-4)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	g = y<<3 + z + 24
	goto j
}
func Fn59420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, j, k, l, n, o, d i
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c < f {
		d = c
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, b+12, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+12))
	n = Fn60543(m, l0, j, l, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn59458(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 11206224 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto b
	}
	f = *I(p.Add(a, k[31]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	return l0
b:
	Fn9058(m, b)
	a = m.M
	goto a
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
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
func Fn59479(m *base.Module) int32 {
	a := m.M
	var d, e, f, g, b, h, c, j, k, l i
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525692), 4)))))
	if d == 2 {
		goto b
	}
	e = Fn60174(m, 18525692)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525676, 4)))
	if g != 0 {
		goto c
	}
	b = Fn9252(m, 1009113)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	c = 9359917
e:
	Fn59477(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	Fn60175(m, 18525692)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525676, 4)))
	return l
a:
	return 0
d:
	c = b
	goto e
}
func Fn59573(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k, l i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11255540
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if c == 0 {
		goto b
	}
	d = Fn59561(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn60393(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*I(p.Add(a, u(l0))) = 11256124
	k = Fn60245(m, l0+4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return l0
	}
a:
	return 0
}
func Fn59649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, c, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < d {
		goto a
	}
	b = l0 + 44
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if e == 2 {
		goto c
	}
	f = Fn60174(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	Fn59651(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = j
	Fn60175(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *I(p.Add(a, u(l1)))
	return base.B2i32(l < 1)
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c < 1 {
		goto a
	}
	*I(p.Add(a, u(l1))) = c
	goto a
b:
	return 0
}
func Fn59655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	c = 0
	if l1&1 == c {
		b = c
		goto a
	}
	if l1 != 1 {
		goto b
	}
	return 1
a:
	return b
b:
	if l2 == 0 {
		b = 1
		goto a
	}
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if u(l1) < u(d) {
		goto c
	}
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 2))))
	if !(u(e&65535) <= u(l1)) {
		return base.B2i32(u(l1&6) < 3)
	}
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+l1&65534)), 0, 2))))
	b = base.B2i32(u(g) < 512)
	goto a
}
func Fn59682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c i
	if l1-l0 < 3 {
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 225 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	switch e + -134 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
a:
	return -1
c:
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if -125 <= c {
		goto a
	}
	return c&255 + -103
b:
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if u((b+64)&255) < 232 {
		goto a
	}
	return b + -167
}
func Fn59705(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, g, l, n, c, o, f, q, r, h, s, d, j i
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	g = Fn59703(m, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g == 0 {
		c = e
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	c = n
c:
	o = *I(p.Add(a, v(u(b))+12))
	if 0 < o {
		j = e
		goto d
	}
	f = 0
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	if l0 < q {
		d = f
		goto a
	}
	if 65535 < u(l0) {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(u(l0)>>8))), 0, 1))))
	if h == 0 {
		d = f
		goto a
	}
	if i(1)<<(uint(i(u(l0)>>5)&7)%32)&h == 0 {
		d = f
		goto a
	}
e:
	s = Fn59646(m, c, l0)
	a = m.M
	d = s
a:
	j = d
d:
	m.G0 = b + 16
	return j
b:
	return 0
}
func Fn59774(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, b, g, h, j i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11294692
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto b
	}
	Fn60451(m, c, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	return l0
c:
	m.ExcPending = 0
	m.G0 = d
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
}
func Fn59880(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = f, h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11295976
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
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
	*I(p.Add(a, v(u(l0))+72)) = 0
	f = Fn60353(m, l0+76)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11295156
	h = Fn60353(m, l0+4)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return l0
	}
a:
	return 0
}
func Fn59986(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 11206224 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto b
	}
	f = *I(p.Add(a, k[31]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	return l0
b:
	Fn9058(m, b)
	a = m.M
	goto a
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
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
func Fn60171(m *base.Module) {
	a := m.M
	var c, d i
	var b j
	_, _ = c, d
	c = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18526292, 8))) = b
	*J(p.Add(a, k[32])) = b
	*J(p.Add(a, k[33])) = b
	*I(p.Add(a, k[34])) = 18526276
	base.MemoryFill(m, i(18526300), i(0), i(48))
	d = 0
	*I(p.Add(a, k[35])) = 24834
	*I(p.Add(a, k[36])) = 18526300
	return
}
func Fn60288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, j, k, d, y, e, f, z, g, l, b, n, o, q, c, h i
	var A, r, s, B, t, w i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = i(*T(p.Add(a, v(u(l1))+4)))
	if j < 0 {
		goto b
	}
	k = j >> 5
c:
	if k < 1 {
		goto d
	}
	d = 0
e:
	y = *I(p.Add(a, v(u(l1))+8))
	e = i(*T(p.Add(a, v(u(l1))+4)))
	if e < 0 {
		goto f
	}
	f = e >> 5
g:
	if u(f) <= u(d) {
		c = 65535
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if e&2 != 0 {
		goto h
	}
	g = z
i:
	l = g + d<<1
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 != 0 {
		goto j
	}
	n = d + 1
	if n == f {
		c = b
		goto a
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+n<<1)), 0, 2))))
	if o&64512 != 56320 {
		c = b
		goto a
	}
	h = b<<10 + o + -56613888
k:
	Fn60289(m, l0, h, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto l
	}
	if u(h) < 65536 {
		goto m
	}
	r = 2
n:
	s = r + d
	B = *I(p.Add(a, v(u(l1))+8))
	t = i(*T(p.Add(a, v(u(l1))+4)))
	if t < 0 {
		goto o
	}
	w = t >> 5
p:
	if s < w {
		d = s
		goto e
	}
d:
	return
b:
	k = x
	goto c
a:
	h = c
	goto k
f:
	f = y
	goto g
h:
	g = l1 + 6
	goto i
j:
	if d < 1 {
		c = b
		goto a
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-2)), 0, 2))))
	if q&64512 != 55296 {
		c = b
		goto a
	}
	c = b + q<<10 + -56613888
	goto a
l:
	return
m:
	r = 1
	goto n
o:
	w = B
	goto p
}
func Fn60352(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o i
	var q j
	_ = e
	c = m.G0
	a = Fn60392(m, 64)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	e = Fn60347(m, a, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 1))))
	if k&1 != 0 {
		goto d
	}
	return a
b:
	return 0
a:
	return 0
c:
	g = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
d:
	l = *I(p.Add(b, u(a)))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i))(m, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn60393(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	if l0 == 0 {
		goto a
	}
	if l0 == 11206224 {
		goto a
	}
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if b == d {
		goto b
	}
	e = *I(p.Add(a, k[31]))
	m.T0[b].(func(*base.Module, i, i))(m, e, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	return
b:
	Fn9058(m, l0)
	a = m.M
	goto a
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn60395(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	if l0 == 0 {
		goto a
	}
	if l0 == 11206224 {
		goto a
	}
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if b == d {
		goto b
	}
	e = *I(p.Add(a, k[31]))
	m.T0[b].(func(*base.Module, i, i))(m, e, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	return
b:
	Fn9058(m, l0)
	a = m.M
	goto a
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn60412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, j, k, l, n, e i
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = Fn59624(m, l2+-35, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+12))
	if 0 < h {
		e = c
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 68, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = base.B2i32(l != 0)
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn60555(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.M
	var a, j, b, e, c, f, g, h, d i
	a = 0
	if l0 == a {
		d = a
	} else {
		j = base.I32_div_s(l1+-32, i(32))
		if l1 < 1 {
			d = a
		} else {
			b = l0
			e = 0
			for {
				c = i(*B(p.Add(k, base.MemoryEA(m, v(u(b)), 0, 1))))
				if u((c+-65)&255) < 26 {
					f = c | 32
				} else {
					f = c
				}
				g = e*37 + f&255
				h = b + j + 1
				if u(h) < u(l0+l1) {
					b = h
					e = g
					continue
				}
				break
				break
			}
			d = g
		}
	}
	return d
}
func Fn60614(m *base.Module, l0 int32) int32 {
	var b, c, a i
	if l0 < 32 {
		goto a
	}
	b = 0
	if u(l0) < 127 {
		a = b
		goto b
	}
	if u(l0) < 160 {
		goto a
	}
	if u(l0) < 55296 {
		a = b
		goto b
	}
	c = 65534
	if l0&c == c {
		goto a
	}
	if u(l0) < 57344 {
		goto a
	}
	if u(l0+-64976) < 32 {
		a = 1
		goto b
	}
	a = base.B2i32(1114111 < u(l0))
b:
	return a
a:
	return 1
}
func Fn60642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, c, d, f, g, h i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, u(a))) = d
	g = m.T0[f].(func(*base.Module, i, i) i)(m, a+4, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 16
	return g
}
func Fn60740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, h, e, b, k, d, s, l, t, f, w, x, n, o, q i
	var g i
	var y, z j
	r = m.G0
	c = r - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
		if e == 0 {
		} else {
			y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 2096, 8)))
			*J(p.Add(a, v(u(e))+2096)) = y + 1
		}
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	k = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = d
	if d != 0 {
		t = *I(p.Add(a, u(b)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 136, 4)))
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))))
		if w != 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 50
			if f == 0 {
			} else {
				base.MemoryCopy(m, l1, d, f)
			}
			o = 0
			*I(p.Add(a, v(u(b))+8)) = o
			q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
			*I(p.Add(a, v(u(b))+16)) = q
			*I(p.Add(a, v(u(b))+12)) = q
			g = o
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 48
			x = m.G1
			n = 134
			*I(p.Add(a, base.MemoryEA(m, v(u(x+496)), 0, 4))) = n
			g = n
		}
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 0
		s = m.G1
		l = 137
		*I(p.Add(a, base.MemoryEA(m, v(u(s+496)), 0, 4))) = l
		g = l
	}
	m.G0 = c + 16
	return g
}
func Fn60990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var c, a, d, e, b, f, g, h, j i
	_ = d
	c = m.G0
	a = c - 1024
	m.G0 = a
	d = Fn52070(m, a+512, l0, 9359917, l1, 38)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = a + 512
	f = Fn52070(m, a, b, 9359917, l2, 6)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn61010(m, b, f, l3|48)
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 1024
		return h
	}
a:
	return 0
}
func Fn61026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, h, j, k, e, c, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != g {
		goto b
	}
	d = Fn61027(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d != 0 {
		goto d
	}
	return 1
a:
	if c == 0 {
		goto e
	}
	base.MemoryCopy(m, f, l1, c)
e:
	return 0
b:
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	k = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = e
	f = k + e*b
	goto a
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = j
	f = d
	goto a
c:
	return 0
}
func Fn61130(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, c, l, d, n, o, q, r, s i
	var t, w, x j
	_, _, _, _ = g, o, q, s
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 460, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 4)))
	g = Fn7885(m, e, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, 0, 14890248, 8)))
	if t == 4294967295 {
		goto b
	}
	c = 18400704
	l = i(*B(p.Add(a, base.MemoryEA(m, 18400704, 0, 1))))
	if l&15 != 0 {
		goto c
	}
	d = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if n == d {
		goto d
	}
c:
	o = Fn9547(m, c, 0)
	a = m.M
d:
	q = 0
	w = *J(p.Add(a, base.MemoryEA(m, 0, 18527640, 8)))
	r = *I(p.Add(a, u(l0)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 736, 8)))
	*J(p.Add(a, k[37])) = w - x
	s = Fn9550(m, 18400704)
	a = m.M
b:
	return
a:
	return
}
func Fn61314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var e, b, c, f, g j
	var h, l, d, n, o, k, q i
	e = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == l {
		g = e
		goto a
	}
	b = e
	d = h
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = Fn61139(m, n, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if c != -1 {
		goto e
	}
	return -1
a:
	return g
b:
	g = f
	goto a
e:
	if v(b) <= v(c^-1) {
		goto f
	}
	return -2
d:
	return 0
f:
	f = c + b
	k = d + 16
	q = *I(p.Add(a, v(u(l0))+8))
	if k != q {
		b = f
		d = k
		goto c
	}
	goto b
	goto b
}
func Fn61324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, c, k, l, n, o, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	switch e + -1 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	o = m.G1
	d = 131
	*I(p.Add(a, base.MemoryEA(m, v(u(o+496)), 0, 4))) = d
	return d
b:
	j = *I(p.Add(a, v(u(l0))+8))
	c = j + -16
	*I(p.Add(a, v(u(l0))+4)) = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = Fn61189(m, k, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	return l
a:
	b = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = Fn61189(m, f, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
c:
	return 0
}
func Fn61356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, f, q, g, r, s, t, h, j, c, w, d, x, e, y, z i
	var A, C, l, D, b, E, n i
	_, _ = s, E
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if o != 0 {
		h = 1
		goto b
	}
	f = 18667108
	q = i(*B(p.Add(a, base.MemoryEA(m, 18667108, 0, 1))))
	if q&15 != 0 {
		goto c
	}
	g = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if r == g {
		goto d
	}
c:
	s = Fn9547(m, f, 0)
	a = m.M
d:
	t = i(*B(p.Add(a, k[23])))
	h = t
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 196, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 204, 4)))
	d = 0
	if c == d {
		b = d
		goto a
	}
	x = 0
	e = *I(p.Add(a, k[38]))
	if e == x {
		b = d
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if z == y {
		goto e
	}
	A = Fn9467(m, c, e)
	a = m.M
	l = A
f:
	if l != 0 {
		b = 0
		goto a
	}
	D = Fn61659(m, w)
	a = m.M
	b = D
a:
	if h&1 != 0 {
		goto g
	}
	E = Fn9550(m, 18667108)
	a = m.M
g:
	if b != 0 {
		goto h
	}
	n = 131
i:
	return n
e:
	C = Fn9471(m, c, e)
	a = m.M
	l = C
	goto f
h:
	n = 0
	goto i
}
func Fn61540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, j, k, e, l, n, f, g, h, o, q, d i
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if j == c {
		d = c
		goto a
	}
	k = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k+544)), 0, 4)))
	if e == 0 {
		d = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 348, 4)))
	n = *I(p.Add(a, v(u(l2))+56))
	f = 1024
	if u(l6) < u(f) {
		goto b
	}
	g = f
c:
	h = Fn62065(m, l0, e, l, n, l1, l3, l4, l5, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	q = 1
	*B(p.Add(a, u(l2))) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 352, 4))) = h
	d = h
a:
	return d
b:
	g = l6
	goto c
d:
	return 0
}
func Fn61566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	h := m.M
	var k, b, a, c, d, e, f, g, l, n i
	k = m.G1
	b = *I(p.Add(h, base.MemoryEA(m, v(u(k+544)), 0, 4)))
	if b != 0 {
		if u(l0+-1) < 4 {
			a = l0
		} else {
			a = 5
		}
		if u(a) < 5 {
			c = base.I32_wrap_i64(j(base.Ui64(j(4379050496)) >> (uint(base.I64_extend_i32_u(a<<3)) % 64)))
		} else {
			c = 0
		}
		d = 64
		if u(l4) < u(d) {
			e = l4
		} else {
			e = d
		}
		f = 64
		if u(l2) < u(f) {
			g = l2
		} else {
			g = f
		}
		l = Fn62075(m, b, c&7, l3, e, l1, g)
		h = m.M
		n = m.ExcPending
		if n != 0 {
			return 0
		}
		return l
	}
	return 0
}
func Fn61570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	h := m.M
	var k, b, a, c, d, e, f, g, l i
	k = m.G1
	b = *I(p.Add(h, base.MemoryEA(m, v(u(k+544)), 0, 4)))
	if b == 0 {
		goto a
	}
	if u(l0+-1) < 4 {
		goto b
	}
	a = 5
c:
	if u(a) < 5 {
		goto d
	}
	c = 0
e:
	d = 64
	if u(l4) < u(d) {
		goto f
	}
	e = d
g:
	f = 64
	if u(l2) < u(f) {
		goto h
	}
	g = f
i:
	Fn62077(m, b, c&7, l3, e, l1, g)
	h = m.M
	l = m.ExcPending
	if l != 0 {
		goto j
	}
a:
	return
b:
	a = l0
	goto c
d:
	c = base.I32_wrap_i64(j(base.Ui64(j(4379050496)) >> (uint(base.I64_extend_i32_u(a<<3)) % 64)))
	goto e
f:
	e = l4
	goto g
h:
	g = l2
	goto i
j:
	return
}
func Fn61664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
		return 137
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1 + l2*112
	c = *I(p.Add(a, u(b)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	m.T0[d].(func(*base.Module, i, i, i, i))(m, b, l3, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
}
func Fn61723(m *base.Module) {
	var j u
	a := m.M
	var c, b, k, e, l, n, f, d, g, h i
	_ = k
	c = 0
	for {
		j++
		if j&8191 == 0 {
			base.SpinRelax()
		}
		b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c<<2, i(18574988), 4)))))
		if b == 0 {
		} else {
			k = 68
			e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
			f = l + n*3904
			if u(f) <= u(e) {
			} else {
				d = e
				for {
					*I(p.Add(a, base.MemoryEA(m, v(u(d+3296)), 0, 4))) = 0
					g = d + 3904
					if u(g) < u(f) {
						d = g
						continue
					}
					break
					break
				}
			}
		}
		h = c + 1
		if h != 256 {
			c = h
			continue
		}
		break
		break
	}
	return
}
func Fn61744(m *base.Module) {
	var j u
	a := m.M
	var c, b, k, e, l, n, f, d, g, h i
	_ = k
	c = 0
	for {
		j++
		if j&8191 == 0 {
			base.SpinRelax()
		}
		b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c<<2, i(18574988), 4)))))
		if b == 0 {
		} else {
			k = 68
			e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
			f = l + n*3904
			if u(f) <= u(e) {
			} else {
				d = e
				for {
					*I(p.Add(a, base.MemoryEA(m, v(u(d+3400)), 0, 4))) = 0
					g = d + 3904
					if u(g) < u(f) {
						d = g
						continue
					}
					break
					break
				}
			}
		}
		h = c + 1
		if h != 256 {
			c = h
			continue
		}
		break
		break
	}
	return
}
func Fn61778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, k i
	var c j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = c
	*J(p.Add(b, u(a))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 256, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, 112, 16044356, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 40, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i, i))(m, 16044356, l1, e, a+8, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	k = *I(p.Add(b, v(u(a))+8))
	m.G0 = a + 16
	return k
}
func Fn61807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, k i
	var c j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = c
	*J(p.Add(b, u(a))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 512, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, 112, 15060140, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 40, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i, i))(m, 15060140, l1, e, a+8, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	k = *I(p.Add(b, v(u(a))+8))
	m.G0 = a + 16
	return k
}
func Fn62026(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&f != 0 {
		goto a
	}
b:
	l = Fn63341(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	return
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto b
	}
	goto a
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
d:
	return
}
func Fn62029(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&f != 0 {
		goto a
	}
b:
	l = Fn63342(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	return
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto b
	}
	goto a
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
d:
	return
}
func Fn62031(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&f != 0 {
		goto a
	}
b:
	l = Fn63343(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	return
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto b
	}
	goto a
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
d:
	return
}
func Fn62037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&f != 0 {
		goto a
	}
b:
	l = Fn63344(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	return
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto b
	}
	goto a
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
d:
	return
}
func Fn62039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&f != 0 {
		goto a
	}
b:
	l = Fn63345(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	return
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto b
	}
	goto a
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
d:
	return
}
func Fn62041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&f != 0 {
		goto a
	}
b:
	l = Fn63346(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	return
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto b
	}
	goto a
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
d:
	return
}
func Fn62044(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&f != 0 {
		goto a
	}
b:
	l = Fn63347(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	return
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto b
	}
	goto a
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
d:
	return
}
func Fn62115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, h, j, k, l, c, n, d i
	_ = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn52061(m, 18710996, e, l1+4, 460)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 468, 4)))
	h = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	k = j & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(k))
	l = base.AtomicLoad32_8u(m, b, h)
	if l != 1 {
	} else {
		c = 0
		base.AtomicStore32_8(m, b, c, c)
	}
	n = base.AtomicLoad32_8u(m, i(0), i(18528101))
	if n != 1 {
	} else {
		d = 0
		base.AtomicStore32_8(m, d, i(18528101), d)
	}
	return
}
func Fn62133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, h, j, k, l, c, n, d i
	_ = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn52061(m, 18711128, e, l1+4, 396)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
	h = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	k = j & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(k))
	l = base.AtomicLoad32_8u(m, b, h)
	if l != 1 {
	} else {
		c = 0
		base.AtomicStore32_8(m, b, c, c)
	}
	n = base.AtomicLoad32_8u(m, i(0), i(18532381))
	if n != 1 {
	} else {
		d = 0
		base.AtomicStore32_8(m, d, i(18532381), d)
	}
	return
}
func Fn62562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, h, j, b, d, e, k, l, n, o, q, r, s, t i
	_, _, _, _, _ = k, l, n, o, r
	c = l1
	for {
		if c == 0 {
			break
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(c))+8))
			j = *I(p.Add(a, v(u(c))+16))
			Fn9018(m, h, j&2147483647)
			a = m.M
		}
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		d = 20
		if c == 0 {
		} else {
			Fn9058(m, c)
			a = m.M
			e = 1
			base.AtomicStore32_8(m, b, i(192), e)
			k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
			l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
			n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(d)))
			o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(d)))
			q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
			if q != 0 {
			} else {
				r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
			}
			s = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(d)))
			if u(d) <= u(s) {
			} else {
				t = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(t))
			}
		}
		c = f
		continue
		break
	}
	return
}
func Fn62742(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c i
	var d j
	a = Fn9012(m, 104)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15042996
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 96, 4))) = c
	d = 4294967296
	*J(p.Add(b, v(u(a))+88)) = d
	*J(p.Add(b, v(u(a))+80)) = d
	*I(p.Add(b, u(a))) = 11552580
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*I(p.Add(b, v(u(a))+8)) = a + 80
	return a
}
func Fn62788(m *base.Module) int32 {
	c := m.M
	var l, d, n, e, a, f, b, g, h i
	var o j
	l = 0
	d = *I(p.Add(c, base.MemoryEA(m, 0, 18666888, 4)))
	if d == l {
	} else {
		n = 0
		e = *I(p.Add(c, k[39]))
		if e == n {
		} else {
			a = d + 560
			f = 0
			for {
				b = 0
				for {
					o = 0
					atomic.StoreUint64(V(p.Add(c, base.AtomicEA(m, a+b, i(0), 8))), v(o))
					g = b + 8
					if g != 3600 {
						b = g
						continue
					}
					break
					break
				}
				h = f + 1
				if h != e {
					a = a + 4160
					f = h
					continue
				}
				break
				break
			}
		}
	}
	return 0
}
func Fn62838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, j, k, l, f, g, n, o, s, t, b, e, c, q, w i
	var x, r i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 0 {
		return 1
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	j = base.B2i32(d == 0)
	k = l1 + 4
	l = l0 + 49
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	g = i(*B(p.Add(a, v(u(l0))+48)))
	n = *I(p.Add(a, v(u(l0))+44))
	if n != 0 {
		goto d
	}
	o = j & g
	if d == 0 {
		e = o
		goto b
	}
	if g != 0 {
		e = o
		goto b
	}
	if f == d {
		goto e
	}
	c = 0
a:
	if c == 0 {
		return 0
	}
	q = 1
	if h == q {
		r = q
		goto f
	}
	w = Fn63403(m, l0+376, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	r = w
f:
	return r
b:
	c = e
	goto a
d:
	if g == 0 {
		goto h
	}
	b = j ^ 1
c:
	switch n + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		e = 0
		goto b
	}
e:
	s = Fn9479(m, k, l, f)
	a = m.M
	c = base.B2i32(s == 0)
	goto a
h:
	if d == 0 {
		b = -1
		goto c
	}
	t = Fn9479(m, k, l, f)
	a = m.M
	b = t
	goto c
k:
	e = base.B2i32(0 < b)
	goto b
l:
	c = i(u(b) >> 31)
	goto a
j:
	c = base.B2i32(b < 1)
	goto a
i:
	c = base.B2i32(-1 < b)
	goto a
g:
	return 0
}
func Fn63005(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c i
	var d j
	a = Fn9012(m, 208)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15045324
	*I(p.Add(b, v(u(a))+12)) = 18718720
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = d
	*I(p.Add(b, u(a))) = 11556220
	*I(p.Add(b, v(u(a))+8)) = a + 184
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a+200)), 0, 4))) = c
	return a
}
func Fn63079(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 464)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 284, 4))) = c
	*J(p.Add(b, v(u(a))+276)) = 4294967295
	*I(p.Add(b, v(u(a))+16)) = c
	*I(p.Add(b, v(u(a))+4)) = 15046196
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 456, 8))) = 0
	*I(p.Add(b, u(a))) = 11557328
	*I(p.Add(b, v(u(a))+8)) = a + 456
	return a
}
func Fn63142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, d, b, e, t, f, g, n, w, x, y, o, h, z, A i
	var q, j, l, C, D, E, F, G, c i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r != 0 {
		s = 0
		d = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		if u(b) < u(d) {
			c = s
		} else {
			e = 0
			t = *I(p.Add(a, k[40]))
			if u(d+t<<8) <= u(b) {
				c = e
			} else {
				if b == 0 {
					c = e
				} else {
					if (b-d)&255 != 0 {
						c = e
					} else {
						f = l0 + 36
						g = b + 24
						n = 128
						w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
						if w != 0 {
							x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
							y = Fn27273(m)
							a = m.M
							o = *I(p.Add(a, v(u(b))+156))
							if u(y+-1) < u(x) {
								h = o
							} else {
								h = g
							}
							if o == 0 {
								j = n
								l = h
							} else {
								z = *I(p.Add(a, v(u(b))+164))
								A = Fn27273(m)
								a = m.M
								if u(A+-1) < u(z) {
									q = 136
								} else {
									q = 128
								}
								j = q
								l = h
							}
						} else {
							j = n
							l = g
						}
						C = *I(p.Add(a, base.MemoryEA(m, v(u(g+j)), 0, 4)))
						D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 656, 4)))
						E = i(*B(p.Add(a, v(u(f))+12)))
						F = *I(p.Add(a, v(u(f))+8))
						G = Fn63386(m, 0, l, C, l0+49, D, E, F)
						a = m.M
						c = G
					}
				}
			}
		}
		return c
	}
	return 1
}
func Fn63143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, d, b, e, t, f, g, n, w, x, y, o, h, z, A i
	var q, j, l, C, D, E, F, G, c i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r != 0 {
		s = 0
		d = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		if u(b) < u(d) {
			c = s
		} else {
			e = 0
			t = *I(p.Add(a, k[41]))
			if u(d+t<<8) <= u(b) {
				c = e
			} else {
				if b == 0 {
					c = e
				} else {
					if (b-d)&255 != 0 {
						c = e
					} else {
						f = l0 + 36
						g = b + 24
						n = 128
						w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
						if w != 0 {
							x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
							y = Fn27273(m)
							a = m.M
							o = *I(p.Add(a, v(u(b))+156))
							if u(y+-1) < u(x) {
								h = o
							} else {
								h = g
							}
							if o == 0 {
								j = n
								l = h
							} else {
								z = *I(p.Add(a, v(u(b))+164))
								A = Fn27273(m)
								a = m.M
								if u(A+-1) < u(z) {
									q = 136
								} else {
									q = 128
								}
								j = q
								l = h
							}
						} else {
							j = n
							l = g
						}
						C = *I(p.Add(a, base.MemoryEA(m, v(u(g+j)), 0, 4)))
						D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 656, 4)))
						E = i(*B(p.Add(a, v(u(f))+12)))
						F = *I(p.Add(a, v(u(f))+8))
						G = Fn63386(m, 0, l, C, l0+49, D, E, F)
						a = m.M
						c = G
					}
				}
			}
		}
		return c
	}
	return 1
}
func Fn63144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, d, b, e, t, f, g, n, w, x, y, o, h, z, A i
	var q, j, l, C, D, E, F, G, c i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r != 0 {
		s = 0
		d = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		if u(b) < u(d) {
			c = s
		} else {
			e = 0
			t = *I(p.Add(a, k[42]))
			if u(d+t<<8) <= u(b) {
				c = e
			} else {
				if b == 0 {
					c = e
				} else {
					if (b-d)&255 != 0 {
						c = e
					} else {
						f = l0 + 36
						g = b + 24
						n = 128
						w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
						if w != 0 {
							x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
							y = Fn27273(m)
							a = m.M
							o = *I(p.Add(a, v(u(b))+156))
							if u(y+-1) < u(x) {
								h = o
							} else {
								h = g
							}
							if o == 0 {
								j = n
								l = h
							} else {
								z = *I(p.Add(a, v(u(b))+164))
								A = Fn27273(m)
								a = m.M
								if u(A+-1) < u(z) {
									q = 136
								} else {
									q = 128
								}
								j = q
								l = h
							}
						} else {
							j = n
							l = g
						}
						C = *I(p.Add(a, base.MemoryEA(m, v(u(g+j)), 0, 4)))
						D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 656, 4)))
						E = i(*B(p.Add(a, v(u(f))+12)))
						F = *I(p.Add(a, v(u(f))+8))
						G = Fn63386(m, 0, l, C, l0+49, D, E, F)
						a = m.M
						c = G
					}
				}
			}
		}
		return c
	}
	return 1
}
func Fn63234(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c i
	var d j
	a = Fn9012(m, 96)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15047348
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = c
	d = 4294967297
	*J(p.Add(b, v(u(a))+80)) = d
	*J(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, u(a))) = 11559992
	*I(p.Add(b, v(u(a))+12)) = 18715096
	*I(p.Add(b, v(u(a))+8)) = a + 72
	return a
}
func Fn63279(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, f, g, h, e, j, k, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	*I(p.Add(a, v(u(l0))+224)) = b
	d = 137
	if b == 0 {
		c = d
		goto a
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(f) < u(b) {
		c = d
		goto a
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	e = h + b*320 + -320
	if e == g {
		c = d
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+224))
	*I(p.Add(a, v(u(l0))+228)) = j + 1
	Fn63280(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 0
a:
	return c
b:
	return 0
}
func Fn63289(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, d i
	a = Fn9012(m, 768)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15047732
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 536, 4))) = d
	*I(p.Add(c, u(a))) = 11560792
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 760, 4))) = d
	*J(p.Add(c, v(u(a))+752)) = 0
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18715096
	*I(p.Add(c, v(u(a))+8)) = a + 752
	return a
}
func Fn63481(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 728)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15048756
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 708, 8))) = e
	d = 0
	*I(p.Add(c, v(u(a))+512)) = d
	*I(p.Add(c, v(u(a))+316)) = d
	*B(p.Add(c, v(u(a))+120)) = b(d)
	*I(p.Add(c, u(a))) = 11562916
	*I(p.Add(c, v(u(a))+8)) = a + 712
	*J(p.Add(c, base.MemoryEA(m, v(u(a+716)), 0, 8))) = e
	return a
}
func Fn63603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j, k i
	_ = j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != e {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918466, 1))))
	if f&1 != 0 {
		goto a
	}
b:
	c = l0 + 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, c, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	return 0
c:
	return 0
}
func Fn63624(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11564860
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = *I(p.Add(a, v(u(l0))+24))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	m.T0[j].(func(*base.Module, i))(m, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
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
func Fn63739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, s, g, e, t, w, h, b, x, k, d, l i
	var f, y, c, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(1500), 4)))))
	f = 0
	if l2 == 0 {
		c = f
		goto b
	}
	if r == 0 {
		c = f
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1492, 4)))
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(6932), 4)))))
	if g == 0 {
		c = f
		goto b
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 504, 8)))
	c = y
b:
	e = l0 + 40
	t = base.B2i32(c == 0)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if w != 1 {
		goto e
	}
	b = t ^ 1
c:
	x = *I(p.Add(a, v(u(e))+8))
	switch x {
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
	default:
		k = 0
	}
k:
	d = k
a:
	if d == 0 {
		l = 0
		goto l
	}
d:
	l = 1
l:
	return l
e:
	h = -1
	if c == 0 {
		b = h
		goto c
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if v(c) < v(n) {
		b = h
		goto c
	}
	b = base.B2i32(v(n) < v(c))
	goto c
i:
	k = base.B2i32(0 < b)
	goto k
j:
	d = i(u(b) >> 31)
	goto a
h:
	d = base.B2i32(b < 1)
	goto a
g:
	d = base.B2i32(-1 < b)
	goto a
f:
	d = base.B2i32(b == 0)
	goto a
}
func Fn63744(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 27141
	*I(p.Add(a, v(u(l0))+4)) = 18381844
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 11567572
	*I(p.Add(a, u(l0))) = 11567516
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	d = Fn9559(m, c+4, b)
	a = m.M
	return l0
}
func Fn63814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, d, o, q, r, b i
	c = 137
	e = Fn23808(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		b = c
		goto b
	}
	g = Fn23817(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		b = c
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	k = Fn23817(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if u(k) <= u(j) {
		b = 134
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if d == 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+8))
	base.MemoryCopy(m, o, l1, d)
c:
	q = *I(p.Add(a, v(u(l0))+688))
	Fn63800(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn63860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j, k i
	_ = j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != e {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211266, 1))))
	if f&1 != 0 {
		goto a
	}
b:
	c = l0 + 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, c, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	return 0
c:
	return 0
}
func Fn63874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j, k i
	_ = j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != e {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918466, 1))))
	if f&1 != 0 {
		goto a
	}
b:
	c = l0 + 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, c, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	return 0
c:
	return 0
}
func Fn64024(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, f, g, h, e, j, k, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	*I(p.Add(a, v(u(l0))+224)) = b
	d = 137
	if b == 0 {
		c = d
		goto a
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(f) < u(b) {
		c = d
		goto a
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	e = h + b*320 + -320
	if e == g {
		c = d
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+224))
	*I(p.Add(a, v(u(l0))+228)) = j + 1
	Fn64025(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 0
a:
	return c
b:
	return 0
}
func Fn64069(m *base.Module) int32 {
	var h u
	a := m.M
	var z, e, l, A, n, C, D, E, F, j, f, G, o, H, J, q i
	var c, K, L, N, O, P, r, s, k, g, Q, t, R, S, w, d i
	var T, V, x, y, W i
	_, _, _, _ = D, G, Q, W
	z = m.G0
	e = z - 16
	m.G0 = e
	l = 17820884
	A = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if A&15 != 0 {
		goto c
	}
	n = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if C == n {
		goto d
	}
c:
	D = Fn9547(m, l, 0)
	a = m.M
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 9722668
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, E, e+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	j = 0
f:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j<<2, i(18541104), 4)))))
	if f == 0 {
		goto a
	}
	G = 68
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	q = H + J*896
	if u(q) <= u(o) {
		goto a
	}
	c = o
g:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
	if K&3 != 2 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c+804)), 0, 4)))
	N = Fn62157(m, 18541648, L)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+808)), 0, 4)))
	P = Fn61787(m, 18542340, O)
	a = m.M
	Fn61621(m, c, N, P)
	a = m.M
h:
	r = c + 896
	if u(r) < u(q) {
		c = r
		goto g
	}
a:
	s = j + 1
	if s != 128 {
		j = s
		goto f
	}
	k = 0
i:
	h++
	if h&4095 == 0 {
		base.SpinRelax()
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k<<2, i(18542488), 4)))))
	if g == 0 {
		goto b
	}
	Q = 68
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	w = R + S*768
	if u(w) <= u(t) {
		goto b
	}
	d = t
j:
	h++
	if h&8191 == 0 {
		base.SpinRelax()
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+436, i(0), 4)))))
	if T&3 != 2 {
		goto k
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))) = b(V)
	base.MemoryFill(m, d+40, i(0), i(392))
k:
	x = d + 768
	if u(x) < u(w) {
		d = x
		goto j
	}
b:
	y = k + 1
	if y != 128 {
		k = y
		goto i
	}
	W = Fn9550(m, 17820884)
	a = m.M
	m.G0 = e + 16
	return 0
e:
	return 0
}
func Fn64104(m *base.Module) int32 {
	var h u
	a := m.M
	var z, e, l, A, n, C, D, E, F, j, f, G, o, H, J, q i
	var c, K, L, N, O, P, r, s, k, g, Q, t, R, S, w, d i
	var T, V, x, y, W i
	_, _, _, _ = D, G, Q, W
	z = m.G0
	e = z - 16
	m.G0 = e
	l = 17820884
	A = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if A&15 != 0 {
		goto c
	}
	n = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if C == n {
		goto d
	}
c:
	D = Fn9547(m, l, 0)
	a = m.M
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 9722668
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, E, e+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	j = 0
f:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j<<2, i(18541104), 4)))))
	if f == 0 {
		goto a
	}
	G = 68
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	q = H + J*896
	if u(q) <= u(o) {
		goto a
	}
	c = o
g:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
	if K&3 != 2 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c+804)), 0, 4)))
	N = Fn62157(m, 18541648, L)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+808)), 0, 4)))
	P = Fn61787(m, 18542340, O)
	a = m.M
	Fn61621(m, c, N, P)
	a = m.M
h:
	r = c + 896
	if u(r) < u(q) {
		c = r
		goto g
	}
a:
	s = j + 1
	if s != 128 {
		j = s
		goto f
	}
	k = 0
i:
	h++
	if h&4095 == 0 {
		base.SpinRelax()
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k<<2, i(18541796), 4)))))
	if g == 0 {
		goto b
	}
	Q = 68
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	w = R + S*576
	if u(w) <= u(t) {
		goto b
	}
	d = t
j:
	h++
	if h&8191 == 0 {
		base.SpinRelax()
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+436, i(0), 4)))))
	if T&3 != 2 {
		goto k
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))) = b(V)
	base.MemoryFill(m, d+40, i(0), i(392))
k:
	x = d + 576
	if u(x) < u(w) {
		d = x
		goto j
	}
b:
	y = k + 1
	if y != 128 {
		k = y
		goto i
	}
	W = Fn9550(m, 17820884)
	a = m.M
	m.G0 = e + 16
	return 0
e:
	return 0
}
func Fn64350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j, k i
	_ = j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != e {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918466, 1))))
	if f&1 != 0 {
		goto a
	}
b:
	c = l0 + 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, c, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	return 0
c:
	return 0
}
func Fn64719(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	var a, c, d, e, f, g, h, k, b, l i
	var n j
	_, _ = c, f
	a = m.G0
	c = Fn28756(m, l0, l1, base.I32_wrap_i64(l2), l3)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = 0
c:
	return b
a:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	if e != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = a
	f = Fn9042(m, i(n))
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn52473(m, 1062125)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9043(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 1
	goto c
d:
	return 0
}
func Fn64740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, c i
	d = m.G0
	if l0 != 0 {
		b = l0
		goto a
	}
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	b = f
a:
	if l1 != 0 {
		c = 1
		goto b
	}
	g = Fn23878(m, b, 1, 2, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = g
b:
	return c
c:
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
func Fn64803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c i
	d = m.G0
	e = Fn64799(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = 1227
		goto b
	}
	if l1 == 1 {
		goto c
	}
	b = 0
d:
	g = Fn14663(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 472, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i, i, i) i)(m, l6, l7, l2, l3, l4, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	return c
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = 12
	goto d
e:
	return 0
}
func Fn64867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, j, c, k, d, e, f, l, g, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 476, 4)))
	c = m.T0[j].(func(*base.Module, i, i) i)(m, b, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 4))) = d
	if c != 0 {
		e = d
	} else {
		e = 2
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4))) = e
	if c != 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
		if f == 0 {
		} else {
			l = *I(p.Add(a, u(l1)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 304, 4)))
			if g == 0 {
			} else {
				n = *I(p.Add(a, v(u(l1))+56))
				base.MemoryCopy(m, f, n, g)
			}
		}
	}
	return c
}
func Fn64906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, b i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 23988120, 4)))
	e = Fn64897(m, d, 2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if base.B2i32(l0 == 0)|e != 0 {
		b = 1
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, k[43]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	l = m.T0[j].(func(*base.Module, i, i, i, i, i) i)(m, g, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	return b
a:
	m.ExcPending = 0
	m.G0 = c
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
func Fn65053(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == c {
	} else {
		a = c + -16
		for {
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+11)), 0, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
				f = *I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4)))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			if a != l1 {
				a = a + -16
				continue
			}
			break
			break
		}
	}
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
}
func Fn65165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, j, g, k, h, c i
	d = 1
	if l0 == 0 {
		c = d
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if e == 0 {
			c = d
		} else {
			f = e + l1<<3
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
			if j != 5 {
				h = 1
			} else {
				g = *I(p.Add(a, u(f)))
				k = Fn9478(m, g)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = k
				*I(p.Add(a, u(l2))) = g
				h = 0
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(h)
			c = 0
		}
	}
	return c
}
func Fn65186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, a, g, h, d, j, e i
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 3 {
		e = c
	} else {
		if l1 == 0 {
		} else {
			*I(p.Add(b, v(u(a))+12)) = 1
		}
		h = *I(p.Add(b, u(l0)))
		d = 12
		j = Fn9086(m, h, 2147483647, d, a+d, 4)
		b = m.M
		e = j
	}
	m.G0 = a + 16
	return e
}
func Fn65290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var a, e, f, b, c, d, g, h, j i
	if u(l2) <= u(l1) {
		j = 0
	} else {
		a = l1
		e = 0
		for {
			f = i(*B(p.Add(k, base.MemoryEA(m, v(u(a)), 0, 1))))
			switch f + -142 {
			case 0:
				c = 1
				d = 2
			case 1:
				c = 2
				d = 3
			default:
				if -1 < base.I32_extend8_s(f) {
					b = 1
				} else {
					b = 2
				}
				c = b
				d = b
			}
			g = c + e
			h = a + d
			if u(h) < u(l2) {
				a = h
				e = g
				continue
			}
			break
			break
		}
		j = g
	}
	return j
}
func Fn65522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.M
	var a, d, b, e, f, g, c i
	if l3 != 2 {
		c = 0
		goto a
	}
	a = 0
b:
	d = l1 + a
	if u(l2) <= u(d) {
		c = a
		goto a
	}
	if u(l2) < u(d+4) {
		c = a
		goto a
	}
	b = *I(p.Add(h, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = 24
	f = 65280
	g = 8
	if b<<(uint(e)%32)|b&f<<(uint(g)%32)|(i(u(b)>>(uint(g)%32))&f|i(u(b)>>(uint(e)%32))) == 32 {
		a = a + 4
		goto b
	}
	c = a
a:
	return c
}
func Fn65567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var a, e, f, b, c, d, g, h, j i
	if u(l2) <= u(l1) {
		j = 0
	} else {
		a = l1
		e = 0
		for {
			f = i(*B(p.Add(k, base.MemoryEA(m, v(u(a)), 0, 1))))
			switch f + -142 {
			case 0:
				c = 1
				d = 2
			case 1:
				c = 2
				d = 3
			default:
				if -1 < base.I32_extend8_s(f) {
					b = 1
				} else {
					b = 2
				}
				c = b
				d = b
			}
			g = c + e
			h = a + d
			if u(h) < u(l2) {
				a = h
				e = g
				continue
			}
			break
			break
		}
		j = g
	}
	return j
}
func Fn65626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, n, o, q, r, b i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	c = m.T0[g].(func(*base.Module, i, i) i)(m, l0, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	d = 0
	j = *I(p.Add(a, v(u(l0))+92))
	if j != 2 {
		b = d
		goto a
	}
	if u(l2) <= u(l1+1) {
		b = d
		goto a
	}
	k = i(*B(p.Add(a, u(l1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	n = *I(p.Add(a, v(u(l0))+108))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, k<<8|l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
a:
	return b
b:
	return 0
}
func Fn65672(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, d, b i
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 9999 < u(e) {
		b = c
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if 12 < u(f) {
			b = c
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			if 31 < u(g) {
				b = c
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
				if 59 < u(h) {
					b = c
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					if 59 < u(j) {
						b = c
					} else {
						k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
						if 999999 < u(k) {
							b = c
						} else {
							l = *I(p.Add(a, v(u(l0))+12))
							n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
							if n == 2 {
								d = 838
							} else {
								d = 23
							}
							b = base.B2i32(u(d) < u(l))
						}
					}
				}
			}
		}
	}
	return b
}
func Fn65691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, c, b, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 14721184, 4)))
	if l3 == 0 {
		goto b
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f != 0 {
		c = e
		b = f
		goto a
	}
	g = base.I32_div_u_s(d, i(1000))
	c = e
	b = g
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u((6-l1)<<3)), 14720976, 4)))
	n = base.I32_rem_s(b, l)
	*I(p.Add(a, v(u(l0))+24)) = b - n
	return c
b:
	h = Fn65690(m, l0, d, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		c = h
		b = k
		goto a
	}
	return 0
}
func Fn65738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, e, Q, n, o, q, r, h, f, s, t, w, R, T, x i
	var j, y, z, U, V, A, C, D, W, E, c, F, G, X, k, g i
	var Y, H, Z, J, K, L, aa, N, O, P i
	l = l0
	d = l1
	e = 0
	for {
		if e == 0 {
			n = d
		} else {
			Q = 45
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Q)
			n = d + 1
		}
		o = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 14721328, 4)))
		q = 1
		if q < o {
			r = o
		} else {
			r = q
		}
		h = l
		f = n
		s = r
		for {
			t = 1
			w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
			R = i(*B(p.Add(a, base.MemoryEA(m, v(u(w&15)), 14722384, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 1))) = b(R)
			T = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>4))), 14722384, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(T)
			x = h + t
			j = f + 2
			y = s + -1
			if y != 0 {
				h = x
				f = j
				s = y
				continue
			}
			break
			break
		}
		z = e + 1
		if z != 5 {
			l = x
			d = j
			e = z
			continue
		}
		break
		break
	}
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(U)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if A < 0 {
		C = V
	} else {
		C = A
	}
	if C != 0 {
		D = Fn9478(m, l2)
		a = m.M
		if D == 0 {
		} else {
			base.MemoryCopy(m, l1+36, l2, D)
		}
		W = Fn9478(m, l2)
		a = m.M
		E = W + 36
		c = l0 + 16
		F = l1 + E
		G = 0
		X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
		if k < G {
			g = X
		} else {
			g = k
		}
		if g == 0 {
			P = G
		} else {
			if g == 0 {
			} else {
				Y = *I(p.Add(a, u(c)))
				if k < 0 {
					H = Y
				} else {
					H = c
				}
				base.MemoryCopy(m, F, H, g)
			}
			Z = *I(p.Add(a, v(u(c))+4))
			J = i(*S(p.Add(a, v(u(c))+11)))
			if J < 0 {
				K = Z
			} else {
				K = J
			}
			L = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(F+K)), 0, 1))) = b(L)
			aa = *I(p.Add(a, v(u(c))+4))
			N = i(*S(p.Add(a, v(u(c))+11)))
			if N < L {
				O = aa
			} else {
				O = N
			}
			P = O
		}
		return E + P
	}
	return 36
}
func Fn65741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, l, z, c, A, n, C, d, D, e, g, h, j, k i
	var o, q, r, s, t, f, w i
	_, _ = y, A
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	l = l0
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	A = base.B2i32(c < 0)
	if c < 0 {
		goto d
	}
	n = l1
e:
	C = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		goto f
	}
	d = c
g:
	D = *I(p.Add(a, v(u(l0))+4))
	if b < 0 {
		goto h
	}
	e = b
i:
	if u(d) < u(e) {
		goto j
	}
	g = e
k:
	h = 0
	if g == h {
		f = h
		goto a
	}
	j = l
	k = n
	o = g
l:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if q != r {
		goto m
	}
	s = 1
	t = o + -1
	if t != 0 {
		j = j + s
		k = k + s
		o = t
		goto l
	}
	f = h
a:
	if f != 0 {
		goto n
	}
	w = base.B2i32(u(e) < u(d))
o:
	return w
b:
	l = x
	goto c
d:
	n = z
	goto e
f:
	d = C
	goto g
h:
	e = D
	goto i
j:
	g = d
	goto k
m:
	f = q - r
	goto a
n:
	w = base.B2i32(f < 0)
	goto o
}
func Fn65751(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f i
	Fn65749(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	c = *I(p.Add(a, v(u(l0))+724))
	base.MemoryFill(m, l0+560, i(0), i(44))
	if b == 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.T0[c].(func(*base.Module, i, i))(m, e, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
a:
	return
c:
	Fn9058(m, b)
	a = m.M
	goto a
}
func Fn65777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, e, f, b i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2432, 4))) = 0
	Fn65749(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2480, 4))) = c
	h = *I(p.Add(a, v(u(l0))+2432))
	if h == c {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = 1
	}
	d = -131072
	if l1 < d {
		b = d
	} else {
		e = 22
		if e < l1 {
			b = e
		} else {
			if l1 != 0 {
				f = l1
			} else {
				f = 3
			}
			b = f
		}
	}
	*I(p.Add(a, v(u(l0))+56)) = b
	return 0
}
func Fn65796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, bl, b, c, T, bm, du, U, bn, bo, bp, bq, w, V, W, D i
	var dv, br, X, Y, bs, dw, Z, bt, bu, bv, bw, bx, aa, ab, ac, ad i
	var ae, by, bz, af, E, dx, bA, ag, ah, dy, ai, bB, bC, bD, bE, aj i
	var dz, bF, bG, dA, ak, al, bH, am, bI, bJ, bK, an, bL, bM, bN, dB i
	var ao, bO, bP, x, ap, aq, F, dC, bQ, ar, as, bR, dD, at, bS, bT i
	var bU, au, av, aw, ax, ay, bV, bW, az, G, dE, J, aA, l, dF, aB i
	var bX, bY, bZ, b0, b1, b2, b3, dG, b4, dH, aC, b5, aD, b6, b7, b8 i
	var b9, ca, cb, cc, dI, aE, cd, ce, y, aF, aG, K, dJ, cf, aH, aI i
	var cg, dK, aJ, ch, ci, cj, aK, aL, aM, aN, aO, ck, cl, aP, L, dL i
	var N, aQ, n, dM, aR, cm, cn, co, cp, cq, cr, dN, cs, dO, aS, ct i
	var aT, cu, cv, cw, cx, cy, cz, o, cA, cB, aU, cC, cD, cE, dP, aV i
	var aW, cF, aX, cG, cH, aY, aZ, O, P, dQ, a0, cI, cJ, dR, a1, cK i
	var cL, cM, cN, dS, a2, cO, cP, cQ, cR, a3, a4, a5, Q, cS, cT, cU i
	var a6, a7, a8, z, a9, cV, cW, dT, ba, cX, cY, cZ, dU, bb, c0, c1 i
	var c2, c3, bc, bd, c4, c5, dV, be, c6, c7, c8, c9, da, dW, bf, bg i
	var db, bh, dc, dd, de, df, dg, bi, e, f, d, dh, di, dj, bj, bk i
	var q, dk, R, g, j, dl, dm, r, dn, do, dp, s, dq, S, k, A i
	var C, dr, ds, dt i
	t = l2 - l1
	if l5 != 0 {
		goto f
	}
	bl = 0
	if u(t) < 8 {
		bk = bl
		goto d
	}
	b = l6 + 4
	c = l1 + t + -4
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if u(t) < u(i(u(T*l4)>>3)+8) {
		goto g
	}
	if u(T) < 12 {
		goto h
	}
g:
	if l4&-2147483647 == 1 {
		goto i
	}
	w = l4
	V = 0
	W = 0
	D = l1
j:
	if w&3 == 0 {
		aa = w
		ab = V
		ac = W
		ad = D
		goto k
	}
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+w+-1)), 0, 1))))
	br = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b+dv<<(uint(br)%32))), 0, 4)))
	Y = 255
	bs = w + -2
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bs)), 0, 1))))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b+dw<<(uint(br)%32))), 0, 4)))
	bt = i(u(i(u(V)>>(uint(X&Y)%32))|X)>>(uint(Z&Y)%32)) | Z&-256
	bu = X + W + Z
	bv = bu & Y
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = i(u(bt) >> (uint(32-bv) % 32))
	bw = D + i(u(bv)>>3)
	if u(c) < u(bw) {
		goto l
	}
	bx = bw
m:
	aa = bs
	ab = bt
	ac = bu & 7
	ad = bx
k:
	if aa < 1 {
		e = ab
		f = ac
		d = ad
		goto a
	}
	ae = aa + 4
	by = ab
	bz = ac
	af = ad
n:
	E = l3 + ae
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-5)), 0, 1))))
	bA = 2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b+dx<<(uint(bA)%32))), 0, 4)))
	ah = 255
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-6)), 0, 1))))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b+dy<<(uint(bA)%32))), 0, 4)))
	bB = i(u(i(u(by)>>(uint(ag&ah)%32))|ag)>>(uint(ai&ah)%32)) | ai&-256
	bC = ag + bz + ai
	bD = bC & ah
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = i(u(bB) >> (uint(32-bD) % 32))
	bE = af + i(u(bD)>>3)
	if u(c) < u(bE) {
		goto o
	}
	aj = bE
p:
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-7)), 0, 1))))
	bF = 2
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(b+dz<<(uint(bF)%32))), 0, 4)))
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-8)), 0, 1))))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b+dA<<(uint(bF)%32))), 0, 4)))
	al = 255
	bH = ak + bG
	am = i(u(bG)>>(uint(ak&al)%32)) | ak&-256 | i(u(bB)>>(uint(bH&al)%32))
	bI = bH + bC&7
	bJ = bI & al
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = i(u(am) >> (uint(32-bJ) % 32))
	bK = aj + i(u(bJ)>>3)
	if u(c) < u(bK) {
		goto q
	}
	an = bK
r:
	bL = bI & 7
	bM = ae + -4
	if 4 < u(bM) {
		ae = bM
		by = am
		bz = bL
		af = an
		goto n
	}
	e = am
	f = bL
	d = an
a:
	dh = f + -2147483647
	di = dh & 15
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = i(u(i(u(e)>>1)|-2147483648) >> (uint(32-di) % 32))
	dj = d + i(u(di)>>3)
	if u(c) < u(dj) {
		goto s
	}
	bj = dj
t:
	if u(c) <= u(bj) {
		bk = bl
		goto d
	}
	bk = base.B2i32(dh&7 != 0) - l1 + bj
d:
	C = bk
u:
	if 4294967176 < u(C) {
		dt = C
		goto e
	}
	if C != 0 {
		goto v
	}
	return 0
f:
	q = 0
	if u(t) < 17 {
		k = q
		goto b
	}
	if u(l4) < 12 {
		k = q
		goto b
	}
	dk = l1 + 6
	R = t + -6
	g = i(u(l4+3) >> 2)
	j = Fn65791(m, dk, R, l3, g, l6)
	a = m.M
	if u(j) <= 4294967176 {
		goto w
	}
	A = j
c:
	C = A
	goto u
h:
	switch T + -8 {
	case 0, 1, 2:
		goto x
	case 3:
		goto y
	default:
	}
	o = base.I32_rem_s(l4, i(3))
	if 1 <= o {
		goto z
	}
	cA = 0
	aY = cA
	aZ = cA
	O = l1
	P = l4
A:
	dQ = base.I32_rem_s(P, i(6))
	if dQ == 0 {
		a3 = aY
		a4 = aZ
		a5 = O
		Q = P
		goto B
	}
	a0 = 0
	cI = aY
	cJ = aZ
C:
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+(o^-1+(l4+o>>31&o))+a0)), 0, 1))))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(b+dR<<2)), 0, 4)))
	cK = i(u(cI)>>(uint(a1&255)%32)) | a1
	cL = a1 + cJ
	cM = a0 + -1
	if cM != -2 {
		a0 = cM
		cI = cK
		cJ = cL
		goto C
	}
	cN = P + -3
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+cN)), 0, 1))))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(b+dS<<2)), 0, 4)))
	cO = 255
	cP = i(u(cK)>>(uint(a2&cO)%32)) | a2
	cQ = a2 + cL
	cR = cQ & cO
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = i(u(cP) >> (uint(32-cR) % 32))
	a3 = cP
	a4 = cQ & 7
	a5 = O + i(u(cR)>>3)
	Q = cN
B:
	if Q < 1 {
		e = a3
		f = a4
		d = a5
		goto a
	}
	cS = Q + l3
	cT = a3
	cU = a4
	a6 = a5
	a7 = cS + -4
	a8 = cS + -1
	z = Q
D:
	a9 = 0
	cV = cT
	cW = cU
E:
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+a9)), 0, 1))))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(b+dT<<2)), 0, 4)))
	cX = i(u(cV)>>(uint(ba&255)%32)) | ba
	cY = ba + cW
	cZ = a9 + -1
	if cZ != -2 {
		a9 = cZ
		cV = cX
		cW = cY
		goto E
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+l3+-3)), 0, 1))))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b+dU<<2)), 0, 4)))
	c0 = 255
	c1 = i(u(cX)>>(uint(bb&c0)%32)) | bb
	c2 = bb + cY
	c3 = c2 & c0
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = i(u(c1) >> (uint(32-c3) % 32))
	bc = 0
	bd = bc
	c4 = bc
	c5 = bc
F:
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+bd)), 0, 1))))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(b+dV<<2)), 0, 4)))
	c6 = i(u(c5)>>(uint(be&255)%32)) | be
	c7 = be + c4
	c8 = bd + -1
	if c8 != -2 {
		bd = c8
		c4 = c7
		c5 = c6
		goto F
	}
	c9 = 3
	da = a6 + i(u(c3)>>(uint(c9)%32))
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+-6+z)), 0, 1))))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(b+dW<<2)), 0, 4)))
	bg = 255
	db = bf + c7
	bh = i(u(c6)>>(uint(bf&bg)%32)) | i(u(c1)>>(uint(db&bg)%32)) | bf
	dc = 7
	dd = db + c2&dc
	de = dd & bg
	*I(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 4))) = i(u(bh) >> (uint(32-de) % 32))
	df = dd & dc
	dg = da + i(u(de)>>(uint(c9)%32))
	bi = -6
	if 6 < z {
		cT = bh
		cU = df
		a6 = dg
		a7 = a7 + bi
		a8 = a8 + bi
		z = z + bi
		goto D
	}
	e = bh
	f = df
	d = dg
	goto a
i:
	bm = l4 + -1
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bm)), 0, 1))))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b+du<<2)), 0, 4)))
	bn = U & -256
	bo = U & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = i(u(bn) >> (uint(32-bo) % 32))
	bp = l1 + i(u(bo)>>3)
	if u(c) < u(bp) {
		goto G
	}
	bq = bp
H:
	w = bm
	V = bn
	W = U & 7
	D = bq
	goto j
G:
	bq = c
	goto H
l:
	bx = c
	goto m
o:
	aj = c
	goto p
q:
	an = c
	goto r
x:
	if l4&-2147483647 == 1 {
		goto I
	}
	y = l4
	aF = 0
	aG = 0
	K = l1
J:
	if y&3 == 0 {
		aK = y
		aL = aF
		aM = aG
		aN = K
		goto K
	}
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+y+-1)), 0, 1))))
	cf = 2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b+dJ<<(uint(cf)%32))), 0, 4)))
	aI = 255
	cg = y + -2
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+cg)), 0, 1))))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b+dK<<(uint(cf)%32))), 0, 4)))
	ch = i(u(i(u(aF)>>(uint(aH&aI)%32))|aH)>>(uint(aJ&aI)%32)) | aJ
	ci = aH + aG + aJ
	cj = ci & aI
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = i(u(ch) >> (uint(32-cj) % 32))
	aK = cg
	aL = ch
	aM = ci & 7
	aN = K + i(u(cj)>>3)
K:
	if aK < 1 {
		e = aL
		f = aM
		d = aN
		goto a
	}
	aO = aK + 4
	ck = aL
	cl = aM
	aP = aN
L:
	L = l3 + aO
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-5)), 0, 1))))
	N = 2
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b+dL<<(uint(N)%32))), 0, 4)))
	n = 255
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-6)), 0, 1))))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+dM<<(uint(N)%32))), 0, 4)))
	cm = i(u(i(u(ck)>>(uint(aQ&n)%32))|aQ)>>(uint(aR&n)%32)) | aR
	cn = 32
	co = aQ + cl + aR
	cp = co & n
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = i(u(cm) >> (uint(cn-cp) % 32))
	cq = 3
	cr = aP + i(u(cp)>>(uint(cq)%32))
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-7)), 0, 1))))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(b+dN<<(uint(N)%32))), 0, 4)))
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-8)), 0, 1))))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b+dO<<(uint(N)%32))), 0, 4)))
	ct = aS + cs
	aT = i(u(cs)>>(uint(aS&n)%32)) | i(u(cm)>>(uint(ct&n)%32)) | aS
	cu = 7
	cv = ct + co&cu
	cw = cv & n
	*I(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 4))) = i(u(aT) >> (uint(cn-cw) % 32))
	cx = cv & cu
	cy = cr + i(u(cw)>>(uint(cq)%32))
	cz = aO + -4
	if 4 < u(cz) {
		aO = cz
		ck = aT
		cl = cx
		aP = cy
		goto L
	}
	e = aT
	f = cx
	d = cy
	goto a
y:
	if l4&-2147483647 == 1 {
		goto M
	}
	x = l4
	ap = 0
	aq = 0
	F = l1
N:
	if x&3 == 0 {
		au = x
		av = ap
		aw = aq
		ax = F
		goto O
	}
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+x+-1)), 0, 1))))
	bQ = 2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b+dC<<(uint(bQ)%32))), 0, 4)))
	as = 255
	bR = x + -2
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bR)), 0, 1))))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b+dD<<(uint(bQ)%32))), 0, 4)))
	bS = i(u(i(u(ap)>>(uint(ar&as)%32))|ar)>>(uint(at&as)%32)) | at&-256
	bT = ar + aq + at
	bU = bT & as
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = i(u(bS) >> (uint(32-bU) % 32))
	au = bR
	av = bS
	aw = bT & 7
	ax = F + i(u(bU)>>3)
O:
	if au < 1 {
		e = av
		f = aw
		d = ax
		goto a
	}
	ay = au + 4
	bV = av
	bW = aw
	az = ax
P:
	G = l3 + ay
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-5)), 0, 1))))
	J = 2
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b+dE<<(uint(J)%32))), 0, 4)))
	l = 255
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-6)), 0, 1))))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b+dF<<(uint(J)%32))), 0, 4)))
	bX = -256
	bY = i(u(i(u(bV)>>(uint(aA&l)%32))|aA)>>(uint(aB&l)%32)) | aB&bX
	bZ = 32
	b0 = aA + bW + aB
	b1 = b0 & l
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = i(u(bY) >> (uint(bZ-b1) % 32))
	b2 = 3
	b3 = az + i(u(b1)>>(uint(b2)%32))
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-7)), 0, 1))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b+dG<<(uint(J)%32))), 0, 4)))
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-8)), 0, 1))))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b+dH<<(uint(J)%32))), 0, 4)))
	b5 = aC + b4
	aD = i(u(b4)>>(uint(aC&l)%32)) | aC&bX | i(u(bY)>>(uint(b5&l)%32))
	b6 = 7
	b7 = b5 + b0&b6
	b8 = b7 & l
	*I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4))) = i(u(aD) >> (uint(bZ-b8) % 32))
	b9 = b7 & b6
	ca = b3 + i(u(b8)>>(uint(b2)%32))
	cb = ay + -4
	if 4 < u(cb) {
		ay = cb
		bV = aD
		bW = b9
		az = ca
		goto P
	}
	e = aD
	f = b9
	d = ca
	goto a
M:
	bN = l4 + -1
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+bN)), 0, 1))))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b+dB<<2)), 0, 4)))
	bO = ao & -256
	bP = ao & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = i(u(bO) >> (uint(32-bP) % 32))
	x = bN
	ap = bO
	aq = ao & 7
	F = l1 + i(u(bP)>>3)
	goto N
I:
	cc = l4 + -1
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+cc)), 0, 1))))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b+dI<<2)), 0, 4)))
	cd = aE & -256
	ce = aE & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = i(u(cd) >> (uint(32-ce) % 32))
	y = cc
	aF = cd
	aG = aE & 7
	K = l1 + i(u(ce)>>3)
	goto J
z:
	cB = 0
	aU = l4 + l3 + -1
	cC = cB
	cD = cB
	cE = o + 1
Q:
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b+dP<<2)), 0, 4)))
	aW = i(u(cC)>>(uint(aV&255)%32)) | aV&-256
	cF = -1
	aX = aV + cD
	cG = cE + cF
	if 1 < u(cG) {
		aU = aU + cF
		cC = aW
		cD = aX
		cE = cG
		goto Q
	}
	cH = aX & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = i(u(aW) >> (uint(32-cH) % 32))
	aY = aW
	aZ = aX & 7
	O = l1 + i(u(cH)>>3)
	P = l4 - o
	goto A
s:
	bj = c
	goto t
b:
	A = k
	goto c
w:
	if u(j+-65536) < 4294901761 {
		k = q
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(j)
	dl = dk + j
	dm = l3 + g
	r = Fn65791(m, dl, R-j, dm, g, l6)
	a = m.M
	if !(u(r) <= 4294967176) {
		A = r
		goto c
	}
	if u(r+-65536) < 4294901761 {
		k = q
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))) = h(r)
	dn = dl + r
	do = r + j
	dp = dm + g
	s = Fn65791(m, dn, R-do, dp, g, l6)
	a = m.M
	if !(u(s) <= 4294967176) {
		A = s
		goto c
	}
	if u(s+-65536) < 4294901761 {
		k = q
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(s)
	dq = do + s
	S = Fn65791(m, dn+s, R-dq, dp+g, g*-3+l4, l6)
	a = m.M
	if !(u(S) <= 4294967176) {
		A = S
		goto c
	}
	if u(S+-65536) < 4294901761 {
		k = q
		goto b
	}
	k = dq + S + 6
	goto b
e:
	return dt
v:
	dr = l1 + C - l0
	if u(dr) < u(l4+-1) {
		goto R
	}
	ds = 0
S:
	dt = ds
	goto e
R:
	ds = dr
	goto S
}
func Fn65970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, g, e, h, f, j i
	base.MemoryFill(m, l0, i(0), i(1024))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4096, 4))) = d
	b = l2 + -1
	if b == d {
	} else {
		c = 0
		for {
			g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
			e = l0 + g<<2
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, u(e))) = h + 1
			f = c + 43
			if u(f) < u(b) {
				c = f
				continue
			}
			break
			break
		}
	}
	j = base.I32_div_u_s(b, i(43))
	*I(p.Add(a, v(u(l0))+v(k[44]))) = j
	return
}
func Fn65971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, f, d, g, e, h i
	base.MemoryFill(m, l0, i(0), i(2048))
	b = l2 + -1
	if b == 0 {
	} else {
		c = 0
		for {
			f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 2))))
			d = l0 + i(u(f*-1640531527)>>21)&2044
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, u(d))) = g + 1
			e = c + 11
			if u(e) < u(b) {
				c = e
				continue
			}
			break
			break
		}
	}
	h = base.I32_div_u_s(b, i(11))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4096, 4))) = h
	return
}
func Fn65972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, f, d, g, e, h i
	base.MemoryFill(m, l0, i(0), i(4100))
	b = l2 + -1
	if b == 0 {
	} else {
		c = 0
		for {
			f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 2))))
			d = l0 + i(u(f*-1640531527)>>20)&4092
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, u(d))) = g + 1
			e = c + 5
			if u(e) < u(b) {
				c = e
				continue
			}
			break
			break
		}
	}
	h = base.I32_div_u_s(b, i(5))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4096, 4))) = h
	return
}
func Fn65973(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, h, e, j, f, g i
	base.MemoryFill(m, l0, i(0), i(4100))
	b = l2 + -1
	if b == 0 {
	} else {
		c = l1
		d = b
		for {
			h = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
			e = l0 + i(u(h*-1640531527)>>20)&4092
			j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			f = 1
			*I(p.Add(a, u(e))) = j + f
			g = d + -1
			if g != 0 {
				c = c + f
				d = g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4096, 4))) = b
	return
}
func Fn66018(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, h, g, r, j, b, s, t, w, k, c, x, y, z, l, d i
	var A, C, D, n, e, E, F, G, o, f, H, J, K i
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if q&1 == 0 {
	} else {
		h = l0 + 4
		g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		if g&1 == 0 {
			j = g
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(g&-2)), 0, 4)))
			j = r
		}
		if j != 0 {
		} else {
			b = g & -2
			if b == 0 {
			} else {
				s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
				if -1 < s {
				} else {
					t = *I(p.Add(a, v(u(b))+4))
					w = *I(p.Add(a, v(u(b))+12))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				Fn9018(m, b, 16)
				a = m.M
			}
			*I(p.Add(a, u(h))) = 0
		}
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4)))
	if k == 2 {
	} else {
		c = k ^ 2
		if c&3 != 0 {
		} else {
			x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < x {
			} else {
				y = *I(p.Add(a, u(c)))
				z = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, y, z&2147483647)
				a = m.M
			}
			Fn9018(m, c, 12)
			a = m.M
		}
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4)))
	if l == 2 {
	} else {
		d = l ^ 2
		if d&3 != 0 {
		} else {
			A = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
			if -1 < A {
			} else {
				C = *I(p.Add(a, u(d)))
				D = *I(p.Add(a, v(u(d))+8))
				Fn9018(m, C, D&2147483647)
				a = m.M
			}
			Fn9018(m, d, 12)
			a = m.M
		}
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4)))
	if n == 2 {
	} else {
		e = n ^ 2
		if e&3 != 0 {
		} else {
			E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
			if -1 < E {
			} else {
				F = *I(p.Add(a, u(e)))
				G = *I(p.Add(a, v(u(e))+8))
				Fn9018(m, F, G&2147483647)
				a = m.M
			}
			Fn9018(m, e, 12)
			a = m.M
		}
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4)))
	if o == 2 {
	} else {
		f = o ^ 2
		if f&3 != 0 {
		} else {
			H = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
			if -1 < H {
			} else {
				J = *I(p.Add(a, u(f)))
				K = *I(p.Add(a, v(u(f))+8))
				Fn9018(m, J, K&2147483647)
				a = m.M
			}
			Fn9018(m, f, 12)
			a = m.M
		}
	}
	return l0
}
func Fn66044(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, h, g, r, j, b, s, t, w, k, c, x, y, z, l, d i
	var A, C, D, n, e, E, F, G, o, f, H, J, K i
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if q&1 == 0 {
	} else {
		h = l0 + 4
		g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		if g&1 == 0 {
			j = g
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(g&-2)), 0, 4)))
			j = r
		}
		if j != 0 {
		} else {
			b = g & -2
			if b == 0 {
			} else {
				s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
				if -1 < s {
				} else {
					t = *I(p.Add(a, v(u(b))+4))
					w = *I(p.Add(a, v(u(b))+12))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
				Fn9018(m, b, 16)
				a = m.M
			}
			*I(p.Add(a, u(h))) = 0
		}
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4)))
	if k == 2 {
	} else {
		c = k ^ 2
		if c&3 != 0 {
		} else {
			x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < x {
			} else {
				y = *I(p.Add(a, u(c)))
				z = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, y, z&2147483647)
				a = m.M
			}
			Fn9018(m, c, 12)
			a = m.M
		}
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4)))
	if l == 2 {
	} else {
		d = l ^ 2
		if d&3 != 0 {
		} else {
			A = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
			if -1 < A {
			} else {
				C = *I(p.Add(a, u(d)))
				D = *I(p.Add(a, v(u(d))+8))
				Fn9018(m, C, D&2147483647)
				a = m.M
			}
			Fn9018(m, d, 12)
			a = m.M
		}
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4)))
	if n == 2 {
	} else {
		e = n ^ 2
		if e&3 != 0 {
		} else {
			E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
			if -1 < E {
			} else {
				F = *I(p.Add(a, u(e)))
				G = *I(p.Add(a, v(u(e))+8))
				Fn9018(m, F, G&2147483647)
				a = m.M
			}
			Fn9018(m, e, 12)
			a = m.M
		}
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4)))
	if o == 2 {
	} else {
		f = o ^ 2
		if f&3 != 0 {
		} else {
			H = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
			if -1 < H {
			} else {
				J = *I(p.Add(a, u(f)))
				K = *I(p.Add(a, v(u(f))+8))
				Fn9018(m, J, K&2147483647)
				a = m.M
			}
			Fn9018(m, f, 12)
			a = m.M
		}
	}
	return l0
}
func Fn66310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, j, k, l, e, n, c, f, g, h i
	_ = k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, v(u(l0))+8))
	if d != j {
		c = b
		f = d
		goto b
	}
a:
	k = Fn66307(m, l0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = e
	f = n
b:
	g = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f + g
	h = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = h + g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+h<<2+4)), 0, 4))) = l1
	return l1
c:
	return 0
}
func Fn66349(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var d, e, g j
	var c, h, f, k, l i
	if l1 == 0 {
	} else {
		d = l0
		c = 0
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
			if l1+-1 == c {
				e = 0
			} else {
				e = 128
			}
			g = e | d&127
			*B(p.Add(a, base.MemoryEA(m, v(u(h+c)), 0, 1))) = b(g)
			f = c + 1
			if l1 != f {
				d = j(v(d) >> 7)
				c = f
				continue
			}
			break
			break
		}
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = k + l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l2))+4)) = l - l1
	return
}
func Fn66483(m *base.Module) {
	a := m.M
	var b, e, f, g, c, h, d, j, l i
	b = 0
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(23992784), 4))), base.Ui32(b), base.Ui32(i(1707250555))))
	if e == b {
		goto a
	}
	f = Fn66507(m, 23992784, 3, 14735904, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
a:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 23992760, 8))) = 4294967296
	*I(p.Add(a, k[45])) = c
	h = Fn9262(m)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, 0, 23992772, 8))) = 137438953488
	*I(p.Add(a, k[46])) = h
	*I(p.Add(a, k[47])) = 23992616
	*I(p.Add(a, k[48])) = -1307387834
	*I(p.Add(a, base.MemoryEA(m, 0, 23992780, 4))) = c
	*I(p.Add(a, k[49])) = c
	base.MemoryFill(m, i(23992636), i(0), i(124))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 23992932, 8))) = 0
	*I(p.Add(a, k[50])) = d
	j = Fn9262(m)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, 0, 23992944, 8))) = 137438953488
	*I(p.Add(a, k[51])) = j
	*I(p.Add(a, k[52])) = 23992788
	*I(p.Add(a, k[53])) = -1307387726
	*I(p.Add(a, base.MemoryEA(m, 0, 23992952, 4))) = d
	*I(p.Add(a, k[54])) = d
	base.MemoryFill(m, i(23992808), i(0), i(124))
	l = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992784), 4))), base.Ui32(i(221))))
	if l == 94570706 {
	}
c:
	return
b:
	return
}
