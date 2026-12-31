package p300

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p299"
	"sync/atomic"
	p "unsafe"
)

func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b&-16777216 != 50331648 {
		d = 0
		goto a
	}
	c = 2
	e = Fn3788(m, l1, base.I64_extend_i32_u(b&65535), c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		d = c
		goto a
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	return 1
b:
	return 0
}
func Fn222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 860, 4)))
	if u(c+9) <= u(l0) {
		a = 0
		goto a
	}
	if u(l0) < 9 {
		goto b
	}
	d = *I(p.Add(b, v(u(l1))+220))
	return d + l0<<3 + -72
a:
	return a
b:
	a = l0<<3 + 9361680
	goto a
}
func Fn275(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn4796(m, b, 63)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn4942(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn5659(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = -1
		*J(p.Add(a, v(u(l0))+12)) = 0
		return
	}
a:
	return
}
func Fn433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	if l1 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 531860, 387, 30254)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 20, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	g = Fn430(m, f, l1, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, c, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 1))))
	if f&2 != 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
		if g != 0 {
			if l2 != 0 {
				b = 716
			} else {
				b = 712
			}
			if l2 != 0 {
				c = 724
			} else {
				c = 720
			}
			h = Fn546(m, l1, l0+b, l0+c)
			a = m.M
			j = m.ExcPending
			if j != 0 {
				return 0
			}
			return h
		}
		return 0
	}
	return 1
}
func Fn661(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if b&2 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1000, 4)))
	Fn3737(m, c, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	Fn3734(m, f, 525115, 284)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2444, 8))) = 0
		*I(p.Add(a, v(u(l0))+992)) = 0
		return
	}
b:
	return
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 523925, 1582, 328730)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 50, 278, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4))) = 2
	return 1
a:
	return 0
}
func Fn894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 522379, 3018, 393695)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 50, 159, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn908(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn1076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, h, r, s, d, e, f, j, k, l, n, o, c, t, w i
	var g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = b - q
	if h != 0 {
		g = h
		goto a
	}
	if b == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = 0
	if b == d {
		c = d
		goto b
	}
	e = r
	f = s
	j = b
d:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if k != l {
		goto e
	}
	n = 1
	o = j + -1
	if o != 0 {
		e = e + n
		f = f + n
		j = o
		goto d
	}
	c = d
b:
	if c != 0 {
		g = c
		goto a
	}
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = t - w
a:
	return g
e:
	c = k - l
	goto b
}
func Fn1134(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	e = Fn1135(m, a+12, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *I(p.Add(b, v(u(a))+12))
	m.G0 = a + 16
	if e != 0 {
		c = g
	} else {
		c = 0
	}
	return c
}
func Fn1283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, e i
	_ = d
	if l0 != 0 {
		a = l0
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4)))
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
		*I(p.Add(b, v(u(a))+44)) = l1
		if l1 == 0 {
		} else {
			*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 48, 4))) = a
		}
		d = Fn1277(m, l0, 6, 0, a)
		b = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return l0
	}
	return l1
}
func Fn1293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, j, k, a, l, e, f, g, h i
	c = 2147483647
	if u(l2) < u(c) {
		d = l2
	} else {
		d = c
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 12, 4)))
	a = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, l1, d)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	e = 0
	if e < a {
		f = a
	} else {
		f = e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	g = 1
	if a < g {
		h = a
	} else {
		h = g
	}
	return h
}
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, j, k, a, l, e, f, g, h i
	c = 2147483647
	if u(l2) < u(c) {
		d = l2
	} else {
		d = c
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 20, 4)))
	a = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, l1, d)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	e = 0
	if e < a {
		f = a
	} else {
		f = e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	g = 1
	if a < g {
		h = a
	} else {
		h = g
	}
	return h
}
func Fn1363(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b&2 != 0 {
		c = b
		goto c
	}
	Fn1361(m, l0, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+16))
	c = e
c:
	if c&1 == 0 {
		goto a
	}
	Fn3734(m, l0, 531298, 231)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn1373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b < e {
		goto a
	}
	f = Fn1367(m, l0, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		d = b
		goto c
	}
a:
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l1
	*I(p.Add(a, v(u(l0))+4)) = base.B2i32(l1 != c)
	d = 1
c:
	return d
b:
	return 0
}
func Fn1459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, g, b, r, s, t, w, x, c, h, y, j, z, d, k, l i
	var n, e, f, A, B, o i
	Fn1421(m, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	b = Fn1423(m, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		c = g
		goto b
	}
	s = Fn1369(m, b, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = g
		goto b
	}
	w = Fn1457(m, l0, b, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
b:
	if l3 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if h == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l3))+36)) = h + -1
f:
	return c
a:
	return 0
c:
	goto f
e:
	y = *I(p.Add(a, v(u(l3))+24))
	j = y + -1
	*I(p.Add(a, v(u(l3))+24)) = j
	z = *I(p.Add(a, v(u(l3))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z+j<<2)), 0, 4)))
	k = *I(p.Add(a, v(u(l3))+32))
	if u(k) <= u(d) {
		goto d
	}
	l = *I(p.Add(a, v(u(l3))+12))
	n = d - k
	*I(p.Add(a, v(u(l3))+12)) = l + n
	e = n
	f = (l + -1) & 15
g:
	if e == 0 {
		goto d
	}
	if f != 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l3))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = B
	o = 15
i:
	e = e + 1
	f = o
	goto g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = d
	goto c
h:
	o = f + -1
	goto i
}
func Fn1463(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	if l0 == 0 {
		goto b
	}
	Fn1360(m, l0+4)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn1360(m, l0+24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn1360(m, l0+44)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	if e&1 == 0 {
		goto b
	}
	Fn3734(m, l0, 522330, 257)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn1535(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h i
	_ = g
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn1529(m, a+4, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, a+4)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	if l1 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn1360(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+68)) = l1
b:
	if l2 == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn1360(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+72)) = l2
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	b = 1
	*I(p.Add(a, v(u(l0))+112)) = g + b
	return b
a:
	return 0
}
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, c, f, g, d i
	switch l0 {
	case 0:
		goto b
	default:
		d = 1
	case 2:
		goto c
	}
d:
	return d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn1783(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = 0
	d = 2
	goto d
b:
	b = Fn1785(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	if b != 0 {
		goto e
	}
	c = 0
f:
	return c
a:
	return 0
e:
	c = 2
	goto f
}
func Fn1796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	if l1 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Fn1363(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+64)) = l1
b:
	if l2 == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn1363(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+68)) = l2
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	b = 1
	*I(p.Add(a, v(u(l0))+108)) = g + b
	return b
a:
	return 0
}
func Fn1854(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if d != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 527305, 430, 320669)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 125, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = Fn1995(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn1889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 532309, 1082, 119869)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 16, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = Fn1886(m, f, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn1906(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b i
	switch l0 + -2 {
	case 0:
		goto b
	default:
		b = 0
	case 2:
		a = 9400592
		goto a
	case 4:
		goto c
	}
d:
	return b
a:
	c = *I(p.Add(d, base.MemoryEA(m, v(u(a)), 4, 4)))
	b = c
	goto d
c:
	a = 9400608
	goto a
b:
	a = 9400600
	goto a
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = Fn1946(m, l1, l2, d, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 526315, 929, 42675)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 165, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn2195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, f, e i
	c = 0
	a = c
	for {
		if a == 40 {
			break
		}
		d = l0 + a
		f = *I(p.Add(b, base.MemoryEA(m, v(u(l1+a)), 0, 4)))
		e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
		*I(p.Add(b, u(d))) = (f^e)&(c-l2) ^ e
		a = a + 4
		continue
		break
	}
	return
}
func Fn2201(m *base.Module, l0 int32) int64 {
	a := m.M
	var U, b, c, s, f, t, w, g, x, y, h, z, A, d, C, e i
	var D i
	var V, W, X, Y, E, Z, aa, ab, F, ac, ad, G, ae, af, ag, ah j
	var H, ai, aj, ak, I, l, K, al, n, L, N, O, P, Q, o, R j
	var am, q, an, r, S, T, ao j
	U = m.G0
	b = U - 64
	m.G0 = b
	c = 0
	for {
		if c == 64 {
			break
		}
		s = l0 + c
		V = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
		W = *J(p.Add(a, u(s)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = V + W
		c = c + 8
		continue
		break
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	E = j(v(Y) >> 56)
	*J(p.Add(a, v(u(b))+32)) = X + E
	f = 0
	for {
		if f == -56 {
			break
		}
		t = b + f
		w = t + 56
		Z = j(*B(p.Add(a, base.MemoryEA(m, v(u(t+55)), 0, 1))))
		aa = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
		*J(p.Add(a, u(w))) = Z + aa&72057594037927935
		f = f + -8
		continue
		break
	}
	ab = *J(p.Add(a, u(b)))
	F = ab&72057594037927935 + E
	*J(p.Add(a, u(b))) = F
	ac = *J(p.Add(a, v(u(b))+32))
	ad = *J(p.Add(a, v(u(b))+56))
	G = j(v(ad) >> 56)
	*J(p.Add(a, v(u(b))+32)) = ac + G
	g = 0
	for {
		if g == -56 {
			break
		}
		x = b + g
		y = x + 56
		ae = j(*B(p.Add(a, base.MemoryEA(m, v(u(x+55)), 0, 1))))
		af = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
		*J(p.Add(a, u(y))) = ae + af&72057594037927935
		g = g + -8
		continue
		break
	}
	*J(p.Add(a, u(b))) = F&72057594037927935 + G
	ag = *J(p.Add(a, v(u(b))+32))
	ah = *J(p.Add(a, v(u(b))+56))
	H = j(v(ah) >> 56)
	*J(p.Add(a, v(u(b))+32)) = ag + H
	h = 0
	for {
		if h == -56 {
			break
		}
		z = b + h
		A = z + 56
		ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(z+55)), 0, 1))))
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
		*J(p.Add(a, u(A))) = ai + aj&72057594037927935
		h = h + -8
		continue
		break
	}
	ak = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = ak&72057594037927935 + H
	I = 0
	l = I
	d = 0
	K = I
	for {
		if d == 64 {
			break
		}
		C = b + d
		al = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		n = l + al
		L = *J(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 8)))
		N = n - L
		*J(p.Add(a, u(C))) = N & 72057594037927935
		O = 56
		P = K + base.I64_extend_i32_u(base.B2i32(v(n) < v(l))) - base.I64_extend_i32_u(base.B2i32(v(n) < v(L)))
		l = j(v(N)>>(uint(O)%64)) | P<<8
		d = d + 8
		K = P >> (uint(O) % 64)
		continue
		break
	}
	Q = 0
	e = 0
	o = Q
	R = Q
	for {
		if e == 64 {
			break
		}
		D = b + e
		am = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
		q = o + am
		an = *J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[0]))), 0, 8)))
		r = q + an&l
		*J(p.Add(a, u(D))) = r & 72057594037927935
		S = 56
		T = R + base.I64_extend_i32_u(base.B2i32(v(q) < v(o))) + base.I64_extend_i32_u(base.B2i32(v(r) < v(q)))
		e = e + 8
		o = j(v(r)>>(uint(S)%64)) | T<<8
		R = j(v(T) >> (uint(S) % 64))
		continue
		break
	}
	ao = *J(p.Add(a, u(b)))
	m.G0 = b + 64
	return 0 - ao&1
}
func Fn2576(m *base.Module) int32 {
	a := m.M
	var d, b, h, j, e, f, g, k, c i
	d = 0
	b = Fn2550(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b == 0 {
		c = d
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 580, 4)))
		e = *I(p.Add(a, v(u(b))+576))
		if j == e {
			c = d
		} else {
			f = 1
			g = b + e<<2 + 64
			k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			*I(p.Add(a, u(g))) = k + f
			c = f
		}
	}
	return c
}
func Fn2605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b&1024 != 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3351(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
c:
	Fn2601(m, l0, 0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	Fn3737(m, l0, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn2706(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d, e, f i
	a = -128
b:
	c = a + 8
	if c != 0 {
		goto c
	}
	return 0
a:
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[1]))), 0, 4)))
	return f
c:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[2]))), 0, 4)))
	e = Fn9471(m, d, l0)
	b = m.M
	if e != 0 {
		a = c
		goto b
	}
	goto a
	goto a
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, c, d, e, f, g, b i
	a = Fn1145(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		b = 0
		goto b
	}
	d = Fn1864(m, a, l1, l2)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	Fn1146(m, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	return b
a:
	return 0
c:
	Fn1095(m, l0, 4, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 1
	goto b
}
func Fn2907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, d i
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if e != 0 {
		goto b
	}
	return -1
a:
	return d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if c != 0 {
		goto c
	}
	Fn2908(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	return 0
c:
	g = m.T0[c].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = g
		goto a
	}
d:
	return 0
}
func Fn2912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, d i
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if e != 0 {
		goto b
	}
	return -1
a:
	return d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if c != 0 {
		goto c
	}
	Fn2908(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	return 0
c:
	g = m.T0[c].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = g
		goto a
	}
d:
	return 0
}
func Fn2927(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	f = *I(p.Add(a, u(l0)))
	Fn2939(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, l0, 531533, 52)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, c, d, e, f, g, h, b i
	a = Fn2987(m, l1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	d = Fn3002(m, l1, a, l2, l3)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn2956(m, l0, l1, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		b = a
		goto c
	}
b:
	Fn2988(m, l1, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
c:
	return b
a:
	return 0
}
func Fn3067(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	f = *I(p.Add(a, u(l0)))
	Fn3085(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, l0, 531621, 47)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn3242(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 116 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 531237, 885, 77599)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 129, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn3240(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn3257(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d, e, f, g i
	a = -104
a:
	c = a + 8
	if c == 0 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[3]))), 0, 4)))
	if l0 != d {
		a = c
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[4]))), 0, 4)))
	return e
b:
	f = Fn4140(m, l0)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
	return 0
}
func Fn3288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 2 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 525369, 259, 295868)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 151, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return -1
b:
	g = Fn3286(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn3289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 4 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 525369, 268, 295785)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 151, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return -1
b:
	g = Fn3286(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn3312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l i
	var n, o j
	b = Fn1365(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = 4 | d&1 | e&-4 | 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, v(u(l1))+8))
	h = Fn1665(m, l3, f, b, g, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn1360(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return base.B2i32(h != 0)
	}
a:
	return 0
}
func Fn3400(m *base.Module, l0 int32) int32 {
	f := m.M
	var b, a, c, e, d i
	b = 0
	a = b
a:
	c = a + 28
	if c == 420 {
		d = b
		goto b
	}
	e = *I(p.Add(f, base.MemoryEA(m, v(u(a+i(k[5]))), 0, 4)))
	if e != l0 {
		a = c
		goto a
	}
	d = a + 9499808
b:
	return d
}
func Fn3448(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	if l0 == 0 {
		goto b
	}
	Fn3442(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn2608(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn2608(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	Fn2608(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 530976, 196)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn3493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, e, f, g, h, d i
	c = 0
	a = Fn3490(m, c, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		d = c
		goto b
	}
	f = Fn3908(m, a, l0, l1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	Fn3491(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	return d
a:
	return 0
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 160, 4))) = 1
	d = a
	goto b
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, T, U, w, V, W, x, k, X, Y, Z, l, y, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, z, am, n, o, A, B, an i
	var ao, C, f, ap, a2, a3, a4, D, aq, ar, as, d, a5, E, at, au i
	var b, F, a6, a7, a8, av, aw, a9, ax, G, ay, az, H, aA, aB, J i
	var q, aC, aD, aE, r, K, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, L, aQ, s, t, N, O, aR, aS, P, g, aT, ba, bb, bc, Q i
	var aU, aV, aW, e, bd, R, aX, aY, c, S, be, bf, bg, aZ, a0, bh i
	var a1 i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 384, 4))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = 4
	V = *I(p.Add(a, u(l1)))
	W = (i(u(U)>>(uint(w)%32)) ^ V) & 252645135
	x = W<<(uint(w)%32) ^ U
	k = 18
	X = -859045888
	Y = (x<<(uint(k)%32) ^ x) & X
	Z = i(u(Y)>>(uint(k)%32)) | Y ^ x
	l = 1
	y = W ^ V
	aa = (y<<(uint(k)%32) ^ y) & X
	ab = i(u(aa)>>(uint(k)%32)) | aa ^ y
	ac = 1431655765
	ad = (i(u(Z)>>(uint(l)%32)) ^ ab) & ac
	ae = ad ^ ab
	af = 8
	ag = ad<<(uint(l)%32) ^ Z
	ah = (i(u(ae)>>(uint(af)%32)) ^ ag) & 16711935
	ai = ah ^ ag
	aj = ah<<(uint(af)%32) ^ ae
	ak = (i(u(ai)>>(uint(l)%32)) ^ aj) & ac
	al = ak ^ aj
	z = ak<<(uint(l)%32) ^ ai
	am = 16
	n = h
	o = T
	A = al
	B = i(u(al)>>(uint(w)%32))&251658240 | z&65280 | z<<(uint(am)%32)&16711680 | i(u(z)>>(uint(am)%32))&255
	for {
		if o == 16 {
			break
		}
		an = 1
		ao = an << (uint(o) % 32) & 33027
		if ao != 0 {
			C = an
		} else {
			C = 2
		}
		f = i(u(B) >> (uint(C) % 32))
		ap = 2
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(f)>>7)&3|i(u(f)>>8)&60)<<(uint(ap)%32))), 9508208, 4)))
		a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f&63<<(uint(ap)%32))), 9507952, 4)))
		a4 = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>13)&252)), 9508464, 4)))
		if ao != 0 {
			D = 27
		} else {
			D = 26
		}
		aq = i(j(f) | j(B<<(uint(D)%32)))
		ar = 22
		as = 48
		d = 2
		a5 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(f)>>21)&15|i(u(aq)>>(uint(ar)%32))&as)<<(uint(d)%32))), 9508720, 4)))
		E = a2 | a3 | a4 | a5
		at = 16
		au = 268435455
		b = i(u(A&au) >> (uint(C) % 32))
		F = 6
		a6 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>(uint(F)%32))&3|i(u(b)>>7)&60)<<(uint(d)%32))), 9507184, 4)))
		a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b&63<<(uint(d)%32))), 9506928, 4)))
		a8 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>13)&15|i(u(b)>>14)&as)<<(uint(d)%32))), 9507440, 4)))
		av = 1
		aw = i(j(b) | j(A<<(uint(D)%32)))
		a9 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>20)&av|i(u(b)>>21)&F|i(u(aw)>>(uint(ar)%32))&56)<<(uint(d)%32))), 9507696, 4)))
		ax = a6 | a7 | a8 | a9
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = base.I32_rotl(E<<(uint(at)%32), d) | ax&65535<<(uint(d)%32)
		*I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4))) = (E&67043328|i(u(ax)>>(uint(at)%32)))<<(uint(F)%32) | i(u(E)>>26)
		n = n + 8
		o = o + av
		A = aw
		B = aq & au
		continue
		break
	}
	G = 8
	ay = l1 + G
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	H = 4
	aA = *I(p.Add(a, u(ay)))
	aB = (i(u(az)>>(uint(H)%32)) ^ aA) & 252645135
	J = aB<<(uint(H)%32) ^ az
	q = 18
	aC = -859045888
	aD = (J<<(uint(q)%32) ^ J) & aC
	aE = i(u(aD)>>(uint(q)%32)) | aD ^ J
	r = 1
	K = aB ^ aA
	aF = (K<<(uint(q)%32) ^ K) & aC
	aG = i(u(aF)>>(uint(q)%32)) | aF ^ K
	aH = 1431655765
	aI = (i(u(aE)>>(uint(r)%32)) ^ aG) & aH
	aJ = aI ^ aG
	aK = aI<<(uint(r)%32) ^ aE
	aL = (i(u(aJ)>>(uint(G)%32)) ^ aK) & 16711935
	aM = aL ^ aK
	aN = aL<<(uint(G)%32) ^ aJ
	aO = (i(u(aM)>>(uint(r)%32)) ^ aN) & aH
	aP = aO ^ aN
	L = aO<<(uint(r)%32) ^ aM
	aQ = 16
	s = h + 128
	t = 0
	N = aP
	O = i(u(aP)>>(uint(H)%32))&251658240 | L&65280 | L<<(uint(aQ)%32)&16711680 | i(u(L)>>(uint(aQ)%32))&255
	for {
		if t == 16 {
			break
		}
		aR = 1
		aS = aR << (uint(t) % 32) & 33027
		if aS != 0 {
			P = aR
		} else {
			P = 2
		}
		g = i(u(O) >> (uint(P) % 32))
		aT = 2
		ba = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(g)>>7)&3|i(u(g)>>8)&60)<<(uint(aT)%32))), 9508208, 4)))
		bb = *I(p.Add(a, base.MemoryEA(m, v(u(g&63<<(uint(aT)%32))), 9507952, 4)))
		bc = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(g)>>13)&252)), 9508464, 4)))
		if aS != 0 {
			Q = 27
		} else {
			Q = 26
		}
		aU = i(j(g) | j(O<<(uint(Q)%32)))
		aV = 22
		aW = 48
		e = 2
		bd = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(g)>>21)&15|i(u(aU)>>(uint(aV)%32))&aW)<<(uint(e)%32))), 9508720, 4)))
		R = ba | bb | bc | bd
		aX = 16
		aY = 268435455
		c = i(u(N&aY) >> (uint(P) % 32))
		S = 6
		be = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(c)>>(uint(S)%32))&3|i(u(c)>>7)&60)<<(uint(e)%32))), 9507184, 4)))
		bf = *I(p.Add(a, base.MemoryEA(m, v(u(c&63<<(uint(e)%32))), 9506928, 4)))
		bg = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(c)>>13)&15|i(u(c)>>14)&aW)<<(uint(e)%32))), 9507440, 4)))
		aZ = 1
		a0 = i(j(c) | j(N<<(uint(Q)%32)))
		bh = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(c)>>20)&aZ|i(u(c)>>21)&S|i(u(a0)>>(uint(aV)%32))&56)<<(uint(e)%32))), 9507696, 4)))
		a1 = be | bf | bg | bh
		*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = base.I32_rotl(R<<(uint(aX)%32), e) | a1&65535<<(uint(e)%32)
		*I(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 4))) = (R&67043328|i(u(a1)>>(uint(aX)%32)))<<(uint(S)%32) | i(u(R)>>26)
		s = s + 8
		t = t + aZ
		N = a0
		O = aU & aY
		continue
		break
	}
	base.MemoryCopy(m, h+256, h, i(128))
	return 1
}
func Fn3729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, 0, 14759152, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	}
	if l1 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, 0, 14759156, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	}
	if l2 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, 0, 14759160, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	}
	return
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, c, d, b i
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if 2147483646 < u(l1) {
		b = a
		goto a
	}
	c = Fn3730(m, l1, l2, l3)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		b = a
		goto a
	}
	if l1 == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l0, l1)
c:
	b = c
a:
	return b
b:
	return 0
}
func Fn3780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, d i
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l2
	e = 0
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+4)) = l1
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	g = f | 1
	*B(p.Add(a, v(u(l0))+24)) = b(g)
	h = Fn3779(m, l0, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = h
a:
	return d
b:
	return 0
}
func Fn3786(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, f, g, h, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c != 0 {
		goto a
	}
	e = 0
b:
	return e
a:
	a = c
c:
	if a == 0 {
		return 1
	}
	d = 0
	f = Fn3776(m, l0, a, d)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if f == 0 {
		e = d
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	a = h
	goto c
d:
	return 0
}
func Fn3916(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 8, 528539, 32)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn4025(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = c
	if c == 0 {
		goto c
	}
	return a
b:
	return 0
a:
	return 0
c:
	Fn3734(m, a, 528539, 39)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3933(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, k, l, n, d i
	_ = n
	e = 0
	c = Fn3934(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c == 0 {
		d = e
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		h = Fn9564(m, g)
		a = m.M
		if base.B2i32(h == 0) == 0 {
			d = e
		} else {
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
			k = j & 254
			*B(p.Add(a, v(u(c))+36)) = b(k)
			l = *I(p.Add(a, v(u(c))+16))
			n = Fn9562(m, l)
			a = m.M
			d = 1
		}
	}
	return d
}
func Fn3943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3734(m, c, 529502, 794)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
	if l1 != 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	b = Fn3747(m, l1, 529502, 798)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = b
	return base.B2i32(b != 0)
}
func Fn4025(m *base.Module) int32 {
	a := m.M
	var b, n, o, c, e, f, g, h, k, l i
	var d, q, r, s, t j
	b = Fn3731(m, 32, 530620, 626)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if b != 0 {
		o = m.G0
		c = o - 32
		e = 8
		f = c + e
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = d
		g = 16
		h = c + g
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
		k = 24
		l = c + k
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
		q = *J(p.Add(a, u(c)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = q
		r = *J(p.Add(a, u(f)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = r
		s = *J(p.Add(a, u(h)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = s
		t = *J(p.Add(a, u(l)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = t
		return b
	}
	return 0
}
func Fn4275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c, d, f, g, e i
	a = 0
	if a < l2 {
		goto a
	}
	b = a
b:
	c = b + 1
c:
	d = c + -1
	if d == 0 {
		e = 1
		goto d
	}
	f = m.T0[l0].(func(*base.Module, i, i, i) i)(m, l1, 1555618, 1)
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	if f != 0 {
		c = d
		goto c
	}
	e = 0
d:
	return e
a:
	b = l2
	goto b
e:
	return 0
}
func Fn4336(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, l, n, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d == 0 {
		c = b
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+16))
	f = Fn4149(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 22 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+16))
	j = Fn4149(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 24 {
		c = b
		goto a
	}
c:
	l = *I(p.Add(a, v(u(l0))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	c = n
a:
	return c
b:
	return 0
}
func Fn4358(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	if l0 == 0 {
		goto a
	}
	Fn4357(m, l0, 0, 1278, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return
b:
	return
}
func Fn4462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j, k i
	b = Fn4488(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4)))
	if base.B2i32(f != 0) == 0 {
		goto b
	}
	c = 0
	g = Fn4459(m, b, l1, l2, l3, l4, c, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	j = Fn4461(m, b, l1, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn4494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, e, 531579, 973)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
	return 1
b:
	b = Fn3747(m, l1, 531579, 969)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		c = b
		goto c
	}
	return 0
a:
	return 0
}
func Fn4497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g i
	b = Fn4476(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		if c == 0 {
		} else {
			e = *I(p.Add(a, v(u(b))+12))
			if e != 0 {
			} else {
				f = Fn3957(m, l1)
				a = m.M
				g = Fn9471(m, c, f)
				a = m.M
				if g != 0 {
				} else {
					*I(p.Add(a, v(u(b))+12)) = l1
				}
			}
		}
		return 1
	}
	return 0
}
func Fn4633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, f, d i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 912 {
		goto a
	}
	if c != 6 {
		d = -1
		goto b
	}
a:
	e = Fn3368(m, l0, -1, l1, l2, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	d = e
b:
	return d
c:
	return 0
}
func Fn4722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if b == 0 {
		goto a
	}
	e = m.T0[b].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return e
a:
	c = 0
	g = Fn4721(m, l0, l1, l2, c, c, l3, l4, l5)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
b:
	return 0
}
func Fn4800(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f i
	if l0 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	if c < 2 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+4))
	Fn9451(m, e, c, 4, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+8)) = 1
a:
	return
c:
	return
}
func Fn4817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 1 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 531554, 644, 263970)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 44, 524550, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
	return 1
a:
	return 0
}
func Fn4893(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	if l0 == 0 {
		goto b
	}
	Fn3576(m, 14, l0, l0+36)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, c, 531401, 637)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	Fn3734(m, l0, 531401, 639)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn4954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a, d, e, f, g, h, j, c i
	b = 0
	a = Fn1537(m, b)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		c = b
		goto b
	}
	Fn1529(m, a, l0)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn4950(m, a, l1, l2, l3)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn1529(m, a, 0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn1538(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = f
b:
	return c
a:
	return 0
}
func Fn5021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d i
	if l0 == 0 {
		return 1
	}
	b = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != b {
		d = b
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn5604(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = Fn5020(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	d = base.B2i32(c != 0)
b:
	return d
a:
	return 0
}
func Fn5172(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, d, e, b, j, k, f, l, g i
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = base.B2i32(h == c)
	e = *I(p.Add(a, v(u(l0))+4))
	if e == c {
		g = d
		goto b
	}
	b = Fn1027(m, e, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if k == 0 {
		f = d
		goto d
	}
c:
	f = 0
d:
	Fn1363(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = f
b:
	return g
a:
	return 0
}
func Fn5333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, e, h, c, d, j, k, l, b i
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 521995, 442, 389877)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 11, 786690, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = 0
	if c == d {
		b = d
		goto b
	}
	if l1 < 0 {
		b = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j <= l1 {
		b = 0
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+l1<<2)), 0, 4)))
	b = l
b:
	return b
a:
	return 0
}
func Fn5360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, c, d, e, f, b i
	a = 0
	if l1|l2 == a {
		b = a
		goto a
	}
	if l1 == 0 {
		goto c
	}
	c = Fn5357(m, l0, l1, l3, l4)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		b = a
		goto a
	}
c:
	if l2 == 0 {
		goto d
	}
	e = Fn5358(m, l0, l2)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = a
		goto a
	}
d:
	b = 1
a:
	return b
b:
	return 0
}
func Fn5463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, d, j, e, f, k, l, n, c i
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn4789(m, h, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = 0
	if e == f {
		c = f
	} else {
		if d < 0 {
			c = f
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if k <= d {
				c = 0
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l+d<<2)), 0, 4)))
				c = n
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = Fn2606(m, l5, l4, l6, l7)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		return -1
	}
	d = Fn5560(m, l0, l1, l2, l3, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn3351(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2608(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return d
	}
a:
	return 0
}
func Fn5652(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e != 0 {
		goto b
	}
	c = Fn1198(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = c
	if c == 0 {
		return 0
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if g == 0 {
		goto c
	}
	return 1
a:
	return 0
c:
	d = Fn1156(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = d
	return base.B2i32(d != 0)
}
func Fn5740(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = Fn3730(m, 384, 523837, 42)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = b
b:
	return c
a:
	return 0
}
func Fn5797(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, a, e, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	a = Fn3750(m, l0, 376, 525856, 46)
	d = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if a == 0 {
		c = b
		goto a
	}
	*I(p.Add(d, base.MemoryEA(m, v(u(a)), 100, 4))) = a + 128
	c = a
a:
	return c
b:
	return 0
}
func Fn5808(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, f, g, h, d i
	a = Fn3731(m, 904, 525752, 30)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a == 0 {
		d = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4))) = -1
		*I(p.Add(c, u(a))) = 6
		*J(p.Add(c, v(u(a))+8)) = -4294967284
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 204, 4))) = 9631576
		*I(p.Add(c, v(u(a))+4)) = i(u(l1) >> 3)
		f = i(*B(p.Add(c, v(u(a))+52)))
		g = f | 2
		*B(p.Add(c, v(u(a))+52)) = b(g)
		h = Fn7853(m, l0)
		c = m.M
		*I(p.Add(c, v(u(a))+200)) = h
		d = a
	}
	return d
}
func Fn5830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c, f i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	c = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, l0, l1, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if l2 == 0 {
	} else {
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
		}
	}
	return base.B2i32(c != 0)
}
func Fn5974(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, l, c, d, n, e, o, g, h, q, j, r i
	b = -32
b:
	f = b + 8
	if f != 0 {
		goto c
	}
	return -1
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[6]))), 0, 4)))
	return r
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[7]))), 0, 4)))
	c = l0
	d = l
d:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e = Fn3556(m, n)
	a = m.M
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	g = Fn3556(m, o)
	a = m.M
	if e != g {
		j = g
		goto e
	}
	h = 1
	q = i(*B(p.Add(a, u(c))))
	if q != 0 {
		c = c + h
		d = d + h
		goto d
	}
	j = e
e:
	if e-j != 0 {
		b = f
		goto b
	}
	goto a
	goto a
}
func Fn5995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32 {
	c := m.M
	var a, f, g, h, d, j, k, l, e i
	a = Fn3731(m, 520, 525147, 31)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		if l5&512 == 0 {
		} else {
			g = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 80, 1))))
			h = g | 64
			*B(p.Add(c, v(u(a))+80)) = b(h)
		}
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = l6
		*I(p.Add(c, v(u(a))+56)) = l1
		d = 3
		*I(p.Add(c, v(u(a))+64)) = i(u(l4) >> (uint(d) % 32))
		*I(p.Add(c, v(u(a))+60)) = i(u(l2) >> (uint(d) % 32))
		*I(p.Add(c, v(u(a))+68)) = i(u(l3) >> (uint(d) % 32))
		j = i(*B(p.Add(c, v(u(a))+80)))
		k = j | i(u(base.I32_wrap_i64(l5))>>(uint(d)%32))&32 | 1
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		e = a
	}
	return e
}
func Fn5996(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = Fn3730(m, 520, 525147, 48)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = b
b:
	return c
a:
	return 0
}
func Fn6034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, T, U, t, V, W, w, h, X, Y, Z, k, x, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, y, am, l, n, z, A, an i
	var ao, B, f, ap, a2, a3, a4, C, aq, ar, as, d, a5, D, at, au i
	var b, E, a6, a7, a8, av, aw, a9, ax, F, ay, az, G, aA, aB, H i
	var o, aC, aD, aE, q, J, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, K, aQ, r, s, L, N, aR, aS, O, g, aT, ba, bb, bc, P i
	var aU, aV, aW, e, bd, Q, aX, aY, c, R, be, bf, bg, aZ, a0, bh i
	var a1 i
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4))) = S
	T = l0 + 128
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = 4
	V = *I(p.Add(a, u(l1)))
	W = (i(u(U)>>(uint(t)%32)) ^ V) & 252645135
	w = W<<(uint(t)%32) ^ U
	h = 18
	X = -859045888
	Y = (w<<(uint(h)%32) ^ w) & X
	Z = i(u(Y)>>(uint(h)%32)) | Y ^ w
	k = 1
	x = W ^ V
	aa = (x<<(uint(h)%32) ^ x) & X
	ab = i(u(aa)>>(uint(h)%32)) | aa ^ x
	ac = 1431655765
	ad = (i(u(Z)>>(uint(k)%32)) ^ ab) & ac
	ae = ad ^ ab
	af = 8
	ag = ad<<(uint(k)%32) ^ Z
	ah = (i(u(ae)>>(uint(af)%32)) ^ ag) & 16711935
	ai = ah ^ ag
	aj = ah<<(uint(af)%32) ^ ae
	ak = (i(u(ai)>>(uint(k)%32)) ^ aj) & ac
	al = ak ^ aj
	y = ak<<(uint(k)%32) ^ ai
	am = 16
	l = T
	n = S
	z = al
	A = i(u(al)>>(uint(t)%32))&251658240 | y&65280 | y<<(uint(am)%32)&16711680 | i(u(y)>>(uint(am)%32))&255
	for {
		if n == 16 {
			break
		}
		an = 1
		ao = an << (uint(n) % 32) & 33027
		if ao != 0 {
			B = an
		} else {
			B = 2
		}
		f = i(u(A) >> (uint(B) % 32))
		ap = 2
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(f)>>7)&3|i(u(f)>>8)&60)<<(uint(ap)%32))), 9508208, 4)))
		a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f&63<<(uint(ap)%32))), 9507952, 4)))
		a4 = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>13)&252)), 9508464, 4)))
		if ao != 0 {
			C = 27
		} else {
			C = 26
		}
		aq = i(j(f) | j(A<<(uint(C)%32)))
		ar = 22
		as = 48
		d = 2
		a5 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(f)>>21)&15|i(u(aq)>>(uint(ar)%32))&as)<<(uint(d)%32))), 9508720, 4)))
		D = a2 | a3 | a4 | a5
		at = 16
		au = 268435455
		b = i(u(z&au) >> (uint(B) % 32))
		E = 6
		a6 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>(uint(E)%32))&3|i(u(b)>>7)&60)<<(uint(d)%32))), 9507184, 4)))
		a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b&63<<(uint(d)%32))), 9506928, 4)))
		a8 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>13)&15|i(u(b)>>14)&as)<<(uint(d)%32))), 9507440, 4)))
		av = 1
		aw = i(j(b) | j(z<<(uint(C)%32)))
		a9 = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>20)&av|i(u(b)>>21)&E|i(u(aw)>>(uint(ar)%32))&56)<<(uint(d)%32))), 9507696, 4)))
		ax = a6 | a7 | a8 | a9
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = base.I32_rotl(D<<(uint(at)%32), d) | ax&65535<<(uint(d)%32)
		*I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4))) = (D&67043328|i(u(ax)>>(uint(at)%32)))<<(uint(E)%32) | i(u(D)>>26)
		l = l + 8
		n = n + av
		z = aw
		A = aq & au
		continue
		break
	}
	F = 8
	ay = l1 + F
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	G = 4
	aA = *I(p.Add(a, u(ay)))
	aB = (i(u(az)>>(uint(G)%32)) ^ aA) & 252645135
	H = aB<<(uint(G)%32) ^ az
	o = 18
	aC = -859045888
	aD = (H<<(uint(o)%32) ^ H) & aC
	aE = i(u(aD)>>(uint(o)%32)) | aD ^ H
	q = 1
	J = aB ^ aA
	aF = (J<<(uint(o)%32) ^ J) & aC
	aG = i(u(aF)>>(uint(o)%32)) | aF ^ J
	aH = 1431655765
	aI = (i(u(aE)>>(uint(q)%32)) ^ aG) & aH
	aJ = aI ^ aG
	aK = aI<<(uint(q)%32) ^ aE
	aL = (i(u(aJ)>>(uint(F)%32)) ^ aK) & 16711935
	aM = aL ^ aK
	aN = aL<<(uint(F)%32) ^ aJ
	aO = (i(u(aM)>>(uint(q)%32)) ^ aN) & aH
	aP = aO ^ aN
	K = aO<<(uint(q)%32) ^ aM
	aQ = 16
	r = l0 + 256
	s = 0
	L = aP
	N = i(u(aP)>>(uint(G)%32))&251658240 | K&65280 | K<<(uint(aQ)%32)&16711680 | i(u(K)>>(uint(aQ)%32))&255
	for {
		if s == 16 {
			break
		}
		aR = 1
		aS = aR << (uint(s) % 32) & 33027
		if aS != 0 {
			O = aR
		} else {
			O = 2
		}
		g = i(u(N) >> (uint(O) % 32))
		aT = 2
		ba = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(g)>>7)&3|i(u(g)>>8)&60)<<(uint(aT)%32))), 9508208, 4)))
		bb = *I(p.Add(a, base.MemoryEA(m, v(u(g&63<<(uint(aT)%32))), 9507952, 4)))
		bc = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(g)>>13)&252)), 9508464, 4)))
		if aS != 0 {
			P = 27
		} else {
			P = 26
		}
		aU = i(j(g) | j(N<<(uint(P)%32)))
		aV = 22
		aW = 48
		e = 2
		bd = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(g)>>21)&15|i(u(aU)>>(uint(aV)%32))&aW)<<(uint(e)%32))), 9508720, 4)))
		Q = ba | bb | bc | bd
		aX = 16
		aY = 268435455
		c = i(u(L&aY) >> (uint(O) % 32))
		R = 6
		be = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(c)>>(uint(R)%32))&3|i(u(c)>>7)&60)<<(uint(e)%32))), 9507184, 4)))
		bf = *I(p.Add(a, base.MemoryEA(m, v(u(c&63<<(uint(e)%32))), 9506928, 4)))
		bg = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(c)>>13)&15|i(u(c)>>14)&aW)<<(uint(e)%32))), 9507440, 4)))
		aZ = 1
		a0 = i(j(c) | j(L<<(uint(P)%32)))
		bh = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(c)>>20)&aZ|i(u(c)>>21)&R|i(u(a0)>>(uint(aV)%32))&56)<<(uint(e)%32))), 9507696, 4)))
		a1 = be | bf | bg | bh
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = base.I32_rotl(Q<<(uint(aX)%32), e) | a1&65535<<(uint(e)%32)
		*I(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 4))) = (Q&67043328|i(u(a1)>>(uint(aX)%32)))<<(uint(R)%32) | i(u(Q)>>26)
		r = r + 8
		s = s + aZ
		L = a0
		N = aU & aY
		continue
		break
	}
	base.MemoryCopy(m, l0+384, T, i(128))
	return 1
}
func Fn6096(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 92, 521472, 24)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(92))
		b = a
	}
	return b
}
func Fn6103(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 188, 521654, 61)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(188))
		b = a
	}
	return b
}
func Fn6120(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 96, 521608, 63)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(96))
		b = a
	}
	return b
}
func Fn6129(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 112, 521608, 68)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(112))
		b = a
	}
	return b
}
func Fn6136(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 112, 521608, 73)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(112))
		b = a
	}
	return b
}
func Fn6143(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 112, 521608, 78)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(112))
		b = a
	}
	return b
}
func Fn6150(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 216, 521608, 83)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(216))
		b = a
	}
	return b
}
func Fn6157(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 216, 521608, 88)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(216))
		b = a
	}
	return b
}
func Fn6164(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 216, 521608, 93)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(216))
		b = a
	}
	return b
}
func Fn6171(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 216, 521608, 98)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(216))
		b = a
	}
	return b
}
func Fn6179(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 400, 521562, 577)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(400))
		b = a
	}
	return b
}
func Fn6320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 1
	*I(p.Add(b, v(u(a))+8)) = 0
	d = Fn6321(m, l0, a+12, a+8)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn6322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, d, a, e, f i
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+8)) = c
	e = Fn6321(m, l0, a+12, a+8)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 724, 236628)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 220, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn1892(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn7079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c i
	b = Fn3819(m, l1, 28007)
	a = m.M
	if b == 0 {
		goto b
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e != 5 {
		c = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = Fn1712(m, l0, f, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h == 0 {
		c = d
		goto a
	}
b:
	c = 1
a:
	return c
c:
	return 0
}
func Fn7202(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, c, d i
	a = Fn3731(m, 8, 522447, 36)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a == 0 {
		d = 0
	} else {
		f = 1
		atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(4), 4))), u(f))
		if l0 != 0 {
			g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
			c = g
		} else {
			c = 0
		}
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = c
		d = a
	}
	return d
}
func Fn7208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, e, c i
	a = Fn3731(m, 36, 522500, 72)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a == 0 {
		c = 0
	} else {
		e = 1
		atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(4), 4))), u(e))
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))) = l1
		*I(p.Add(b, u(a))) = l0
		c = a
	}
	return c
}
func Fn7236(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, c, a, f, g, h, d i
	if l0 != 0 {
		e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = e
	} else {
		c = 0
	}
	a = Fn4604(m, c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		d = 0
	} else {
		g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4)))
		*I(p.Add(b, v(u(a))+92)) = g & -61441
		h = *I(p.Add(b, v(u(a))+92))
		*I(p.Add(b, v(u(a))+92)) = h | 0
		d = a
	}
	return d
}
func Fn7376(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn2608(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn5714(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3742(m, b, 356, 527762, 460)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	Fn7345(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn7467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = Fn7525(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if l4 != b {
		c = 0
		goto c
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn1819(m, 0, l3, l4, l1, l2, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = f
c:
	return c
a:
	return 0
}
func Fn7775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, f, d, g, h, k, e i
	a = Fn3731(m, 264, 523790, 40)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = l4
		*I(p.Add(c, v(u(a))+56)) = l3
		d = 3
		*I(p.Add(c, v(u(a))+64)) = i(u(l2) >> (uint(d) % 32))
		*I(p.Add(c, v(u(a))+60)) = 8
		*I(p.Add(c, v(u(a))+68)) = i(u(l1) >> (uint(d) % 32))
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(16)))>>(uint(d)%32))&32 | 1
		*B(p.Add(c, v(u(a))+80)) = b(h)
		if l0 == 0 {
		} else {
			k = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = k
		}
		e = a
	}
	return e
}
func Fn7776(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = Fn3730(m, 264, 523790, 55)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = b
b:
	return c
a:
	return 0
}
func Fn7814(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3730(m, 92, 521517, 24)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		base.MemoryCopy(m, a, l0, i(92))
		b = a
	}
	return b
}
func Fn8036(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	_, _, _ = b, d, f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686184
	b = Fn8004(m, l0+36)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn8038(m, l0+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8010(m, l0+8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 88)
		a = m.M
		return
	}
a:
	return
}
func Fn8051(m *base.Module) int32 {
	c := m.M
	var k, b, d, l, e, f, n, o, g, a, h, j i
	k = m.G0
	b = k - 16
	m.G0 = b
	d = i(*T(p.Add(c, base.MemoryEA(m, 168, 9708336, 2))))
	if d != 0 {
		goto b
	}
	l = m.G1
	e = 28
	*I(p.Add(c, base.MemoryEA(m, v(u(l+e)), 0, 4))) = e
	a = -1
a:
	m.G0 = b + 16
	h = 0
	if h < a {
		goto c
	}
	j = h
d:
	return j
b:
	if -2 < d {
		goto e
	}
	switch d&255 + -1 {
	case 0:
		a = 200809
		goto a
	case 1:
		goto f
	default:
	case 3:
		goto g
	case 5, 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
e:
	a = d
	goto a
i:
	a = 0
	goto a
h:
	f = 1
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	n = Fn9155(m, b+12)
	c = m.M
	o = *I(p.Add(c, v(u(b))+12))
	if n != 0 {
		goto k
	}
	g = o
l:
	a = g
	goto a
j:
	a = 2147483647
	goto a
g:
	a = 65536
	goto a
f:
	a = 131072
	goto a
k:
	g = f
	goto l
c:
	j = a
	goto d
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, g, h, c, j, d, k i
	b = 8
	e = Fn8152(m, l0+b, l1, l2|b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	c = l0 + h
	if e != 0 {
		d = 0
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	d = j | 4
b:
	Fn8069(m, c, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn8155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, c, j i
	d = Fn8152(m, l0+4, l1, l2|16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	b = l0 + g
	if d != 0 {
		c = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	c = h | 4
b:
	Fn8069(m, b, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn8181(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	_, _ = e, g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = 9687676
	*I(p.Add(a, u(b))) = 9687656
	e = Fn8158(m, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn8067(m, b+108)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return b
	}
a:
	return 0
}
func Fn8184(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	_, _ = e, g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 9687832
	*I(p.Add(a, u(b))) = 9687812
	e = Fn8158(m, b+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn8067(m, b+104)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return b
	}
a:
	return 0
}
func Fn8195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	l := m.M
	var b, a, c, k, d, e, f, g, h, j i
	b = 0
	if l1 == l2 {
		j = b
	} else {
		a = l1
		c = b
		for {
			k = *I(p.Add(l, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = 4
			e = k + c<<(uint(d)%32)
			f = e & -268435456
			g = i(u(f)>>24) | f ^ e
			h = a + d
			if h != l2 {
				a = h
				c = g
				continue
			}
			break
			break
		}
		j = g
	}
	return j
}
func Fn8777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if f&192 == 64 {
		goto b
	}
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn8780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if f&192 == 64 {
		goto b
	}
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn8879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if f&192 == 64 {
		goto b
	}
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn8968(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706780
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = -1
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c+-4, i(0), 4))), base.Ui32(b)))
	if b < d+b {
	} else {
		Fn9058(m, c+-12)
		a = m.M
	}
	return l0
}
func Fn8971(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706800
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = -1
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c+-4, i(0), 4))), base.Ui32(b)))
	if b < d+b {
	} else {
		Fn9058(m, c+-12)
		a = m.M
	}
	return l0
}
func Fn9107(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, D, d, E, b, o, q, e, r, s, F, G, K, t, c, w i
	var f, x, g, y, k, z, l, A, B, C j
	n = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	*J(p.Add(a, u(d))) = base.I64_extend_i32_u(l0)
	E = m.G0
	b = E - 112
	m.G0 = b
	o = b + 104
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = f
	q = b + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = f
	*H(p.Add(a, u(o))) = h(n)
	*I(p.Add(a, u(q))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = f
	e = 28
	r = *I(p.Add(a, v(u(d))+8))
	if 999999999 < u(r) {
		c = e
	} else {
		x = *J(p.Add(a, u(d)))
		if x < 0 {
			c = e
		} else {
			s = 0
			*I(p.Add(a, v(u(b))+20)) = s
			g = 0
			Fn9610(m, b, x, g, 1000000000, g, b+20)
			a = m.M
			y = *J(p.Add(a, v(u(b))+8))
			k = g - y&1
			F = *I(p.Add(a, v(u(b))+20))
			if base.B2i32(k^y != g)|base.B2i32(F != s) != 0 {
				c = e
			} else {
				if k < 0 {
					c = e
				} else {
					z = *J(p.Add(a, u(b)))
					l = z + base.I64_extend_i32_u(r)
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = l
					A = 0
					B = base.I64_extend_i32_u(base.B2i32(v(l) < v(z))) + k
					C = A - B&1
					if C^B != A {
						c = e
					} else {
						if C < 0 {
							c = e
						} else {
							if l != 0 {
							} else {
								*J(p.Add(a, v(u(b))+88)) = 1
							}
							G = Fn9142(m, b+64, b+24, 1, b+60)
							a = m.M
							K = i(*H(p.Add(a, v(u(b))+32)))
							if (G|K)&65535 != 0 {
								t = 58
							} else {
								t = 0
							}
							c = t
						}
					}
				}
			}
		}
	}
	m.G0 = b + 112
	m.G0 = d + 16
	if c != 0 {
		w = l0
	} else {
		w = 0
	}
	return w
}
func Fn9371(m *base.Module, l0 int32) {
	var t u
	a := m.M
	var w, x, y, z, d, h, c, j, A, k, l, n, b, o, B, q i
	var C, r, e, s, D, f, g, E, F, G, H i
	_ = G
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if w < 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+72))
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if x&-1073741825 != d {
		goto d
	}
	s = 0
e:
	D = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = D & -49
	if s == 0 {
		goto a
	}
	f = l0 + 72
f:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(g), base.Ui32(E)))
	if g != F {
		goto f
	}
	if g&1073741824 == 0 {
		goto g
	}
	G = Fn9368(m, f, 1)
	a = m.M
g:
	return
a:
	return
c:
	H = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = H & -49
	goto a
d:
	h = 1
	c = l0 + 72
	j = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(j), base.Ui32(d)))
	if A == j {
		e = h
		goto b
	}
	k = 0
	l = d | 1073741824
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(l)))
	if n == k {
		e = h
		goto b
	}
	b = n
h:
	if b&1073741824 == 0 {
		goto i
	}
	q = b
j:
	Fn9503(m, c, 0, q, 1)
	a = m.M
k:
	C = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(C), base.Ui32(l)))
	if r != 0 {
		b = r
		goto h
	}
	e = 1
b:
	s = e
	goto e
i:
	o = b | 1073741824
	B = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(o)))
	if B != b {
		goto k
	}
	q = o
	goto j
}
func Fn9434(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, b, c, d i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = l1
	e = *I(p.Add(a, v(u(l0))+40))
	b = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = base.I64_extend_i32_s(e - b)
	c = *I(p.Add(a, v(u(l0))+8))
	if l1 == 0 {
		d = c
	} else {
		if base.I64_extend_i32_s(c-b) <= l1 {
			d = c
		} else {
			d = b + base.I32_wrap_i64(l1)
		}
	}
	*I(p.Add(a, v(u(l0))+100)) = d
	return
}
func Fn9487(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, l, d, e, f, g, h, j, n, o i
	if u(l0+-65) < 4294967232 {
		f = 9721584
	} else {
		c = l0
		b = 9721584
		for {
			l = Fn9478(m, b)
			a = m.M
			d = b + l + 1
			e = c + -1
			if e != 0 {
				c = e
				b = d
				continue
			}
			break
			break
		}
		f = d
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if g != 0 {
		j = g
	} else {
		h = 17643464
		*I(p.Add(a, k[8])) = h
		j = h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	o = Fn9270(m, f, n)
	a = m.M
	return o
}
func Fn9502(m *base.Module, l0 int32) {
	var g u
	a := m.M
	var h, c, j, k, l, d, e, n, f i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if -1 < h {
		goto a
	}
c:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, u(l0)))
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(c), base.Ui32(c+2147483647)))
	if c != j {
		goto c
	}
	if c == -2147483647 {
		goto a
	}
	k = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(k)
	e = 1
d:
	n = Fn9158(m, l0, d+15)
	a = m.M
	if n != 0 {
		goto b
	}
	f = e + -1
	if f == 0 {
		goto b
	}
	e = f
	goto d
a:
	return
b:
	m.G0 = d + 16
	goto a
	goto b
}
func Fn9716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d, j i
	_ = j
	b = Fn24176(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	c = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 5
	if c != 0 {
		goto b
	}
	d = 9359917
c:
	j = Fn9465(m, l2, d)
	a = m.M
	return 0
a:
	return 0
b:
	d = c
	goto c
}
func Fn9753(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = 0
	d = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17906097, 17906098))))
	if d == c {
		b = 1
		goto a
	}
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA32(m, u(e+384), 0, 4)))
	g = Fn9752(m, f, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = g
a:
	return b
b:
	return 0
}
func Fn9761(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.M
	var c, f, d, e, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		a = 1
	} else {
		f = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 1))))
		if f&6 != 0 {
			a = 0
		} else {
			d = 0
			e = Fn64572(m, c, 2, d, d)
			b = m.M
			if e == d {
				a = 1
			} else {
				*J(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 8))) = l1
				a = 0
			}
		}
	}
	return a
}
func Fn9797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, c, q, d, k, g, l, n i
	var e j
	f = Fn9798(m, 296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if f == 0 {
	} else {
		c = Fn10571(m, f, l1, l2)
		a = m.M
		q = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(q)
		d = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
		*B(p.Add(a, v(u(c))+104)) = b(d)
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		k = 1
		*I(p.Add(a, v(u(c))+80)) = k
		*I(p.Add(a, u(c))) = 9758276
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
		*I(p.Add(a, v(u(c))+284)) = -1
		*J(p.Add(a, v(u(c))+276)) = e
		*B(p.Add(a, v(u(c))+272)) = b(d)
		*I(p.Add(a, v(u(c))+268)) = d
		g = 15060140
		*I(p.Add(a, v(u(c))+264)) = g
		*J(p.Add(a, v(u(c))+256)) = e
		*B(p.Add(a, v(u(c))+252)) = b(d)
		*I(p.Add(a, v(u(c))+248)) = d
		*I(p.Add(a, v(u(c))+244)) = g
		*J(p.Add(a, v(u(c))+236)) = e
		*J(p.Add(a, v(u(c))+228)) = 12884901889
		*I(p.Add(a, v(u(c))+224)) = g
		*I(p.Add(a, v(u(c))+220)) = d
		*B(p.Add(a, v(u(c))+216)) = b(k)
		l = *I(p.Add(a, v(u(c))+116))
		*I(p.Add(a, v(u(c))+168)) = l
		*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
		*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
		*I(p.Add(a, v(u(c))+172)) = l + 4
		n = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = n
		*I(p.Add(a, v(u(c))+136)) = n
		*I(p.Add(a, u(c))) = 9757524
	}
	return f
}
func Fn9849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, c, g, h i
	var b j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	if b&8388608 == 0 {
		c = 65
	} else {
		c = 81
	}
	g = Fn27275(m, d, e, f, l2, c|i(u(base.I32_wrap_i64(b))>>19)&32|base.I32_wrap_i64(j(v(b)>>30))&4, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn9955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a, c, d, e, f i
	b = m.G0
	a = b - 1616
	m.G0 = a
	c = Fn12002(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn16390(m, l1, 20000, a)
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 1616
		return c | e
	}
a:
	return 0
}
func Fn10010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, k, l, d, n, o, q, r, f, e, s, g i
	var t j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = h + l1*56
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 152, 4)))
	d = m.T0[l].(func(*base.Module, i, i) i)(m, l2, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	if d == c {
	} else {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
		if o&1 != 0 {
		} else {
			if c == d {
			} else {
				t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
				q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = q
				r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(r)
				f = 20
				e = f
				for {
					s = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))) = s
					g = e + 4
					if g != 56 {
						e = g
						continue
					}
					break
					break
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + f
			}
		}
	}
	return
}
func Fn10153(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, e, f, c, g, h, k i
	var l, d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if b == 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e != 1 {
		d = 1
		goto b
	}
a:
	f = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	l = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = l
b:
	return d
c:
	return 0
}
func Fn10195(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 845354
	Fn52178(m, 1235, 0, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	m.G0 = a + 16
	return 1
}
func Fn10476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g, h, k, l i
	var e j
	d = Fn9693(m, 128, l1, 9685386)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if d == 0 {
	} else {
		e = 0
		c = Fn12990(m, d)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = e
		*I(p.Add(a, u(c))) = 9948728
		g = 8
		*B(p.Add(a, v(u(c))+98)) = b(g)
		*I(p.Add(a, v(u(c))+80)) = 21
		h = i(*B(p.Add(a, v(u(c))+107)))
		if h&1 != 0 {
		} else {
			*I(p.Add(a, v(u(c))+80)) = 22
		}
		k = 1
		*B(p.Add(a, v(u(c))+103)) = b(k)
		l = 12
		*B(p.Add(a, v(u(c))+98)) = b(l)
		*I(p.Add(a, u(c))) = 9941924
	}
	return d
}
func Fn10478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g, h, k, l i
	var e j
	d = Fn9693(m, 128, l1, 9685386)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if d == 0 {
	} else {
		e = 0
		c = Fn12990(m, d)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = e
		*I(p.Add(a, u(c))) = 9948728
		g = 8
		*B(p.Add(a, v(u(c))+98)) = b(g)
		*I(p.Add(a, v(u(c))+80)) = 21
		h = i(*B(p.Add(a, v(u(c))+107)))
		if h&1 != 0 {
		} else {
			*I(p.Add(a, v(u(c))+80)) = 22
		}
		k = 1
		*B(p.Add(a, v(u(c))+103)) = b(k)
		l = 11
		*B(p.Add(a, v(u(c))+98)) = b(l)
		*I(p.Add(a, u(c))) = 9941924
	}
	return d
}
func Fn10481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g, h, k, l i
	var e j
	d = Fn9693(m, 128, l1, 9685386)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if d == 0 {
	} else {
		e = 0
		c = Fn12990(m, d)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = e
		*I(p.Add(a, u(c))) = 9948728
		g = 8
		*B(p.Add(a, v(u(c))+98)) = b(g)
		*I(p.Add(a, v(u(c))+80)) = 21
		h = i(*B(p.Add(a, v(u(c))+107)))
		if h&1 != 0 {
		} else {
			*I(p.Add(a, v(u(c))+80)) = 22
		}
		k = 1
		*B(p.Add(a, v(u(c))+103)) = b(k)
		l = 12
		*B(p.Add(a, v(u(c))+98)) = b(l)
		*I(p.Add(a, u(c))) = 9941924
	}
	return d
}
func Fn10497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e j
	var f, g, h, k, l, b, c i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 132, 4)))
	e = m.T0[g].(func(*base.Module, i) j)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	k = i(*B(p.Add(a, v(u(l0))+4)))
	if k != 0 {
		c = -1
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
		if l != 0 {
			b = -1
		} else {
			b = base.B2i32(d != e)
		}
		c = b
	}
	return c
}
func Fn10501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f d
	var g, h, j, k, l, b, c i
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 128, 4)))
	f = m.T0[h].(func(*base.Module, i) d)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	k = i(*B(p.Add(a, v(u(l0))+4)))
	if k != 0 {
		c = -1
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
		if l != 0 {
			b = -1
		} else {
			b = base.F64_ne(e, f)
		}
		c = b
	}
	return c
}
func Fn10590(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = Fn52206(m, 8, 16)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		m.ExcPending = 0
		m.G0 = c
		Fn8954(m)
		b = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 9755556
			*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 0
		}
		return a
	}
}
func Fn10630(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, a, f, g i
	_, _ = d, f
	if l1 != 2 {
		goto b
	}
	b = 1
	c = 0
	d = Fn10626(m, l0, b, 1264, b, c, c)
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	return base.B2i32(l1 == 2)
b:
	if l1 != 1 {
		goto a
	}
	a = 0
	f = Fn10626(m, l0, a, 1265, 1, a, a)
	g = m.ExcPending
	if g == 0 {
		goto a
	}
c:
	return 0
}
func Fn10706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, j, d, e, f, g, h i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if j != 1 {
		g = base.I32_extend8_s(c)
		h = base.I32_extend8_s(b)
		return base.B2i32(h < g) - base.B2i32(g < h)
	}
	d = 255
	e = c & d
	f = b & d
	return base.B2i32(u(f) < u(e)) - base.B2i32(u(e) < u(f))
}
func Fn10738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	f = d ^ (e^-1)<<7
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(f)
	g = *I(p.Add(a, v(u(l0))+4))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(h)
	j = *I(p.Add(a, v(u(l0))+4))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(k)
	l = *I(p.Add(a, v(u(l0))+4))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(n)
	return 4
}
func Fn10784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, n, o, c, d, e, C, f, q, r, s, D, E i
	var g, t, F, w, h, k, G, l, x, H j
	_ = D
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	g = m.T0[z].(func(*base.Module, i) j)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = 63
	F = j(v(g) >> (uint(t) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(F)
	w = g >> (uint(t) % 64)
	h = g ^ w - w
	if base.B2i32(h == 0) == 0 {
		goto b
	}
	c = 1
c:
	*I(p.Add(a, v(u(l1))+4)) = 0
	d = *I(p.Add(a, v(u(l1))+8))
	if c < d {
		goto d
	}
	e = d
e:
	*I(p.Add(a, u(l1))) = e * 9
	if d == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = h
	f = e<<2 + C + -4
	q = e
g:
	x = base.I64_div_u_s(l, j(1000000000))
	H = x*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(H)
	r = q + -1
	if r != 0 {
		l = x
		f = f + -4
		q = r
		goto g
	}
f:
	if d < c {
		goto h
	}
	s = 0
i:
	D = Fn28811(m, l1, 30, s)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return l1
	}
a:
	return 0
b:
	n = 0
	k = h
j:
	o = n + 1
	G = base.I64_div_u_s(k, j(1000000000))
	if 999999999 < v(k) {
		n = o
		k = G
		goto j
	}
	c = o
	goto c
d:
	e = c
	goto e
h:
	s = 2
	goto i
}
func Fn10957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = Fn10909(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if d != e {
		goto b
	}
	f = Fn16375(m, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	j = *I(p.Add(a, v(u(l0))+96))
	if f != h+j {
		goto b
	}
	return 1
a:
	return 0
b:
	return 2
}
func Fn11055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, h, e, j, k, l, n, b i
	c = 0
	f = Fn11054(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if h != j {
		b = c
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+144))
	l = Fn11056(m, k, d, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	return b
a:
	return 0
}
func Fn11132(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, o, b, c, f, q, g, h, j, l, r, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if 19 < u(e) {
		goto a
	}
	if i(1)<<(uint(e)%32)&949376 != 0 {
		goto b
	}
a:
	o = *I(p.Add(a, v(u(l0))+144))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	c = b + -14
	if 5 < u(c) {
		goto c
	}
	if i(base.Ui32(i(57))>>(uint(c&255)%32))&1 != 0 {
		goto d
	}
c:
	if b < 17 {
		goto e
	}
	f = b + -226
f:
	g = f
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2+i(k[9]))), 0, 4)))
	j = 1
	if u(j) < u(h) {
		goto h
	}
	l = j
i:
	return l
b:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	if r != 0 {
		goto j
	}
	n = 2
k:
	return n
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 9781176, 4)))
	g = q
	goto g
e:
	f = b
	goto f
h:
	l = h
	goto i
j:
	n = 4
	goto k
}
func Fn11139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d i
	if l1 != 0 {
		goto b
	}
	d = 0
c:
	return d
b:
	b = Fn52206(m, l1, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		d = b
		goto c
	}
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4))) = 9706628
	Fn9040(m, c, 9706744, 3542)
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
func Fn11266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c i
	d = m.G0
	b = d - 16
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(c)
	if u(l3) < 2 {
		if l3 == 0 {
		} else {
			base.MemoryCopy(m, l1, b+14, l3)
		}
	} else {
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(c)
	}
	return l1 + 2
}
func Fn11284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c i
	d = m.G0
	b = d - 16
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	if u(l3) < 4 {
		if l3 == 0 {
		} else {
			base.MemoryCopy(m, l1, b+12, l3)
		}
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	}
	return l1 + 4
}
func Fn11351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c i
	d = m.G0
	b = d - 16
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	if u(l3) < 4 {
		if l3 == 0 {
		} else {
			base.MemoryCopy(m, l1, b+12, l3)
		}
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	}
	return l1 + 4
}
func Fn11540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, j, e, f i
	c = 1
	d = Fn12006(m, l0, l1, 0, c, c, 12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if d != 0 {
	} else {
		h = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(h)
		j = *I(p.Add(a, v(u(l0))+44))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
		if 536870911 < u(e) {
			f = -1
		} else {
			f = e << 3
		}
		*I(p.Add(a, v(u(l0))+80)) = f
	}
	return d
}
func Fn11546(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, k, l, n, c, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if h != 1 {
		d = 0
	} else {
		k = *I(p.Add(a, v(u(l0))+116))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
		if (n+-10)&-3 != 0 {
			c = 0
		} else {
			c = 4
		}
		d = c
	}
	return d
}
func Fn11548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, j, e, f i
	c = 1
	d = Fn12006(m, l0, l1, 0, c, c, 12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if d != 0 {
	} else {
		h = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(h)
		j = *I(p.Add(a, v(u(l0))+44))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
		if 1073741823 < u(e) {
			f = -1
		} else {
			f = e << 2
		}
		*I(p.Add(a, v(u(l0))+80)) = f
	}
	return d
}
func Fn11558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, j, e, f i
	c = 1
	d = Fn12006(m, l0, l1, 0, c, c, 12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if d != 0 {
	} else {
		h = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(h)
		j = *I(p.Add(a, v(u(l0))+44))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
		if 1073741823 < u(e) {
			f = -1
		} else {
			f = e << 2
		}
		*I(p.Add(a, v(u(l0))+80)) = f
	}
	return d
}
func Fn11587(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 1 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))))
	if l == 7 {
		c = 1
		goto c
	}
b:
	c = 0
c:
	return c
a:
	return 0
}
func Fn11613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, d i
	c = Fn11513(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if c != 0 {
	} else {
		f = 12
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(f)
		*J(p.Add(a, v(u(l0))+48)) = 4294967301
		*I(p.Add(a, v(u(l0))+44)) = 15078284
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
		*I(p.Add(a, v(u(l0))+80)) = d + base.B2i32(d != 0) + 19
	}
	return c
}
func Fn11623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, d i
	c = Fn11513(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if c != 0 {
	} else {
		f = 12
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(f)
		*J(p.Add(a, v(u(l0))+48)) = 4294967301
		*I(p.Add(a, v(u(l0))+44)) = 15078284
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
		*I(p.Add(a, v(u(l0))+80)) = d + base.B2i32(d != 0) + 19
	}
	return c
}
func Fn12041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, b i
	var n j
	_ = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	n = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 0 {
		b = 0
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	h = *I(p.Add(a, v(u(l0))+44))
	k = Fn28753(m, l1, n, g, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = l1
b:
	return b
a:
	return 0
}
func Fn12059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1441120, 11)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn12063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1441106, 13)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn12115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, j, k, l, c i
	b = 1
	d = Fn12006(m, l0, l1, 0, -1, b, 5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		c = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 23
	f = 287
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 2))) = h(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	j = *I(p.Add(a, v(u(l0))+116))
	k = Fn12049(m, g, j, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	return c
a:
	return 0
}
func Fn12166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, d i
	c = 1
	e = Fn12006(m, l0, l1, 0, c, c, 5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		d = c
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 23
	g = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	j = *I(p.Add(a, v(u(l0))+116))
	k = Fn12049(m, h, j, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
b:
	return d
a:
	return 0
}
func Fn12181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, d, h, j, k, l, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	f = *I(p.Add(a, v(u(l0))+160))
	if e <= f {
		c = 1
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 232, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, d, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	*B(p.Add(a, v(u(l0))+106)) = b(c)
	return c
b:
	return 0
}
func Fn12182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, d, h, j, k, l, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	f = *I(p.Add(a, v(u(l0))+160))
	if e <= f {
		c = 1
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 236, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	*B(p.Add(a, v(u(l0))+106)) = b(c)
	return c
b:
	return 0
}
func Fn12241(m *base.Module, l0 int32) {
	a := m.M
	var n, d, g, x, b, y, c, o, q, r, h, z, A, s, t, B i
	var j, k, e, C, l, f, D, E, F, w i
	_ = E
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4388, 4)))
	if n == 0 {
		goto c
	}
	d = l0 + 860
	g = n
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = m.G0
	c = y - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	q = o + -1
	*I(p.Add(a, v(u(d))+32)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = *I(p.Add(a, v(u(b))+4))
	if h == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = r
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = h
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0+868)), 4, 4)))
	if z != b {
		goto f
	}
	A = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+872)), 0, 4))) = A
f:
	s = *I(p.Add(a, v(u(d))+24))
	if u(q) < u(s+-1) {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if o != s {
		goto g
	}
	Fn15029(m, t)
	a = m.M
a:
	m.G0 = c + 16
	Fn15012(m, d, 2, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	w = *I(p.Add(a, u(g)))
	if w != 0 {
		g = w
		goto d
	}
c:
	return
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = B
	Fn15030(m, c+8, t, c+4)
	a = m.M
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if j == k {
		f = j
		goto b
	}
	e = j
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if C == b {
		f = e
		goto b
	}
	l = *I(p.Add(a, u(e)))
	if l != k {
		e = l
		goto i
	}
	f = l
b:
	if f == k {
		goto a
	}
	D = *I(p.Add(a, v(u(d))+36))
	E = Fn15031(m, D, f)
	a = m.M
	goto a
h:
	return
}
func Fn12292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_, _ = c, e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if b == 0 {
		goto b
	}
	c = Fn12283(m, l0, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn12285(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+112))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l1, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
b:
	n = Fn13316(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
}
func Fn12670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c i
	var g, d j
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	f = 8
	*B(p.Add(a, v(u(l0))+98)) = b(f)
	g = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	d = g * 21
	if base.I32_wrap_i64(j(v(d)>>32)) != 0 {
		c = -1
	} else {
		c = base.I32_wrap_i64(d)
	}
	*I(p.Add(a, v(u(l0))+80)) = c
	return 0
}
func Fn12982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b i
	switch l1 {
	case 0:
		goto a
	case 1:
		goto b
	case 2, 3, 4:
		goto c
	default:
		b = 0
	}
d:
	return b
a:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	b = base.B2i32(e&6 != 0)
	goto d
b:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	return base.B2i32(d&6 != 0)
c:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	return base.B2i32(c&3 != 0)
}
func Fn13058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, b, f, g, d i
	c = Fn9798(m, 216)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	b = Fn13059(m, c, l1, l0, l2, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10105204
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 1))))
	if g != 0 {
		goto b
	}
	d = 0
c:
	return d
a:
	return 0
b:
	d = b
	goto c
}
func Fn13357(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, j, k, l, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1690, 1))))
	if f != 0 {
		d = 1
		goto b
	}
a:
	g = *I(p.Add(a, v(u(l0))+160))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 244, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	d = k
b:
	return d
c:
	return 0
}
func Fn13396(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, k, l i
	var n j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if c == 0 {
		goto a
	}
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	n = m.T0[f].(func(*base.Module, i) j)(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = n
	k = *I(p.Add(a, v(u(l0))+120))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 2))))
	*H(p.Add(a, v(u(l0))+106)) = h(l)
a:
	return base.B2i32(c != 0)
b:
	return 0
}
func Fn13424(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k i
	var l d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if c == 0 {
		goto a
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	l = m.T0[g].(func(*base.Module, i) d)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = l
	j = *I(p.Add(a, v(u(l0))+120))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
a:
	return base.B2i32(c != 0)
b:
	return 0
}
func Fn13426(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, g, h, k, l i
	var n d
	var b, c j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 672, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h == 0 {
		c = 0
		goto c
	}
a:
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	l = i(*B(p.Add(a, v(u(l0))+106)))
	if l != 0 {
		goto d
	}
	b = base.I64_trunc_sat_f64_s(base.F64_nearest(n))
e:
	c = b
c:
	return c
b:
	return 0
d:
	b = 0
	goto e
}
func Fn13467(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, h, j, k, l, n, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if c != 0 {
		goto a
	}
	d = 0
	e = d
	f = d
b:
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	return f
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(l0))+120))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
		e = n
		f = j
		goto b
	}
	return 0
}
func Fn13482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	b = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if e != b {
		goto a
	}
	f = Fn13128(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		d = b
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	*I(p.Add(a, v(u(c))+444)) = h + 1
a:
	d = 0
c:
	return d
b:
	return 0
}
func Fn13499(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, l, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 15060140
		goto b
	}
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 308, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	return c
a:
	return 0
}
func Fn13511(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, l, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 15060140
		goto b
	}
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 308, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	return c
a:
	return 0
}
func Fn13551(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, c, k, l, n i
	var e, f j
	d = Fn9798(m, 128)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if d == 0 {
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
		c = Fn12990(m, d)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = e
		*I(p.Add(a, u(c))) = 9948728
		k = 8
		*B(p.Add(a, v(u(c))+98)) = b(k)
		*I(p.Add(a, v(u(c))+80)) = 21
		if e < f {
		} else {
			l = i(*B(p.Add(a, v(u(c))+107)))
			if l&1 != 0 {
			} else {
				*I(p.Add(a, v(u(c))+80)) = 22
			}
		}
		n = 1
		*B(p.Add(a, v(u(c))+103)) = b(n)
		*B(p.Add(a, v(u(c))+98)) = b(h)
		*I(p.Add(a, u(c))) = 9941924
	}
	return d
}
func Fn13556(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, k, e, c, l, n, f, o i
	var g, h, q j
	d = Fn9798(m, 128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if d == 0 {
	} else {
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
		e = *I(p.Add(a, v(u(l0))+80))
		c = Fn12990(m, d)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = g
		*I(p.Add(a, u(c))) = 9948728
		l = 8
		*B(p.Add(a, v(u(c))+98)) = b(l)
		*I(p.Add(a, v(u(c))+80)) = e
		if g < h {
		} else {
			n = i(*B(p.Add(a, v(u(c))+107)))
			if n&1 != 0 {
			} else {
				*I(p.Add(a, v(u(c))+80)) = e + 1
			}
		}
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8)))
		f = 1
		*B(p.Add(a, v(u(c))+103)) = b(f)
		*B(p.Add(a, v(u(c))+64)) = b(f)
		*J(p.Add(a, v(u(c))+56)) = q
		o = 1
		*B(p.Add(a, v(u(c))+107)) = b(o)
		*I(p.Add(a, u(c))) = 9928940
	}
	return d
}
func Fn13585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, c, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 284, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if b != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, c, f, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
}
func Fn13608(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, j, k, l, n, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 3 {
		c = 1
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 532, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	return c
a:
	return 0
}
func Fn13609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, j, k, l, n, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 3 {
		c = l0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 536, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	return c
a:
	return 0
}
func Fn13612(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, j, k, l, n, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 3 {
		c = 0
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 548, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	return c
a:
	return 0
}
func Fn13649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if c != 1 {
		b = 0
		goto a
	}
	d = Fn13128(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d != 0 {
		b = 1
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	g = Fn10068(m, f, l1, l0+212)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = g
a:
	return b
b:
	return 0
}
func Fn13839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e i
	if -1 < l1 {
		goto a
	}
	Fn13866(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	d = Fn9012(m, b<<2)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
		*I(p.Add(a, v(u(l0))+4)) = 0
		*I(p.Add(a, u(l0))) = d
		return
	}
b:
	return
c:
	b = i(u(l1+-1)>>5) + 1
	goto d
}
func Fn14461(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, h, j, k, g, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if d == e {
		goto a
	}
	c = d
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	m.T0[j].(func(*base.Module, i))(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	g = c + 4
	if g != e {
		c = g
		goto b
	}
a:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))) = b(l)
	return
c:
	return
}
func Fn14539(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e j
	var f, b, g, h, c, k, l i
	d = Fn7923(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	*J(p.Add(a, v(u(l0))+80)) = e + 1
	b = *I(p.Add(a, v(u(l0))+72))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	c = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn13975(m, l0+8, d, base.B2i32(c == 0))
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return c
	}
a:
	return 0
}
func Fn14642(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, g, f, h i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = d
	if e == d {
		f = c
	} else {
		Fn9058(m, e)
		a = m.M
		g = *I(p.Add(a, v(u(l0))+12))
		f = g
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(h)
	Fn9018(m, l0, 40)
	a = m.M
	return
}
func Fn14648(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, g, f, h i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = d
	if e == d {
		f = c
	} else {
		Fn9058(m, e)
		a = m.M
		g = *I(p.Add(a, v(u(l0))+12))
		f = g
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(h)
	Fn9018(m, l0, 40)
	a = m.M
	return
}
func Fn14737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, c, d, g i
	var h j
	e = Fn9478(m, l2)
	a = m.M
	b = Fn7953(m, l1, l2, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	*J(p.Add(a, u(b))) = 0
	c = 8
	d = b + c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = g
	*I(p.Add(a, u(d))) = 0
	return
}
func Fn14814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, b, l0, 8487, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		d = 1
		goto c
	}
a:
	d = 0
c:
	return d
b:
	return 0
}
func Fn14820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, c i
	Fn14698(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA32(m, u(e), 484, 488)))
	b = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		c = b
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12)))
	j = Fn14816(m, h, 0, l1, 8488)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	return c
a:
	return 0
}
func Fn14821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, c i
	Fn14698(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 488, 4)))
	b = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		c = b
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = Fn14816(m, h, l1, l2, 8489)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	return c
a:
	return 0
}
func Fn14822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, c i
	Fn14698(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 492, 4)))
	b = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		c = b
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = Fn14816(m, h, l1, 0, 8490)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	return c
a:
	return 0
}
func Fn15106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, c, q, r, s, t i
	var w, x, y, z, A i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 1 {
		goto b
	}
	b = l1 + 44
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < e {
		goto c
	}
	f = *I(p.Add(a, v(u(b))+24))
	g = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, f, g&2147483647)
	a = m.M
c:
	h = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < h {
		goto d
	}
	j = *I(p.Add(a, v(u(b))+12))
	k = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, j, k&2147483647)
	a = m.M
d:
	l = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < l {
		goto e
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
e:
	c = l1 + 8
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < q {
		goto f
	}
	r = *I(p.Add(a, v(u(c))+24))
	s = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, r, s&2147483647)
	a = m.M
f:
	t = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, v(u(c))+12))
	x = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	y = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < y {
		goto a
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
a:
	Fn9018(m, l1, 80)
	a = m.M
h:
	return
b:
	if l1 == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn15262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, l, n, o, q, d, k, e, r, s, t, w, f, g i
	var h i
	if l0 == l1 {
		h = l0
		goto a
	}
	j = l2 + 8
	b = l0
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == l {
		goto e
	}
	d = 0
b:
	if d == 0 {
		goto f
	}
	k = b + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if e == r {
		goto g
	}
	f = 0
c:
	if f != 0 {
		h = b
		goto a
	}
f:
	g = b + 16
	if g != l1 {
		b = g
		goto d
	}
	h = g
a:
	return h
e:
	if c == 0 {
		d = 1
		goto b
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, u(l2)))
	q = Fn9463(m, n, o, c)
	a = m.M
	d = base.B2i32(q == 0)
	goto b
g:
	if e == 0 {
		f = 1
		goto c
	}
	s = *I(p.Add(a, u(k)))
	t = *I(p.Add(a, u(j)))
	w = Fn9463(m, s, t, e)
	a = m.M
	f = base.B2i32(w == 0)
	goto c
}
func Fn15354(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, f, g, h, j, k, l, n, o, q i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = d
	if c == d {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if e != 1 {
		} else {
			b = c + 16
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+24))
				h = *I(p.Add(a, v(u(b))+32))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			j = i(*S(p.Add(a, v(u(b))+23)))
			if -1 < j {
			} else {
				k = *I(p.Add(a, v(u(b))+12))
				l = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, k, l&2147483647)
				a = m.M
			}
			n = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < n {
			} else {
				o = *I(p.Add(a, u(b)))
				q = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, o, q&2147483647)
				a = m.M
			}
		}
		Fn9018(m, c, 52)
		a = m.M
	}
	return
}
func Fn15364(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, d, b, h, j, c, k, l i
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 267, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+256))
		g = *I(p.Add(a, v(u(l0))+264))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	d = l0 + 12
	b = *I(p.Add(a, v(u(l0))+16))
	if b == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn15085(m, d, h)
		a = m.M
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn15085(m, d, j)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn15085(m, l0, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn15085(m, l0, l)
		a = m.M
		Fn9018(m, c, 24)
		a = m.M
	}
	return
}
func Fn15372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn15373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+16))
	e = *I(p.Add(a, v(u(l1))+24))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	Fn9018(m, l1, 28)
	a = m.M
c:
	return
b:
	if l1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn15379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn15402(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			Fn9018(m, c, d-c)
			a = m.M
		}
		Fn9018(m, b, 12)
		a = m.M
	}
	return
}
func Fn15645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 864, 4)))
	if b == 0 {
		c = l1
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if f == 0 {
		c = l1
		goto a
	}
	d = Fn15680(m, b, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	e = -1
d:
	c = e & l1
a:
	return c
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	e = h ^ -1
	goto d
b:
	return 0
}
func Fn15743(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, e, f i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17821848, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15798(m, b+8)
			a = m.M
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
	e = 0
	f = *I(p.Add(a, k[10]))
	*I(p.Add(a, k[10])) = e
	if f == e {
	} else {
		Fn9058(m, f)
		a = m.M
	}
	return
}
func Fn15772(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, c, d, e, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if b != 0 {
		f = Fn9478(m, b)
		a = m.M
		c = f
	} else {
		c = 0
	}
	d = *I(p.Add(a, u(l1)))
	if d != 0 {
		e = d
	} else {
		e = 9359917
	}
	g = *I(p.Add(a, v(u(l1))+4))
	Fn15767(m, l0, b, c, e, g, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	return
}
func Fn15881(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var b, a, c, d, e, f i
	var g j
	b = m.G0
	a = Fn52206(m, 128, 0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn15877(m, a, l2, l1)
	e = m.ExcPending
	if e == 0 {
		return d
	}
	f = i(m.ExcTag)
	g = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(g)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn15892(m *base.Module) {
	a := m.M
	var g, c, b, d, e, f i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17821848, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15798(m, b+8)
			a = m.M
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
	e = 0
	f = *I(p.Add(a, k[10]))
	*I(p.Add(a, k[10])) = e
	if f == e {
	} else {
		Fn9058(m, f)
		a = m.M
	}
	return
}
func Fn15922(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f, g, h, j i
	b = l0 + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
	} else {
		e = Fn15674(m, c)
		a = m.M
		Fn9018(m, e, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	d = *I(p.Add(a, v(u(b))+4))
	if d == 0 {
	} else {
		f = Fn15674(m, d)
		a = m.M
		Fn9018(m, f, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < g {
	} else {
		h = *I(p.Add(a, u(l0)))
		j = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	return
}
func Fn15998(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, f, g, h, j, k, l, n, o, q i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = d
	if c == d {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if e != 1 {
		} else {
			b = c + 16
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+24))
				h = *I(p.Add(a, v(u(b))+32))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			j = i(*S(p.Add(a, v(u(b))+23)))
			if -1 < j {
			} else {
				k = *I(p.Add(a, v(u(b))+12))
				l = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, k, l&2147483647)
				a = m.M
			}
			n = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < n {
			} else {
				o = *I(p.Add(a, u(b)))
				q = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, o, q&2147483647)
				a = m.M
			}
		}
		Fn9018(m, c, 56)
		a = m.M
	}
	return
}
func Fn16090(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, g, h, j, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		goto a
	}
	b = c
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	m.T0[h].(func(*base.Module, i, i, i))(m, e, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = b + 4
	if f != d {
		b = f
		goto b
	}
a:
	return
c:
	return
}
func Fn16091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, g, h, j, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		goto a
	}
	b = c
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	m.T0[h].(func(*base.Module, i, i, i, i))(m, e, l1, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = b + 4
	if f != d {
		b = f
		goto b
	}
a:
	return
c:
	return
}
func Fn16096(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, g, a, h, e, j, f, k, c i
	_ = h
	d = 12
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 11, 1))))
	h = base.B2i32(a < 0)
	if a < 0 {
		goto b
	}
	e = a
c:
	switch e {
	case 0:
		c = d
		goto a
	case 1:
		goto d
	default:
	}
e:
	c = 0
a:
	return l0 + c
d:
	j = *I(p.Add(b, u(l0)))
	if a < 0 {
		goto f
	}
	f = l0
g:
	k = i(*B(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 1))))
	if k == 42 {
		c = d
		goto a
	}
	goto e
b:
	e = g
	goto c
f:
	f = j
	goto g
}
func Fn16137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, d, f i
	c = 0
	b = Fn16105(m, l0, c, c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
	*I(p.Add(a, u(l0))) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	return
}
func Fn16179(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d, f, g, h, j i
	b = l0 + 44
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
	} else {
		e = Fn15674(m, c)
		a = m.M
		Fn9018(m, e, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	d = *I(p.Add(a, v(u(b))+4))
	if d == 0 {
	} else {
		f = Fn15674(m, d)
		a = m.M
		Fn9018(m, f, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+32))
		j = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	return l0
}
func Fn16220(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_, _, _ = c, e, j
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6324, 1))))
	if b != 1 {
		goto c
	}
	c = Fn28317(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn28315(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	Fn24008(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
c:
	g = Fn28316(m, l0, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	j = Fn28313(m, l0, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
}
func Fn16254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, g, h, d, e, j, k, l i
	_, _ = h, l
	b = 17708344
	f = i(*B(p.Add(a, base.MemoryEA(m, 17708344, 0, 1))))
	if f&15 != 0 {
		goto a
	}
	c = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if g == c {
		goto b
	}
a:
	h = Fn9547(m, b, 0)
	a = m.M
b:
	if l1 == l0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_div_s(e-d, i(24))
	Fn16255(m, l1, d, e, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	l = Fn9550(m, 17708344)
	a = m.M
	return
d:
	return
}
func Fn16265(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, j, d, e, l, n, o i
	_, _, _ = h, j, o
	b = 17823660
	f = i(*B(p.Add(a, base.MemoryEA(m, 17823660, 0, 1))))
	if f&15 != 0 {
		goto a
	}
	c = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if g == c {
		goto b
	}
a:
	h = Fn9547(m, b, 0)
	a = m.M
b:
	j = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17823744, 4)))
	e = *I(p.Add(a, k[11]))
	l = base.B2i32(u(d) <= u(e))
	if u(d) <= u(e) {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = n + 1
c:
	o = Fn9550(m, 17823660)
	a = m.M
	return l
}
func Fn16336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 357913942 {
		goto a
	}
	Fn14965(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 * 12
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn16385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, l, g, n, c, h, j, o, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	f = l0 + e<<2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	g = l + -1
	*I(p.Add(a, v(u(b))+44)) = g
	if g != 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		if e == n {
		} else {
			c = 0
			*I(p.Add(a, v(u(b))+24)) = c
			h = 18399584
			*I(p.Add(a, v(u(b))+8)) = h
			*I(p.Add(a, v(u(b))+4)) = h
			j = *I(p.Add(a, u(b)))
			*I(p.Add(a, u(b))) = c
			o = *I(p.Add(a, v(u(b))+16))
			*I(p.Add(a, v(u(b))+12)) = o
			if j == c {
			} else {
				d = j
				for {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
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
			*I(p.Add(a, u(f))) = 0
		}
	}
	return
}
func Fn16455(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, k, e, l, n i
	var f, c, o, g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	e = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if e != 0 {
	} else {
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		c = 0
		n = base.B2i32(f != c)
		*B(p.Add(a, v(u(l0))+24)) = b(n)
		o = *J(p.Add(a, v(u(l0))+32))
		if f != c {
			g = o
		} else {
			g = c
		}
		*J(p.Add(a, v(u(l0))+16)) = g
	}
	return e
}
func Fn16492(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, h, j, k, g, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == e {
		goto a
	}
	c = d
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	m.T0[j].(func(*base.Module, i))(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	g = c + 4
	if g != e {
		c = g
		goto b
	}
a:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(l)
	return
c:
	return
}
func Fn16688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if b != 1 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 796, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c != f {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 776, 4)))
	m.T0[j].(func(*base.Module, i))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn16697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l i
	_ = k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, v(u(l2))+12))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		base.MemoryCopy(m, g, l0, b)
	}
	c = *I(p.Add(a, v(u(l2))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 780, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return 0
}
func Fn16699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, b i
	var l j
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	l = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 0 {
		b = 0
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	h = Fn28753(m, l1, l, g, 15060140)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = l1
b:
	return b
a:
	return 0
}
func Fn16829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, b i
	var l j
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	l = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 0 {
		b = 0
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	h = Fn28753(m, l1, l, g, 15060140)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = l1
b:
	return b
a:
	return 0
}
func Fn16860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, b i
	var l j
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	l = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 0 {
		b = 0
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	h = Fn28753(m, l1, l, g, 15060140)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = l1
b:
	return b
a:
	return 0
}
func Fn16861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, n, o, c, d, e, C, f, q, r, s, D, E i
	var g, t, F, w, h, k, G, l, x, H j
	_ = D
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	g = m.T0[z].(func(*base.Module, i) j)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = 63
	F = j(v(g) >> (uint(t) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(F)
	w = g >> (uint(t) % 64)
	h = g ^ w - w
	if base.B2i32(h == 0) == 0 {
		goto b
	}
	c = 1
c:
	*I(p.Add(a, v(u(l1))+4)) = 0
	d = *I(p.Add(a, v(u(l1))+8))
	if c < d {
		goto d
	}
	e = d
e:
	*I(p.Add(a, u(l1))) = e * 9
	if d == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = h
	f = e<<2 + C + -4
	q = e
g:
	x = base.I64_div_u_s(l, j(1000000000))
	H = x*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(H)
	r = q + -1
	if r != 0 {
		l = x
		f = f + -4
		q = r
		goto g
	}
f:
	if d < c {
		goto h
	}
	s = 0
i:
	D = Fn28811(m, l1, 30, s)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return l1
	}
a:
	return 0
b:
	n = 0
	k = h
j:
	o = n + 1
	G = base.I64_div_u_s(k, j(1000000000))
	if 999999999 < v(k) {
		n = o
		k = G
		goto j
	}
	c = o
	goto c
d:
	e = c
	goto e
h:
	s = 2
	goto i
}
func Fn16867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, b i
	var l j
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	l = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 0 {
		b = 0
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	h = Fn28753(m, l1, l, g, 15060140)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = l1
b:
	return b
a:
	return 0
}
func Fn16868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, n, o, c, d, e, C, f, q, r, s, D, E i
	var g, t, F, w, h, k, G, l, x, H j
	_ = D
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	g = m.T0[z].(func(*base.Module, i) j)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = 63
	F = j(v(g) >> (uint(t) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(F)
	w = g >> (uint(t) % 64)
	h = g ^ w - w
	if base.B2i32(h == 0) == 0 {
		goto b
	}
	c = 1
c:
	*I(p.Add(a, v(u(l1))+4)) = 0
	d = *I(p.Add(a, v(u(l1))+8))
	if c < d {
		goto d
	}
	e = d
e:
	*I(p.Add(a, u(l1))) = e * 9
	if d == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = h
	f = e<<2 + C + -4
	q = e
g:
	x = base.I64_div_u_s(l, j(1000000000))
	H = x*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(H)
	r = q + -1
	if r != 0 {
		l = x
		f = f + -4
		q = r
		goto g
	}
f:
	if d < c {
		goto h
	}
	s = 0
i:
	D = Fn28811(m, l1, 30, s)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return l1
	}
a:
	return 0
b:
	n = 0
	k = h
j:
	o = n + 1
	G = base.I64_div_u_s(k, j(1000000000))
	if 999999999 < v(k) {
		n = o
		k = G
		goto j
	}
	c = o
	goto c
d:
	e = c
	goto e
h:
	s = 2
	goto i
}
func Fn16889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, b i
	var l j
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	l = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 0 {
		b = 0
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	h = Fn28753(m, l1, l, g, 15060140)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = l1
b:
	return b
a:
	return 0
}
func Fn16890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, n, o, c, d, e, C, f, q, r, s, D, E i
	var g, t, F, w, h, k, G, l, x, H j
	_ = D
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	g = m.T0[z].(func(*base.Module, i) j)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = 63
	F = j(v(g) >> (uint(t) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(F)
	w = g >> (uint(t) % 64)
	h = g ^ w - w
	if base.B2i32(h == 0) == 0 {
		goto b
	}
	c = 1
c:
	*I(p.Add(a, v(u(l1))+4)) = 0
	d = *I(p.Add(a, v(u(l1))+8))
	if c < d {
		goto d
	}
	e = d
e:
	*I(p.Add(a, u(l1))) = e * 9
	if d == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = h
	f = e<<2 + C + -4
	q = e
g:
	x = base.I64_div_u_s(l, j(1000000000))
	H = x*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(H)
	r = q + -1
	if r != 0 {
		l = x
		f = f + -4
		q = r
		goto g
	}
f:
	if d < c {
		goto h
	}
	s = 0
i:
	D = Fn28811(m, l1, 30, s)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return l1
	}
a:
	return 0
b:
	n = 0
	k = h
j:
	o = n + 1
	G = base.I64_div_u_s(k, j(1000000000))
	if 999999999 < v(k) {
		n = o
		k = G
		goto j
	}
	c = o
	goto c
d:
	e = c
	goto e
h:
	s = 2
	goto i
}
func Fn16997(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, h, e, j i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	*I(p.Add(a, v(u(l0))+220)) = d
	if c == d {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	m.T0[g].(func(*base.Module, i))(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	e = 0
	*B(p.Add(a, v(u(l0))+216)) = b(e)
	*B(p.Add(a, v(u(l0))+212)) = b(e)
	j = 1
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	return
b:
	return
}
func Fn17111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c i
	var g, d j
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	f = 8
	*B(p.Add(a, v(u(l0))+98)) = b(f)
	g = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	d = g * 21
	if base.I32_wrap_i64(j(v(d)>>32)) != 0 {
		c = -1
	} else {
		c = base.I32_wrap_i64(d)
	}
	*I(p.Add(a, v(u(l0))+80)) = c
	return 0
}
func Fn17143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c i
	var g, d j
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	f = 8
	*B(p.Add(a, v(u(l0))+98)) = b(f)
	g = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	d = g * 21
	if base.I32_wrap_i64(j(v(d)>>32)) != 0 {
		c = -1
	} else {
		c = base.I32_wrap_i64(d)
	}
	*I(p.Add(a, v(u(l0))+80)) = c
	return 0
}
func Fn17148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c i
	var g, d j
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	f = 8
	*B(p.Add(a, v(u(l0))+98)) = b(f)
	g = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	d = g * 21
	if base.I32_wrap_i64(j(v(d)>>32)) != 0 {
		c = -1
	} else {
		c = base.I32_wrap_i64(d)
	}
	*I(p.Add(a, v(u(l0))+80)) = c
	return 0
}
func Fn17283(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = b
	*I(p.Add(a, v(u(l0))+84)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
	if c < 1 {
	} else {
		d = c << 3
		if d == 0 {
		} else {
			e = *I(p.Add(a, v(u(l0))+924))
			base.MemoryFill(m, e, i(0), d)
		}
	}
	Fn17276(m, l0+240)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn17304(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = b
	*I(p.Add(a, v(u(l0))+84)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
	if c < 1 {
	} else {
		d = c << 3
		if d == 0 {
		} else {
			e = *I(p.Add(a, v(u(l0))+924))
			base.MemoryFill(m, e, i(0), d)
		}
	}
	Fn17276(m, l0+240)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn17309(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = b
	*I(p.Add(a, v(u(l0))+84)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 4)))
	if c < 1 {
	} else {
		d = c << 3
		if d == 0 {
		} else {
			e = *I(p.Add(a, v(u(l0))+884))
			base.MemoryFill(m, e, i(0), d)
		}
	}
	Fn17276(m, l0+200)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn17450(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, g, c, h, j, k, d i
	a = 1
	f = Fn12006(m, l0, l1, 0, a, a, 245)
	e = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = a
		goto b
	}
	c = 1
	h = Fn12006(m, l0, l1, c, 3, c, 15)
	e = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = c
		goto b
	}
	k = 1
	*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(k)
	d = 0
b:
	return d
a:
	return 0
}
func Fn17457(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, g, c, h, j, k, d i
	a = 1
	f = Fn12006(m, l0, l1, 0, a, a, 245)
	e = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = a
		goto b
	}
	c = 1
	h = Fn12006(m, l0, l1, c, -1, c, 15)
	e = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = c
		goto b
	}
	k = 1
	*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(k)
	d = 0
b:
	return d
a:
	return 0
}
func Fn17470(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, g, c, h, j, k, d i
	a = 1
	f = Fn12006(m, l0, l1, 0, a, a, 245)
	e = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = a
		goto b
	}
	c = 1
	h = Fn12006(m, l0, l1, c, 2, c, 15)
	e = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = c
		goto b
	}
	k = 1
	*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(k)
	d = 0
b:
	return d
a:
	return 0
}
func Fn17583(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, d, h, e i
	var b j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f == 0 {
	} else {
		b = 0
		*J(p.Add(a, u(l0))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	}
	c = *I(p.Add(a, v(u(l0))+28))
	if c == 0 {
	} else {
		g = Fn17647(m, c)
		a = m.M
		Fn9018(m, g, 12)
		a = m.M
	}
	d = l0 + 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, h)
	a = m.M
	e = *I(p.Add(a, v(u(d))+4))
	if e == 0 {
	} else {
		Fn9018(m, e, 1)
		a = m.M
	}
	return l0
}
func Fn17639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, r, b, s, l, t, n, w, c, x, d, y, e, o, f, z i
	var A, g i
	var B, C, h, D, E, q j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = *I(p.Add(a, u(l1)))
	if r == 0 {
		g = k
		goto a
	}
	b = k
c:
	B = j(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 21, 1))))
	C = *J(p.Add(a, u(l2)))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 22, 2))))
	l = s & 4096
	if l != 0 {
		goto d
	}
	h = C
e:
	D = j(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 21, 1))))
	E = *J(p.Add(a, u(b)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	n = t & 4096
	if n != 0 {
		goto f
	}
	q = E
g:
	if h == q {
		goto h
	}
	e = 0
b:
	if e != 0 {
		g = b
		goto a
	}
	o = 48
	f = b + o
	z = *I(p.Add(a, v(u(l1))+16))
	A = *I(p.Add(a, u(l1)))
	if f != z+A*o {
		b = f
		goto c
	}
	g = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	return
h:
	w = *I(p.Add(a, v(u(l2))+16))
	if l != 0 {
		goto i
	}
	c = w
j:
	x = *I(p.Add(a, v(u(b))+16))
	if n != 0 {
		goto k
	}
	d = x
l:
	if c != d {
		goto m
	}
	e = 1
	goto b
d:
	h = 21 - B
	goto e
f:
	q = 21 - D
	goto g
m:
	y = Fn9463(m, c, d, base.I32_wrap_i64(h))
	a = m.M
	e = base.B2i32(y == 0)
	goto b
i:
	c = l2
	goto j
k:
	d = b
	goto l
}
func Fn17731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, r, b, s, l, t, n, w, c, x, d, y, e, o, f, z i
	var A, g i
	var B, C, h, D, E, q j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = *I(p.Add(a, u(l1)))
	if r == 0 {
		g = k
		goto a
	}
	b = k
c:
	B = j(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 21, 1))))
	C = *J(p.Add(a, u(l2)))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 22, 2))))
	l = s & 4096
	if l != 0 {
		goto d
	}
	h = C
e:
	D = j(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 21, 1))))
	E = *J(p.Add(a, u(b)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	n = t & 4096
	if n != 0 {
		goto f
	}
	q = E
g:
	if h == q {
		goto h
	}
	e = 0
b:
	if e != 0 {
		g = b
		goto a
	}
	o = 48
	f = b + o
	z = *I(p.Add(a, v(u(l1))+16))
	A = *I(p.Add(a, u(l1)))
	if f != z+A*o {
		b = f
		goto c
	}
	g = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	return
h:
	w = *I(p.Add(a, v(u(l2))+16))
	if l != 0 {
		goto i
	}
	c = w
j:
	x = *I(p.Add(a, v(u(b))+16))
	if n != 0 {
		goto k
	}
	d = x
l:
	if c != d {
		goto m
	}
	e = 1
	goto b
d:
	h = 21 - B
	goto e
f:
	q = 21 - D
	goto g
m:
	y = Fn9463(m, c, d, base.I32_wrap_i64(h))
	a = m.M
	e = base.B2i32(y == 0)
	goto b
i:
	c = l2
	goto j
k:
	d = b
	goto l
}
func Fn17794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, f, l, d, n, o, q, g, r, s, t, h i
	var e, w, x, y, z j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto a
	}
	e = 0
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = w
	f = 8
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = x
	*J(p.Add(a, v(u(c))+16)) = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = l
	y = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(c))+16)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = e
	d = 0
	*I(p.Add(a, v(u(l1))+24)) = d
	*J(p.Add(a, v(u(l1))+16)) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(c))+32)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(l1))+28)) = d
	*I(p.Add(a, v(u(l1))+32)) = d
	*I(p.Add(a, v(u(l1))+36)) = d
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = z
	g = 48
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(r)
	h = c + 52
b:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
a:
	s = Fn17808(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		h = s
		goto b
	}
	return
}
func Fn17805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 357913942 {
		goto a
	}
	Fn17806(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 * 12
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn17820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 536870912 {
		goto a
	}
	Fn17819(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 << 3
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn17919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, r, b, s, l, t, n, w, c, x, d, y, e, o, f, z i
	var A, g i
	var B, C, h, D, E, q j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = *I(p.Add(a, u(l1)))
	if r == 0 {
		g = k
		goto a
	}
	b = k
c:
	B = j(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 21, 1))))
	C = *J(p.Add(a, u(l2)))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 22, 2))))
	l = s & 4096
	if l != 0 {
		goto d
	}
	h = C
e:
	D = j(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 21, 1))))
	E = *J(p.Add(a, u(b)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	n = t & 4096
	if n != 0 {
		goto f
	}
	q = E
g:
	if h == q {
		goto h
	}
	e = 0
b:
	if e != 0 {
		g = b
		goto a
	}
	o = 48
	f = b + o
	z = *I(p.Add(a, v(u(l1))+16))
	A = *I(p.Add(a, u(l1)))
	if f != z+A*o {
		b = f
		goto c
	}
	g = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	return
h:
	w = *I(p.Add(a, v(u(l2))+16))
	if l != 0 {
		goto i
	}
	c = w
j:
	x = *I(p.Add(a, v(u(b))+16))
	if n != 0 {
		goto k
	}
	d = x
l:
	if c != d {
		goto m
	}
	e = 1
	goto b
d:
	h = 21 - B
	goto e
f:
	q = 21 - D
	goto g
m:
	y = Fn9463(m, c, d, base.I32_wrap_i64(h))
	a = m.M
	e = base.B2i32(y == 0)
	goto b
i:
	c = l2
	goto j
k:
	d = b
	goto l
}
func Fn18001(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	Fn17976(m, l0, l1, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn18011(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	Fn17976(m, l0, 25, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn18012(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	Fn17976(m, l0, 26, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn18013(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	Fn17976(m, l0, 27, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn18050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	Fn17976(m, l0+-8, l1, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn18058(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	Fn17976(m, l0+-8, 25, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn18059(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	Fn17976(m, l0+-8, 26, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn18060(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	Fn17976(m, l0+-8, 27, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn18213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if g&1 == 0 {
		b = 8
		goto c
	}
b:
	h = Fn13017(m, l0, l1, l0+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = h
c:
	return b
a:
	return 0
}
func Fn18395(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, d i
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))) = b(e)
	f = i(*B(p.Add(a, v(u(l0))+40)))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+36)) = c
		*B(p.Add(a, v(u(l0))+40)) = b(c)
		g = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	d = 0
	*I(p.Add(a, v(u(l0))+112)) = d
	*I(p.Add(a, v(u(l0))+84)) = d
	return
}
func Fn18476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, j, k, d, e i
	c = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		g = 287
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 2))) = h(g)
		j = *I(p.Add(a, v(u(l0))+44))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
		d = k << 24
		*I(p.Add(a, v(u(l0))+80)) = d
		if d != 0 {
			e = -5
		} else {
			e = 15
		}
		*B(p.Add(a, v(u(l0))+98)) = b(e)
	}
	return c
}
func Fn18601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn18762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn18766(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, n, o, q, g, r, d, h, j, k, s, e, l i
	f = l0 + 76
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn18767(m, f, n)
		a = m.M
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn18767(m, f, o)
		a = m.M
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
		if q != 1 {
		} else {
			g = 0
			*I(p.Add(a, v(u(c))+28)) = g
			*B(p.Add(a, v(u(c))+32)) = b(g)
			r = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, r)
			a = m.M
			*J(p.Add(a, v(u(c))+16)) = 0
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	d = l0 + 36
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
	} else {
		j = 0
		*I(p.Add(a, u(d))) = j
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = j
		k = 18399584
		*I(p.Add(a, v(u(d))+8)) = k
		*I(p.Add(a, v(u(d))+4)) = k
		s = *I(p.Add(a, v(u(d))+16))
		*I(p.Add(a, v(u(d))+12)) = s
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
	return l0
}
func Fn18772(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18773(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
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
	return l0
}
func Fn18776(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18777(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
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
	return l0
}
func Fn18780(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18781(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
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
	return l0
}
func Fn18784(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18785(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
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
	return l0
}
func Fn18788(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18789(m, l0+76, l)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 10109616
	b = l0 + 36
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		n = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = n
		d = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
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
	return l0
}
func Fn18797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn18920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn18922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn18924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn18927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn18930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn19083(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, l, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if e != 7 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+128))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 1 {
		b = c
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 4)))
	b = l
a:
	return b
b:
	return 0
}
func Fn19141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if g != 0 {
		b = 0
		goto b
	}
	h = Fn28753(m, l1, base.I64_extend_i32_u(e), 0, 15060140)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = l1
b:
	return b
a:
	return 0
}
func Fn19145(m *base.Module, l0 int32) int64 {
	c := m.M
	var d, a, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 309592
	Fn52178(m, 1815, 0, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	m.G0 = a + 16
	return 0
}
func Fn19147(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 309592
	Fn52178(m, 1815, 0, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	m.G0 = a + 16
	return 0
}
func Fn19271(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, k, b i
	var l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	d = Fn14707(m, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	h = Fn18612(m, l0, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return h
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto c
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(b))) = l + 1
c:
	return 0
a:
	return 0
}
func Fn19846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, d, e, h, j, k, c i
	b = 1
	f = Fn12006(m, l0, l1, 0, b, b, 255)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = b
		goto b
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if e == d {
		c = d
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+116))
	j = Fn12008(m, l1, e, h, 15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	return c
a:
	return 0
}
func Fn20166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, b i
	var n j
	_ = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	n = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 0 {
		b = 0
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	h = *I(p.Add(a, v(u(l0))+44))
	k = Fn28753(m, l1, n, g, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = l1
b:
	return b
a:
	return 0
}
func Fn20208(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn20209(m, l1, a+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn20213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, b, r, h, c, d, e, j, k, l, n, o, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q == 42 {
		return 1
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, v(u(l1))+12))
	if b != r-h {
		return 0
	}
	c = 0
	if b == c {
		f = c
		goto a
	}
	d = g
	e = h
	j = b
b:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if k != l {
		goto c
	}
	n = 1
	o = j + -1
	if o != 0 {
		d = d + n
		e = e + n
		j = o
		goto b
	}
	f = c
a:
	return base.B2i32(f == 0)
c:
	f = k - l
	goto a
}
func Fn20357(m *base.Module, l0 int32) int32 {
	var k u
	a := m.M
	var l, g, n, d, c, o, h, e, j, f, q, r i
	_ = r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l == 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(n)
	d = g + 4
b:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = 0
	e = c & 2147483647
	if e == 1 {
		goto c
	}
	j = c + -1
d:
	if e == 2147483647 {
		goto e
	}
	f = j
f:
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != q {
		goto b
	}
	if f != 0 {
		goto a
	}
	if o != 0 {
		goto g
	}
	if -1 < c {
		goto a
	}
g:
	r = Fn9368(m, d, e)
	a = m.M
a:
	return l0
c:
	j = h
	goto d
e:
	f = h
	goto f
}
func Fn20363(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, g, c, h, j, k, d i
	a = 1
	f = Fn12006(m, l0, l1, 0, a, a, 15)
	e = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = a
		goto b
	}
	c = 1
	h = Fn12006(m, l0, l1, c, 2, c, 5)
	e = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = c
		goto b
	}
	k = 1
	*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(k)
	d = 0
b:
	return d
a:
	return 0
}
func Fn20569(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, f, l, n, o, q, r, s, t, g, h i
	var d, w, x, y j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 0
	k = m.G0
	c = k - 32
	g = 16
	e = c + g
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = d
	h = 24
	f = c + h
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = d
	w = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = w
	x = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = x
	y = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = y
	l = Fn20570(m, l0, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn20571(m, l0, l, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn20570(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn20571(m, l0, q, 1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(t)
		return
	}
a:
	return
}
func Fn20570(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f i
	var g j
	b = m.G0
	a = Fn9012(m, 136)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn20580(m, a, l1)
	e = m.ExcPending
	if e == 0 {
		return d
	}
	f = i(m.ExcTag)
	g = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, a, 136)
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(g)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn20573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, f, g, h, d, j, k, l, n i
	_, _ = g, n
	b = l0 + 8
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e&15 != 0 {
		goto a
	}
	c = 0
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if f == c {
		goto b
	}
a:
	g = Fn9547(m, b, 0)
	a = m.M
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	d = h + -1
	*I(p.Add(a, v(u(l1))+124)) = d
	if d != 0 {
		goto c
	}
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	n = Fn9550(m, b)
	a = m.M
	return
d:
	return
}
func Fn20644(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d j
	var a, e, f i
	d = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if j(v(d)>>(uint(base.I64_extend_i32_u(l1))%64))&1 == 0 {
	} else {
		a = l1 + -14
		if 7 < u(a) {
		} else {
			if i(base.Ui32(i(245))>>(uint(a&255)%32))&1 == 0 {
			} else {
				e = *I(p.Add(c, base.MemoryEA(m, v(u(a<<2)), 10214216, 4)))
				f = 0
				*B(p.Add(c, base.MemoryEA(m, v(u(l0+e)), 16, 1))) = b(f)
			}
		}
	}
	return
}
func Fn20731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, k, b, l, c, d, e, f, n, o, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	k = *I(p.Add(a, v(u(l0))+32))
	if k != 0 {
		b = 1
	} else {
		b = 5
	}
	l = *I(p.Add(a, v(u(l0))+28))
	c = l & 2
	if c != 0 {
		d = 10
	} else {
		d = 9
	}
	if c != 0 {
		e = 5
	} else {
		e = 4
	}
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	o = Fn26118(m, g, h, l2, j, b, d, e, f, n, f, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	return base.B2i32(o == 0)
}
func Fn20947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j i
	c = Fn20944(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if c != 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1024, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 512, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
		*I(p.Add(a, v(u(b))+512)) = f | g
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 516, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, v(u(b))+516)) = h | j
	}
	return c
}
func Fn21040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f i
	_ = e
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 81280
	Fn52178(m, 1235, 0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn9646(m, l0, 9359917)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn21390(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, c, d, g i
	var h j
	e = Fn9478(m, l1)
	a = m.M
	b = Fn7949(m, l2, 0, l1, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	*J(p.Add(a, u(b))) = 0
	c = 8
	d = b + c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = g
	*I(p.Add(a, u(d))) = 0
	return
}
func Fn21420(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10230912
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		c = Fn9550(m, b+3268)
		a = m.M
	}
	return l0
}
func Fn21501(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, b, h, d, e, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	b = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14776228, 4)))
	j = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = j
	*I(p.Add(a, v(u(b))+44)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = d
	return d
}
func Fn21504(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10230660
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+36)) = c
		*B(p.Add(a, v(u(l0))+40)) = b(c)
		e = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, e)
		a = m.M
	}
	Fn9018(m, l0, 48)
	a = m.M
	return
}
func Fn21609(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, a, e, c, f i
	b = l0 + 4
	a = -32
a:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[12]))), 0, 4)))
	c = Fn21561(m, l1, b, e)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	if a != 0 {
		b = b + 12
		a = a + 4
		goto a
	}
c:
	return c
b:
	return 0
}
func Fn21682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, j, k, d, l, n, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4)))
	c = l0 + g
	if l1 == 0 {
	} else {
		h = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(h)
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+-16)), 0, 4)))
	d = c + k
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if l != 0 {
		e = 0
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		e = n
	}
	return e
}
func Fn21756(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, a, e, c, f i
	b = l0 + 8
	a = -32
a:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[12]))), 0, 4)))
	c = Fn21561(m, l1, b, e)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	if a != 0 {
		b = b + 12
		a = a + 4
		goto a
	}
c:
	return c
b:
	return 0
}
func Fn21761(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, a, e, c, f i
	b = l0 + 4
	a = -32
a:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[12]))), 0, 4)))
	c = Fn21561(m, l1, b, e)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	if a != 0 {
		b = b + 12
		a = a + 4
		goto a
	}
c:
	return c
b:
	return 0
}
func Fn21772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, d, k, l, e i
	_ = f
	if l1 == 0 {
		goto a
	}
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(c)
	f = Fn21551(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-16)), 0, 4)))
	d = l0 + 132 + j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if k != 0 {
		e = 0
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = l
c:
	return e
b:
	return 0
}
func Fn21778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, d, k, l, e i
	_ = f
	if l1 == 0 {
		goto a
	}
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(c)
	f = Fn21551(m, l0+-132, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-16)), 0, 4)))
	d = l0 + j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if k != 0 {
		e = 0
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = l
c:
	return e
b:
	return 0
}
func Fn21808(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, a, e, c, f i
	b = l0 + 8
	a = -32
a:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[12]))), 0, 4)))
	c = Fn21561(m, l1, b, e)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	if a != 0 {
		b = b + 12
		a = a + 4
		goto a
	}
c:
	return c
b:
	return 0
}
func Fn21813(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, a, e, c, f i
	b = l0 + 4
	a = -32
a:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[12]))), 0, 4)))
	c = Fn21561(m, l1, b, e)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	if a != 0 {
		b = b + 12
		a = a + 4
		goto a
	}
c:
	return c
b:
	return 0
}
func Fn21822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, j, k i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if d != 1 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b = 0
	Fn20661(m, e, 10242896, 369366, 4, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	c = l0 + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
b:
	return 0
}
func Fn21978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, b, l, c i
	d = Fn13023(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		c = 1
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	k = *I(p.Add(a, v(u(l0))+120))
	b = Fn19392(m, f, g, h, j, k, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	c = base.B2i32(b == 0)
b:
	return c
a:
	return 0
}
func Fn22170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f i
	if l1 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				Fn22177(m, b+8)
				a = m.M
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
		e = *I(p.Add(a, u(l1)))
		f = 0
		*I(p.Add(a, u(l1))) = f
		if e == f {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		Fn9018(m, l1, 44)
		a = m.M
	}
	return
}
func Fn22179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	b = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		return 131
	}
	Fn14698(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn22212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn14594(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 << 2
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn22214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c i
	b = Fn22209(m, l0, l1, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		c = b
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 73, 1))))
	if e != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+64))
	if f == 4 {
		goto c
	}
	g = Fn22210(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	return c
a:
	return 0
c:
	j = Fn22211(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn22315(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if b == 0 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		if c == 0 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
	}
	return l0
}
func Fn22402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = f, h
	b = i(u(l1+9) >> 3)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = b
	c = b + 1
	d = *I(p.Add(a, v(u(l0))+16))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(c) < u(e) {
		goto a
	}
	f = Fn28750(m, d, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = Fn22374(m, l0, l1, l2, l3)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
b:
	return 0
}
func Fn22417(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10269072
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+32)) = c
		*B(p.Add(a, v(u(l0))+36)) = b(c)
		e = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, e)
		a = m.M
	}
	Fn9018(m, l0, 72)
	a = m.M
	return
}
func Fn22420(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10269072
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+32)) = c
		*B(p.Add(a, v(u(l0))+36)) = b(c)
		e = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, e)
		a = m.M
	}
	Fn9018(m, l0, 76)
	a = m.M
	return
}
func Fn22835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn22841(m *base.Module, l0 int32) {
	a := m.M
	var h, c, e, d, j, k, b, f, g, l, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if h == 0 {
		goto a
	}
	c = l0 + 32
	e = l0 + 20
	d = *I(p.Add(a, v(u(l0))+32))
	if e == d+8 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn22842(m, e, j, d+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = l + -1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn22824(m, b+8, n)
	a = m.M
	Fn9018(m, b, 20)
	a = m.M
a:
	return
c:
	return
}
func Fn22843(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, g, f, b, h, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = g + -1
	f = c + 8
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if b == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn22824(m, f, h)
		a = m.M
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn22824(m, f, j)
		a = m.M
		k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < k {
		} else {
			l = *I(p.Add(a, v(u(b))+16))
			n = *I(p.Add(a, v(u(b))+24))
			Fn9018(m, l, n&2147483647)
			a = m.M
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	Fn9018(m, c, 20)
	a = m.M
	return
}
func Fn23050(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h i
	var k, l, n j
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G0
	c = e - 16
	m.G0 = c
	if b == 0 {
	} else {
		f = Fn9092(m, 0, c)
		a = m.M
		k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		h = base.I32_div_s(g, i(1000))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_extend_i32_s(h)
	}
	m.G0 = c + 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = l*1000000 + n
	m.G0 = b + 16
	return
}
func Fn23167(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10275044
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9686480
	d = Fn8423(m, l0+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l0
}
func Fn23807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	return
}
func Fn23811(m *base.Module) int32 {
	a := m.M
	var c, b, e, f, g, h, j, k, l, d i
	c = 0
	b = Fn26321(m, c, 14776684, 9)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		d = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = m.T0[h].(func(*base.Module) i)(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26325(m, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = j
b:
	return d
a:
	return 0
}
func Fn23812(m *base.Module) int32 {
	a := m.M
	var c, b, e, f, g, h, j, k, l, d i
	c = 0
	b = Fn26321(m, c, 14776684, 9)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		d = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	j = m.T0[h].(func(*base.Module) i)(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26325(m, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = j
b:
	return d
a:
	return 0
}
func Fn23813(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = Fn26321(m, 0, 14776684, 9)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		return 1
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn26325(m, 0, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return g
	}
a:
	return 0
}
func Fn23814(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = Fn26321(m, 0, 14776684, 9)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		return 1
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn26325(m, 0, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return g
	}
a:
	return 0
}
func Fn23815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = Fn26321(m, 0, 14776684, 9)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		return 1
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn26325(m, 0, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return g
	}
a:
	return 0
}
func Fn23816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = Fn26321(m, 0, 14776684, 9)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		return 1
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn26325(m, 0, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return g
	}
a:
	return 0
}
func Fn23817(m *base.Module) int32 {
	a := m.M
	var c, b, e, f, g, h, j, k, l, d i
	c = 0
	b = Fn26321(m, c, 14776684, 9)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		d = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	j = m.T0[h].(func(*base.Module) i)(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26325(m, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = j
b:
	return d
a:
	return 0
}
func Fn23893(m *base.Module) {
	a := m.M
	var l, n, o, q, c, f, r, g, s, t, v, w, x, y, d, h i
	var z, j, A, e, C, D i
	_, _, _, _, _ = r, t, x, z, C
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17902576, 4)))
	if n == l {
		goto a
	}
	o = 0
	q = *I(p.Add(a, k[13]))
	if q == o {
		goto b
	}
	c = 18362016
	f = 0
c:
	r = Fn9546(m, c)
	a = m.M
	g = f + 1
	s = *I(p.Add(a, k[13]))
	if u(g) < u(s) {
		c = c + 56
		f = g
		goto c
	}
b:
	t = Fn9546(m, 17903192)
	a = m.M
	v = 0
	w = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17903180, 1))) = b(w)
	x = Fn9550(m, 17903192)
	a = m.M
	y = *I(p.Add(a, k[13]))
	if y == v {
		goto d
	}
	d = 18362016
	h = 0
e:
	z = Fn9550(m, d)
	a = m.M
	j = h + 1
	A = *I(p.Add(a, k[13]))
	if u(j) < u(A) {
		d = d + 56
		h = j
		goto e
	}
d:
	e = 0
	C = Fn23894(m, e, e, e, 31536000)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
a:
	return
f:
	return
}
func Fn23922(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, U, V, f, W, q, r, g, d, b, h, j, s, X, t, w i
	var x, k, y, z, A, C, D, E, F, Y, G, H, Z, J, K, L i
	var l, N, O, P, Q, R, T, aa, ab, ac, ad, e, c, n i
	o = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	V = Fn9471(m, 542566, U)
	a = m.M
	if V != 0 {
		n = o
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	W = Fn9471(m, f, 166097)
	a = m.M
	if W == 0 {
		n = o
		goto c
	}
	q = 545126
	r = i(*S(p.Add(a, base.MemoryEA(m, 545126, 0, 1))))
	g = r & 255
	if g != 0 {
		goto d
	}
	c = f
a:
	n = base.B2i32(c == 0)
c:
	return n
d:
	d = 0
	b = Fn9469(m, f, r)
	a = m.M
	if b == d {
		e = d
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, 545126, 1, 1))))
	if h != 0 {
		goto e
	}
	c = b
	goto a
b:
	c = e
	goto a
e:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if j == 0 {
		e = d
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, 545126, 2, 1))))
	if s != 0 {
		goto f
	}
	X = i(*B(p.Add(a, u(b))))
	t = 8
	w = X<<(uint(t)%32) | j
	x = g<<(uint(t)%32) | h
	if w != x {
		goto g
	}
	c = b
	goto a
f:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if F == 0 {
		e = d
		goto b
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, 545126, 3, 1))))
	if Y != 0 {
		goto h
	}
	G = 8
	H = 16
	Z = i(*B(p.Add(a, u(b))))
	J = 24
	K = F<<(uint(G)%32) | j<<(uint(H)%32) | Z<<(uint(J)%32)
	L = h<<(uint(H)%32) | g<<(uint(J)%32) | s<<(uint(G)%32)
	if K != L {
		goto i
	}
	c = b
	goto a
g:
	k = b
	y = w
j:
	z = k + 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+2)), 0, 1))))
	C = A & 255
	if C == 0 {
		goto k
	}
	D = y<<8&65280 | C
	if D != x {
		k = z
		y = D
		goto j
	}
k:
	if A&255 != 0 {
		goto l
	}
	E = 0
m:
	c = E
	goto a
l:
	E = z
	goto m
h:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if aa == 0 {
		e = d
		goto b
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, 545126, 4, 1))))
	if ab != 0 {
		goto n
	}
	ac = Fn9490(m, b, q)
	a = m.M
	c = ac
	goto a
i:
	l = b
	N = K
o:
	O = l + 1
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+3)), 0, 1))))
	Q = P & 255
	if Q == 0 {
		goto p
	}
	R = (N | Q) << 8
	if R != L {
		l = O
		N = R
		goto o
	}
p:
	if P&255 != 0 {
		goto q
	}
	T = 0
r:
	c = T
	goto a
q:
	T = O
	goto r
n:
	ad = Fn9491(m, b, q)
	a = m.M
	e = ad
	goto b
}
func Fn23966(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g i
	b = 0
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	if c == b {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn23923(m, e, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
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
func Fn24052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, k, l, d, n, o, e i
	b = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = Fn15145(m, l1, 262144, f, g, b, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		e = b
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	d = 0
	n = Fn15133(m, l1, 1, l, d, -1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	return e
a:
	return 0
}
func Fn24233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn24234(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 << 2
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn24925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	Fn24900(m, l0, l1, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn24935(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	Fn24900(m, l0, 25, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn24936(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	Fn24900(m, l0, 26, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn24937(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	Fn24900(m, l0, 27, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn24974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	Fn24900(m, l0+-8, l1, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn24982(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	Fn24900(m, l0+-8, 25, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn24983(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	Fn24900(m, l0+-8, 26, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn24984(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	Fn24900(m, l0+-8, 27, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn25010(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, b, d, e, f, l, c, g i
	h = m.G0
	Fn25017(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		m.ExcPending = 0
		m.G0 = h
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
		b = l0 + 4
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if d == 0 {
		} else {
			e = 0
			*I(p.Add(a, u(b))) = e
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
			f = 18399584
			*I(p.Add(a, v(u(b))+8)) = f
			*I(p.Add(a, v(u(b))+4)) = f
			l = *I(p.Add(a, v(u(b))+16))
			*I(p.Add(a, v(u(b))+12)) = l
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
		return l0
	}
}
func Fn25301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, d, g, e, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	b = f
	d = c * 36
b:
	Fn13799(m, b, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	e = d + -36
	if e != 0 {
		b = b + 36
		d = e
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	return base.B2i32(j == 3)
c:
	return 0
}
func Fn25367(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, l, n, f, o, q, g, h, j, r, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4344, 4)))
	if d == 0 {
		goto b
	}
	c = d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	if l == 0 {
		goto d
	}
	Fn25358(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	f = *I(p.Add(a, u(c)))
	if f != 0 {
		c = f
		goto c
	}
b:
	b = l0 + i(k[14])
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if o == 0 {
		goto f
	}
	q = *I(p.Add(a, v(u(b))+12))
	Fn24112(m, l0+4332, q)
	a = m.M
	g = 0
	*I(p.Add(a, v(u(b))+12)) = g
	h = *I(p.Add(a, v(u(b))+4))
	if h == g {
		goto a
	}
	j = h << 2
	if j == 0 {
		goto a
	}
	r = *I(p.Add(a, u(b)))
	base.MemoryFill(m, r, i(0), j)
a:
	*I(p.Add(a, v(u(b))+20)) = 0
f:
	return
e:
	return
}
func Fn25465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, d, k, c, e, l, n, o, q, r, s i
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = g
	d = Fn13858(m, l1+4, l3+1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = d
	if d == 0 {
	} else {
		*I(p.Add(a, u(l0))) = l1
		c = 0
		*I(p.Add(a, v(u(l0))+12)) = c
		*J(p.Add(a, v(u(l0))+4)) = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
		*B(p.Add(a, v(u(l0))+88)) = b(c)
		*I(p.Add(a, v(u(l0))+84)) = c
		*I(p.Add(a, v(u(l0))+76)) = c
		f = 0
		*J(p.Add(a, v(u(l0))+68)) = f
		e = 1
		*B(p.Add(a, v(u(l0))+56)) = b(e)
		*I(p.Add(a, v(u(l0))+52)) = l3
		*I(p.Add(a, v(u(l0))+48)) = l2
		*J(p.Add(a, v(u(l0))+36)) = f
		*I(p.Add(a, v(u(l0))+32)) = l2
		*B(p.Add(a, v(u(l0))+24)) = b(c)
		*I(p.Add(a, v(u(l0))+20)) = 17903592
		*I(p.Add(a, v(u(l0))+44)) = l2 + l3
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
		*I(p.Add(a, v(u(l0))+16)) = l
		*I(p.Add(a, v(u(l0))+100)) = c
		*I(p.Add(a, v(u(l0))+116)) = c
		n = *I(p.Add(a, v(u(l0))+60))
		*I(p.Add(a, v(u(l0))+64)) = n
		o = *I(p.Add(a, u(l0)))
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1432, 1))))
		r = 256
		*H(p.Add(a, v(u(l0))+98)) = h(r)
		s = i(u(q)>>3) & e
		*B(p.Add(a, v(u(l0))+97)) = b(s)
	}
	return base.B2i32(d == 0)
}
func Fn25636(m *base.Module) {
	var g u
	a := m.M
	var h, d, j, e, k, l, n, o, q, r, s, f, c, t, v, w i
	_, _, _, _ = l, r, v, w
	h = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17904664, 1))) = b(h)
	d = 17904668
	j = i(*B(p.Add(a, base.MemoryEA(m, 17904668, 0, 1))))
	if j&15 != 0 {
		goto b
	}
	e = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if k == e {
		goto c
	}
b:
	l = Fn9547(m, d, 0)
	a = m.M
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 17904665, 1))))
	if n != 1 {
		goto a
	}
	o = 17904696
	q = *I(p.Add(a, base.MemoryEA(m, 17904696, 0, 4)))
	if q != 0 {
		goto d
	}
	r = Fn9521(m, o, 1)
	a = m.M
a:
	w = Fn9550(m, 17904668)
	a = m.M
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, 17904696, 12, 4)))
	if s == 0 {
		goto e
	}
	f = 17904704
f:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 17904704, 0, 4)))
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(c), base.Ui32(c+1)))
	if c != t {
		goto f
	}
	v = Fn9368(m, f, 1)
	a = m.M
e:
	goto a
}
func Fn25718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, c, r, s, t, j, d, e, w, x, y, z, A, B, C i
	var f, g, h, D, E, F, G, k, H, J, l, n, o i
	q = m.G0
	b = q - 16
	m.G0 = b
	c = Fn25717(m, l1, l0, b+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if c == 0 {
		o = l0
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1708, 4)))
	if j == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if e == -2 {
		goto a
	}
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+e<<2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	if u(B) < 4 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	f = c + 164
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h != 0 {
		goto f
	}
	n = 0
g:
	o = n
e:
	m.G0 = b + 16
	return o
d:
	return 0
c:
	n = l
	goto g
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	l = J
	goto c
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 156, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1708, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if k < e {
		f = g
		goto b
	}
	if C < k {
		f = g
		goto b
	}
	l = h
	goto c
}
func Fn26101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, j, k, c i
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1184, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1712, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))))
	if f&1 == 0 {
		c = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6340, 4)))
	if g != 0 {
		c = b
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+1072))
	j = Fn44783(m, d, h, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = j ^ 1
a:
	return c
b:
	return 0
}
func Fn26203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	e = *I(p.Add(a, v(u(l0))+204))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = *I(p.Add(a, v(u(l0))+68))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 256, 4)))
	c = m.T0[h].(func(*base.Module, i, i) i)(m, b, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	k = base.I32_rem_u_s(c, d)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = base.I64_extend_i32_u(c)
	return 0
}
func Fn26316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, j, d, k, l, e, f, n i
	_, _ = j, n
	b = 17906692
	g = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if g&15 != 0 {
		goto a
	}
	c = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if h == c {
		goto b
	}
a:
	j = Fn9547(m, b, 0)
	a = m.M
b:
	d = Fn26317(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if d != 0 {
		goto d
	}
	f = 1
e:
	n = Fn9550(m, 17906692)
	a = m.M
	return f
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l == 8 {
		goto f
	}
	e = 2
g:
	f = e
	goto e
c:
	return 0
f:
	e = 0
	goto g
}
func Fn26320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, j, k, l, n i
	_, _ = h, n
	if l0 != 0 {
		goto a
	}
	b = 0
b:
	c = 17906692
	f = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if f&15 != 0 {
		goto c
	}
	d = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if g == d {
		goto d
	}
c:
	h = Fn9547(m, c, 0)
	a = m.M
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn26318(m, b, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	n = Fn9550(m, 17906692)
	a = m.M
	return k
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	b = e
	goto b
e:
	return 0
}
func Fn26447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == 0 {
		goto a
	}
	Fn24174(m, l1, l0+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if f != 1 {
		goto a
	}
	c = 0
	*I(p.Add(a, v(u(l0))+24)) = c
	*B(p.Add(a, v(u(l0))+28)) = b(c)
	g = *I(p.Add(a, v(u(l0))+12))
	Fn9058(m, g)
	a = m.M
	*J(p.Add(a, v(u(l0))+12)) = 0
a:
	return
b:
	return
}
func Fn26454(m *base.Module, l0 int32) {
	a := m.M
	var l, n, f, e, t, w, g, x, h, c, o, y, q, k, d, z i
	var A, C, D, E, F, G, r, s i
	var H, K, L, N j
	_, _, _ = D, E, F
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+24))
	f = n
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if u(t) < 256 {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 1))))
	if w != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(e))+36)) = g
	*B(p.Add(a, v(u(e))+40)) = b(g)
	x = *I(p.Add(a, v(u(e))+24))
	Fn9058(m, x)
	a = m.M
	*I(p.Add(a, v(u(e))+24)) = g
c:
	*I(p.Add(a, v(u(e))+28)) = 0
d:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = h
	*I(p.Add(a, v(u(e))+120)) = h
	*I(p.Add(a, v(u(e))+240)) = 243
	*B(p.Add(a, v(u(e))+106)) = b(h)
	c = *I(p.Add(a, u(f)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4)))
	if o == 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(c))+280))
	q = o << 2
	k = y
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	z = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4))) = z
	A = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4))) = A
	H = *J(p.Add(a, v(u(c))+256))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 256, 8))) = H
	base.MemoryCopy(m, d+192, c+192, i(40))
	K = *J(p.Add(a, v(u(c))+236))
	*J(p.Add(a, v(u(d))+236)) = K
	C = i(*B(p.Add(a, v(u(c))+244)))
	*B(p.Add(a, v(u(d))+244)) = b(C)
	L = *J(p.Add(a, v(u(c))+248))
	*J(p.Add(a, v(u(d))+248)) = L
	D = Fn9901(m, d+136, c+136)
	a = m.M
	E = Fn9992(m, d+24, c+24)
	a = m.M
	F = Fn9992(m, d+116, c+116)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 4))) = G
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8)))
	*J(p.Add(a, v(u(d))+44)) = N
	r = q + -4
	if r != 0 {
		q = r
		k = k + 4
		goto f
	}
e:
	s = f + 4
	if u(s) < u(n+l<<2) {
		f = s
		goto b
	}
a:
	return
}
func Fn26472(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 10269072
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+60)) = c
		*B(p.Add(a, v(u(l0))+64)) = b(c)
		e = *I(p.Add(a, v(u(l0))+48))
		Fn9058(m, e)
		a = m.M
	}
	Fn9018(m, l0, 104)
	a = m.M
	return
}
func Fn26495(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, d, h, e, j, f i
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if b < c {
		goto a
	}
	d = b
b:
	switch d {
	case 0:
		f = c
		goto c
	case 1:
		goto d
	default:
	}
	f = 1
c:
	return f
d:
	h = *I(p.Add(a, u(l0)))
	if b < 0 {
		goto e
	}
	e = l0
f:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	return base.B2i32(j&223 != 78)
a:
	d = g
	goto b
e:
	e = h
	goto f
}
func Fn26496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn26645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	_, _, _ = e, j, l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto b
	}
	e = Fn28764(m, l2, 1498144, 12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = Fn28763(m, l2, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn28764(m, l2, 1498852, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn26678(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, d, h, e, j, f, k, l, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if c != 0 {
		b = c
		goto a
	}
	d = Fn26677(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	return 0
a:
	return b
c:
	e = 0
	j = *I(p.Add(a, v(u(l0))+228))
	f = Fn14657(m, j, d, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == 0 {
		b = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	b = l
	goto a
b:
	return 0
}
func Fn26695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, c, b, j, k, l, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	Fn25551(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if c == 0 {
		goto b
	}
	b = c
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 392, 4)))
	m.T0[k].(func(*base.Module, i))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if d != 0 {
		b = d
		goto c
	}
b:
	return 0
a:
	return 0
}
func Fn26853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 351953
	*I(p.Add(b, u(a))) = 803641
	Fn52178(m, 1289, 0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = a + 16
	return 1
}
func Fn26856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 1))))
	if e != 0 {
		goto b
	}
	f = Fn15245(m, l1, 256)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		return 1
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if b != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	c = 0
	j = Fn15133(m, l1, 1, b, c, -1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn26958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 351953
	*I(p.Add(b, u(a))) = 935667
	Fn52178(m, 1289, 0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = a + 16
	return 1
}
func Fn27111(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if e&-3 != 1 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	Fn15036(m, f, 9)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn27418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto a
	}
	b = c
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4)))
	if e == 0 {
		goto b
	}
	f = Fn26751(m, b, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if f == 0 {
		goto b
	}
	return 1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	return 0
b:
	d = *I(p.Add(a, v(u(b))+520))
	if d != 0 {
		b = d
		goto c
	}
	goto a
d:
	return 0
}
func Fn27420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 620, 4)))
			if e == 0 {
			} else {
				*I(p.Add(a, v(u(d))+616)) = e
			}
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
			if f != 0 {
				b = f
				continue
			}
			break
			break
		}
	}
	Fn27398(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn27728(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, d, e, f, g, h, j, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	d = *I(p.Add(a, v(u(l0))+1024))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1096, 4)))
	if e != 2 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 4)))
		h = *I(p.Add(a, v(u(b))+632))
		j = *I(p.Add(a, v(u(b))+636))
		c = g + h + j
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 652, 4)))
		c = f
	}
	return base.I64_extend_i32_u(c)
}
func Fn27955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	f = Fn26320(m, l1, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = f
	m.G0 = b + 16
	return
}
func Fn28074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 1 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = 0
	*I(p.Add(a, v(u(l1))+12)) = c
	if b == c {
		goto a
	}
	Fn9058(m, b)
	a = m.M
a:
	Fn9058(m, l1)
	a = m.M
c:
	return
b:
	if l1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn28117(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, n, b, g, h, j, k, o, c, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
	} else {
		e = 0
		*I(p.Add(a, u(l0))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
		f = 18399584
		*I(p.Add(a, v(u(l0))+8)) = f
		*I(p.Add(a, v(u(l0))+4)) = f
		n = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+12)) = n
		b = d
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9058(m, b)
			a = m.M
			if g != 0 {
				b = g
				continue
			}
			break
			break
		}
	}
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
	} else {
		j = 0
		*I(p.Add(a, u(l0))) = j
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = j
		k = 18399584
		*I(p.Add(a, v(u(l0))+8)) = k
		*I(p.Add(a, v(u(l0))+4)) = k
		o = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+12)) = o
		c = h
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if l != 0 {
				c = l
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn28174(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, e, b, f, q, g, c, h, r, j, k, d, l, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if o == 2 {
		e = *I(p.Add(a, v(u(l0))+184))
		if e != 0 {
			b = e
			f = 0
			for {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 432, 4)))
				if q == 2 {
					g = *I(p.Add(a, v(u(b))+184))
					if g != 0 {
						c = g
						h = 0
						for {
							r = Fn28174(m, c)
							a = m.M
							j = r + h
							k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
							if k != 0 {
								c = k
								h = j
								continue
							}
							break
							break
						}
						d = j
					} else {
						d = 0
					}
				} else {
					d = 1
				}
				l = d + f
				n = *I(p.Add(a, u(b)))
				if n != 0 {
					b = n
					f = l
					continue
				}
				break
				break
			}
			return l
		}
		return 0
	}
	return 1
}
func Fn28367(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, h, j, l, e, f i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18365744, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+8))
				l = *I(p.Add(a, v(u(b))+16))
				Fn9018(m, j, l&2147483647)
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
	e = 0
	f = *I(p.Add(a, k[16]))
	*I(p.Add(a, k[16])) = e
	if f == e {
	} else {
		Fn9058(m, f)
		a = m.M
	}
	return
}
func Fn28396(m *base.Module) {
	a := m.M
	var g, c, b, d, h, j, l, e, f i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18365744, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+8))
				l = *I(p.Add(a, v(u(b))+16))
				Fn9018(m, j, l&2147483647)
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
	e = 0
	f = *I(p.Add(a, k[16]))
	*I(p.Add(a, k[16])) = e
	if f == e {
	} else {
		Fn9058(m, f)
		a = m.M
	}
	return
}
func Fn28530(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10834024
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn28508(m, l0+56, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, v(u(l0))+56))
	c = 0
	*I(p.Add(a, v(u(l0))+56)) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn28825(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	e = Fn28826(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = e + 92
c:
	*I(p.Add(a, v(u(l0))+4)) = c
	return
a:
	g = Fn28827(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
b:
	return
}
func Fn28833(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j i
	_ = h
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if d != 1 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+88))
	c = 0
	*I(p.Add(a, v(u(l0))+88)) = c
	if b == c {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	h = Fn17281(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn28864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, c, s, d, t, w, j, e, f, g, k, l, n, o, q i
	var h i
	_ = s
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	s = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = c
c:
	if b != d {
		return base.B2i32(u(b) < u(d))
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, u(l2)))
	if c < 0 {
		goto d
	}
	j = l2
e:
	e = 0
	if b == e {
		h = e
		goto a
	}
	f = t
	g = j
	k = b
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if l != n {
		goto g
	}
	o = 1
	q = k + -1
	if q != 0 {
		f = f + o
		g = g + o
		k = q
		goto f
	}
	h = e
a:
	return i(u(h) >> 31)
b:
	d = r
	goto c
d:
	j = w
	goto e
g:
	h = l - n
	goto a
}
func Fn28865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, b, h, t, j, w, d, e, f, k, l, n, o, q i
	var g i
	_ = s
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	s = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	b = c
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b != h {
		return base.B2i32(u(b) < u(h))
	}
	t = *I(p.Add(a, u(l1)))
	if c < 0 {
		goto d
	}
	j = l1
e:
	w = *I(p.Add(a, u(l2)))
	d = 0
	if b == d {
		g = d
		goto a
	}
	e = j
	f = w
	k = b
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if l != n {
		goto g
	}
	o = 1
	q = k + -1
	if q != 0 {
		e = e + o
		f = f + o
		k = q
		goto f
	}
	g = d
a:
	return i(u(g) >> 31)
b:
	b = r
	goto c
d:
	j = t
	goto e
g:
	g = l - n
	goto a
}
func Fn29037(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f i
	var c j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = c
	*J(p.Add(b, u(a))) = c
	e = Fn65173(m, a, 2, 1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn29042(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f i
	var c j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = c
	*J(p.Add(b, u(a))) = c
	e = Fn65173(m, a, 1, 0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn29064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = l2
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if c != 0 {
		goto c
	}
	h = *J(p.Add(a, v(u(l0))+80))
	Fn29063(m, l0, l1, h)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
c:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if e != 0 {
		goto a
	}
	k = *J(p.Add(a, v(u(l0))+88))
	Fn29063(m, l0, l1, k)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	return g
b:
	return 0
}
func Fn29147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, f, g, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if c == 0 {
	} else {
		a = 0
		for {
			d = l2 + a
			f = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
			g = *I(p.Add(b, base.MemoryEA(m, v(u(c+12+a)), 0, 4)))
			*I(p.Add(b, u(d))) = f | g
			e = a + 4
			if e != 52 {
				a = e
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn29229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn29296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, h, r, c, s, j, e, k, l, n, t, f, w, x i
	var o i
	var y, z, A, B, C, E, F, G, H, I d
	q = m.G0
	b = q - 32
	m.G0 = b
	g = 16
	h = b + g
	r = m.G0
	c = r - g
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, u(c))) = z
	Fn29842(m, c+8, c)
	a = m.M
	A = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = A
	B = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = B
	m.G0 = c + g
	s = m.G0
	j = 16
	e = s - j
	m.G0 = e
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(e))) = E
	Fn29842(m, e+8, e)
	a = m.M
	F = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	G = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = G
	m.G0 = e + j
	k = 16
	l = b + k
	n = 0
	t = m.G0
	f = t - k
	m.G0 = f
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = H
	I = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(f))) = I
	w = Fn29370(m, f+8, f)
	a = m.M
	if w == n {
		o = n
	} else {
		x = Fn29841(m, l, b)
		a = m.M
		o = x
	}
	m.G0 = f + 16
	m.G0 = b + 32
	return o
}
func Fn29440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	m.G0 = a + 16
	return h
}
func Fn29453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, e, f, g i
	var h, t, j, k, l, n, w, o, q, r d
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = b + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	j = d(1)
	k = base.F64_abs(h)
	if base.F64_lt(k, j) != 0 {
		l = j
	} else {
		l = k
	}
	*D(p.Add(a, u(e))) = base.F64_sub(h, base.F64_mul(t, l))
	Fn29475(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = l0
	f = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	w = *D(p.Add(a, u(l1)))
	o = d(1)
	q = base.F64_abs(n)
	if base.F64_lt(q, o) != 0 {
		r = o
	} else {
		r = q
	}
	*D(p.Add(a, v(u(g))+16)) = base.F64_add(n, base.F64_mul(w, r))
	Fn29476(m, f)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn29486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b i
	var e, f, g, h, j, k, l, n d
	c = 1
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_lt(e, f) != 0 {
		b = c
	} else {
		g = *D(p.Add(a, u(l0)))
		h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
		if base.F64_gt(g, h) != 0 {
			b = c
		} else {
			j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
			k = *D(p.Add(a, v(u(l1))+8))
			if base.F64_lt(j, k) != 0 {
				b = c
			} else {
				l = *D(p.Add(a, v(u(l0))+8))
				n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
				if base.F64_gt(l, n) != 0 {
					b = c
				} else {
					b = 0
				}
			}
		}
	}
	return b
}
func Fn29510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, e i
	var g, h, j, k, l, n d
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(b))) = h
	switch l0 + 1 {
	case 0:
		goto b
	default:
		c = 0
	case 2:
		goto c
	}
a:
	e = c
d:
	m.G0 = b + 16
	return e
b:
	l = *D(p.Add(a, u(b)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	c = base.F64_gt(l, n)
	goto a
c:
	j = *D(p.Add(a, u(b)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_lt(j, k) != 0 {
		c = 1
		goto a
	}
	e = 0
	goto d
}
func Fn29646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h i
	var j, c, e, f, k, g d
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(h)
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	e = base.F64_sub(j, c)
	*D(p.Add(a, v(u(l0))+8)) = e
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	g = base.F64_sub(f, k)
	*D(p.Add(a, u(l0))) = g
	*D(p.Add(a, v(u(l0))+16)) = base.F64_sub(base.F64_mul(c, base.F64_neg(g)), base.F64_mul(e, f))
	return
}
func Fn29649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	m.G0 = a + 16
	return h
}
func Fn29652(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	m.G0 = a + 16
	return h
}
func Fn29685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, s, h, j, t, b, w, x, k, l, n, y, z i
	var A, o i
	var B, C, E, F, q, r d
	f = 0
	g = 56
	c = l0 + g
	e = l1 + g
	B = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, C)), d(50)) == f {
		h = f
		goto a
	}
	s = Fn29690(m, c, e)
	a = m.M
	h = s
a:
	if h == 0 {
		goto b
	}
	j = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = F
	w = Fn29370(m, b+8, b)
	a = m.M
	if w == j {
		k = j
		goto c
	}
	x = Fn29652(m, l0, l1)
	a = m.M
	k = x
c:
	m.G0 = b + 16
	if k != 0 {
		l = 18367501
		n = 32
		y = Fn29689(m, l, l0+n)
		a = m.M
		z = Fn29689(m, l, l1+n)
		a = m.M
		return base.B2i32(y < z)
	}
b:
	q = *D(p.Add(a, v(u(c))+16))
	r = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, r)), d(50)) == 0 {
		goto d
	}
	A = Fn29607(m, c, e)
	a = m.M
	o = A
e:
	return o
d:
	o = base.F64_lt(q, r)
	goto e
}
func Fn29723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, s, h, j, t, b, w, x, k, l, n, y, z i
	var A, o i
	var B, C, E, F, q, r d
	f = 0
	g = 120
	c = l0 + g
	e = l1 + g
	B = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, C)), d(50)) == f {
		h = f
		goto a
	}
	s = Fn29690(m, c, e)
	a = m.M
	h = s
a:
	if h == 0 {
		goto b
	}
	j = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = F
	w = Fn29370(m, b+8, b)
	a = m.M
	if w == j {
		k = j
		goto c
	}
	x = Fn29652(m, l0, l1)
	a = m.M
	k = x
c:
	m.G0 = b + 16
	if k != 0 {
		l = 18367503
		n = 96
		y = Fn29689(m, l, l0+n)
		a = m.M
		z = Fn29689(m, l, l1+n)
		a = m.M
		return base.B2i32(y < z)
	}
b:
	q = *D(p.Add(a, v(u(c))+16))
	r = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, r)), d(50)) == 0 {
		goto d
	}
	A = Fn29607(m, c, e)
	a = m.M
	o = A
e:
	return o
d:
	o = base.F64_lt(q, r)
	goto e
}
func Fn29779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, e, f, g, l, a, n, o, h, j, k i
	var q, r, s, t d
	c = l0
	e = l2
	for {
		if e == 0 {
			break
		}
		f = i(u(e) >> 1)
		g = c + f<<4
		l = m.G0
		a = l - 16
		m.G0 = a
		q = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 8)))
		*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = q
		r = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*D(p.Add(b, u(a))) = r
		n = Fn29370(m, a+8, a)
		b = m.M
		if n == 0 {
			s = *D(p.Add(b, v(u(a))+8))
			t = *D(p.Add(b, u(a)))
			h = base.F64_lt(s, t)
		} else {
			o = Fn29770(m, g, l1)
			b = m.M
			h = o
		}
		m.G0 = a + 16
		if h != 0 {
			j = e + (f ^ -1)
		} else {
			j = f
		}
		if h != 0 {
			k = g + 16
		} else {
			k = c
		}
		c = k
		e = j
		continue
		break
	}
	return c
}
func Fn29804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 178956971 {
		goto a
	}
	Fn29807(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn29808(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*24
		return
	}
b:
	return
}
func Fn29834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, e, f, g, l, a, n, o, h, j, k i
	var q, r, s, t d
	c = l0
	e = l2
	for {
		if e == 0 {
			break
		}
		f = i(u(e) >> 1)
		g = c + f*24
		l = m.G0
		a = l - 16
		m.G0 = a
		q = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 8, 8)))
		*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = q
		r = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(b, u(a))) = r
		n = Fn29370(m, a+8, a)
		b = m.M
		if n == 0 {
			s = *D(p.Add(b, v(u(a))+8))
			t = *D(p.Add(b, u(a)))
			h = base.F64_lt(s, t)
		} else {
			o = Fn29595(m, g, l1)
			b = m.M
			h = o
		}
		m.G0 = a + 16
		if h != 0 {
			j = e + (f ^ -1)
		} else {
			j = f
		}
		if h != 0 {
			k = g + 24
		} else {
			k = c
		}
		c = k
		e = j
		continue
		break
	}
	return c
}
func Fn29841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	m.G0 = a + 16
	return h
}
func Fn29853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, e, f, g i
	var h, t, j, k, l, n, w, o, q, r d
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = b + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	j = d(1)
	k = base.F64_abs(h)
	if base.F64_lt(k, j) != 0 {
		l = j
	} else {
		l = k
	}
	*D(p.Add(a, u(e))) = base.F64_sub(h, base.F64_mul(t, l))
	Fn29962(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = l0
	f = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	w = *D(p.Add(a, u(l1)))
	o = d(1)
	q = base.F64_abs(n)
	if base.F64_lt(q, o) != 0 {
		r = o
	} else {
		r = q
	}
	*D(p.Add(a, v(u(g))+16)) = base.F64_add(n, base.F64_mul(w, r))
	Fn29963(m, f)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn29860(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, h, c, j, e, n, b, o, q i
	var r, s, t, k, f, w, x, g, y d
	l = m.G0
	h = 16
	c = l - h
	m.G0 = c
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(r, s)
	j = 8
	e = c + j
	n = m.G0
	b = n - h
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_abs(t)
	*J(p.Add(a, u(b))) = 4614256656552045848
	o = Fn29370(m, b+j, b)
	a = m.M
	if o != 0 {
		g = d(3.141592653589793)
		goto a
	}
	k = d(3.141592653589793)
	f = *D(p.Add(a, u(e)))
	if base.F64_gt(f, k) == 0 {
		goto c
	}
	w = Fn11973(m, base.F64_add(f, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(e))) = base.F64_add(w, d(-3.141592653589793))
	*J(p.Add(a, v(u(b))+8)) = -4609115380302729960
	q = Fn29370(m, e, b+8)
	a = m.M
	if q != 0 {
		g = k
		goto a
	}
b:
	m.G0 = b + 16
	y = *D(p.Add(a, v(u(c))+8))
	m.G0 = c + 16
	return y
a:
	*D(p.Add(a, u(e))) = g
	goto b
c:
	if base.F64_lt(f, d(-3.141592653589793)) == 0 {
		goto b
	}
	x = Fn11973(m, base.F64_add(f, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	g = base.F64_add(x, d(3.141592653589793))
	goto a
}
func Fn29864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn29887(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn29875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l4+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn29876(m, a, l0, l1, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn29887(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var b, a, c, d, e i
	b = m.G0
	a = b - 64
	m.G0 = a
	Fn29888(m, l1, a, l2)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn29889(m, l0, a+32)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn29890(m, a, l0)
	e = m.ExcPending
	if e == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn29903(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var o, g, h, a, j i
	var q, r, b, c, k, l, f, n d
	o = m.G0
	g = o - 16
	m.G0 = g
	q = *D(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 8)))
	r = *D(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_le(q, r) != 0 {
		j = 1
	} else {
		b = *D(p.Add(e, u(l0)))
		c = *D(p.Add(e, u(l1)))
		if base.F64_eq(b, c) != 0 {
			a = 1
		} else {
			h = 0
			if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
				a = h
			} else {
				if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
					a = h
				} else {
					k = base.F64_abs(c)
					l = base.F64_abs(b)
					if base.F64_lt(l, k) != 0 {
						f = k
					} else {
						f = l
					}
					if base.F64_lt(f, d(1)) != 0 {
						n = d(1)
					} else {
						n = f
					}
					a = base.F64_le(base.F64_abs(base.F64_sub(b, c)), base.F64_mul(n, d(2.220446049250313e-16)))
				}
			}
		}
		j = a
	}
	m.G0 = g + 16
	return j
}
func Fn29911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, j, f, a, g, k, c, l, h i
	var n, o, q, r d
	e = 0
	j = m.G0
	f = 16
	a = j - f
	m.G0 = a
	n = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = n
	o = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(b, u(a))) = o
	g = a + 8
	k = m.G0
	c = k - f
	m.G0 = c
	q = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 8)))
	r = *D(p.Add(b, u(a)))
	if base.F64_lt(q, r) == e {
		h = e
	} else {
		l = Fn29441(m, a, g, c+15)
		b = m.M
		h = l ^ 1
	}
	m.G0 = c + 16
	m.G0 = a + 16
	return h
}
func Fn29912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, j, f, a, g, k, c, l, h i
	var n, o, q, r d
	e = 0
	j = m.G0
	f = 16
	a = j - f
	m.G0 = a
	n = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = n
	o = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(b, u(a))) = o
	g = a + 8
	k = m.G0
	c = k - f
	m.G0 = c
	q = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 8)))
	r = *D(p.Add(b, u(a)))
	if base.F64_lt(q, r) == e {
		h = e
	} else {
		l = Fn29441(m, a, g, c+15)
		b = m.M
		h = l ^ 1
	}
	m.G0 = c + 16
	m.G0 = a + 16
	return h
}
func Fn29939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 536870912 {
		goto a
	}
	Fn29942(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn29943(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1<<3
		return
	}
b:
	return
}
func Fn29994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, s, g, c, t, b, w, h, j, e i
	var x, y, z, A, B, k, C, l, n, o, E, q, r d
	f = 0
	s = m.G0
	g = 16
	c = s - g
	m.G0 = c
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = x
	y = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(c))) = y
	t = m.G0
	b = t - 32
	m.G0 = b
	z = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(b))+16)) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = B
	w = Fn30021(m, b+24, b+g, b+8)
	a = m.M
	if w != 0 {
		e = f
	} else {
		switch l0 + 1 {
		case 0:
			j = b + 8
			o = Fn29860(m, j, b+24)
			a = m.M
			E = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
			*D(p.Add(a, u(b))) = E
			q = Fn29860(m, j, b)
			a = m.M
			r = d(0)
			e = base.F64_le(o, q) & (base.F64_gt(o, r) & base.F64_ge(q, r))
		default:
			e = f
		case 2:
			h = b + 16
			k = Fn29860(m, h, b+24)
			a = m.M
			C = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*D(p.Add(a, u(b))) = C
			l = Fn29860(m, h, b)
			a = m.M
			n = d(0)
			e = base.F64_le(l, n) & base.F64_le(l, k) & base.F64_lt(k, n)
		}
	}
	m.G0 = b + 32
	m.G0 = c + 16
	return e
}
func Fn30018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, h, r, c, s, j, e, k, l, n, t, f, w, x i
	var o i
	var y, z, A, B, C, E, F, G, H, I d
	q = m.G0
	b = q - 32
	m.G0 = b
	g = 16
	h = b + g
	r = m.G0
	c = r - g
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, u(c))) = z
	Fn29842(m, c+8, c)
	a = m.M
	A = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = A
	B = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = B
	m.G0 = c + g
	s = m.G0
	j = 16
	e = s - j
	m.G0 = e
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(e))) = E
	Fn29842(m, e+8, e)
	a = m.M
	F = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	G = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = G
	m.G0 = e + j
	k = 16
	l = b + k
	n = 0
	t = m.G0
	f = t - k
	m.G0 = f
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = H
	I = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(f))) = I
	w = Fn29370(m, f+8, f)
	a = m.M
	if w == n {
		o = n
	} else {
		x = Fn29841(m, l, b)
		a = m.M
		o = x
	}
	m.G0 = f + 16
	m.G0 = b + 32
	return o
}
func Fn30112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, h, r, c, s, j, e, k, l, n, t, f, w, x i
	var o i
	var y, z, A, B, C, E, F, G, H, I d
	q = m.G0
	b = q - 32
	m.G0 = b
	g = 16
	h = b + g
	r = m.G0
	c = r - g
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, u(c))) = z
	Fn29842(m, c+8, c)
	a = m.M
	A = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = A
	B = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = B
	m.G0 = c + g
	s = m.G0
	j = 16
	e = s - j
	m.G0 = e
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(e))) = E
	Fn29842(m, e+8, e)
	a = m.M
	F = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	G = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = G
	m.G0 = e + j
	k = 16
	l = b + k
	n = 0
	t = m.G0
	f = t - k
	m.G0 = f
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = H
	I = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(f))) = I
	w = Fn29370(m, f+8, f)
	a = m.M
	if w == n {
		o = n
	} else {
		x = Fn29841(m, l, b)
		a = m.M
		o = x
	}
	m.G0 = f + 16
	m.G0 = b + 32
	return o
}
func Fn30126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, s, h, t, j, b, k, w, l, n, x, y, z i
	var o i
	var A, B, q, r d
	f = 0
	g = 56
	c = l0 + g
	e = l1 + g
	A = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(A, B)), d(50)) == f {
		h = f
		goto a
	}
	s = Fn29690(m, c, e)
	a = m.M
	h = s
a:
	if h == 0 {
		goto b
	}
	t = m.G0
	j = 32
	b = t - j
	m.G0 = b
	k = b + 16
	Fn29877(m, l0, k)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	w = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if w != 0 {
		l = 18367581
		n = 32
		x = Fn30129(m, l, l0+n)
		a = m.M
		y = Fn30129(m, l, l1+n)
		a = m.M
		return base.B2i32(x < y)
	}
b:
	q = *D(p.Add(a, v(u(c))+16))
	r = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, r)), d(50)) == 0 {
		goto c
	}
	z = Fn29607(m, c, e)
	a = m.M
	o = z
d:
	return o
c:
	o = base.F64_lt(q, r)
	goto d
}
func Fn30161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, s, h, t, j, b, k, w, l, n, x, y, z i
	var o i
	var A, B, q, r d
	f = 0
	g = 120
	c = l0 + g
	e = l1 + g
	A = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(A, B)), d(50)) == f {
		h = f
		goto a
	}
	s = Fn29690(m, c, e)
	a = m.M
	h = s
a:
	if h == 0 {
		goto b
	}
	t = m.G0
	j = 32
	b = t - j
	m.G0 = b
	k = b + 16
	Fn29877(m, l0, k)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	w = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if w != 0 {
		l = 18367583
		n = 96
		x = Fn30129(m, l, l0+n)
		a = m.M
		y = Fn30129(m, l, l1+n)
		a = m.M
		return base.B2i32(x < y)
	}
b:
	q = *D(p.Add(a, v(u(c))+16))
	r = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, r)), d(50)) == 0 {
		goto c
	}
	z = Fn29607(m, c, e)
	a = m.M
	o = z
d:
	return o
c:
	o = base.F64_lt(q, r)
	goto d
}
func Fn30209(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, g, h, e, c, j i
	var k, l d
	f = m.G0
	a = f - 16
	m.G0 = a
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_abs(k)
	l = Fn30212(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*D(p.Add(b, u(a))) = l
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	j = Fn29441(m, a+8, a, c+15)
	b = m.M
	m.G0 = c + e
	m.G0 = a + 16
	return j
}
func Fn30221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c, d, e, h, f, g i
	a = l0
	b = l2
a:
	if b == 0 {
		goto b
	}
	c = i(u(b) >> 1)
	d = a + c<<4
	e = Fn30197(m, d, l1)
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	f = c
e:
	if e != 0 {
		goto f
	}
	g = a
g:
	a = g
	b = f
	goto a
b:
	return a
c:
	return 0
d:
	f = b + (c ^ -1)
	goto e
f:
	g = d + 16
	goto g
}
func Fn30289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d, c, e, f, g i
	d = Fn30292(m, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	if d == 0 {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
		Fn30293(m, l0, l1, l2, l3, e, f, g)
		a = m.M
		return
	}
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(c)
	*I(p.Add(a, u(l0))) = c
	return
}
func Fn30294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, h, r, c, s, j, e, k, l, n, t, f, w, x i
	var o i
	var y, z, A, B, C, E, F, G, H, I d
	q = m.G0
	b = q - 32
	m.G0 = b
	g = 16
	h = b + g
	r = m.G0
	c = r - g
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, u(c))) = z
	Fn29842(m, c+8, c)
	a = m.M
	A = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = A
	B = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = B
	m.G0 = c + g
	s = m.G0
	j = 16
	e = s - j
	m.G0 = e
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(e))) = E
	Fn29842(m, e+8, e)
	a = m.M
	F = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	G = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = G
	m.G0 = e + j
	k = 16
	l = b + k
	n = 0
	t = m.G0
	f = t - k
	m.G0 = f
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = H
	I = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(f))) = I
	w = Fn29370(m, f+8, f)
	a = m.M
	if w == n {
		o = n
	} else {
		x = Fn29841(m, l, b)
		a = m.M
		o = x
	}
	m.G0 = f + 16
	m.G0 = b + 32
	return o
}
func Fn30296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, b, j, c, k, g, f, l i
	var n, o, q d
	h = m.G0
	e = 16
	b = h - e
	m.G0 = b
	j = m.G0
	c = j - e
	m.G0 = c
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(n, o)
	Fn29844(m, c+8)
	a = m.M
	q = *D(p.Add(a, v(u(c))+8))
	m.G0 = c + e
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	g = 16
	f = k - g
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + g
	m.G0 = b + 16
	return l
}
func Fn30300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d, c, e, f, g i
	d = Fn30302(m, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	if d == 0 {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
		Fn30303(m, l0, l1, l2, l3, e, f, g)
		a = m.M
		return
	}
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(c)
	*I(p.Add(a, u(l0))) = c
	return
}
func Fn30315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, f, C, n, E, o, b, q, F, r, g, h, G, H i
	var s, t, w, J, K, L, N, x, O, P, y, Q, R, j, c, S i
	var z i
	var T, U, A, B d
	k = 0
	l = 56
	e = l0 + l
	f = l1 + l
	T = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(T, U)), d(50)) == k {
		n = k
		goto e
	}
	C = Fn29690(m, e, f)
	a = m.M
	n = C
e:
	if n == 0 {
		goto c
	}
	E = m.G0
	o = 32
	b = E - o
	m.G0 = b
	q = b + 16
	Fn29877(m, l0, q)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	F = Fn29840(m, q, b)
	a = m.M
	m.G0 = b + o
	if F == 0 {
		goto c
	}
	r = 32
	g = l1 + r
	h = l0 + r
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if G != H {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if s != t {
		goto g
	}
	w = 18367597
	J = Fn30318(m, w, h)
	a = m.M
	K = Fn30318(m, w, g)
	a = m.M
	c = base.B2i32(J < K)
a:
	return c
c:
	A = *D(p.Add(a, v(u(e))+16))
	B = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(A, B)), d(50)) == 0 {
		goto h
	}
	S = Fn29607(m, e, f)
	a = m.M
	z = S
i:
	return z
b:
	c = j
	goto a
f:
	y = 18367597
	Q = Fn30318(m, y, h)
	a = m.M
	R = Fn30318(m, y, g)
	a = m.M
	j = base.B2i32(Q < R)
	goto b
g:
	if s != -1 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	switch L + -1 {
	case 0:
		j = 0
		goto b
	case 1:
		goto k
	default:
	}
d:
	x = 18367598
	O = Fn30319(m, x, h)
	a = m.M
	P = Fn30319(m, x, g)
	a = m.M
	c = base.B2i32(O < P)
	goto a
j:
	if t != -1 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch N + -1 {
	case 0:
		j = 1
		goto b
	case 1:
		goto l
	default:
		goto d
	}
k:
	c = 1
	goto a
l:
	c = 0
	goto a
h:
	z = base.F64_lt(A, B)
	goto i
}
func Fn30348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, f, C, n, E, o, b, q, F, r, g, h, G, H i
	var s, t, w, J, K, L, N, x, O, P, y, Q, R, j, c, S i
	var z i
	var T, U, A, B d
	k = 0
	l = 112
	e = l0 + l
	f = l1 + l
	T = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(T, U)), d(50)) == k {
		n = k
		goto e
	}
	C = Fn29690(m, e, f)
	a = m.M
	n = C
e:
	if n == 0 {
		goto c
	}
	E = m.G0
	o = 32
	b = E - o
	m.G0 = b
	q = b + 16
	Fn29877(m, l0, q)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	F = Fn29840(m, q, b)
	a = m.M
	m.G0 = b + o
	if F == 0 {
		goto c
	}
	r = 88
	g = l1 + r
	h = l0 + r
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if G != H {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if s != t {
		goto g
	}
	w = 18367600
	J = Fn30318(m, w, h)
	a = m.M
	K = Fn30318(m, w, g)
	a = m.M
	c = base.B2i32(J < K)
a:
	return c
c:
	A = *D(p.Add(a, v(u(e))+16))
	B = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(A, B)), d(50)) == 0 {
		goto h
	}
	S = Fn29607(m, e, f)
	a = m.M
	z = S
i:
	return z
b:
	c = j
	goto a
f:
	y = 18367600
	Q = Fn30318(m, y, h)
	a = m.M
	R = Fn30318(m, y, g)
	a = m.M
	j = base.B2i32(Q < R)
	goto b
g:
	if s != -1 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	switch L + -1 {
	case 0:
		j = 0
		goto b
	case 1:
		goto k
	default:
	}
d:
	x = 18367601
	O = Fn30319(m, x, h)
	a = m.M
	P = Fn30319(m, x, g)
	a = m.M
	c = base.B2i32(O < P)
	goto a
j:
	if t != -1 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch N + -1 {
	case 0:
		j = 1
		goto b
	case 1:
		goto l
	default:
		goto d
	}
k:
	c = 1
	goto a
l:
	c = 0
	goto a
h:
	z = base.F64_lt(A, B)
	goto i
}
func Fn30383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 178956971 {
		goto a
	}
	Fn30386(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn30387(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*24
		return
	}
b:
	return
}
func Fn30415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c, d, e, h, f, g i
	a = l0
	b = l2
a:
	if b == 0 {
		goto b
	}
	c = i(u(b) >> 1)
	d = a + c*24
	e = Fn30381(m, d, l1)
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	f = c
e:
	if e != 0 {
		goto f
	}
	g = a
g:
	a = g
	b = f
	goto a
b:
	return a
c:
	return 0
d:
	f = b + (c ^ -1)
	goto e
f:
	g = d + 24
	goto g
}
func Fn30560(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	Fn33133(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = f
	for {
		if b == e {
			break
		}
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn9018(m, g, 4080)
		a = m.M
		b = b + 4
		continue
		break
	}
	Fn33875(m, l0)
	a = m.M
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn30564(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, d, h, j, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	c = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if 1 < u(c) {
		b = 1
	} else {
		if c != 1 {
			b = 0
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
			j = *I(p.Add(a, v(u(d))+28))
			b = base.B2i32(h != j)
		}
	}
	return b
}
func Fn30571(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn33102(m, b+8, l0)
	a = m.M
	Fn33103(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -3968
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 3968)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 3968)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 8
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 248
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 16
	goto a
i:
	Fn33876(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn30622(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h i
	Fn31102(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = f
	for {
		if b == e {
			break
		}
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn9018(m, g, 4080)
		a = m.M
		b = b + 4
		continue
		break
	}
	Fn31923(m, l0)
	a = m.M
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn30625(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, d, h, j, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	c = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if 1 < u(c) {
		b = 1
	} else {
		if c != 1 {
			b = 0
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
			j = *I(p.Add(a, v(u(d))+28))
			b = base.B2i32(h != j)
		}
	}
	return b
}
func Fn30631(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn31068(m, b+8, l0)
	a = m.M
	Fn31069(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -3968
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 3968)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 3968)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 8
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 248
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 16
	goto a
i:
	Fn31926(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn30773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, e, f, a i
	b = 0
	if l2 == b {
		a = b
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if 3 < u(d+-3) {
			a = b
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
			switch e + -1 {
			case 0:
				f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 60, 1))))
				a = f
			default:
				a = 0
			case 2:
				a = 1
			}
		}
	}
	return a & 1
}
func Fn30784(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn30791(m, b+8, l0)
	a = m.M
	Fn30792(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -4032
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 4032)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 4032)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 12
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 168
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 24
	goto a
i:
	Fn31015(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn30806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, e, f, g i
	var h, t, j, k, l, n, w, o, q, r d
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = b + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	j = d(1)
	k = base.F64_abs(h)
	if base.F64_lt(k, j) != 0 {
		l = j
	} else {
		l = k
	}
	*D(p.Add(a, v(u(e))+8)) = base.F64_sub(h, base.F64_mul(t, l))
	Fn30831(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = l0
	f = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	w = *D(p.Add(a, u(l1)))
	o = d(1)
	q = base.F64_abs(n)
	if base.F64_lt(q, o) != 0 {
		r = o
	} else {
		r = q
	}
	*D(p.Add(a, v(u(g))+32)) = base.F64_add(n, base.F64_mul(w, r))
	Fn30832(m, f)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn30808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, b, e, f, t, g, k, l, n, o, q, r, w, x, y i
	var c i
	var z, A, B, C, D, E, F, G, K j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = z
	e = 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	f = 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	g = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = A
	k = 40
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	l = 10841320
	*I(p.Add(a, v(u(b))+24)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = g
	*J(p.Add(a, v(u(b))+32)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = B
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = D
	n = 64
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = E
	*I(p.Add(a, v(u(b))+48)) = l
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = F
	o = 80
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = G
	q = 88
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = K
	r = 96
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 2))) = h(w)
	*I(p.Add(a, v(u(l0))+4)) = b + 104
	c = d + 104
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -104
a:
	x = Fn30818(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto b
	}
	return 0
}
func Fn30848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b i
	var e, f, g, h, j, k, l, n d
	c = 1
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(e, f) != 0 {
		b = c
	} else {
		g = *D(p.Add(a, v(u(l0))+8))
		h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
		if base.F64_gt(g, h) != 0 {
			b = c
		} else {
			j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			k = *D(p.Add(a, v(u(l1))+16))
			if base.F64_lt(j, k) != 0 {
				b = c
			} else {
				l = *D(p.Add(a, v(u(l0))+16))
				n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
				if base.F64_gt(l, n) != 0 {
					b = c
				} else {
					b = 0
				}
			}
		}
	}
	return b
}
func Fn30978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn31003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, y, h, j, z, b, A, B, k, l, n, o, C i
	var E, q, F, G, r, H, J, s, K, t i
	var L, N, O, P, w, x d
	f = 0
	g = 64
	c = l0 + g
	e = l1 + g
	L = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == f {
		h = f
		goto b
	}
	y = Fn29690(m, c, e)
	a = m.M
	h = y
b:
	if h == 0 {
		goto a
	}
	j = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = P
	A = Fn29370(m, b+8, b)
	a = m.M
	if A == j {
		k = j
		goto c
	}
	B = Fn29440(m, l0, l1)
	a = m.M
	k = B
c:
	m.G0 = b + 16
	if k == 0 {
		goto a
	}
	l = 40
	n = l1 + l
	o = l0 + l
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	if C != E {
		goto d
	}
	q = 18367669
	F = Fn31007(m, q, o)
	a = m.M
	G = Fn31007(m, q, n)
	a = m.M
	s = base.B2i32(F < G)
e:
	return s
a:
	w = *D(p.Add(a, v(u(c))+16))
	x = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, x)), d(50)) == 0 {
		goto f
	}
	K = Fn29607(m, c, e)
	a = m.M
	t = K
g:
	return t
d:
	r = 18367670
	H = Fn31008(m, r, o)
	a = m.M
	J = Fn31008(m, r, n)
	a = m.M
	s = base.B2i32(H < J)
	goto e
f:
	t = base.F64_lt(w, x)
	goto g
}
func Fn31005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(c) <= u(b) {
		if b == c {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if u(d) < u(e) {
				f = -1
			} else {
				f = 1
			}
			if d == e {
				g = 0
			} else {
				g = f
			}
			return g
		}
		return 1
	}
	return 255
}
func Fn31094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, e, g, c, E, F, G, H, q, b, K, L, k, N, r, s i
	var O, t, w, P, Q, R, f, x, S, T, y, U, l, n, V, z i
	var o, A, W d
	var X, h j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = C
	g = 0
b:
	if e == l0+4 {
		return
	}
	c = e + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	o = *D(p.Add(a, v(u(c))+48))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	q = g * 80
	b = H + q
	X = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = X
	h = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = h
	*J(p.Add(a, v(u(b))+64)) = h
	*J(p.Add(a, v(u(b))+48)) = h
	*J(p.Add(a, v(u(b))+40)) = h
	*D(p.Add(a, v(u(b))+24)) = base.F64_abs(o)
	if F != 0 {
		goto c
	}
	A = o
d:
	*D(p.Add(a, v(u(b))+16)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = E
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	k = L + q
	N = *I(p.Add(a, u(c)))
	switch N {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
h:
	Fn31839(m, k+32)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_gt(W, d(0)) == 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = S + 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = g
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if y == 0 {
		goto j
	}
	U = Fn31424(m, y)
	a = m.M
	z = U
k:
	e = z
	g = g + 1
	goto b
c:
	A = base.F64_neg(o)
	goto d
a:
	Fn31838(m, f, k+32)
	a = m.M
	goto h
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = Fn31837(m, c, Q)
	a = m.M
	f = R
	goto a
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, v(u(c))+8))
	if -1 < w {
		goto l
	}
	f = t + 4
	goto a
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, v(u(c))+8))
	if !(-1 < s) {
		f = r + 4
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	f = O + s*24
	goto a
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	f = P + w*24
	goto a
j:
	l = e
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != V {
		l = n
		goto m
	}
	z = n
	goto k
}
func Fn31186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn31317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, f, l, A, c, B, C, e, E, F, G, n, H, o i
	var J, K, L, N, q, O, r, P, s, Q, g, h, R, t i
	var w, j, k, x, S, T d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = y
	for {
		if b == l0+4 {
			break
		}
		z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		if u(z) < 2 {
		} else {
			f = b + 20
			w = d(0)
			l = b + 24
			A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			c = A
			j = w
			k = w
			for {
				if c != l {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					q = L + N
					O = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(q)>>2)&1073741820)), 0, 4)))
					r = O + q&15*248
					S = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
					T = *D(p.Add(a, v(u(r))+8))
					P = Fn31077(m, c)
					a = m.M
					c = P
					j = base.F64_add(j, S)
					k = base.F64_add(k, T)
					continue
				}
				break
				break
			}
			B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
			x = base.F64_convert_i32_u(B)
			C = *I(p.Add(a, u(f)))
			e = C
			for {
				if e == l {
					break
				}
				E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
				F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
				n = F + G
				H = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(n)>>2)&1073741820)), 0, 4)))
				o = H + n&15*248
				*D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = base.F64_div(j, x)
				*D(p.Add(a, v(u(o))+8)) = base.F64_div(k, x)
				J = Fn31077(m, e)
				a = m.M
				e = J
				continue
				break
			}
		}
		s = *I(p.Add(a, v(u(b))+4))
		if s == 0 {
			g = b
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
				R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				if g != R {
					g = h
					continue
				}
				break
				break
			}
			t = h
		} else {
			Q = Fn31424(m, s)
			a = m.M
			t = Q
		}
		b = t
		continue
		break
	}
	return
}
func Fn31322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, f i
	var g j
	c = Fn9012(m, 36)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
	return
}
func Fn31323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn31348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(c) {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = Fn31393(m, e, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = f + 40
	b = c + 40
b:
	*I(p.Add(a, v(u(l0))+4)) = b
	return b + -40
a:
	g = Fn31392(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	return 0
}
func Fn31358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	var g j
	b = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = l0 + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn31409(m, l0, c, l1+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		Fn31411(m, l0, f)
		a = m.M
		{
			m.ExcTag = u(e)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn31415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn31422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, c, f, g i
	if -1 < l1 {
		c = l1
		for {
			if c < 1 {
				break
			}
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
			g = Fn31077(m, f)
			a = m.M
			*I(p.Add(a, u(l0))) = g
			c = c + -1
			continue
			break
		}
	} else {
		b = l1
		for {
			if b == 0 {
				break
			}
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
			e = Fn31417(m, d)
			a = m.M
			*I(p.Add(a, u(l0))) = e
			b = b + 1
			continue
			break
		}
	}
	return
}
func Fn31428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn31434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, c, g, h, o, b, q, j, k, d, e, r, s, l, t i
	var w i
	n = m.G0
	f = 16
	c = n - f
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 0 {
		goto d
	}
	h = l0 + 4
	d = h
	e = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l1
	s = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if l == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = l
e:
	t = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, t, l1)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = w + 1
	m.G0 = c + 16
	return l1
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	b = g
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if q <= o {
		goto f
	}
	j = *I(p.Add(a, u(b)))
	if j != 0 {
		b = j
		goto b
	}
	d = b
	e = b
	goto a
c:
	d = b
	e = b + 4
	goto a
f:
	k = *I(p.Add(a, v(u(b))+4))
	if k != 0 {
		b = k
		goto b
	}
	goto c
	goto c
}
func Fn31449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, aK, L, N, aL, O, aM, aN, P, ak, al, Q, am, t, an, aO i
	var R, S, ao, e, w, x, ap, aq, aP, y, T, aQ, A, aR, ar, U i
	var aS, as, V, n, g, at, c, o, aT, au, q, W, C, aU, av, aw i
	var aV, X, d, h, aW, Y, aX, aY, D, aZ, a0, Z, a1, ax, a2, ay i
	var aa, E, a3, az, ab, k, a4, aA, r, ac, F, a5, a6, aB, ad, G i
	var a7, aC, aD, a8, ae, f, z, a9, j, ba, bb, H, bc, bd, be, bf i
	var aE, af, J, bg, aF, ag, aG, bh, aH, bi, bj, aI, ah, l, bk, aJ i
	var s, ai, K, bl i
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if aj == 0 {
		goto k
	}
	aK = Fn31424(m, aj)
	a = m.M
	O = aK
l:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aM != l1 {
		goto m
	}
	*I(p.Add(a, u(l0))) = O
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aN + -1
	P = *I(p.Add(a, v(u(l0))+4))
	ak = *I(p.Add(a, u(l1)))
	if ak == 0 {
		t = l1
		goto n
	}
	al = *I(p.Add(a, v(u(l1))+4))
	if al == 0 {
		R = l1
		S = ak
		goto c
	}
	Q = al
o:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if am != 0 {
		Q = am
		goto o
	}
	t = Q
n:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if an != 0 {
		R = t
		S = an
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aO
	ap = 1
p:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != aq {
		goto q
	}
	*I(p.Add(a, u(x))) = w
	if e != P {
		goto r
	}
	y = w
	T = 0
d:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		V = y
		goto s
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aR {
		goto t
	}
	*I(p.Add(a, u(A))) = e
u:
	ar = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4))) = e
	*I(p.Add(a, u(e))) = ar
	U = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = U
	if U == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4))) = e
v:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aS)
	if y == l1 {
		goto w
	}
	as = y
x:
	V = as
s:
	if V == 0 {
		goto b
	}
	if aQ&1 == 0 {
		goto b
	}
	if ap == 0 {
		goto y
	}
	n = V
	g = T
z:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto A
	}
	if at&1 != 0 {
		X = n
		d = g
		goto B
	}
	aT = 1
	*B(p.Add(a, v(u(g))+12)) = b(aT)
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(au)
	q = *I(p.Add(a, v(u(c))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = W
	if W == au {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = c
C:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aU {
		goto D
	}
	*I(p.Add(a, u(C))) = q
E:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	av = *I(p.Add(a, u(g)))
	if n == av {
		goto F
	}
	aw = n
G:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	X = aw
	d = aV
B:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto H
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aW != 1 {
		goto I
	}
H:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Y == 0 {
		goto J
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 1))))
	if aX != 1 {
		ax = Y
		goto e
	}
J:
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aY)
	D = *I(p.Add(a, v(u(d))+8))
	if D == X {
		goto K
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if aZ != 0 {
		aF = X
		ag = D
		goto f
	}
K:
	a0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a0)
a:
	return O
k:
	L = l1
L:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aL {
		L = N
		goto L
	}
	O = N
	goto l
c:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4))) = ao
	e = R
	w = S
	x = ao
	ap = 0
	goto p
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = P
	T = aq
	goto d
r:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = P
	T = aP
	goto d
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto u
w:
	as = e
	goto x
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 1))) = b(bk)
	aJ = 1
	*B(p.Add(a, v(u(l))+12)) = b(aJ)
	s = *I(p.Add(a, u(l)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = ai
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 1))) = b(aJ)
	if ai == 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4))) = l
M:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bl {
		goto N
	}
	*I(p.Add(a, u(K))) = s
O:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aI = z
	ah = f
	goto g
b:
	goto a
y:
	bj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bj)
	goto b
f:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if ag == bh {
		goto P
	}
	aH = 0
Q:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aG+aH)), 0, 4)))
	n = aF
	g = bi
	goto z
A:
	if at&1 != 0 {
		ae = n
		f = g
		goto R
	}
	a6 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a6)
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aB)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ad
	if ad == aB {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = c
S:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a7 {
		goto T
	}
	*I(p.Add(a, u(G))) = o
U:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aC = *I(p.Add(a, v(u(g))+4))
	if n == aC {
		goto V
	}
	aD = n
W:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	ae = aD
	f = a8
R:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto X
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if a9 != 1 {
		goto h
	}
X:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if ba != 1 {
		goto Z
	}
Y:
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bb)
	H = *I(p.Add(a, v(u(f))+8))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bc != 1 {
		goto aa
	}
	if H != ae {
		aF = ae
		ag = H
		goto f
	}
aa:
	bd = 1
	*B(p.Add(a, v(u(H))+12)) = b(bd)
	goto a
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto E
F:
	aw = g
	goto G
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 1))) = b(a4)
	aA = 1
	*B(p.Add(a, v(u(k))+12)) = b(aA)
	r = *I(p.Add(a, v(u(k))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ac
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 1))) = b(aA)
	if ac == 0 {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = k
ab:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a5 {
		goto ac
	}
	*I(p.Add(a, u(F))) = r
ad:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a2 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a2)
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(ay)
	aa = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = aa
	if aa == ay {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4))) = d
ae:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a3 {
		goto af
	}
	*I(p.Add(a, u(E))) = h
ag:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	az = d
	ab = h
	goto i
e:
	az = ax
	ab = d
	goto i
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto j
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if a1 == 1 {
		goto j
	}
	ax = Z
	goto e
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ag
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ad
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto U
V:
	aD = g
	goto W
Z:
	if z == 0 {
		goto ah
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if be != 1 {
		goto h
	}
ah:
	bf = 1
	*B(p.Add(a, v(u(j))+12)) = b(bf)
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aE)
	af = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = af
	if af == aE {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4))) = f
ai:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bg {
		goto aj
	}
	*I(p.Add(a, u(J))) = j
ak:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aI = f
	ah = j
	goto g
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto ak
P:
	aH = 4
	goto Q
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto O
}
func Fn31463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn31511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn31494(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn31493(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn31494(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn31493(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn31494(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn31493(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn31539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, c, k, l, n, o, q, r, s, t, w i
	var x, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if e == f {
		g = *I(p.Add(a, v(u(l1))+32))
		h = *I(p.Add(a, v(u(l2))+32))
		if g == h {
			j = 56
			b = l1 + j
			c = l2 + j
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			if k == l {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				if n == o {
					q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
					r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
					if q == r {
						s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
						t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
						if s == t {
							w = *I(p.Add(a, v(u(b))+12))
							x = *I(p.Add(a, v(u(c))+12))
							d = base.B2i32(w < x)
						} else {
							d = base.B2i32(s < t)
						}
					} else {
						d = base.B2i32(q < r)
					}
				} else {
					d = base.B2i32(n < o)
				}
			} else {
				d = base.B2i32(k < l)
			}
			return d
		}
		return base.B2i32(g < h)
	}
	return base.B2i32(e < f)
}
func Fn31572(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0 + 4
a:
	a = *I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4)))
	if a == 0 {
		return 0
	}
	e = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4)))
	if d < e {
		b = a
		goto a
	}
	if !(e < d) {
		return 1
	}
	b = a + 4
	goto a
}
func Fn31584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn31595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn31599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, c i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	d = l0 + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
	c = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = b
	*J(p.Add(a, u(c))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b
	*I(p.Add(a, v(u(c))+8)) = l0 + 16
	*I(p.Add(a, v(u(c))+20)) = d
	return l0
}
func Fn31604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn31621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = base.I32_div_s(d-c, i(24))
	if u(l1) <= u(b) {
		goto b
	}
	Fn31631(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	if u(b) <= u(l1) {
		goto c
	}
	Fn30475(m, l0, c+l1*24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn31690(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn31696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn31701(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn31705(m, b+8, l0)
	a = m.M
	Fn31706(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -3952
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 3952)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 3952)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 13
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 152
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 26
	goto a
i:
	Fn31783(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn31766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn31812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 357913942 {
		goto a
	}
	Fn31814(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn31815(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*12
		return
	}
b:
	return
}
func Fn31823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn31828(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 53687092 {
		goto a
	}
	Fn31834(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn31835(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*80
		return
	}
b:
	return
}
func Fn31839(m *base.Module, l0 int32) {
	a := m.M
	var s, b, c, e, f, g i
	var h, j, k, l, n, o, q, r d
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = b + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	j = d(1)
	k = base.F64_abs(h)
	if base.F64_lt(k, j) != 0 {
		l = j
	} else {
		l = k
	}
	*D(p.Add(a, v(u(e))+8)) = base.F64_add(h, base.F64_mul(l, d(-2.220446049250313e-16)))
	Fn30831(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = l0
	f = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	o = d(1)
	q = base.F64_abs(n)
	if base.F64_lt(q, o) != 0 {
		r = o
	} else {
		r = q
	}
	*D(p.Add(a, v(u(g))+32)) = base.F64_add(n, base.F64_mul(r, d(2.220446049250313e-16)))
	Fn30832(m, f)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn31844(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	var e, f, g, h, j, k, l, n d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	f = d(1)
	g = base.F64_abs(e)
	if base.F64_lt(g, f) != 0 {
		h = f
	} else {
		h = g
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(e, base.F64_mul(h, d(-2.220446049250313e-16)))
	c = *I(p.Add(a, u(l0)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	k = d(1)
	l = base.F64_abs(j)
	if base.F64_lt(l, k) != 0 {
		n = k
	} else {
		n = l
	}
	*D(p.Add(a, v(u(c))+16)) = base.F64_add(j, base.F64_mul(n, d(-2.220446049250313e-16)))
	return
}
func Fn31845(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	var e, f, g, h, j, k, l, n d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	f = d(1)
	g = base.F64_abs(e)
	if base.F64_lt(g, f) != 0 {
		h = f
	} else {
		h = g
	}
	*D(p.Add(a, v(u(b))+32)) = base.F64_add(e, base.F64_mul(h, d(2.220446049250313e-16)))
	c = *I(p.Add(a, u(l0)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	k = d(1)
	l = base.F64_abs(j)
	if base.F64_lt(l, k) != 0 {
		n = k
	} else {
		n = l
	}
	*D(p.Add(a, v(u(c))+40)) = base.F64_add(j, base.F64_mul(n, d(2.220446049250313e-16)))
	return
}
func Fn31895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = base.I32_div_s(d-c, i(24))
	if u(l1) <= u(b) {
		goto b
	}
	Fn31898(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	if u(b) <= u(l1) {
		goto c
	}
	Fn30489(m, l0, c+l1*24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn31941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, e, g, b, E, F, G, H, q, c, K, L, k, N, r, s i
	var O, P, Q, R, t, w, S, T, U, f, x, V, W, y, X, l i
	var n, Y, z i
	var o, A, Z d
	var aa, h j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = C
	g = 0
b:
	if e == l0+4 {
		return
	}
	b = e + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 1))))
	o = *D(p.Add(a, v(u(b))+48))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	q = g * 80
	c = H + q
	aa = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aa
	h = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = h
	*J(p.Add(a, v(u(c))+64)) = h
	*J(p.Add(a, v(u(c))+48)) = h
	*J(p.Add(a, v(u(c))+40)) = h
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(o)
	if F != 0 {
		goto c
	}
	A = o
d:
	*D(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = E
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	k = L + q
	N = *I(p.Add(a, u(b)))
	switch N {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
h:
	Fn31839(m, k+32)
	a = m.M
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_gt(Z, d(0)) == 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = V + 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = g
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if y == 0 {
		goto j
	}
	X = Fn31424(m, y)
	a = m.M
	z = X
k:
	e = z
	g = g + 1
	goto b
c:
	A = base.F64_neg(o)
	goto d
a:
	Fn31838(m, f, k+32)
	a = m.M
	goto h
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	U = Fn31837(m, b, T)
	a = m.M
	f = U
	goto a
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	R = *I(p.Add(a, v(u(b))+4))
	t = Q + R*44
	w = *I(p.Add(a, v(u(b))+8))
	if -1 < w {
		goto l
	}
	f = t + 4
	goto a
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, v(u(b))+8))
	if !(-1 < s) {
		f = r + 4
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	f = O + s*24
	goto a
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	f = S + w*24
	goto a
j:
	l = e
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != Y {
		l = n
		goto m
	}
	z = n
	goto k
}
func Fn32008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn32000(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn31493(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn32000(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn31493(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn32000(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn31493(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn32037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn32047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn32051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, c i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	d = l0 + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
	c = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = b
	*J(p.Add(a, u(c))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b
	*I(p.Add(a, v(u(c))+8)) = l0 + 16
	*I(p.Add(a, v(u(c))+20)) = d
	return l0
}
func Fn32056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn32413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, e, g, b, E, F, G, H, q, c, K, L, k, N, O, P i
	var Q, r, s, R, t, w, S, T, U, f, x, V, W, y, X, l i
	var n, Y, z i
	var o, A, Z d
	var aa, h j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = C
	g = 0
b:
	if e == l0+4 {
		return
	}
	b = e + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 1))))
	o = *D(p.Add(a, v(u(b))+48))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	q = g * 80
	c = H + q
	aa = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aa
	h = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = h
	*J(p.Add(a, v(u(c))+64)) = h
	*J(p.Add(a, v(u(c))+48)) = h
	*J(p.Add(a, v(u(c))+40)) = h
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(o)
	if F != 0 {
		goto c
	}
	A = o
d:
	*D(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = E
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	k = L + q
	N = *I(p.Add(a, u(b)))
	switch N {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
h:
	Fn31839(m, k+32)
	a = m.M
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_gt(Z, d(0)) == 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = V + 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = g
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if y == 0 {
		goto j
	}
	X = Fn31424(m, y)
	a = m.M
	z = X
k:
	e = z
	g = g + 1
	goto b
c:
	A = base.F64_neg(o)
	goto d
a:
	Fn31838(m, f, k+32)
	a = m.M
	goto h
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	U = Fn31837(m, b, T)
	a = m.M
	f = U
	goto a
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, v(u(b))+8))
	if -1 < w {
		goto l
	}
	f = t + 4
	goto a
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	r = P + Q*44
	s = *I(p.Add(a, v(u(b))+8))
	if !(-1 < s) {
		f = r + 4
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	f = R + s*24
	goto a
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	f = S + w*24
	goto a
j:
	l = e
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != Y {
		l = n
		goto m
	}
	z = n
	goto k
}
func Fn32499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn31494(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn32491(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn31494(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn32491(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn31494(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn32491(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn32528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn32538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn32542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, c i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	d = l0 + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
	c = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = b
	*J(p.Add(a, u(c))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b
	*I(p.Add(a, v(u(c))+8)) = l0 + 16
	*I(p.Add(a, v(u(c))+20)) = d
	return l0
}
func Fn32547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn32603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, e, g, b, E, F, G, H, q, c, K, L, k, N, O, P i
	var Q, r, s, R, S, T, U, t, w, V, W, X, f, x, Y, Z i
	var y, aa, l, n, ab, z i
	var o, A, ac d
	var ad, h j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = C
	g = 0
b:
	if e == l0+4 {
		return
	}
	b = e + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 1))))
	o = *D(p.Add(a, v(u(b))+48))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	q = g * 80
	c = H + q
	ad = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ad
	h = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = h
	*J(p.Add(a, v(u(c))+64)) = h
	*J(p.Add(a, v(u(c))+48)) = h
	*J(p.Add(a, v(u(c))+40)) = h
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(o)
	if F != 0 {
		goto c
	}
	A = o
d:
	*D(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = E
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	k = L + q
	N = *I(p.Add(a, u(b)))
	switch N {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
h:
	Fn31839(m, k+32)
	a = m.M
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_gt(ac, d(0)) == 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = Y + 1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = g
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if y == 0 {
		goto j
	}
	aa = Fn31424(m, y)
	a = m.M
	z = aa
k:
	e = z
	g = g + 1
	goto b
c:
	A = base.F64_neg(o)
	goto d
a:
	Fn31838(m, f, k+32)
	a = m.M
	goto h
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	X = Fn31837(m, b, W)
	a = m.M
	f = X
	goto a
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	U = *I(p.Add(a, v(u(b))+4))
	t = T + U*44
	w = *I(p.Add(a, v(u(b))+8))
	if -1 < w {
		goto l
	}
	f = t + 4
	goto a
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	r = P + Q*44
	s = *I(p.Add(a, v(u(b))+8))
	if !(-1 < s) {
		f = r + 4
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	f = R + s*24
	goto a
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	f = V + w*24
	goto a
j:
	l = e
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != ab {
		l = n
		goto m
	}
	z = n
	goto k
}
func Fn32645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn32000(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn32491(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn32000(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn32491(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn32000(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn32491(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn32674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn32684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn32688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, c i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	d = l0 + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
	c = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = b
	*J(p.Add(a, u(c))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b
	*I(p.Add(a, v(u(c))+8)) = l0 + 16
	*I(p.Add(a, v(u(c))+20)) = d
	return l0
}
func Fn32693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn32810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, e, f, a i
	b = 0
	if l2 == b {
		a = b
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if 3 < u(d+-3) {
			a = b
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
			switch e + -1 {
			case 0:
				f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 60, 1))))
				a = f
			default:
				a = 0
			case 2:
				a = 1
			}
		}
	}
	return a & 1
}
func Fn32821(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn32828(m, b+8, l0)
	a = m.M
	Fn32829(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -4032
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 4032)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 4032)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 12
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 168
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 24
	goto a
i:
	Fn33048(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn32843(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, e, f, g i
	var h, t, j, k, l, n, w, o, q, r d
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = b + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	j = d(1)
	k = base.F64_abs(h)
	if base.F64_lt(k, j) != 0 {
		l = j
	} else {
		l = k
	}
	*D(p.Add(a, v(u(e))+8)) = base.F64_sub(h, base.F64_mul(t, l))
	Fn32886(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = l0
	f = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	w = *D(p.Add(a, u(l1)))
	o = d(1)
	q = base.F64_abs(n)
	if base.F64_lt(q, o) != 0 {
		r = o
	} else {
		r = q
	}
	*D(p.Add(a, v(u(g))+32)) = base.F64_add(n, base.F64_mul(w, r))
	Fn32887(m, f)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn32845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, b, e, f, t, g, k, l, n, o, q, r, w, x, y i
	var c i
	var z, A, B, C, D, E, F, G, K j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = z
	e = 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	f = 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	g = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = A
	k = 40
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	l = 10841392
	*I(p.Add(a, v(u(b))+24)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = g
	*J(p.Add(a, v(u(b))+32)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = B
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = D
	n = 64
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = E
	*I(p.Add(a, v(u(b))+48)) = l
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = F
	o = 80
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = G
	q = 88
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = K
	r = 96
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 2))) = h(w)
	*I(p.Add(a, v(u(l0))+4)) = b + 104
	c = d + 104
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -104
a:
	x = Fn32857(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto b
	}
	return 0
}
func Fn32854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn32871(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn32867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l4+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn32868(m, a, l0, l1, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn32882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, j, f, a, g, k, c, l, h i
	var n, o, q, r d
	e = 0
	j = m.G0
	f = 16
	a = j - f
	m.G0 = a
	n = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = n
	o = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(b, u(a))) = o
	g = a + 8
	k = m.G0
	c = k - f
	m.G0 = c
	q = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 8)))
	r = *D(p.Add(b, u(a)))
	if base.F64_lt(q, r) == e {
		h = e
	} else {
		l = Fn29441(m, a, g, c+15)
		b = m.M
		h = l ^ 1
	}
	m.G0 = c + 16
	m.G0 = a + 16
	return h
}
func Fn32883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, j, f, a, g, k, c, l, h i
	var n, o, q, r d
	e = 0
	j = m.G0
	f = 16
	a = j - f
	m.G0 = a
	n = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = n
	o = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*D(p.Add(b, u(a))) = o
	g = a + 8
	k = m.G0
	c = k - f
	m.G0 = c
	q = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 8)))
	r = *D(p.Add(b, u(a)))
	if base.F64_lt(q, r) == e {
		h = e
	} else {
		l = Fn29441(m, a, g, c+15)
		b = m.M
		h = l ^ 1
	}
	m.G0 = c + 16
	m.G0 = a + 16
	return h
}
func Fn33012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn33035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, y, h, z, j, b, k, A, l, n, o, B, C i
	var q, E, F, r, G, H, s, J, t i
	var K, L, w, x d
	f = 0
	g = 64
	c = l0 + g
	e = l1 + g
	K = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(K, L)), d(50)) == f {
		h = f
		goto b
	}
	y = Fn29690(m, c, e)
	a = m.M
	h = y
b:
	if h == 0 {
		goto a
	}
	z = m.G0
	j = 32
	b = z - j
	m.G0 = b
	k = b + 16
	Fn29839(m, l0, k)
	a = m.M
	Fn29839(m, l1, b)
	a = m.M
	A = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if A == 0 {
		goto a
	}
	l = 40
	n = l1 + l
	o = l0 + l
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	if B != C {
		goto c
	}
	q = 18367781
	E = Fn33039(m, q, o)
	a = m.M
	F = Fn33039(m, q, n)
	a = m.M
	s = base.B2i32(E < F)
d:
	return s
a:
	w = *D(p.Add(a, v(u(c))+16))
	x = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, x)), d(50)) == 0 {
		goto e
	}
	J = Fn29607(m, c, e)
	a = m.M
	t = J
f:
	return t
c:
	r = 18367782
	G = Fn33040(m, r, o)
	a = m.M
	H = Fn33040(m, r, n)
	a = m.M
	s = base.B2i32(G < H)
	goto d
e:
	t = base.F64_lt(w, x)
	goto f
}
func Fn33037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(c) <= u(b) {
		if b == c {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if u(d) < u(e) {
				f = -1
			} else {
				f = 1
			}
			if d == e {
				g = 0
			} else {
				g = f
			}
			return g
		}
		return 1
	}
	return 255
}
func Fn33126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, j, f, k, d, e, l, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = h
	c = 0
a:
	if b == l0+4 {
		return
	}
	Fn33788(m, l1, c, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto c
	}
	k = Fn31424(m, f)
	a = m.M
	g = k
d:
	b = g
	c = c + 1
	goto a
b:
	return
c:
	d = b
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != l {
		d = e
		goto e
	}
	g = e
	goto d
}
func Fn33215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn33333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, w, f, x, g, y, h, z, c, A, B, C, k i
	var D, l, n, E, o, F, d, e, G, q i
	var H, K j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = r
	for {
		if b == l0+4 {
			break
		}
		s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		if u(s) < 2 {
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
			g = w + x
			y = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(g)>>2)&1073741820)), 0, 4)))
			h = y + g&15*248
			z = Fn31077(m, f)
			a = m.M
			c = z
			for {
				if c == b+24 {
					break
				}
				A = *I(p.Add(a, v(u(l1))+4))
				B = *I(p.Add(a, v(u(l1))+16))
				C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				k = B + C
				D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(k)>>2)&1073741820)), 0, 4)))
				l = D + k&15*248
				H = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = H
				n = 16
				K = *J(p.Add(a, base.MemoryEA(m, v(u(h+n)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8))) = K
				E = Fn31077(m, c)
				a = m.M
				c = E
				continue
				break
			}
		}
		o = *I(p.Add(a, v(u(b))+4))
		if o == 0 {
			d = b
			for {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				if d != G {
					d = e
					continue
				}
				break
				break
			}
			q = e
		} else {
			F = Fn31424(m, o)
			a = m.M
			q = F
		}
		b = q
		continue
		break
	}
	return
}
func Fn33341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(c) {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = Fn33378(m, e, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = f + 40
	b = c + 40
b:
	*I(p.Add(a, v(u(l0))+4)) = b
	return b + -40
a:
	g = Fn33377(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	return 0
}
func Fn33405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn33452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn33435(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn33434(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn33435(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn33434(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn33435(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn33434(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn33479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, c, k, l, n, o, q, r, s, t, w i
	var x, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if e == f {
		g = *I(p.Add(a, v(u(l1))+32))
		h = *I(p.Add(a, v(u(l2))+32))
		if g == h {
			j = 56
			b = l1 + j
			c = l2 + j
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			if k == l {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				if n == o {
					q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
					r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
					if q == r {
						s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
						t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
						if s == t {
							w = *I(p.Add(a, v(u(b))+12))
							x = *I(p.Add(a, v(u(c))+12))
							d = base.B2i32(w < x)
						} else {
							d = base.B2i32(s < t)
						}
					} else {
						d = base.B2i32(q < r)
					}
				} else {
					d = base.B2i32(n < o)
				}
			} else {
				d = base.B2i32(k < l)
			}
			return d
		}
		return base.B2i32(g < h)
	}
	return base.B2i32(e < f)
}
func Fn33520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn33530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn33534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, c i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	d = l0 + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
	c = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = b
	*J(p.Add(a, u(c))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b
	*I(p.Add(a, v(u(c))+8)) = l0 + 16
	*I(p.Add(a, v(u(c))+20)) = d
	return l0
}
func Fn33539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn33556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = base.I32_div_s(d-c, i(24))
	if u(l1) <= u(b) {
		goto b
	}
	Fn33566(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	if u(b) <= u(l1) {
		goto c
	}
	Fn30528(m, l0, c+l1*24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn33625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn33629(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn33633(m, b+8, l0)
	a = m.M
	Fn33634(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -3952
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 3952)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 3952)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 13
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 152
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 26
	goto a
i:
	Fn33698(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn33692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn33742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var h, a, k, q, d, e, r, j, l, f, s, c, n, o i
	if u(l1) < u(l3) {
		o = -1
		goto b
	}
	if l4 != 0 {
		goto c
	}
	return l3
b:
	return o
c:
	h = l0 + l3
	a = l0 + l1
	k = l2 + l4
	q = m.G0
	d = q - 16
	m.G0 = d
	if k != l2 {
		goto d
	}
	c = h
a:
	m.G0 = d + 16
	if c == a {
		goto e
	}
	n = c - l0
f:
	o = n
	goto b
d:
	e = k - l2
	if a-h < e {
		c = a
		goto a
	}
	r = i(*B(p.Add(g, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(g, base.MemoryEA(m, v(u(d)), 15, 1))) = b(r)
	j = h
g:
	l = a - j
	if l < e {
		c = a
		goto a
	}
	f = Fn33744(m, j, l-e+1, d+15)
	g = m.M
	if f == 0 {
		c = a
		goto a
	}
	s = Fn9463(m, f, l2, e)
	g = m.M
	if s == 0 {
		c = f
		goto a
	}
	j = f + 1
	goto g
e:
	n = -1
	goto f
}
func Fn33780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn33785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 53687092 {
		goto a
	}
	Fn33791(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn33792(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1*80
		return
	}
b:
	return
}
func Fn33795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn33798(m, a, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn33796(m *base.Module, l0 int32) {
	a := m.M
	var s, b, c, e, f, g i
	var h, j, k, l, n, o, q, r d
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = b + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	j = d(1)
	k = base.F64_abs(h)
	if base.F64_lt(k, j) != 0 {
		l = j
	} else {
		l = k
	}
	*D(p.Add(a, v(u(e))+8)) = base.F64_add(h, base.F64_mul(l, d(-2.220446049250313e-16)))
	Fn32886(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = l0
	f = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	o = d(1)
	q = base.F64_abs(n)
	if base.F64_lt(q, o) != 0 {
		r = o
	} else {
		r = q
	}
	*D(p.Add(a, v(u(g))+32)) = base.F64_add(n, base.F64_mul(r, d(2.220446049250313e-16)))
	Fn32887(m, f)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn33811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, b, j, c, k, g, f, l i
	var n, o, q d
	h = m.G0
	e = 16
	b = h - e
	m.G0 = b
	j = m.G0
	c = j - e
	m.G0 = c
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(n, o)
	Fn29844(m, c+8)
	a = m.M
	q = *D(p.Add(a, v(u(c))+8))
	m.G0 = c + e
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	g = 16
	f = k - g
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + g
	m.G0 = b + 16
	return l
}
func Fn33815(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	var e, f, g, h, j, k, l, n d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	f = d(1)
	g = base.F64_abs(e)
	if base.F64_lt(g, f) != 0 {
		h = f
	} else {
		h = g
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(e, base.F64_mul(h, d(-2.220446049250313e-16)))
	c = *I(p.Add(a, u(l0)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	k = d(1)
	l = base.F64_abs(j)
	if base.F64_lt(l, k) != 0 {
		n = k
	} else {
		n = l
	}
	*D(p.Add(a, v(u(c))+16)) = base.F64_add(j, base.F64_mul(n, d(-2.220446049250313e-16)))
	return
}
func Fn33816(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	var e, f, g, h, j, k, l, n d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	f = d(1)
	g = base.F64_abs(e)
	if base.F64_lt(g, f) != 0 {
		h = f
	} else {
		h = g
	}
	*D(p.Add(a, v(u(b))+32)) = base.F64_add(e, base.F64_mul(h, d(2.220446049250313e-16)))
	c = *I(p.Add(a, u(l0)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	k = d(1)
	l = base.F64_abs(j)
	if base.F64_lt(l, k) != 0 {
		n = k
	} else {
		n = l
	}
	*D(p.Add(a, v(u(c))+40)) = base.F64_add(j, base.F64_mul(n, d(2.220446049250313e-16)))
	return
}
func Fn33856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = base.I32_div_s(d-c, i(24))
	if u(l1) <= u(b) {
		goto b
	}
	Fn33859(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	if u(b) <= u(l1) {
		goto c
	}
	Fn30542(m, l0, c+l1*24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn33891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, j, f, k, d, e, l, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = h
	c = 0
a:
	if b == l0+4 {
		return
	}
	Fn34066(m, l1, c, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto c
	}
	k = Fn31424(m, f)
	a = m.M
	g = k
d:
	b = g
	c = c + 1
	goto a
b:
	return
c:
	d = b
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != l {
		d = e
		goto e
	}
	g = e
	goto d
}
func Fn33958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn33950(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn33434(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn33950(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn33434(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn33950(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn33434(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn33987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn33997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn34001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, c i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	d = l0 + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
	c = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = b
	*J(p.Add(a, u(c))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b
	*I(p.Add(a, v(u(c))+8)) = l0 + 16
	*I(p.Add(a, v(u(c))+20)) = d
	return l0
}
func Fn34006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn34114(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, g, h, e, c, j i
	var k, l d
	f = m.G0
	a = f - 16
	m.G0 = a
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_abs(k)
	l = Fn30212(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*D(p.Add(b, u(a))) = l
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	j = Fn29441(m, a+8, a, c+15)
	b = m.M
	m.G0 = c + e
	m.G0 = a + 16
	return j
}
func Fn34126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l4+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn32868(m, a, l0, l1, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn34248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn34253(m, a, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn34261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var b, a, c, d, e i
	b = m.G0
	a = b - 64
	m.G0 = a
	Fn34263(m, l1, a, l2)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn29889(m, l0, a+32)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn29890(m, a, l0)
	e = m.ExcPending
	if e == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn34401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, j, f, k, d, e, l, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = h
	c = 0
a:
	if b == l0+4 {
		return
	}
	Fn34560(m, l1, c, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto c
	}
	k = Fn31424(m, f)
	a = m.M
	g = k
d:
	b = g
	c = c + 1
	goto a
b:
	return
c:
	d = b
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != l {
		d = e
		goto e
	}
	g = e
	goto d
}
func Fn34483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn33435(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn34475(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn33435(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn34475(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn33435(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn34475(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn34512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn34522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn34526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, c i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	d = l0 + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
	c = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = b
	*J(p.Add(a, u(c))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b
	*I(p.Add(a, v(u(c))+8)) = l0 + 16
	*I(p.Add(a, v(u(c))+20)) = d
	return l0
}
func Fn34531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn34587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, j, f, k, d, e, l, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = h
	c = 0
a:
	if b == l0+4 {
		return
	}
	Fn34706(m, l1, c, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto c
	}
	k = Fn31424(m, f)
	a = m.M
	g = k
d:
	b = g
	c = c + 1
	goto a
b:
	return
c:
	d = b
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != l {
		d = e
		goto e
	}
	g = e
	goto d
}
func Fn34629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn33950(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn34475(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn33950(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn34475(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn33950(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn34475(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn34658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn34668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn34672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, c i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	d = l0 + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
	c = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = b
	*J(p.Add(a, u(c))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b
	*I(p.Add(a, v(u(c))+8)) = l0 + 16
	*I(p.Add(a, v(u(c))+20)) = d
	return l0
}
func Fn34677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn34723(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9012(m, 20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if l0 != 0 {
		c = 10843052
	} else {
		c = 10842864
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*J(p.Add(a, v(u(b))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	return b
}
func Fn34724(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9012(m, 20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if l0 != 0 {
		c = 10844232
	} else {
		c = 10844076
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*J(p.Add(a, v(u(b))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	return b
}
func Fn34750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(c) {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = Fn31907(m, e, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = f + 24
	b = c + 24
b:
	*I(p.Add(a, v(u(l0))+4)) = b
	return b + -24
a:
	g = Fn35091(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	return 0
}
func Fn34760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(c) {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = Fn33868(m, e, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = f + 24
	b = c + 24
b:
	*I(p.Add(a, v(u(l0))+4)) = b
	return b + -24
a:
	g = Fn35097(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	return 0
}
func Fn34764(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9012(m, 20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if l0 != 0 {
		c = 10842696
	} else {
		c = 10842616
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*J(p.Add(a, v(u(b))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	return b
}
func Fn34805(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9012(m, 20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if l0 != 0 {
		c = 10844552
	} else {
		c = 10844356
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*J(p.Add(a, v(u(b))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	return b
}
func Fn34814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(c) {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = Fn31909(m, e, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = f + 20
	b = c + 20
b:
	*I(p.Add(a, v(u(l0))+4)) = b
	return b + -20
a:
	g = Fn35117(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	return 0
}
func Fn34824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(c) {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = Fn33870(m, e, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = f + 20
	b = c + 20
b:
	*I(p.Add(a, v(u(l0))+4)) = b
	return b + -20
a:
	g = Fn35122(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	return 0
}
func Fn34826(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9012(m, 20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if l0 != 0 {
		c = 10844876
	} else {
		c = 10844680
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*J(p.Add(a, v(u(b))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	return b
}
func Fn34835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(c) {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = Fn34773(m, e, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = f + 44
	b = c + 44
b:
	*I(p.Add(a, v(u(l0))+4)) = b
	return b + -44
a:
	g = Fn35127(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	return 0
}
func Fn34845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(c) {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = Fn34788(m, e, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = f + 44
	b = c + 44
b:
	*I(p.Add(a, v(u(l0))+4)) = b
	return b + -44
a:
	g = Fn35132(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	return 0
}
func Fn34962(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, d, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	b = e
a:
	f = base.B2i32(b == c)
	if b == c {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		b = b + 4
		goto a
	}
b:
	return f
c:
	return 0
}
func Fn34977(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, d, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	b = e
a:
	f = base.B2i32(b == c)
	if b == c {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		b = b + 4
		goto a
	}
b:
	return f
c:
	return 0
}
func Fn34991(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h, j i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(b, v(u(l0))+4))
	a = d
a:
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		a = a + 24
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn35004(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h, j i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(b, v(u(l0))+4))
	a = d
a:
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		a = a + 24
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn35019(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h, j i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(b, v(u(l0))+4))
	a = d
a:
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		a = a + 20
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn35033(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h, j i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(b, v(u(l0))+4))
	a = d
a:
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		a = a + 20
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn35048(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h, j i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(b, v(u(l0))+4))
	a = d
a:
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		a = a + 44
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn35066(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h, j i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(b, v(u(l0))+4))
	a = d
a:
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		a = a + 44
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn35153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn35172(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn35154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn35197(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn35184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, g, h, j, k, l i
	var n, o d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = n
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = o
	Fn35191(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn35199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, j, f, a, g, k, c, l, h i
	var n, o, q, r d
	e = 0
	j = m.G0
	f = 16
	a = j - f
	m.G0 = a
	n = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = n
	o = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, u(a))) = o
	g = a + 8
	k = m.G0
	c = k - f
	m.G0 = c
	q = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 8)))
	r = *D(p.Add(b, u(a)))
	if base.F64_lt(q, r) == e {
		h = e
	} else {
		l = Fn29441(m, a, g, c+15)
		b = m.M
		h = l ^ 1
	}
	m.G0 = c + 16
	m.G0 = a + 16
	return h
}
func Fn35201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, j, f, a, g, k, c, l, h i
	var n, o, q, r d
	e = 0
	j = m.G0
	f = 16
	a = j - f
	m.G0 = a
	n = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = n
	o = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, u(a))) = o
	g = a + 8
	k = m.G0
	c = k - f
	m.G0 = c
	q = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 8)))
	r = *D(p.Add(b, u(a)))
	if base.F64_lt(q, r) == e {
		h = e
	} else {
		l = Fn29441(m, a, g, c+15)
		b = m.M
		h = l ^ 1
	}
	m.G0 = c + 16
	m.G0 = a + 16
	return h
}
func Fn35326(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn35353(m, b+8, l0)
	a = m.M
	Fn35341(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -4000
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 4000)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 4000)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 12
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 160
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 25
	goto a
i:
	Fn35380(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn35376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn35524(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn35556(m, b+8, l0)
	a = m.M
	Fn35541(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -4032
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 4032)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 4032)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 14
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 144
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 28
	goto a
i:
	Fn35603(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn35596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn35651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, e, f, g, l, a, n, o, h, j, k i
	var q, r, s, t d
	c = l0
	e = l2
	for {
		if e == 0 {
			break
		}
		f = i(u(e) >> 1)
		g = c + f*24
		l = m.G0
		a = l - 16
		m.G0 = a
		q = *D(p.Add(b, base.MemoryEA(m, v(u(g)), 8, 8)))
		*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = q
		r = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(b, u(a))) = r
		n = Fn29370(m, a+8, a)
		b = m.M
		if n == 0 {
			s = *D(p.Add(b, v(u(a))+8))
			t = *D(p.Add(b, u(a)))
			h = base.F64_lt(s, t)
		} else {
			o = Fn29595(m, g, l1)
			b = m.M
			h = o
		}
		m.G0 = a + 16
		if h != 0 {
			j = e + (f ^ -1)
		} else {
			j = f
		}
		if h != 0 {
			k = g + 24
		} else {
			k = c
		}
		c = k
		e = j
		continue
		break
	}
	return c
}
func Fn35726(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn35752(m, b+8, l0)
	a = m.M
	Fn35741(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -4000
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 4000)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 4000)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 12
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 160
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 25
	goto a
i:
	Fn35779(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn35775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn35896(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, c, e, f, j, A, g, B, k, C, D, l i
	var n, o, E, q, r, s, t, F, G, d, H, h, J i
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn35917(m, b+8, l0)
	a = m.M
	Fn35912(m, b, l0)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+4))
	c = x
	e = y
b:
	f = e
	j = e + -4032
c:
	if f != z {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
e:
	B = *I(p.Add(a, v(u(l0))+8))
	k = (B - g) >> 2
	if u(k) < 3 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, C, 4032)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+4))
	l = D + 4
	*I(p.Add(a, v(u(l0))+4)) = l
	g = l
	goto e
g:
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	d = G
h:
	if d == F {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, H, 4032)
	a = m.M
	d = d + 4
	goto h
f:
	switch k + -1 {
	case 0:
		t = 14
		goto a
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	goto g
l:
	r = c + 4
	*I(p.Add(a, v(u(b))+8)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = s
	c = r
	e = s
	goto b
d:
	n = 144
	o = f + n
	*I(p.Add(a, v(u(b))+12)) = o
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = j + n
	if E != q {
		f = o
		j = q
		goto c
	}
	goto l
a:
	*I(p.Add(a, v(u(l0))+16)) = t
	goto k
j:
	t = 28
	goto a
i:
	Fn35942(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, J-h)
	a = m.M
m:
	return l0
}
func Fn35936(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 << 2
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn35990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c, d, e, h, f, g i
	a = l0
	b = l2
a:
	if b == 0 {
		goto b
	}
	c = i(u(b) >> 1)
	d = a + c*24
	e = Fn30381(m, d, l1)
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	f = c
e:
	if e != 0 {
		goto f
	}
	g = a
g:
	a = g
	b = f
	goto a
b:
	return a
c:
	return 0
d:
	f = b + (c ^ -1)
	goto e
f:
	g = d + 24
	goto g
}
func Fn36075(m *base.Module, l0 float64, l1 float64, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	switch e {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
d:
	return
c:
	Fn36077(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
b:
	Fn36076(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn36090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, k, d, l, e, n, f, o, g, q, h, r, j, c i
	b = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch k {
	case 0:
		d = l0
		goto a
	case 1:
		goto e
	default:
		e = b
	}
f:
	if e == 0 {
		c = b
		goto b
	}
	n = *I(p.Add(a, u(l2)))
	switch n {
	case 0:
		f = l0
		goto c
	case 1:
		goto g
	default:
		g = 0
	}
h:
	if g == 0 {
		c = b
		goto b
	}
	q = *I(p.Add(a, u(l2)))
	switch q {
	case 0:
		h = l0
		goto d
	case 1:
		goto i
	default:
		j = 0
	}
j:
	c = j
b:
	return c
a:
	l = Fn34475(m, d, l2, b, l3)
	a = m.M
	e = l
	goto f
e:
	d = l1
	goto a
c:
	o = Fn34475(m, f, l2, 1, l4)
	a = m.M
	g = o
	goto h
g:
	f = l1
	goto c
d:
	r = Fn34475(m, h, l2, 2, l5)
	a = m.M
	j = r
	goto j
i:
	h = l1
	goto d
}
func Fn36110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, k, d, l, e, n, f, o, g, q, h, r, j, c i
	b = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch k {
	case 0:
		d = l0
		goto a
	case 1:
		goto e
	default:
		e = b
	}
f:
	if e == 0 {
		c = b
		goto b
	}
	n = *I(p.Add(a, u(l2)))
	switch n {
	case 0:
		f = l0
		goto c
	case 1:
		goto g
	default:
		g = 0
	}
h:
	if g == 0 {
		c = b
		goto b
	}
	q = *I(p.Add(a, u(l2)))
	switch q {
	case 0:
		h = l0
		goto d
	case 1:
		goto i
	default:
		j = 0
	}
j:
	c = j
b:
	return c
a:
	l = Fn33434(m, d, l2, b, l3)
	a = m.M
	e = l
	goto f
e:
	d = l1
	goto a
c:
	o = Fn33434(m, f, l2, 1, l4)
	a = m.M
	g = o
	goto h
g:
	f = l1
	goto c
d:
	r = Fn33434(m, h, l2, 2, l5)
	a = m.M
	j = r
	goto j
i:
	h = l1
	goto d
}
func Fn36116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn34475(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn33434(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn34475(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn33434(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn34475(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn33434(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn36137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, k, d, l, e, n, f, o, g, q, h, r, j, c i
	b = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch k {
	case 0:
		d = l0
		goto a
	case 1:
		goto e
	default:
		e = b
	}
f:
	if e == 0 {
		c = b
		goto b
	}
	n = *I(p.Add(a, u(l2)))
	switch n {
	case 0:
		f = l0
		goto c
	case 1:
		goto g
	default:
		g = 0
	}
h:
	if g == 0 {
		c = b
		goto b
	}
	q = *I(p.Add(a, u(l2)))
	switch q {
	case 0:
		h = l0
		goto d
	case 1:
		goto i
	default:
		j = 0
	}
j:
	c = j
b:
	return c
a:
	l = Fn32491(m, d, l2, b, l3)
	a = m.M
	e = l
	goto f
e:
	d = l1
	goto a
c:
	o = Fn32491(m, f, l2, 1, l4)
	a = m.M
	g = o
	goto h
g:
	f = l1
	goto c
d:
	r = Fn32491(m, h, l2, 2, l5)
	a = m.M
	j = r
	goto j
i:
	h = l1
	goto d
}
func Fn36158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, k, d, l, e, n, f, o, g, q, h, r, j, c i
	b = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch k {
	case 0:
		d = l0
		goto a
	case 1:
		goto e
	default:
		e = b
	}
f:
	if e == 0 {
		c = b
		goto b
	}
	n = *I(p.Add(a, u(l2)))
	switch n {
	case 0:
		f = l0
		goto c
	case 1:
		goto g
	default:
		g = 0
	}
h:
	if g == 0 {
		c = b
		goto b
	}
	q = *I(p.Add(a, u(l2)))
	switch q {
	case 0:
		h = l0
		goto d
	case 1:
		goto i
	default:
		j = 0
	}
j:
	c = j
b:
	return c
a:
	l = Fn31493(m, d, l2, b, l3)
	a = m.M
	e = l
	goto f
e:
	d = l1
	goto a
c:
	o = Fn31493(m, f, l2, 1, l4)
	a = m.M
	g = o
	goto h
g:
	f = l1
	goto c
d:
	r = Fn31493(m, h, l2, 2, l5)
	a = m.M
	j = r
	goto j
i:
	h = l1
	goto d
}
func Fn36164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, n, o, q, d, e, f, r, s, t, g, h, j, w, x, y i
	var k, l, c i
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = b
	}
d:
	e = d
e:
	if e == 0 {
		c = b
		goto a
	}
	f = 1
	r = *I(p.Add(a, u(l2)))
	switch r {
	case 0:
		goto f
	case 1:
		goto g
	default:
		g = 0
	}
h:
	h = g
i:
	if h == 0 {
		c = b
		goto a
	}
	j = 2
	w = *I(p.Add(a, u(l2)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	default:
		k = 0
	}
l:
	l = k
m:
	c = l
a:
	return c
c:
	q = Fn32491(m, l1, l2, b, l3)
	a = m.M
	d = q
	goto d
b:
	o = Fn31493(m, l0, l2, b, l3)
	a = m.M
	e = o
	goto e
g:
	t = Fn32491(m, l1, l2, f, l4)
	a = m.M
	g = t
	goto h
f:
	s = Fn31493(m, l0, l2, f, l4)
	a = m.M
	h = s
	goto i
k:
	y = Fn32491(m, l1, l2, j, l5)
	a = m.M
	k = y
	goto l
j:
	x = Fn31493(m, l0, l2, j, l5)
	a = m.M
	l = x
	goto m
}
func Fn36752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g i
	Fn36750(m, l1, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	b = e
b:
	if b != d {
		goto c
	}
	Fn37048(m, l3, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	Fn37048(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = b + 32
	goto b
}
func Fn36753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g i
	Fn36750(m, l1, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	b = e
b:
	if b != d {
		goto c
	}
	Fn37049(m, l3, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	Fn37049(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = b + 32
	goto b
}
func Fn36788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = 1
		goto c
	}
a:
	b = 0
c:
	return b
b:
	return 0
}
func Fn36789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = 1
		goto c
	}
a:
	b = 0
c:
	return b
b:
	return 0
}
func Fn36790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = 0
		goto c
	}
a:
	b = 1
c:
	return b
b:
	return 0
}
func Fn36791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = 0
		goto c
	}
a:
	b = 1
c:
	return b
b:
	return 0
}
func Fn36820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1415406, 10)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn36823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1429966, 15)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn36826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1427687, 12)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn36829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1415390, 15)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn36832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1429945, 20)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn36835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1427669, 17)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn36838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	_, _ = c, j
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
	j = Fn28764(m, l2, 1427441, 23)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn36878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, j, e, k, l, n, f, o, g, c i
	d = 1
	h = Fn36686(m, l0, l1, 0, d, 255)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = d
		goto b
	}
	e = 1
	k = Fn36686(m, l0, l1, e, 2, 5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	n = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(n)
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = -1
	o = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if o&4096 != 0 {
		goto c
	}
	g = 3
d:
	*I(p.Add(a, v(u(l0))+52)) = g
	c = 0
b:
	return c
a:
	return 0
c:
	g = f
	goto d
}
func Fn36890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, j, e, k, l, n, f, o, g, c i
	d = 1
	h = Fn36686(m, l0, l1, 0, d, 255)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = d
		goto b
	}
	e = 1
	k = Fn36686(m, l0, l1, e, 2, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	n = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(n)
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = -1
	o = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if o&4096 != 0 {
		goto c
	}
	g = 3
d:
	*I(p.Add(a, v(u(l0))+52)) = g
	c = 0
b:
	return c
a:
	return 0
c:
	g = f
	goto d
}
func Fn36953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, j, e, k, l, n, f, o, g, c i
	d = 1
	h = Fn36686(m, l0, l1, 0, d, 255)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = d
		goto b
	}
	e = 1
	k = Fn36686(m, l0, l1, e, 2, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	n = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(n)
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = -1
	o = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if o&4096 != 0 {
		goto c
	}
	g = 3
d:
	*I(p.Add(a, v(u(l0))+52)) = g
	c = 0
b:
	return c
a:
	return 0
c:
	g = f
	goto d
}
func Fn37010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, c, f, g, h, k i
	var l j
	_ = h
	d = m.G0
	b = Fn23507(m, l0, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	Fn37012(m, b, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	h = Fn23508(m, b)
	a = m.M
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
func Fn37018(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, c, f, g, h, k i
	var l j
	_ = h
	d = m.G0
	b = Fn23507(m, l0, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		goto b
	}
	Fn37012(m, b, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	h = Fn23508(m, b)
	a = m.M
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
func Fn37154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	m.G0 = a + 16
	return h
}
func Fn37239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, f, C, n, o, E, b, F, G, q, r, g, h, H i
	var J, s, t, w, K, L, N, O, x, P, Q, y, R, S, j, c i
	var T, z i
	var U, V, W, X, A, B d
	k = 0
	l = 56
	e = l0 + l
	f = l1 + l
	U = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(U, V)), d(50)) == k {
		n = k
		goto e
	}
	C = Fn29690(m, e, f)
	a = m.M
	n = C
e:
	if n == 0 {
		goto c
	}
	o = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = W
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = X
	F = Fn29370(m, b+8, b)
	a = m.M
	if F == o {
		q = o
		goto f
	}
	G = Fn29652(m, l0, l1)
	a = m.M
	q = G
f:
	m.G0 = b + 16
	if q == 0 {
		goto c
	}
	r = 32
	g = l1 + r
	h = l0 + r
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if H != J {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if s != t {
		goto h
	}
	w = 18368053
	K = Fn37242(m, w, h)
	a = m.M
	L = Fn37242(m, w, g)
	a = m.M
	c = base.B2i32(K < L)
a:
	return c
c:
	A = *D(p.Add(a, v(u(e))+16))
	B = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(A, B)), d(50)) == 0 {
		goto i
	}
	T = Fn29607(m, e, f)
	a = m.M
	z = T
j:
	return z
b:
	c = j
	goto a
g:
	y = 18368053
	R = Fn37242(m, y, h)
	a = m.M
	S = Fn37242(m, y, g)
	a = m.M
	j = base.B2i32(R < S)
	goto b
h:
	if s != -1 {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	switch N + -1 {
	case 0:
		j = 0
		goto b
	case 1:
		goto l
	default:
	}
d:
	x = 18368054
	P = Fn37243(m, x, h)
	a = m.M
	Q = Fn37243(m, x, g)
	a = m.M
	c = base.B2i32(P < Q)
	goto a
k:
	if t != -1 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch O + -1 {
	case 0:
		j = 1
		goto b
	case 1:
		goto m
	default:
		goto d
	}
l:
	c = 1
	goto a
m:
	c = 0
	goto a
i:
	z = base.F64_lt(A, B)
	goto j
}
func Fn37261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, f, C, n, o, E, b, F, G, q, r, g, h, H i
	var J, s, t, w, K, L, N, O, x, P, Q, y, R, S, j, c i
	var T, z i
	var U, V, W, X, A, B d
	k = 0
	l = 112
	e = l0 + l
	f = l1 + l
	U = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(U, V)), d(50)) == k {
		n = k
		goto e
	}
	C = Fn29690(m, e, f)
	a = m.M
	n = C
e:
	if n == 0 {
		goto c
	}
	o = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = W
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = X
	F = Fn29370(m, b+8, b)
	a = m.M
	if F == o {
		q = o
		goto f
	}
	G = Fn29652(m, l0, l1)
	a = m.M
	q = G
f:
	m.G0 = b + 16
	if q == 0 {
		goto c
	}
	r = 88
	g = l1 + r
	h = l0 + r
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if H != J {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if s != t {
		goto h
	}
	w = 18368056
	K = Fn37242(m, w, h)
	a = m.M
	L = Fn37242(m, w, g)
	a = m.M
	c = base.B2i32(K < L)
a:
	return c
c:
	A = *D(p.Add(a, v(u(e))+16))
	B = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(A, B)), d(50)) == 0 {
		goto i
	}
	T = Fn29607(m, e, f)
	a = m.M
	z = T
j:
	return z
b:
	c = j
	goto a
g:
	y = 18368056
	R = Fn37242(m, y, h)
	a = m.M
	S = Fn37242(m, y, g)
	a = m.M
	j = base.B2i32(R < S)
	goto b
h:
	if s != -1 {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	switch N + -1 {
	case 0:
		j = 0
		goto b
	case 1:
		goto l
	default:
	}
d:
	x = 18368057
	P = Fn37243(m, x, h)
	a = m.M
	Q = Fn37243(m, x, g)
	a = m.M
	c = base.B2i32(P < Q)
	goto a
k:
	if t != -1 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch O + -1 {
	case 0:
		j = 1
		goto b
	case 1:
		goto m
	default:
		goto d
	}
l:
	c = 1
	goto a
m:
	c = 0
	goto a
i:
	z = base.F64_lt(A, B)
	goto j
}
func Fn37293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 - l1
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn37376(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, g, h, e, c, j i
	var k, l d
	f = m.G0
	a = f - 16
	m.G0 = a
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_abs(k)
	l = Fn30212(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*D(p.Add(b, u(a))) = l
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	j = Fn29441(m, a+8, a, c+15)
	b = m.M
	m.G0 = c + e
	m.G0 = a + 16
	return j
}
func Fn37444(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, h, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = l2 - l1
	b = l1
	c = f
	d = e
	for {
		if c == 0 {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
		g = 4
		b = b + g
		c = c + -4
		d = d + g
		continue
		break
	}
	*I(p.Add(a, v(u(l0))+8)) = e + f
	return
}
func Fn37543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 536870912 {
		goto a
	}
	Fn37546(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn37547(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1<<3
		return
	}
b:
	return
}
func Fn37579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn37663(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn37580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn37696(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn37582(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn37703(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn37583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn37716(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn37584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn37713(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn37902(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	if c == 70 {
		goto a
	}
	if c != 48 {
		goto b
	}
a:
	e = 1
	*B(p.Add(a, v(u(l0))+9)) = b(e)
	return
b:
	f = i(*B(p.Add(a, v(u(l0))+6)))
	if 246 < u((f+-58)&255) {
		goto c
	}
	g = 49
	*B(p.Add(a, v(u(l0))+6)) = b(g)
c:
	return
}
func Fn37903(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if c == 70 {
		goto a
	}
	if c != 48 {
		goto b
	}
a:
	e = 1
	*B(p.Add(a, v(u(l0))+9)) = b(e)
	return
b:
	f = i(*B(p.Add(a, u(l0))))
	if 246 < u((f+-58)&255) {
		goto c
	}
	g = 49
	*B(p.Add(a, u(l0))) = b(g)
c:
	return
}
func Fn37905(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	if c == 70 {
		goto a
	}
	if c != 48 {
		goto b
	}
a:
	e = 1
	*B(p.Add(a, v(u(l0))+9)) = b(e)
	return
b:
	f = i(*B(p.Add(a, v(u(l0))+3)))
	if 246 < u((f+-58)&255) {
		goto c
	}
	g = 49
	*B(p.Add(a, v(u(l0))+3)) = b(g)
c:
	return
}
func Fn37907(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	if c == 70 {
		goto a
	}
	if c != 48 {
		goto b
	}
a:
	e = 1
	*B(p.Add(a, v(u(l0))+9)) = b(e)
	return
b:
	f = i(*B(p.Add(a, v(u(l0))+5)))
	if 246 < u((f+-58)&255) {
		goto c
	}
	g = 49
	*B(p.Add(a, v(u(l0))+5)) = b(g)
c:
	return
}
func Fn37919(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	if c == 70 {
		goto a
	}
	if c != 48 {
		goto b
	}
a:
	e = 1
	*B(p.Add(a, v(u(l0))+9)) = b(e)
	return
b:
	f = i(*B(p.Add(a, v(u(l0))+7)))
	if 246 < u((f+-58)&255) {
		goto c
	}
	g = 49
	*B(p.Add(a, v(u(l0))+7)) = b(g)
c:
	return
}
func Fn38032(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	if c == 70 {
		goto a
	}
	if c != 48 {
		goto b
	}
a:
	e = 1
	*B(p.Add(a, v(u(l0))+9)) = b(e)
	return
b:
	f = i(*B(p.Add(a, v(u(l0))+2)))
	if 246 < u((f+-58)&255) {
		goto c
	}
	g = 49
	*B(p.Add(a, v(u(l0))+2)) = b(g)
c:
	return
}
func Fn38103(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if c == 70 {
		goto a
	}
	if c != 48 {
		goto b
	}
a:
	e = 1
	*B(p.Add(a, v(u(l0))+9)) = b(e)
	return
b:
	f = i(*B(p.Add(a, v(u(l0))+1)))
	if 246 < u((f+-58)&255) {
		goto c
	}
	g = 49
	*B(p.Add(a, v(u(l0))+1)) = b(g)
c:
	return
}
func Fn38120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, h, e, j, f, k, l i
	b = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 36
	h = Fn29684(m, l1+d, l2+d)
	a = m.M
	if h == b {
		f = b
	} else {
		e = 56
		j = Fn29687(m, l1+e, l2+e)
		a = m.M
		f = j
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	m.G0 = c + 16
	return f & base.B2i32(l == k)
}
func Fn38157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, y, h, j, z, b, A, B, k, l, n, o, C i
	var E, q, F, G, r, H, J, s, K, t i
	var L, N, O, P, w, x d
	f = 0
	g = 56
	c = l0 + g
	e = l1 + g
	L = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == f {
		h = f
		goto b
	}
	y = Fn29690(m, c, e)
	a = m.M
	h = y
b:
	if h == 0 {
		goto a
	}
	j = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = P
	A = Fn29370(m, b+8, b)
	a = m.M
	if A == j {
		k = j
		goto c
	}
	B = Fn29652(m, l0, l1)
	a = m.M
	k = B
c:
	m.G0 = b + 16
	if k == 0 {
		goto a
	}
	l = 32
	n = l1 + l
	o = l0 + l
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C != E {
		goto d
	}
	q = 18368073
	F = Fn29689(m, q, o)
	a = m.M
	G = Fn29689(m, q, n)
	a = m.M
	s = base.B2i32(F < G)
e:
	return s
a:
	w = *D(p.Add(a, v(u(c))+16))
	x = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, x)), d(50)) == 0 {
		goto f
	}
	K = Fn29607(m, c, e)
	a = m.M
	t = K
g:
	return t
d:
	r = 18368074
	H = Fn38159(m, r, o)
	a = m.M
	J = Fn38159(m, r, n)
	a = m.M
	s = base.B2i32(H < J)
	goto e
f:
	t = base.F64_lt(w, x)
	goto g
}
func Fn38176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	m.G0 = a + 16
	return h
}
func Fn38298(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if c == 70 {
		goto a
	}
	if c != 48 {
		goto b
	}
a:
	e = 1
	*B(p.Add(a, v(u(l0))+9)) = b(e)
	return
b:
	f = i(*B(p.Add(a, v(u(l0))+4)))
	if 246 < u((f+-58)&255) {
		goto c
	}
	g = 49
	*B(p.Add(a, v(u(l0))+4)) = b(g)
c:
	return
}
func Fn38310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn38311(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn38318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn38319(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn38320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn38321(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn38354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn38355(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn38427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, h, e, j, f, k, l i
	b = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 36
	h = Fn29684(m, l1+d, l2+d)
	a = m.M
	if h == b {
		f = b
	} else {
		e = 56
		j = Fn29687(m, l1+e, l2+e)
		a = m.M
		f = j
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	m.G0 = c + 16
	return f & base.B2i32(l == k)
}
func Fn38464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, y, h, z, j, b, k, A, l, n, o, B, C i
	var q, E, F, r, G, H, s, J, t i
	var K, L, w, x d
	f = 0
	g = 56
	c = l0 + g
	e = l1 + g
	K = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(K, L)), d(50)) == f {
		h = f
		goto b
	}
	y = Fn29690(m, c, e)
	a = m.M
	h = y
b:
	if h == 0 {
		goto a
	}
	z = m.G0
	j = 32
	b = z - j
	m.G0 = b
	k = b + 16
	Fn29877(m, l0, k)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	A = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if A == 0 {
		goto a
	}
	l = 32
	n = l1 + l
	o = l0 + l
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if B != C {
		goto c
	}
	q = 18368084
	E = Fn30129(m, q, o)
	a = m.M
	F = Fn30129(m, q, n)
	a = m.M
	s = base.B2i32(E < F)
d:
	return s
a:
	w = *D(p.Add(a, v(u(c))+16))
	x = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, x)), d(50)) == 0 {
		goto e
	}
	J = Fn29607(m, c, e)
	a = m.M
	t = J
f:
	return t
c:
	r = 18368085
	G = Fn38466(m, r, o)
	a = m.M
	H = Fn38466(m, r, n)
	a = m.M
	s = base.B2i32(G < H)
	goto d
e:
	t = base.F64_lt(w, x)
	goto f
}
func Fn38568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn38569(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn38712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, h, e, j, f, k, l i
	b = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 36
	h = Fn29684(m, l1+d, l2+d)
	a = m.M
	if h == b {
		f = b
	} else {
		e = 56
		j = Fn29687(m, l1+e, l2+e)
		a = m.M
		f = j
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	m.G0 = c + 16
	return f & base.B2i32(l == k)
}
func Fn38749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, y, h, j, z, b, A, B, k, l, n, o, C i
	var E, q, F, G, r, H, J, s, K, t i
	var L, N, O, P, w, x d
	f = 0
	g = 56
	c = l0 + g
	e = l1 + g
	L = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == f {
		h = f
		goto b
	}
	y = Fn29690(m, c, e)
	a = m.M
	h = y
b:
	if h == 0 {
		goto a
	}
	j = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = P
	A = Fn29370(m, b+8, b)
	a = m.M
	if A == j {
		k = j
		goto c
	}
	B = Fn29652(m, l0, l1)
	a = m.M
	k = B
c:
	m.G0 = b + 16
	if k == 0 {
		goto a
	}
	l = 32
	n = l1 + l
	o = l0 + l
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C != E {
		goto d
	}
	q = 18368069
	F = Fn29689(m, q, o)
	a = m.M
	G = Fn29689(m, q, n)
	a = m.M
	s = base.B2i32(F < G)
e:
	return s
a:
	w = *D(p.Add(a, v(u(c))+16))
	x = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, x)), d(50)) == 0 {
		goto f
	}
	K = Fn29607(m, c, e)
	a = m.M
	t = K
g:
	return t
d:
	r = 18368070
	H = Fn38159(m, r, o)
	a = m.M
	J = Fn38159(m, r, n)
	a = m.M
	s = base.B2i32(H < J)
	goto e
f:
	t = base.F64_lt(w, x)
	goto g
}
func Fn38825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, y, h, j, z, b, A, B, k, l, n, o, C i
	var E, q, F, G, r, H, J, s, K, t i
	var L, N, O, P, w, x d
	f = 0
	g = 56
	c = l0 + g
	e = l1 + g
	L = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == f {
		h = f
		goto b
	}
	y = Fn29690(m, c, e)
	a = m.M
	h = y
b:
	if h == 0 {
		goto a
	}
	j = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = P
	A = Fn29370(m, b+8, b)
	a = m.M
	if A == j {
		k = j
		goto c
	}
	B = Fn29652(m, l0, l1)
	a = m.M
	k = B
c:
	m.G0 = b + 16
	if k == 0 {
		goto a
	}
	l = 32
	n = l1 + l
	o = l0 + l
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if C != E {
		goto d
	}
	q = 18368065
	F = Fn29689(m, q, o)
	a = m.M
	G = Fn29689(m, q, n)
	a = m.M
	s = base.B2i32(F < G)
e:
	return s
a:
	w = *D(p.Add(a, v(u(c))+16))
	x = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, x)), d(50)) == 0 {
		goto f
	}
	K = Fn29607(m, c, e)
	a = m.M
	t = K
g:
	return t
d:
	r = 18368066
	H = Fn38159(m, r, o)
	a = m.M
	J = Fn38159(m, r, n)
	a = m.M
	s = base.B2i32(H < J)
	goto e
f:
	t = base.F64_lt(w, x)
	goto g
}
func Fn38862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn38863(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn38888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn38889(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn38955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, h, e, j, f, k, l i
	b = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 36
	h = Fn29684(m, l1+d, l2+d)
	a = m.M
	if h == b {
		f = b
	} else {
		e = 56
		j = Fn29687(m, l1+e, l2+e)
		a = m.M
		f = j
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	m.G0 = c + 16
	return f & base.B2i32(l == k)
}
func Fn38992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, y, h, z, j, b, k, A, l, n, o, B, C i
	var q, E, F, r, G, H, s, J, t i
	var K, L, w, x d
	f = 0
	g = 56
	c = l0 + g
	e = l1 + g
	K = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(K, L)), d(50)) == f {
		h = f
		goto b
	}
	y = Fn29690(m, c, e)
	a = m.M
	h = y
b:
	if h == 0 {
		goto a
	}
	z = m.G0
	j = 32
	b = z - j
	m.G0 = b
	k = b + 16
	Fn29877(m, l0, k)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	A = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if A == 0 {
		goto a
	}
	l = 32
	n = l1 + l
	o = l0 + l
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if B != C {
		goto c
	}
	q = 18368080
	E = Fn30129(m, q, o)
	a = m.M
	F = Fn30129(m, q, n)
	a = m.M
	s = base.B2i32(E < F)
d:
	return s
a:
	w = *D(p.Add(a, v(u(c))+16))
	x = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, x)), d(50)) == 0 {
		goto e
	}
	J = Fn29607(m, c, e)
	a = m.M
	t = J
f:
	return t
c:
	r = 18368081
	G = Fn38466(m, r, o)
	a = m.M
	H = Fn38466(m, r, n)
	a = m.M
	s = base.B2i32(G < H)
	goto d
e:
	t = base.F64_lt(w, x)
	goto f
}
func Fn39075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, y, h, z, j, b, k, A, l, n, o, B, C i
	var q, E, F, r, G, H, s, J, t i
	var K, L, w, x d
	f = 0
	g = 56
	c = l0 + g
	e = l1 + g
	K = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(K, L)), d(50)) == f {
		h = f
		goto b
	}
	y = Fn29690(m, c, e)
	a = m.M
	h = y
b:
	if h == 0 {
		goto a
	}
	z = m.G0
	j = 32
	b = z - j
	m.G0 = b
	k = b + 16
	Fn29877(m, l0, k)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	A = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if A == 0 {
		goto a
	}
	l = 32
	n = l1 + l
	o = l0 + l
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if B != C {
		goto c
	}
	q = 18368076
	E = Fn30129(m, q, o)
	a = m.M
	F = Fn30129(m, q, n)
	a = m.M
	s = base.B2i32(E < F)
d:
	return s
a:
	w = *D(p.Add(a, v(u(c))+16))
	x = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, x)), d(50)) == 0 {
		goto e
	}
	J = Fn29607(m, c, e)
	a = m.M
	t = J
f:
	return t
c:
	r = 18368077
	G = Fn38466(m, r, o)
	a = m.M
	H = Fn38466(m, r, n)
	a = m.M
	s = base.B2i32(G < H)
	goto d
e:
	t = base.F64_lt(w, x)
	goto f
}
func Fn39642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn29887(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn39643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l4+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = g
	Fn29876(m, a, l0, l1, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn39708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, s, h, t, j, b, k, w, l, n, x, y, z i
	var o i
	var A, B, q, r d
	f = 0
	g = 56
	c = l0 + g
	e = l1 + g
	A = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(A, B)), d(50)) == f {
		h = f
		goto a
	}
	s = Fn29690(m, c, e)
	a = m.M
	h = s
a:
	if h == 0 {
		goto b
	}
	t = m.G0
	j = 32
	b = t - j
	m.G0 = b
	k = b + 16
	Fn29877(m, l0, k)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	w = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if w != 0 {
		l = 18367581
		n = 32
		x = Fn30129(m, l, l0+n)
		a = m.M
		y = Fn30129(m, l, l1+n)
		a = m.M
		return base.B2i32(x < y)
	}
b:
	q = *D(p.Add(a, v(u(c))+16))
	r = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, r)), d(50)) == 0 {
		goto c
	}
	z = Fn29607(m, c, e)
	a = m.M
	o = z
d:
	return o
c:
	o = base.F64_lt(q, r)
	goto d
}
func Fn39727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, s, h, t, j, b, k, w, l, n, x, y, z i
	var o i
	var A, B, q, r d
	f = 0
	g = 120
	c = l0 + g
	e = l1 + g
	A = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(A, B)), d(50)) == f {
		h = f
		goto a
	}
	s = Fn29690(m, c, e)
	a = m.M
	h = s
a:
	if h == 0 {
		goto b
	}
	t = m.G0
	j = 32
	b = t - j
	m.G0 = b
	k = b + 16
	Fn29877(m, l0, k)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	w = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if w != 0 {
		l = 18367583
		n = 96
		x = Fn30129(m, l, l0+n)
		a = m.M
		y = Fn30129(m, l, l1+n)
		a = m.M
		return base.B2i32(x < y)
	}
b:
	q = *D(p.Add(a, v(u(c))+16))
	r = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, r)), d(50)) == 0 {
		goto c
	}
	z = Fn29607(m, c, e)
	a = m.M
	o = z
d:
	return o
c:
	o = base.F64_lt(q, r)
	goto d
}
func Fn39973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, g, h, e, j, k, l, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = b - c
	if c <= b {
		f = d
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		h = *I(p.Add(a, v(u(l1))+4))
		e = g + h*28
		j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		k = *I(p.Add(a, v(u(e))+4))
		l = base.I32_div_s(j-k, i(24))
		f = d + l + -1
	}
	return f
}
func Fn40137(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, g, h, e, c, j i
	var k, l d
	f = m.G0
	a = f - 16
	m.G0 = a
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_abs(k)
	l = Fn30212(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*D(p.Add(b, u(a))) = l
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	j = Fn29441(m, a+8, a, c+15)
	b = m.M
	m.G0 = c + e
	m.G0 = a + 16
	return j
}
func Fn40218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f i
	var g, h, c, j, k, e, l, n d
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(f)
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	c = base.F64_sub(g, h)
	*D(p.Add(a, u(l0))) = c
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	e = base.F64_sub(j, k)
	*D(p.Add(a, v(u(l0))+8)) = base.F64_neg(e)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	n = *D(p.Add(a, v(u(l3))+8))
	*D(p.Add(a, v(u(l0))+16)) = base.F64_sub(base.F64_mul(e, l), base.F64_mul(c, n))
	return
}
func Fn40228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, g, h, e, j, k, l, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = b - c
	if c <= b {
		f = d
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		h = *I(p.Add(a, v(u(l1))+4))
		e = g + h*28
		j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		k = *I(p.Add(a, v(u(e))+4))
		l = base.I32_div_s(j-k, i(24))
		f = d + l + -1
	}
	return f
}
func Fn40285(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, e, c, f, k, g, b i
	var l, n, o, q, r, s j
	var t d
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = m.G0
	g = 32
	b = k - g
	m.G0 = b
	l = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = n
	Fn40297(m, b, l1, b+e)
	a = m.M
	o = *J(p.Add(a, u(b)))
	q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = q
	*J(p.Add(a, u(c))) = o
	m.G0 = b + g
	r = *J(p.Add(a, u(c)))
	s = *J(p.Add(a, v(u(c))+8))
	t = Fn9604(m, r, s)
	a = m.M
	m.G0 = c + 16
	return t
}
func Fn40286(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, e, c, f, k, g, b i
	var l, n, o, q, r, s j
	var t d
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = m.G0
	g = 32
	b = k - g
	m.G0 = b
	l = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = n
	Fn40299(m, b, l1, b+e)
	a = m.M
	o = *J(p.Add(a, u(b)))
	q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = q
	*J(p.Add(a, u(c))) = o
	m.G0 = b + g
	r = *J(p.Add(a, u(c)))
	s = *J(p.Add(a, v(u(c))+8))
	t = Fn9604(m, r, s)
	a = m.M
	m.G0 = c + 16
	return t
}
func Fn40326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 536870912 {
		goto a
	}
	Fn40329(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn40330(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1<<3
		return
	}
b:
	return
}
func Fn40412(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, j i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
	c = 0
a:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return c
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		a = a + 20
		c = h + c
		goto a
	}
	return 0
}
func Fn40419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f i
	var g, h, j, k d
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if c != 0 {
		Fn34286(m, l0, l1)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return
		}
		return
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(l0))) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(l0))+8)) = h
	j = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(l0))+16)) = j
	e = 1
	*B(p.Add(a, v(u(l0))+48)) = b(e)
	k = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(l0))+24)) = k
	return
}
func Fn40456(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, j i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
	c = 0
a:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return c
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		a = a + 20
		c = h + c
		goto a
	}
	return 0
}
func Fn40499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, j, k, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != f {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if d != g {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if d != h {
		goto b
	}
	return 1
a:
	return b
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	b = base.B2i32(j == k)
	goto a
}
func Fn40638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f i
	var g, h, j, k, c, l, n d
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if e != 0 {
		c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		l = *D(p.Add(a, u(l0)))
		if base.F64_lt(c, l) == 0 {
		} else {
			*D(p.Add(a, u(l0))) = c
		}
		n = *D(p.Add(a, v(u(l0))+16))
		if base.F64_gt(c, n) == 0 {
		} else {
			*D(p.Add(a, v(u(l0))+16)) = c
		}
		Fn32293(m, l0, l1)
		a = m.M
		return
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(l0))) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(l0))+8)) = h
	j = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(l0))+16)) = j
	f = 1
	*B(p.Add(a, v(u(l0))+33)) = b(f)
	k = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(l0))+24)) = k
	return
}
func Fn40737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, b, j, c, k, g, f, l i
	var n, o, q d
	h = m.G0
	e = 16
	b = h - e
	m.G0 = b
	j = m.G0
	c = j - e
	m.G0 = c
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(n, o)
	Fn29844(m, c+8)
	a = m.M
	q = *D(p.Add(a, v(u(c))+8))
	m.G0 = c + e
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	*J(p.Add(a, u(b))) = 0
	k = m.G0
	g = 16
	f = k - g
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + g
	m.G0 = b + 16
	return l
}
func Fn40752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, j, k, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != f {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if d != g {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if d != h {
		goto b
	}
	return 1
a:
	return b
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	b = base.B2i32(j == k)
	goto a
}
func Fn40889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f i
	var g, h, j, k d
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if c != 0 {
		Fn34286(m, l0, l1)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return
		}
		return
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(l0))) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(l0))+8)) = h
	j = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(l0))+16)) = j
	e = 1
	*B(p.Add(a, v(u(l0))+48)) = b(e)
	k = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(l0))+24)) = k
	return
}
func Fn40996(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var q, e, r, s, b, t, f, c, g, w, j, k, l i
	var x, y, h, z, n, o, A d
	q = m.G0
	e = q - 16
	m.G0 = e
	Fn40345(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = x
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	y = Fn41006(m, l1, f)
	a = m.M
	c = f + 24
	g = f
	h = y
b:
	if c != t {
		goto c
	}
	l = g
d:
	A = Fn41005(m, l1, l, e+8)
	a = m.M
	m.G0 = b + 16
	m.G0 = e + 16
	return A
a:
	return d(0)
c:
	z = Fn41006(m, l1, c)
	a = m.M
	*D(p.Add(a, u(b))) = z
	w = Fn29370(m, b, b+8)
	a = m.M
	if w != 0 {
		l = c
		goto d
	}
	n = *D(p.Add(a, u(b)))
	j = base.F64_lt(n, h)
	if j != 0 {
		goto e
	}
	k = g
f:
	if j != 0 {
		goto g
	}
	o = h
h:
	c = c + 24
	g = k
	h = o
	goto b
e:
	k = c
	goto f
g:
	o = n
	goto h
}
func Fn41084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, e, f, a i
	b = 0
	if l2 == b {
		a = b
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if 3 < u(d+-3) {
			a = b
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
			switch e + -1 {
			case 0:
				f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 60, 1))))
				a = f
			default:
				a = 0
			case 2:
				a = 1
			}
		}
	}
	return a & 1
}
func Fn41169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, e, f, a i
	b = 0
	if l2 == b {
		a = b
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if 3 < u(d+-3) {
			a = b
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
			switch e + -1 {
			case 0:
				f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 60, 1))))
				a = f
			default:
				a = 0
			case 2:
				a = 1
			}
		}
	}
	return a & 1
}
func Fn41234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var d, a, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(e)
	*I(p.Add(c, v(u(l0))+32)) = -1
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	Fn31444(m, a+4, l1, a+12)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var d, a, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(e)
	*I(p.Add(c, v(u(l0))+32)) = -1
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	Fn31444(m, a+4, l1, a+12)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d i
	var e, f j
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l3+48)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = e
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 40, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = f
	Fn30586(m, l0, l1, l2, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d i
	var e, f j
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l3+48)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = e
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 40, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = f
	Fn30585(m, l0, l1, l2, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d i
	var e, f j
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l3+48)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = e
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 40, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = f
	Fn30613(m, l0, l1, l2, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, e, f, b, h, j, k, l, n, o, q, r i
	var s, t, w, x, y, z, A, B d
	g = 24
	c = l1 + g
	e = l2 + g
	f = 1
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(s, t) != 0 {
		b = f
		goto a
	}
	w = *D(p.Add(a, v(u(c))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	if base.F64_gt(w, x) != 0 {
		b = f
		goto a
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	z = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(y, z) != 0 {
		b = f
		goto a
	}
	A = *D(p.Add(a, v(u(c))+16))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(A, B) != 0 {
		b = f
		goto a
	}
	b = 0
a:
	if b != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn41647(m, h, j, l1, k, l, l2, 0, n, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	return
c:
	return
}
func Fn41710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, e, w, b, j, f, x, y, z, A, B, C, E, F i
	var k, l, n, g, o, G, q, r, s, t, H, J, K, L d
	h = 24
	c = l1 + h
	e = l2 + h
	w = m.G0
	b = w - 16
	m.G0 = b
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = n
	if base.F64_lt(base.F64_sub(l, k), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	o = base.F64_sub(g, n)
	if base.F64_lt(o, d(6.283185307179586)) == 0 {
		goto a
	}
	G = Fn29993(m, b+8, b)
	a = m.M
	q = *D(p.Add(a, v(u(b))+8))
	r = base.F64_add(G, q)
	if base.F64_gt(r, l) == 0 {
		goto a
	}
	s = base.F64_add(o, base.F64_add(r, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(s, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	t = s
d:
	if base.F64_lt(t, q) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	H = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(H, J) != 0 {
		f = j
		goto b
	}
	K = *D(p.Add(a, v(u(c))+16))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(K, L) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn41736(m, x, y, l1, z, A, l2, 0, B, C, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
e:
	return
c:
	t = g
	goto d
f:
	return
}
func Fn41832(m *base.Module, l0 float64) float64 {
	var a, b d
	if base.F64_le(base.F64_abs(l0), d(3.141592653589793)) != 0 {
		b = l0
	} else {
		a = base.F64_add(l0, d(3.141592653589793))
		b = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(a, d(6.283185307179586))), d(-6.283185307179586)), a), d(-3.141592653589793))
	}
	return b
}
func Fn41871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f j
	_ = c
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = 10891920
	c = Fn7939(m, l0+8, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		f = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		{
			m.ExcTag = u(e)
			m.ExcVals[0] = v(f)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn42148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, e, f d
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	b = d(0.9213177319235613)
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(c, b), base.F64_add(base.F64_mul(base.F64_abs(e), d(-0.3183098861837907)), d(1)))
	f = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(f, b)
	return
}
func Fn42149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, c, f d
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	b = d(0.9213177319235613)
	c = base.F64_div(e, b)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(f, base.F64_mul(base.F64_add(base.F64_mul(base.F64_abs(c), d(-0.3183098861837907)), d(1)), b))
	return
}
func Fn42185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, k, f, g, l, n, o, q, b, r, s d
	var t, e, h, w i
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	t = m.G0
	e = t - 16
	m.G0 = e
	h = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(h) {
		if u(h) < 2146435072 {
			w = Fn11984(m, c, e)
			a = m.M
			f = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			g = *D(p.Add(a, u(e)))
			switch w & 3 {
			default:
				l = Fn11982(m, g, f)
				a = m.M
				b = l
			case 1:
				n = Fn11985(m, g, f, 1)
				a = m.M
				b = base.F64_neg(n)
			case 2:
				o = Fn11982(m, g, f)
				a = m.M
				b = base.F64_neg(o)
			case 3:
				q = Fn11985(m, g, f, 1)
				a = m.M
				b = q
			}
		} else {
			b = base.F64_sub(c, c)
		}
	} else {
		if u(h) < 1044816030 {
			b = d(1)
		} else {
			k = Fn11982(m, c, d(0))
			a = m.M
			b = k
		}
	}
	m.G0 = e + 16
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(r, base.F64_mul(base.F64_add(b, d(1)), d(0.4410127717245515)))
	s = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(s, d(0.882025543449103))
	return
}
func Fn42186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, c, n, f, g, o, q, r, s, b d
	var t, e, h, w i
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = base.F64_mul(l, d(1.133754013619113))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	t = m.G0
	e = t - 16
	m.G0 = e
	h = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(h) {
		if u(h) < 2146435072 {
			w = Fn11984(m, c, e)
			a = m.M
			f = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			g = *D(p.Add(a, u(e)))
			switch w & 3 {
			default:
				o = Fn11982(m, g, f)
				a = m.M
				b = o
			case 1:
				q = Fn11985(m, g, f, 1)
				a = m.M
				b = base.F64_neg(q)
			case 2:
				r = Fn11982(m, g, f)
				a = m.M
				b = base.F64_neg(r)
			case 3:
				s = Fn11985(m, g, f, 1)
				a = m.M
				b = s
			}
		} else {
			b = base.F64_sub(c, c)
		}
	} else {
		if u(h) < 1044816030 {
			b = d(1)
		} else {
			n = Fn11982(m, c, d(0))
			a = m.M
			b = n
		}
	}
	m.G0 = e + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(k, d(2.267508027238226)), base.F64_add(b, d(1)))
	return
}
func Fn42694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, c, g d
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	b = d(0.79788456)
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(e, b), base.F64_sub(d(1), base.F64_mul(base.F64_mul(f, c), c)))
	g = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(g, b)
	return
}
func Fn42695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, c, b, f, g d
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = d(0.79788456)
	b = base.F64_div(e, c)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(f, base.F64_mul(base.F64_sub(d(1), base.F64_mul(base.F64_mul(g, b), b)), c))
	return
}
func Fn42699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, c, g d
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	b = d(0.79788456)
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(e, b), base.F64_sub(d(1), base.F64_mul(base.F64_mul(f, c), c)))
	g = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(g, b)
	return
}
func Fn42700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, c, b, f, g d
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = d(0.79788456)
	b = base.F64_div(e, c)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(f, base.F64_mul(base.F64_sub(d(1), base.F64_mul(base.F64_mul(g, b), b)), c))
	return
}
func Fn43010(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	_, _ = e, f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if d != 1 {
		} else {
			e = Fn7946(m, b+40)
			a = m.M
			f = Fn7946(m, b+8)
			a = m.M
		}
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn43599(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10996780
	b = l0 + -92
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10996760
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+100))
		e = *I(p.Add(a, v(u(l0))+108))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	return b
}
func Fn43741(m *base.Module, l0 int32) {
	a := m.M
	var g, h, l, n, b, o, q, r i
	var c, d, s, t, e, f j
	_, _ = o, q
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 14770652, 1))))
	if g != 1 {
		goto a
	}
	h = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17709712, 4)))
	if l == h {
		goto a
	}
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	d = 1000000000
	o = Fn9115(m, 0, d, b+8)
	a = m.M
	s = *J(p.Add(a, v(u(b))+8))
	t = base.I64_div_u_s(s, d)
	m.G0 = b + 16
	e = j(*U(p.Add(a, k[17])))
	if e == 0 {
		goto b
	}
	f = t - e
c:
	q = Fn43684(m, l0, f, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
a:
	return
b:
	f = c
	goto c
d:
	return
}
func Fn43831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn43936(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var b, d, e, f, g, j, k, c, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[e].(func(*base.Module, i, i, i))(m, b, l1, base.I32_wrap_i64(l2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))) = h(g)
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn52701(m, j, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
		return base.B2i32(c != 0)
	}
a:
	return 0
}
func Fn44219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if c != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+64))
		*I(p.Add(a, v(u(b))+44)) = d
	}
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4))) = c
	return g
}
func Fn44461(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return l0 + -104
}
func Fn44469(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return l0 + -112
}
func Fn44476(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return l0 + -104
}
func Fn44479(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+244)) = 0
	}
	return l0
}
func Fn44484(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return l0 + -240
}
func Fn44498(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return l0 + -96
}
func Fn44541(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return l0 + -104
}
func Fn44623(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return l0 + -104
}
func Fn44682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a, c, d, e, f, g, h i
	var k j
	_, _ = d, g
	b = m.G0
	a = Fn44668(m, l0, l1, l3)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn44708(m, a+8, l2)
	e = m.ExcPending
	if e == 0 {
		return a
	}
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = Fn44676(m, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn44683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a, c, d, e, f, g, h i
	var k j
	_, _ = d, g
	b = m.G0
	a = Fn44671(m, l0, l1, l3)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn44708(m, a+8, l2)
	e = m.ExcPending
	if e == 0 {
		return a
	}
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = Fn44675(m, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn44737(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11013000
	*I(p.Add(a, u(l0))) = 11012948
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*J(p.Add(a, v(u(l0))+8)) = 0
	return l0
}
func Fn44742(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 11012844
	*I(p.Add(a, u(l0))) = 11012700
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		Fn9016(m, b)
		a = m.M
		c = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
		*I(p.Add(a, v(u(l0))+32)) = c
	}
	return l0
}
func Fn44878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 1 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = 0
	*I(p.Add(a, v(u(l1))+16)) = c
	if b == c {
		goto a
	}
	Fn9058(m, b)
	a = m.M
a:
	Fn9058(m, l1)
	a = m.M
c:
	return
b:
	if l1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn45075(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11013556
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if c != 1 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 12)
	a = m.M
	return
b:
	return
}
func Fn45079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, d, e i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if f != 1 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = 0
	*I(p.Add(a, v(u(l1))+12)) = c
	if b == c {
		goto a
	}
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
		goto c
	}
	Fn9058(m, d)
	a = m.M
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e == 0 {
		goto d
	}
	Fn9058(m, e)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
a:
	Fn9058(m, l1)
	a = m.M
e:
	return
b:
	if l1 == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn45085(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e i
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11013880
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	Fn2714(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn45093(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e i
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11013916
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	Fn2714(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn45196(m *base.Module, l0 int32) {
	a := m.M
	var f, q, c, g, d, h, b, r, j, e, k, l, n, o, s i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if f == 0 {
	} else {
		q = *I(p.Add(a, v(u(l0))+40))
		c = f
		g = q
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = g
			*I(p.Add(a, v(u(l0))+40)) = d
			h = *I(p.Add(a, u(c)))
			if h != 0 {
				c = h
				g = d
				continue
			}
			break
			break
		}
	}
	b = l0 + 44
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if r == 0 {
	} else {
		j = *I(p.Add(a, v(u(b))+12))
		if j == 0 {
		} else {
			e = j
			for {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				Fn9058(m, e)
				a = m.M
				if k != 0 {
					e = k
					continue
				}
				break
				break
			}
		}
		l = 0
		*I(p.Add(a, v(u(b))+12)) = l
		n = *I(p.Add(a, v(u(b))+4))
		if n == l {
		} else {
			o = n << 2
			if o == 0 {
			} else {
				s = *I(p.Add(a, u(b)))
				base.MemoryFill(m, s, i(0), o)
			}
		}
		*I(p.Add(a, v(u(b))+20)) = 0
	}
	return
}
func Fn45265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 1 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = 0
	*I(p.Add(a, v(u(l1))+12)) = c
	if b == c {
		goto a
	}
	Fn9058(m, b)
	a = m.M
a:
	Fn9058(m, l1)
	a = m.M
c:
	return
b:
	if l1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn45301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn45370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn22738(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 << 2
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn45623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l5
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	m.T0[e].(func(*base.Module, i, i, i, i, i, i))(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn45672(m *base.Module, l0 int32) {
	a := m.M
	var b, e, d, f, g, c, h, j, l, n i
	_, _ = g, n
	b = l0 + 1140
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e&15 != 0 {
		goto a
	}
	d = 0
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if f == d {
		goto b
	}
a:
	g = Fn9547(m, b, 0)
	a = m.M
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14228, 4)))
	if c == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+v(k[18]))) = 0
c:
	n = Fn9550(m, b)
	a = m.M
	return
d:
	return
}
func Fn45864(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h i
	c = m.G0
	Fn43807(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8))) = 0
	f = 1
	*B(p.Add(a, v(u(l0))+296)) = b(f)
	*I(p.Add(a, v(u(l0))+292)) = 0
	g = Fn43695(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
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
func Fn45886(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if d != 64 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+1184))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 14180, 4)))
	if e == 0 {
		goto a
	}
	c = Fn8999(m, b, 11017748, 11017924, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 14180, 4)))
	Fn45879(m, g, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn45897(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 11012844
	*I(p.Add(a, u(l0))) = 11020172
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		Fn9016(m, b)
		a = m.M
		c = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
		*I(p.Add(a, v(u(l0))+32)) = c
	}
	return l0
}
func Fn46527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		b = c
		goto b
	}
	j = Fn46585(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn46347(m, j, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = base.B2i32(u(n) < 5)
b:
	return b
a:
	return 0
}
func Fn46528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		b = c
		goto b
	}
	j = Fn46585(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn46347(m, j, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = base.B2i32(n == 6)
b:
	return b
a:
	return 0
}
func Fn46578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn46737(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h i
	_ = f
	b = 0
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	if c == b {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = Fn52215(m, e, 24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn46856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47856(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46853(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46857(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn46880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47868(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46873(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46881(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn46894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47873(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46891(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46895(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn46908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47906(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46905(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46909(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn46923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47910(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 196, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46924(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46925(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn46944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47879(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46945(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46946(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn46959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47860(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 416, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46960(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46961(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn46984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47915(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46981(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46985(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn46995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47863(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46996(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46997(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn47016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47885(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 280, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47009(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn47017(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn47041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47897(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47036(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn47042(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn47062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn47891(m, c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47063(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn47064(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn47966(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027656
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn47972(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027856
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn47983(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, d, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	b = Fn14822(m, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	m.T0[k].(func(*base.Module, i, i, i))(m, d, b, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return base.B2i32(b != 0)
a:
	return 0
}
func Fn47995(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, d, j, k, l i
	c = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8)))
	f = *I(p.Add(a, base.MemoryEA32(m, u(c), 56, 60)))
	b = Fn14820(m, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA32(m, u(h), 4, 8)))
	j = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA32(m, u(j), 48, 52)))
	m.T0[k].(func(*base.Module, i, i, i))(m, d, b, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return base.B2i32(b != 0)
a:
	return 0
}
func Fn48478(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, j, k, b, c, l, e, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, h, d, E, f, F, G, H, J, K, L, N i
	var O, P, Q, R, T, U, V i
	g = l0 + -312
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+-56)), 0, 4)))
	b = g + k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11048944
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11048832
	c = b + 164
	l = m.G0
	e = l - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 300
	Fn23093(m, e+12)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, b+288, n)
	a = m.M
	o = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, b+276, o)
	a = m.M
	q = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, b+264, q)
	a = m.M
	r = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, b+252, r)
	a = m.M
	s = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, b+240, s)
	a = m.M
	t = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, b+228, t)
	a = m.M
	w = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, b+216, w)
	a = m.M
	x = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, b+204, x)
	a = m.M
	y = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, z)
		a = m.M
	}
	A = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, B)
		a = m.M
	}
	C = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, D)
		a = m.M
	}
	m.G0 = e + 16
	h = 12
	d = b + h
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 148
	Fn23093(m, f+h)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	Fn46651(m, b+136, F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+116))
	Fn46652(m, b+124, G)
	a = m.M
	H = *I(p.Add(a, v(u(d))+104))
	Fn46651(m, b+112, H)
	a = m.M
	J = *I(p.Add(a, v(u(d))+92))
	Fn46652(m, b+100, J)
	a = m.M
	K = *I(p.Add(a, v(u(d))+80))
	Fn46651(m, b+88, K)
	a = m.M
	L = *I(p.Add(a, v(u(d))+68))
	Fn46652(m, b+76, L)
	a = m.M
	N = *I(p.Add(a, v(u(d))+56))
	Fn46651(m, b+64, N)
	a = m.M
	O = *I(p.Add(a, v(u(d))+44))
	Fn46652(m, b+52, O)
	a = m.M
	P = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(d))+28))
		Fn9058(m, Q)
		a = m.M
	}
	R = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < R {
	} else {
		T = *I(p.Add(a, v(u(d))+16))
		Fn9058(m, T)
		a = m.M
	}
	U = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < U {
	} else {
		V = *I(p.Add(a, v(u(d))+4))
		Fn9058(m, V)
		a = m.M
	}
	m.G0 = f + 16
	return b
}
func Fn48539(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, j, k, b, c, l, e, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, h, d, E, f, F, G, H, J, K, L, N i
	var O, P, Q, R, T, U, V i
	g = l0 + -312
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+-56)), 0, 4)))
	b = g + k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11054744
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11054632
	c = b + 164
	l = m.G0
	e = l - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 300
	Fn23093(m, e+12)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, b+288, n)
	a = m.M
	o = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, b+276, o)
	a = m.M
	q = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, b+264, q)
	a = m.M
	r = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, b+252, r)
	a = m.M
	s = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, b+240, s)
	a = m.M
	t = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, b+228, t)
	a = m.M
	w = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, b+216, w)
	a = m.M
	x = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, b+204, x)
	a = m.M
	y = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, z)
		a = m.M
	}
	A = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, B)
		a = m.M
	}
	C = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, D)
		a = m.M
	}
	m.G0 = e + 16
	h = 12
	d = b + h
	E = m.G0
	f = E - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 148
	Fn23093(m, f+h)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	Fn46651(m, b+136, F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+116))
	Fn46652(m, b+124, G)
	a = m.M
	H = *I(p.Add(a, v(u(d))+104))
	Fn46651(m, b+112, H)
	a = m.M
	J = *I(p.Add(a, v(u(d))+92))
	Fn46652(m, b+100, J)
	a = m.M
	K = *I(p.Add(a, v(u(d))+80))
	Fn46651(m, b+88, K)
	a = m.M
	L = *I(p.Add(a, v(u(d))+68))
	Fn46652(m, b+76, L)
	a = m.M
	N = *I(p.Add(a, v(u(d))+56))
	Fn46651(m, b+64, N)
	a = m.M
	O = *I(p.Add(a, v(u(d))+44))
	Fn46652(m, b+52, O)
	a = m.M
	P = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(d))+28))
		Fn9058(m, Q)
		a = m.M
	}
	R = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < R {
	} else {
		T = *I(p.Add(a, v(u(d))+16))
		Fn9058(m, T)
		a = m.M
	}
	U = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < U {
	} else {
		V = *I(p.Add(a, v(u(d))+4))
		Fn9058(m, V)
		a = m.M
	}
	m.G0 = f + 16
	return b
}
func Fn48961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	if l2 != 1062 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = d
	Fn52178(m, 3822, 0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return base.B2i32(l2 == 1062)
b:
	return 0
}
func Fn48992(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11062676
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11062548
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, d)
		a = m.M
	}
	return b
}
func Fn49542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	if l2 != 1062 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = d
	Fn52178(m, 1826, 0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return base.B2i32(l2 == 1062)
b:
	return 0
}
func Fn49642(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 11070032
	*I(p.Add(a, u(l0))) = 11069460
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 235, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+224))
		Fn9058(m, c)
		a = m.M
	}
	d = Fn50473(m, l0, 11070336)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn50622(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, k, l, n, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 0
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+92))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l ^ 1
b:
	return d
a:
	return 0
}
func Fn50669(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, k, l, n, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 0
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+60))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l ^ 1
b:
	return d
a:
	return 0
}
func Fn50690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h i
	var j d
	c = Fn50684(m, l0+8, l1, l2+16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 456, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 496, 1))))
	if f != 1 {
	} else {
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 512, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(g)
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 528, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 121, 1))) = b(h)
	}
	return c
}
func Fn50962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn50963(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = d
	if b == d {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if e != 1 {
		} else {
			c = b + 20
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, u(c)))
				h = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	return l0
}
func Fn50993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o j
	_ = f
	d = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 12
	f = Fn29655(m, b+c, l1+c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
b:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o j
	_ = f
	d = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 12
	f = Fn29655(m, b+c, l1+c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
b:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o j
	_ = f
	d = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 12
	f = Fn29655(m, b+c, l1+c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
b:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o j
	_ = f
	d = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 12
	f = Fn29655(m, b+c, l1+c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
b:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o j
	_ = f
	d = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 12
	f = Fn29655(m, b+c, l1+c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
b:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o j
	_ = f
	d = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 12
	f = Fn29655(m, b+c, l1+c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
b:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51056(m *base.Module, l0 int32, l1 int32) int32 {
	var c, a, d, b, e, f, g, h, k i
	var l j
	_, _, _ = e, h, k
	c = m.G0
	a = Fn51003(m, l0, l1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 24
	e = Fn51055(m, a+b, l1+b)
	f = m.ExcPending
	if f == 0 {
		return a
	}
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = Fn7946(m, a+12)
	k = Fn7946(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o j
	_ = f
	d = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 12
	f = Fn29655(m, b+c, l1+c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
b:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn51079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j i
	c = Fn51077(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = f
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = j
	return c
}
func Fn51116(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51117(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51118(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51119(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51120(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51121(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51122(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51123(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51124(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51125(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51126(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51127(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51128(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51129(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51130(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51131(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51132(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	if b&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = l0 + 4
	m.T0[c].(func(*base.Module, i, i, i))(m, d, d, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return
c:
	return
}
func Fn51162(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var b, a i
	var c, d, e j
	b = 0
	c = *J(p.Add(f, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if 1844674407370955161 < v(c) {
		a = b
	} else {
		d = c * 10
		e = base.I64_extend_i32_s(l1)
		if v(47-e) < v(d) {
			a = b
		} else {
			*J(p.Add(f, u(l0))) = e + d + -48
			a = 1
		}
	}
	return a
}
func Fn51226(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c, j, k i
	_, _ = j, k
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if d != 0 {
	} else {
		e = *I(p.Add(a, v(u(l0))+4))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, v(u(l0))+8))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		b = h
		for {
			if b == f {
				break
			}
			c = b + -56
			j = Fn50969(m, b+-32)
			a = m.M
			k = Fn7946(m, c)
			a = m.M
			b = c
			continue
			break
		}
	}
	return l0
}
func Fn51531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	if l2 != 1062 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = d
	Fn52178(m, 3606, 0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return base.B2i32(l2 == 1062)
b:
	return 0
}
func Fn51909(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	Fn18604(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+1024))
	Fn25478(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1084, 4)))
	Fn23201(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, v(u(b))+1084)) = c
	j = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 132, 4))) = c
	Fn24135(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn52100(m *base.Module, l0 int32) {
	var f u
	a := m.M
	var c, g, b, h, j, k, d, e, l, n, o i
	_, _ = j, n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
		b = g
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if h != 0 {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
				if k == 0 {
				} else {
					d = b + 8
					for {
						f++
						if f&16383 == 0 {
							base.SpinRelax()
						}
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
						l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(e), base.Ui32(e+1)))
						if e != l {
							continue
						}
						break
						break
					}
					n = Fn9368(m, d, 1)
					a = m.M
				}
			} else {
				j = Fn9521(m, b, 1)
				a = m.M
			}
			o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
			*I(p.Add(a, v(u(b))+52)) = 0
			if b != c {
				b = o
				continue
			}
			break
			break
		}
		*I(p.Add(a, u(l0))) = 0
	}
	return
}
func Fn52119(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, e, f i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18399560, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn52128(m, b+8)
			a = m.M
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
	e = 0
	f = *I(p.Add(a, k[19]))
	*I(p.Add(a, k[19])) = e
	if f == e {
	} else {
		Fn9058(m, f)
		a = m.M
	}
	return
}
func Fn52130(m *base.Module) {
	a := m.M
	var g, c, b, d, e, f i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18399560, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn52128(m, b+8)
			a = m.M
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
	e = 0
	f = *I(p.Add(a, k[19]))
	*I(p.Add(a, k[19])) = e
	if f == e {
	} else {
		Fn9058(m, f)
		a = m.M
	}
	return
}
func Fn52151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = Fn52149(m, l0, (c+7)&-8, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b == 0 {
	} else {
		e = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
		*I(p.Add(a, v(u(l0))+4)) = b + 8
		*I(p.Add(a, u(l0))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(l0))+8)) = f
	}
	return base.B2i32(b == 0)
}
func Fn52347(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l0
	Fn52339(m, a+8, l0, a+4)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e + 28
}
func Fn52414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = d - c
	if u(l1) <= u(b) {
		if u(b) <= u(l1) {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c + l1
		}
		return
	}
	Fn52416(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn52425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18402740, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	m.T0[e].(func(*base.Module, i, i, i))(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn52463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn52439(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 << 2
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn52587(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11147356
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = b
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
		Fn9018(m, b, c-b)
		a = m.M
	}
	Fn9018(m, l0, 176)
	a = m.M
	return
}
func Fn52683(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	b = l0 + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11147476
	*I(p.Add(a, u(b))) = 11147456
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	return b
}
func Fn52850(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b i
	c = m.G0
	Fn58820(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		m.ExcPending = 0
		m.G0 = c
		Fn8954(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
			Fn9058(m, b)
			a = m.M
		}
		return l0
	}
}
func Fn53044(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	b = m.G0
	a = Fn52812(m, l1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn52818(m, a, 0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(184), 4)))))
	Fn52819(m, a)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return base.B2i32(e == 0)
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53124(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	Fn53125(m, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn53126(m, l0+24, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn53127(m, l0)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn53188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = e
a:
	if b == l1 {
		goto b
	}
	c = b + -224
	Fn54857(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	b = c
	goto a
b:
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
c:
	m.ExcPending = 0
	m.G0 = d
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
func Fn53200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 178956971 {
		goto a
	}
	Fn53201(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 * 24
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn53441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	if 4243767279 < u(l0) {
		goto a
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514360, 1))))
	if b&255 != 0 {
		goto a
	}
	Fn58989(m, 428449, 512239, 4468)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	e = Fn53442(m, d, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn53503(m *base.Module, l0 int32) {
	var a, b, c, d i
	a = m.G0
	b = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(28), 4))), base.Ui32(i(1))))
	if b != 0 {
		return
	}
	Fn58989(m, 1076312, 339549, 322)
	c = m.ExcPending
	if c != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		d = m.ExcPending
		if d != 0 {
			return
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
func Fn53605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 153391690 {
		goto a
	}
	Fn53607(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 * 28
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn53655(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g i
	var h j
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if c != 1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	e = i(*B(p.Add(a, v(u(l0))+23)))
	b = d + e*9120
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4600, 8)))
	*J(p.Add(a, v(u(b))+v(k[20]))) = h + 1
a:
	Fn53656(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn53652(m, l0, 0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
b:
	return
}
func Fn53904(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), u(c))
	d = base.AtomicLoad32_8u(m, b, i(28))
	if d != 1 {
		goto a
	}
	e = 0
	base.AtomicStore32_8(m, b, i(28), e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn57688(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[21])) = j + 1
a:
	return
b:
	return
}
func Fn53955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, l, n, c, g, o, q, h, e, j, d, r, s, t, w i
	var x, k i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l0 + 4
	if f == 0 {
		d = b
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	c = f
	g = b
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	h = Fn9471(m, q, n)
	a = m.M
	if h < 0 {
		goto c
	}
	e = c
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(h)>>29)&4)), 0, 4)))
	if j != 0 {
		c = j
		g = e
		goto b
	}
	d = e
a:
	if d == b {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = Fn9471(m, s, w)
	a = m.M
	if -1 < x {
		k = d
		goto f
	}
e:
	k = b
f:
	return k
c:
	e = g
	goto d
}
func Fn54031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn54034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn54046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g i
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b + 1
	if b != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	Fn56220(m, d, e, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn54593(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, e, c, h, d, f, b, j, k, l i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	c = base.I32_div_s(g-e, i(20))
	if u(l1) <= u(c) {
		if u(c) <= u(l1) {
		} else {
			d = e + l1*20
			f = *I(p.Add(a, v(u(l0))+4))
			if d == f {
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
					if b+-4 != d {
						b = b + -20
						continue
					}
					break
					break
				}
			}
			*I(p.Add(a, v(u(l0))+4)) = d
		}
		return
	}
	Fn54596(m, l0, l1-c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	return
}
func Fn54598(m *base.Module) int32 {
	a := m.M
	var f, d, g, h, j, e, l, n, c i
	_ = h
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18407708, 1))))
	if f != 0 {
		c = 10
		goto a
	}
	d = Fn54592(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d != 10 {
		c = d
		goto a
	}
	h = Fn54581(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = Fn54557(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e != 10 {
		c = e
		goto a
	}
	n = 1
	*B(p.Add(a, k[22])) = b(n)
	c = 10
a:
	return c
b:
	return 0
}
func Fn54601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18407776, 4)))
	if c == b {
		goto b
	}
	d = Fn54584(m, l0, l1, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn54602(m, d, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, k[22])))
	if g != 1 {
		goto b
	}
	h = Fn54584(m, l0, l1, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn54602(m, h, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn54767(m *base.Module, l0 int32) {
	a := m.M
	var f, b, d, g, c, e, h i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*J(p.Add(a, u(l0))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto c
	}
b:
	return
a:
	return
}
func Fn54845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f i
	d = m.G0
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == b {
		goto b
	}
	c = b + -224
	*I(p.Add(a, v(u(l0))+8)) = c
	Fn54857(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	goto a
b:
	return
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn54958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn54962(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn54963(m, l0, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1<<2
		return
	}
b:
	return
}
func Fn55032(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, h, k, b i
	var f, g j
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 8)))
	if v(f) < v(g) {
		b = c
		goto a
	}
	if f != g {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	if u(h) <= u(k) {
		b = c
		goto a
	}
b:
	b = 1
a:
	return b
}
func Fn55089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var b, c, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = l4
	b = Fn9060(m, 1, base.I32_wrap_i64(l4))
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	if b != 0 {
		goto b
	}
	return 13
a:
	return 0
b:
	d = Fn55076(m, l0+16, 11158652, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return d
}
func Fn55107(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn9058(m, c)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn9058(m, d)
	a = m.M
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = b
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
		Fn9018(m, b, e-b)
		a = m.M
	}
	return l0
}
func Fn55268(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = *I(p.Add(a, v(u(l0))+28))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14862284, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	h = Fn57753(m, c, d, e, f, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		m.ExcPending = 0
		m.G0 = b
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
		return h
	}
}
func Fn55545(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	Fn55540(m, d, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 0
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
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
func Fn55823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d f
	var e, a i
	var g, h j
	c = *F(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if base.F32_lt(c, d) != 0 {
		a = -1
	} else {
		e = 1
		if base.F32_ne(c, d) != 0 {
			a = e
		} else {
			g = *J(p.Add(b, u(l0)))
			h = *J(p.Add(b, u(l1)))
			if v(g) < v(h) {
				a = e
			} else {
				a = base.B2i32(v(h) < v(g))
			}
		}
	}
	return a
}
func Fn55830(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = b
		Fn9058(m, b)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = c
		Fn9058(m, c)
		a = m.M
	}
	return l0
}
func Fn55863(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g i
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	e = Fn9386(m, d, 1562899, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn58989(m, 0, 503614, 1627)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn55876(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g i
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	e = Fn9386(m, d, 1562899, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn58989(m, 0, 503602, 1619)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn55946(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var d, e, b, f, g, c, k i
	var l j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	b = e + l1*20
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = g
	c = *I(p.Add(a, v(u(b))+12))
	k = c & 255
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 2))) = h(k)
	*I(p.Add(a, v(u(l2))+4)) = i(u(c)>>8) & 3
	l = j(*U(p.Add(a, v(u(b))+8)))
	return l
}
func Fn55973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, b, h, d, j, k, l, n i
	_, _ = j, l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	b = Fn55933(m, c, g&1023)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	j = Fn55941(m, b, d, l1, 4, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn55941(m, b, 1, l1+8, 8, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return b
	}
a:
	return 0
}
func Fn56013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, l, n, o, q, r, e, d, c, s, t, w, x, f, y i
	var z, A, C, D, g, E, F, G, H i
	var K j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 4)))
	Fn56006(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 4))) = 0
	o = Fn52899(m, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(r) <= u(l1) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = e + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = t
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = K
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = w
	x = i(*B(p.Add(a, v(u(l0))+624)))
	if x != 0 {
		goto c
	}
	f = 0
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+f<<5)), 8, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = z
	A = *I(p.Add(a, v(u(l0))+504))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 1))))
	if C&1 != 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	g = D + i(u(l1)>>3)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	F = E & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(g))) = b(F)
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(G)
e:
	*I(p.Add(a, v(u(l0))+576)) = l1
b:
	H = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 168, 4))) = k
	return o
a:
	return 0
c:
	f = l1
	goto d
}
func Fn56040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, A, C, D, l, n, E, g, F, G, o, q, r, s, e, h i
	var K, k, t, f, L, N, O, P, Q, w, d, c, R, S, T, U i
	var x, V, W, X, Y, Z, y, aa, ab, ac i
	var ad j
	Fn56006(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 160, 4)))
	l = D + C*112
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	E = m.G1
	g = 0
	if l4 == g {
		f = g
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1394, 1))))
	if G&1 != 0 {
		goto c
	}
	o = 12
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l+o)), 0, 4)))
	if q == 0 {
		f = g
		goto a
	}
	r = 24
	s = 0
	e = n + r
	h = l4
e:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-10)), 0, 2))))
	k = s + K
	if u(n+q*r) <= u(e) {
		f = k
		goto a
	}
	t = 1
	if u(t) < u(h) {
		s = k
		e = e + 24
		h = i(u(h) >> (uint(t) % 32))
		goto e
	}
	f = k
a:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 564, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, l0, l2, l3, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(Q) <= u(l1) {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = w + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = S
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ad
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = T
	U = i(*B(p.Add(a, v(u(l0))+624)))
	if U != 0 {
		goto g
	}
	x = 0
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+x<<5)), 8, 4))) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = W
	X = *I(p.Add(a, v(u(l0))+504))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 1))))
	if Y&1 != 0 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	y = Z + i(u(l1)>>3)
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ab = aa & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(y))) = b(ab)
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(ac)
i:
	*I(p.Add(a, v(u(l0))+576)) = l1
f:
	return O
b:
	return 0
c:
	o = 16
	goto d
g:
	x = l1
	goto h
}
func Fn56060(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, e, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f == 0 {
	} else {
		d = Fn9478(m, c)
		a = m.M
		e = c + d
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
		if g == 47 {
		} else {
			h = 47
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(h)
			j = *I(p.Add(a, v(u(l0))+20))
			k = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(j+d+1)), 0, 1))) = b(k)
		}
	}
	return
}
func Fn56138(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-544)), 0, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if c != 0 {
		d = c
		goto b
	}
a:
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	d = f
b:
	return d
}
func Fn56527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn56530(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn54131(m, e, g, h, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
func Fn56730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn56869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(l1) < u(c) {
		e = *I(p.Add(a, u(l0)))
		b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+l1*136, i(0), 4)))))
		return base.B2i32(3758096384 < u(b)) & base.B2i32(b != -268435456)
	}
	Fn58989(m, 163663, 337664, 112)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56929(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g i
	_, _ = b, d
	a = m.G0
	b = Fn56915(m, l0+49224)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn56913(m, l0+72)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn56911(m, l0+64)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if u(l1) < 536870912 {
		goto a
	}
	Fn55794(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn55240(m, l0, l1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l1<<3
		return
	}
b:
	return
}
func Fn57051(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11176664
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9686480
	d = Fn8423(m, l0+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l0
}
func Fn57482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	if l1 == l0 {
		return 0
	}
	if l2 == 0 {
		goto b
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	c = Fn57753(m, l3, l2, l4, b, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
b:
	return l0 + 1
c:
	Fn58989(m, 0, 501121, 325)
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
func Fn57509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn57556(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, d, h i
	var k, l, n, o, q j
	_, _, _, _, _ = k, l, n, o, q
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1090, 1))))
	if e != 1 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1092, 4)))
		c = f<<6&8128 + 18416584
		g = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
		switch g + -1 {
		case 0, 1:
			l = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
		case 2:
			n = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
		case 3:
			o = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
		case 4:
			q = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
		default:
			k = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
		}
		d = 0
		*I(p.Add(a, v(u(l0))+1092)) = d
		*B(p.Add(a, v(u(l0))+1090)) = b(d)
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1100, 4)))
		if h != 2 {
		} else {
			*I(p.Add(a, v(u(l0))+1100)) = 0
		}
	}
	return
}
func Fn57657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 56512728 {
		goto a
	}
	Fn57658(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 * 76
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn57815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	c = 0
	d = Fn57879(m, c, c, 10, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = l1
	b = Fn57880(m, d, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l0
	if l0 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 312, 4))) = 0
	return b
a:
	return 0
}
func Fn57850(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g i
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	e = Fn9386(m, d, 1562899, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn58989(m, 0, 502878, 2784)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn58078(m *base.Module, l0 int32) {
	a := m.M
	var b, d, f, c, e, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+184)) = 0
	return
a:
	return
}
func Fn58178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn58198(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn58011(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	Fn54330(m, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	Fn57561(m, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn58260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn58285(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, d, b, h, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 1503
	f = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if c == d {
		goto b
	}
	b = c
c:
	Fn59064(m, b, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = b + 12
	if e != d {
		b = e
		goto c
	}
b:
	return
a:
	return
}
func Fn58327(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, d i
	b = 0
	for {
		c = l0 + b
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
		if e == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, f)
			a = m.M
		}
		d = b + 12
		if d != 192 {
			b = d
			continue
		}
		break
		break
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn58661(m *base.Module, l0 int32) {
	a := m.M
	var g, d, e, c, h, j, f, k, l i
	Fn53125(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == e {
		goto b
	}
	c = d
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(j)
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(k)
	Fn53127(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn58662(m *base.Module, l0 int32) {
	a := m.M
	var g, d, e, c, h, j, f, k, l i
	Fn53125(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == e {
		goto b
	}
	c = d
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(j)
	f = c + 4
	if f != e {
		c = f
		goto c
	}
b:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(k)
	Fn53127(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn58766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn58782(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 321885
	Fn58777(m, l0, 0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+216)) = 9359917
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if c == 10 {
		goto b
	}
	Fn58989(m, 795324, 512156, 173)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	return
}
func Fn58788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, g, h, f, j, c i
	d = 41
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	if e == 0 {
		c = d
		goto a
	}
	b = e
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = Fn9471(m, g, l1)
	a = m.M
	if h == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if f != 0 {
		b = f
		goto b
	}
	c = d
a:
	return c
c:
	Fn58784(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = 10
		goto a
	}
	return 0
}
func Fn58821(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, g, h, e, j, f, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == d {
		f = b
		goto a
	}
	c = b
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn58801(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	e = c + 4
	if e != d {
		c = e
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	f = j
a:
	*I(p.Add(a, v(u(l0))+4)) = f
	Fn58822(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
c:
	return
}
func Fn58934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e i
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, d, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	return
}
func Fn58986(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f i
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn58874(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn58876(m, b+12)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		Fn9058(m, l0)
		a = m.M
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn59032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_ = n
	b = Fn9639(m, l0, 1019331, 16)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn8119(m, b, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9639(m, e, 1018678, 14)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn8119(m, g, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9639(m, k, 747386, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l0
	}
a:
	return 0
}
func Fn59308(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	if l0 == 0 {
		return 11206224
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	e = m.T0[b].(func(*base.Module, i, i) i)(m, d, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return e
a:
	g = Fn9055(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
b:
	return 0
}
func Fn59310(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	if l0 == 11206224 {
		goto a
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if b == c {
		goto b
	}
	d = *I(p.Add(a, k[23]))
	m.T0[b].(func(*base.Module, i, i))(m, d, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	return
a:
	return
b:
	Fn9058(m, l0)
	a = m.M
	goto a
c:
	return
}
func Fn59313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, j, k, b, d, l i
	e = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if c < f {
		b = c
		goto a
	}
	g = Fn59314(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+8))
	b = k
a:
	d = 1
	*I(p.Add(a, v(u(l0))+8)) = b + d
	l = *I(p.Add(a, u(l0)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l+b<<(uint(d)%32))), 0, 2))) = h(e)
c:
	return
b:
	return
}
func Fn59410(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e, f, g, h, k i
	var l j
	_, _, _ = c, e, h
	a = 0
	b = m.G0
	c = Fn59375(m, l0, 9359917, a, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn59365(m, l0, l1, 1)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return
a:
	return
b:
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = Fn59370(m, l0)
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
func Fn59418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, e, l, c, f, g, h, n, j, o, d i
	b = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b < k {
		d = b
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		if l == 0 {
			d = b
		} else {
			c = e
			f = 0
			for {
				g = 1
				h = f + g
				n = Fn9478(m, c)
				a = m.M
				j = c + n + g
				o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
				if o != 0 {
					c = j
					f = h
					continue
				}
				break
				break
			}
			d = h
		}
	}
	return d
}
func Fn59456(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, g, y, h, l, n, o, z, j, f, q, r, b, A, c i
	var C, D, E, s, t, w, F, d, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != 0 {
		goto d
	}
	f = 0
b:
	switch f {
	default:
	case 1:
		x = 0
		goto e
	case 2:
		goto f
	case 3:
		goto g
	}
	x = -1
e:
	return x
f:
	q = *I(p.Add(a, v(u(l0))+8))
	r = 1
	b = q + r
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	c = i(u(A) >> (uint(r) % 32))
	if 80 < c {
		goto h
	}
	d = c + -16
a:
	return d
g:
	return 1
d:
	k = 42
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g < 0 {
		goto i
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if k != y {
		goto j
	}
	h = 1
	l = e + h
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+12)) = g + -1
	if g != 0 {
		j = h
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if u(n) < 32 {
		j = h
		goto c
	}
	f = n&1 ^ 3
	goto b
c:
	f = j
	goto b
i:
	z = Fn59461(m, l0, e, k)
	a = m.M
	j = z
	goto c
j:
	o = 0
	*I(p.Add(a, v(u(l0))+8)) = o
	f = o
	goto b
h:
	if !(107 < u(c)) {
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		d = c<<8 | C + -20736
		goto a
	}
	if !(125 < u(c)) {
		D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = c<<16 | D<<8 | E + -7077888
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	t = i(*B(p.Add(a, v(u(b))+1)))
	w = i(*B(p.Add(a, u(b))))
	if c == 126 {
		d = t<<8 | w<<16 | s
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	d = t<<16 | w<<24 | s<<8 | F
	goto a
}
func Fn59476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, j, d, l, n, o, q, b, r, s, t, w, e i
	f = -1
	g = 7
	c = 1
c:
	h = 0
	j = c << 2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[24]))), 0, 4)))
	if l0 < d {
		b = h
		goto a
	}
	l = c + 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[25]))), 0, 4)))
	if l0 < n {
		goto d
	}
	o = 1
	q = g + -1
	if u(o) < u(q) {
		g = q
		c = (n-d)<<(uint(o)%32) + l
		goto c
	}
	b = h
a:
	if b == 0 {
		e = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b<<2+i(k[25]))), 0, 4)))
	if r == 0 {
		e = f
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2+i(k[24]))), 0, 4)))
	t = Fn59475(m, s, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	e = t
b:
	return e
d:
	b = (l0-d)<<1 + l
	goto a
e:
	return 0
}
func Fn59722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, j, k, l, n, o, q, r, c, s, h, d, t, w i
	var g i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1&-1024 == 55296 {
		h = e
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if 65535 < u(l1) {
			if 1114111 < u(l1) {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
				c = r + -1
			} else {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				if l1 < n {
					q = Fn60021(m, b, l1)
					a = m.M
					c = q
				} else {
					o = *I(p.Add(a, v(u(b))+12))
					c = o + -2
				}
			}
		} else {
			k = *I(p.Add(a, u(b)))
			l = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+i(u(l1)>>5)&134217726)), 0, 2))))
			c = l1&63 + l
		}
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+c<<1)), 0, 2))))
		h = s
	}
	d = h & 65535
	if d == 65024 {
		g = e
	} else {
		t = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 10, 2))))
		if u(d) < u(t&65535) {
			g = e
		} else {
			w = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 2))))
			g = base.B2i32(u(d) < 64513) & base.B2i32(u(w) <= u(d))
		}
	}
	return g
}
func Fn59746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, d, g, h i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < e {
		goto a
	}
	if l1 == l2 {
		goto b
	}
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	c = i(*T(p.Add(a, v(u(l2))+4)))
	if c < b {
		goto c
	}
	d = c >> 5
d:
	g = Fn60383(m, l1, l2, b, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	return l1
a:
	return l1
b:
	*I(p.Add(a, u(l3))) = 1
	goto a
c:
	d = f
	goto d
e:
	return 0
}
func Fn59747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, d, g, h i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < e {
		goto a
	}
	if l1 == l2 {
		goto b
	}
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	c = i(*T(p.Add(a, v(u(l2))+4)))
	if c < b {
		goto c
	}
	d = c >> 5
d:
	g = Fn60383(m, l1, l2, b, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	return l1
a:
	return l1
b:
	*I(p.Add(a, u(l3))) = 1
	goto a
c:
	d = f
	goto d
e:
	return 0
}
func Fn59788(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, s, j, b, t, k, f, w, l, c, g, n, o, q, r, h i
	var d, x, y i
	_ = x
	e = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = i(*T(p.Add(a, v(u(l0))+4)))
	if j < e {
		goto a
	}
	b = j >> 5
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = i(*H(p.Add(a, v(u(l0))+4)))
	if k&2 != 0 {
		goto c
	}
	f = t
d:
	w = *I(p.Add(a, v(u(l0))+8))
	l = base.I32_extend16_s(k)
	if l < 0 {
		goto e
	}
	c = l >> 5
f:
	if e < c {
		goto g
	}
	g = c
h:
	n = c - g
	if b < n {
		goto i
	}
	o = n
j:
	if b < 0 {
		goto k
	}
	q = o
l:
	r = Fn60549(m, f+g<<1, 47, q)
	a = m.M
	if r != 0 {
		goto m
	}
	h = -1
n:
	if h < 0 {
		goto o
	}
	d = 0
	x = Fn60381(m, l0, d, h+1, d, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto p
	}
o:
	return l0
a:
	b = s
	goto b
c:
	f = l0 + 6
	goto d
e:
	c = w
	goto f
g:
	g = e
	goto h
i:
	o = b
	goto j
k:
	q = 0
	goto l
m:
	h = (r - f) >> 1
	goto n
p:
	return 0
}
func Fn59791(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	_ = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11294840
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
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
	f = Fn60353(m, l0+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn60393(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn59999(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+8)) = b
	e = *I(p.Add(a, v(u(l0))+12))
	if b <= e {
		d = 65535
	} else {
		c = b + -1
		*I(p.Add(a, v(u(l0))+8)) = c
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		g = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+c<<1)), 0, 2))))
		d = g
	}
	return d & 65535
}
func Fn60382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d&17 != 0 {
		c = l0
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if -1 < b {
		goto b
	}
	Fn60339(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	return l0
a:
	return c
b:
	f = *I(p.Add(a, u(l3)))
	g = Fn60381(m, l0, l1, l2, f, 0, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto a
	}
c:
	return 0
}
func Fn60384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d&17 != 0 {
		c = l0
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == 0 {
		c = l0
		goto a
	}
	if -1 < b {
		goto b
	}
	Fn60339(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	return l0
a:
	return c
b:
	f = *I(p.Add(a, u(l1)))
	g = Fn60342(m, l0, f, 0, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto a
	}
c:
	return 0
}
func Fn60689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, r, s, t i
	var w, b, f, g, h, k, l, n, o, x, y, z, A, C, D, E j
	var F, G, H, K, L, N, O, P, Q, R, S, T, U, V, W, X j
	var Y, Z, aa, ab, ac, q, c j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if d == 0 {
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 2096, 8)))
	*J(p.Add(a, v(u(d))+2096)) = w + 1
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	switch r + -1 {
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
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	default:
		q = 0
	}
k:
	c = q
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 8))) = c
	s = Fn60671(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto l
	}
	return s
c:
	ac = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	q = ac
	goto k
d:
	aa = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	ab = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	c = aa<<8 | ab
	goto a
e:
	X = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	Y = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	Z = j(*B(p.Add(a, u(l2))))
	c = X<<8 | Y | Z<<16
	goto a
f:
	T = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	U = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	V = j(*B(p.Add(a, v(u(l2))+1)))
	W = j(*B(p.Add(a, u(l2))))
	c = T<<8 | U | V<<16 | W<<24
	goto a
g:
	O = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	P = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	Q = j(*B(p.Add(a, v(u(l2))+2)))
	R = j(*B(p.Add(a, v(u(l2))+1)))
	S = j(*B(p.Add(a, u(l2))))
	c = O<<8 | P | Q<<16 | R<<24 | S<<32
	goto a
h:
	F = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	G = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	H = j(*B(p.Add(a, v(u(l2))+3)))
	K = j(*B(p.Add(a, v(u(l2))+2)))
	L = j(*B(p.Add(a, v(u(l2))+1)))
	N = j(*B(p.Add(a, u(l2))))
	c = F<<8 | G | H<<16 | K<<24 | L<<32 | N<<40
	goto a
i:
	x = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	y = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	z = j(*B(p.Add(a, v(u(l2))+4)))
	A = j(*B(p.Add(a, v(u(l2))+3)))
	C = j(*B(p.Add(a, v(u(l2))+2)))
	D = j(*B(p.Add(a, v(u(l2))+1)))
	E = j(*B(p.Add(a, u(l2))))
	c = x<<8 | y | z<<16 | A<<24 | C<<32 | D<<40 | E<<48
	goto a
j:
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = 56
	g = 65280
	h = 40
	k = 16711680
	l = 24
	n = 4278190080
	o = 8
	c = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&k<<(uint(l)%64) | b&n<<(uint(o)%64)) | (j(v(b)>>(uint(o)%64))&n | j(v(b)>>(uint(l)%64))&k | (j(v(b)>>(uint(h)%64))&g | j(v(b)>>(uint(f)%64))))
	goto a
l:
	return 0
}
func Fn60721(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, g, c, h i
	var b, d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = Fn52218(m, e, f, g, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if u(c+1) < 2 {
		d = -1
	} else {
		b = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+8)) = b
		*J(p.Add(a, v(u(l0))+16)) = b + base.I64_extend_i32_u(c)
		d = b
	}
	return d
}
func Fn60725(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d, j, k, l, n, o i
	_, _, _ = k, l, o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 1))))
	if e != 1 {
		goto a
	}
	f = Fn60778(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return f
a:
	c = 18400760
	h = i(*B(p.Add(a, base.MemoryEA(m, 18400760, 0, 1))))
	if h&15 != 0 {
		goto c
	}
	d = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if j == d {
		goto d
	}
c:
	k = Fn9547(m, c, 0)
	a = m.M
d:
	l = Fn60778(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = Fn9550(m, 18400760)
		a = m.M
		return 0
	}
b:
	return 0
}
func Fn60747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c i
	if l1 == 1 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
		if e != 0 {
			Fn60774(m, b)
			a = m.M
			f = m.ExcPending
			if f != 0 {
				return 0
			}
			g = *I(p.Add(a, v(u(b))+144))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = g
			c = 0
			*I(p.Add(a, v(u(b))+144)) = c
			return c
		}
		return 0
	}
	return 131
}
func Fn60856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, d, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if b == 0 {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2080, 8)))
	*J(p.Add(a, v(u(b))+2080)) = g + 1
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	d = Fn61146(m, e, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if d == 134 {
		goto a
	}
	return d
b:
	return 0
}
func Fn60859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, r, s, t, w i
	var x, b, f, g, h, k, l, n, o, y, z, A, C, D, E, F j
	var G, H, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y j
	var Z, aa, ab, ac, ad, q, c j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if d == 0 {
		goto b
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 2096, 8)))
	*J(p.Add(a, v(u(d))+2096)) = x + 1
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	s = *I(p.Add(a, v(u(l0))+280))
	switch s + -1 {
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
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	default:
		q = 0
	}
k:
	c = q
a:
	t = Fn61148(m, r, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto l
	}
	return t
c:
	ad = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	q = ad
	goto k
d:
	ab = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	ac = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	c = ab<<8 | ac
	goto a
e:
	Y = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	Z = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	aa = j(*B(p.Add(a, u(l2))))
	c = Y<<8 | Z | aa<<16
	goto a
f:
	U = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	V = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	W = j(*B(p.Add(a, v(u(l2))+1)))
	X = j(*B(p.Add(a, u(l2))))
	c = U<<8 | V | W<<16 | X<<24
	goto a
g:
	P = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	Q = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	R = j(*B(p.Add(a, v(u(l2))+2)))
	S = j(*B(p.Add(a, v(u(l2))+1)))
	T = j(*B(p.Add(a, u(l2))))
	c = P<<8 | Q | R<<16 | S<<24 | T<<32
	goto a
h:
	G = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	H = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	K = j(*B(p.Add(a, v(u(l2))+3)))
	L = j(*B(p.Add(a, v(u(l2))+2)))
	N = j(*B(p.Add(a, v(u(l2))+1)))
	O = j(*B(p.Add(a, u(l2))))
	c = G<<8 | H | K<<16 | L<<24 | N<<32 | O<<40
	goto a
i:
	y = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	z = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	A = j(*B(p.Add(a, v(u(l2))+4)))
	C = j(*B(p.Add(a, v(u(l2))+3)))
	D = j(*B(p.Add(a, v(u(l2))+2)))
	E = j(*B(p.Add(a, v(u(l2))+1)))
	F = j(*B(p.Add(a, u(l2))))
	c = y<<8 | z | A<<16 | C<<24 | D<<32 | E<<40 | F<<48
	goto a
j:
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = 56
	g = 65280
	h = 40
	k = 16711680
	l = 24
	n = 4278190080
	o = 8
	c = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&k<<(uint(l)%64) | b&n<<(uint(o)%64)) | (j(v(b)>>(uint(o)%64))&n | j(v(b)>>(uint(l)%64))&k | (j(v(b)>>(uint(h)%64))&g | j(v(b)>>(uint(f)%64))))
	goto a
l:
	return 0
}
func Fn61072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f i
	c = l0 + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	base.MemoryCopy(m, c, d+24, i(56))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 561, 1))) = b(base.B2i32(l1 != e))
	*I(p.Add(a, v(u(l0))+4)) = c
	if l1 == e {
	} else {
		f = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))) = b(f)
	}
	return
}
func Fn61269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, d, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if b == 0 {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2080, 8)))
	*J(p.Add(a, v(u(b))+2080)) = g + 1
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	d = Fn61321(m, e, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if d == 134 {
		goto a
	}
	return d
b:
	return 0
}
func Fn61272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, r, s, t, w i
	var x, b, f, g, h, k, l, n, o, y, z, A, C, D, E, F j
	var G, H, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y j
	var Z, aa, ab, ac, ad, q, c j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if d == 0 {
		goto b
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 2096, 8)))
	*J(p.Add(a, v(u(d))+2096)) = x + 1
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	s = *I(p.Add(a, v(u(l0))+280))
	switch s + -1 {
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
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	default:
		q = 0
	}
k:
	c = q
a:
	t = Fn61323(m, r, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto l
	}
	return t
c:
	ad = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	q = ad
	goto k
d:
	ab = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	ac = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	c = ab<<8 | ac
	goto a
e:
	Y = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	Z = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	aa = j(*B(p.Add(a, u(l2))))
	c = Y<<8 | Z | aa<<16
	goto a
f:
	U = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	V = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	W = j(*B(p.Add(a, v(u(l2))+1)))
	X = j(*B(p.Add(a, u(l2))))
	c = U<<8 | V | W<<16 | X<<24
	goto a
g:
	P = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	Q = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	R = j(*B(p.Add(a, v(u(l2))+2)))
	S = j(*B(p.Add(a, v(u(l2))+1)))
	T = j(*B(p.Add(a, u(l2))))
	c = P<<8 | Q | R<<16 | S<<24 | T<<32
	goto a
h:
	G = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	H = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	K = j(*B(p.Add(a, v(u(l2))+3)))
	L = j(*B(p.Add(a, v(u(l2))+2)))
	N = j(*B(p.Add(a, v(u(l2))+1)))
	O = j(*B(p.Add(a, u(l2))))
	c = G<<8 | H | K<<16 | L<<24 | N<<32 | O<<40
	goto a
i:
	y = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))))
	z = j(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))))
	A = j(*B(p.Add(a, v(u(l2))+4)))
	C = j(*B(p.Add(a, v(u(l2))+3)))
	D = j(*B(p.Add(a, v(u(l2))+2)))
	E = j(*B(p.Add(a, v(u(l2))+1)))
	F = j(*B(p.Add(a, u(l2))))
	c = y<<8 | z | A<<16 | C<<24 | D<<32 | E<<40 | F<<48
	goto a
j:
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = 56
	g = 65280
	h = 40
	k = 16711680
	l = 24
	n = 4278190080
	o = 8
	c = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&k<<(uint(l)%64) | b&n<<(uint(o)%64)) | (j(v(b)>>(uint(o)%64))&n | j(v(b)>>(uint(l)%64))&k | (j(v(b)>>(uint(h)%64))&g | j(v(b)>>(uint(f)%64))))
	goto a
l:
	return 0
}
func Fn61396(m *base.Module, l0 int32) {
	a := m.M
	var e, d, k, c, f, b, g, l, n, o, h, j, q i
	e = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = e
	if d == e {
	} else {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if k != 1 {
		} else {
			c = d + 12
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			if f == 0 {
			} else {
				b = f
				for {
					g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
					if -1 < l {
					} else {
						n = *I(p.Add(a, v(u(b))+8))
						o = *I(p.Add(a, v(u(b))+16))
						Fn9018(m, n, o&2147483647)
						a = m.M
					}
					Fn9018(m, b, 24)
					a = m.M
					if g != 0 {
						b = g
						continue
					}
					break
					break
				}
			}
			h = *I(p.Add(a, u(c)))
			j = 0
			*I(p.Add(a, u(c))) = j
			if h == j {
			} else {
				q = *I(p.Add(a, v(u(c))+4))
				Fn9018(m, h, q<<2)
				a = m.M
			}
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	return
}
func Fn61486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c&1 == 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 0
	}
	if c&4 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = 0
		*I(p.Add(a, v(u(b))+76)) = l2
		*I(p.Add(a, v(u(b))+72)) = l1
		*J(p.Add(a, v(u(b))+56)) = 0
	}
	return
}
func Fn61487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c&1 == 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 0
	}
	if c&4 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l1
		*I(p.Add(a, v(u(b))+76)) = l3
		*I(p.Add(a, v(u(b))+72)) = l2
		*J(p.Add(a, v(u(b))+56)) = 0
	}
	return
}
func Fn61492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c&1 == 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 0
	}
	if c&4 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = 0
		*I(p.Add(a, v(u(b))+76)) = l2
		*I(p.Add(a, v(u(b))+72)) = l1
		*J(p.Add(a, v(u(b))+56)) = 0
	}
	return
}
func Fn61547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b i
	var f, g, c, d j
	e = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e+544)), 0, 4)))
	if b == 0 {
		c = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
		d = c
	} else {
		f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 504, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
		g = *J(p.Add(a, v(u(b))+456))
		d = g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = d
	return
}
func Fn61771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_, _ = e, g
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	e = Fn9430(m, c, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9376(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn62444(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18541032), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 7
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18541100), 4)))))
		if e == 128 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18541100), 4)))))
			b = d + f + -128
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn62488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, g, h, d, e, j, n, o, c, f, a, k i
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(l) < 3 {
		goto c
	}
	g = 0
	h = l0 + 1369
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 1532, 4)))
	e = i(*B(p.Add(b, v(u(l0))+1368)))
	j = *I(p.Add(b, v(u(l0))+1364))
	if j != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == l2 {
		goto e
	}
	a = 0
a:
	if a == 0 {
		k = g
		goto f
	}
c:
	k = 1
f:
	return k
b:
	a = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch j + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	n = Fn9479(m, l1, h, d)
	b = m.M
	a = base.B2i32(n == 0)
	goto a
g:
	o = Fn9479(m, l1, h, d)
	b = m.M
	c = o
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	a = i(u(c) >> 31)
	goto a
j:
	a = base.B2i32(c < 1)
	goto a
i:
	a = base.B2i32(-1 < c)
	goto a
}
func Fn62490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, g, h, d, e, j, n, o, c, f, a, k i
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(l) < 2 {
		goto c
	}
	g = 0
	h = l0 + 709
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	e = i(*B(p.Add(b, v(u(l0))+708)))
	j = *I(p.Add(b, v(u(l0))+704))
	if j != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == l2 {
		goto e
	}
	a = 0
a:
	if a == 0 {
		k = g
		goto f
	}
c:
	k = 1
f:
	return k
b:
	a = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch j + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	n = Fn9479(m, l1, h, d)
	b = m.M
	a = base.B2i32(n == 0)
	goto a
g:
	o = Fn9479(m, l1, h, d)
	b = m.M
	c = o
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	a = i(u(c) >> 31)
	goto a
j:
	a = base.B2i32(c < 1)
	goto a
i:
	a = base.B2i32(-1 < c)
	goto a
}
func Fn62504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, g, h, d, e, j, n, o, c, f, a, k i
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(l) < 2 {
		goto c
	}
	g = 0
	h = l0 + 709
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 872, 4)))
	e = i(*B(p.Add(b, v(u(l0))+708)))
	j = *I(p.Add(b, v(u(l0))+704))
	if j != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == l2 {
		goto e
	}
	a = 0
a:
	if a == 0 {
		k = g
		goto f
	}
c:
	k = 1
f:
	return k
b:
	a = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch j + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	n = Fn9479(m, l1, h, d)
	b = m.M
	a = base.B2i32(n == 0)
	goto a
g:
	o = Fn9479(m, l1, h, d)
	b = m.M
	c = o
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	a = i(u(c) >> 31)
	goto a
j:
	a = base.B2i32(c < 1)
	goto a
i:
	a = base.B2i32(-1 < c)
	goto a
}
func Fn62508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, g, h, d, e, j, n, o, c, f, a, k i
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(l) < 2 {
		goto c
	}
	g = 0
	h = l0 + 709
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 872, 4)))
	e = i(*B(p.Add(b, v(u(l0))+708)))
	j = *I(p.Add(b, v(u(l0))+704))
	if j != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == l2 {
		goto e
	}
	a = 0
a:
	if a == 0 {
		k = g
		goto f
	}
c:
	k = 1
f:
	return k
b:
	a = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch j + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	n = Fn9479(m, l1, h, d)
	b = m.M
	a = base.B2i32(n == 0)
	goto a
g:
	o = Fn9479(m, l1, h, d)
	b = m.M
	c = o
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	a = i(u(c) >> 31)
	goto a
j:
	a = base.B2i32(c < 1)
	goto a
i:
	a = base.B2i32(-1 < c)
	goto a
}
func Fn62575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, g, h, d, e, j, n, o, c, f, a, k i
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(l) < 2 {
		goto c
	}
	g = 0
	h = l0 + 709
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 872, 4)))
	e = i(*B(p.Add(b, v(u(l0))+708)))
	j = *I(p.Add(b, v(u(l0))+704))
	if j != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == l2 {
		goto e
	}
	a = 0
a:
	if a == 0 {
		k = g
		goto f
	}
c:
	k = 1
f:
	return k
b:
	a = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch j + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	n = Fn9479(m, l1, h, d)
	b = m.M
	a = base.B2i32(n == 0)
	goto a
g:
	o = Fn9479(m, l1, h, d)
	b = m.M
	c = o
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	a = i(u(c) >> 31)
	goto a
j:
	a = base.B2i32(c < 1)
	goto a
i:
	a = base.B2i32(-1 < c)
	goto a
}
func Fn62797(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11553188
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+304)) = c
		*B(p.Add(a, v(u(l0))+308)) = b(c)
		e = *I(p.Add(a, v(u(l0))+292))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, v(u(l0))+292)) = 0
	}
	return l0
}
func Fn62812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, b, e, f, g i
	var r, s, h, t, l j
	var n d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if c == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, q, l1, c)
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7272, 4)))
	if 449 < u(b) {
		g = 134
	} else {
		e = b << 3
		r = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 18691464, 8)))
		*J(p.Add(a, v(u(l0))+v(k[26]))) = r
		*I(p.Add(a, v(u(l0))+v(k[27]))) = b
		s = *J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[28]))), 0, 8)))
		*J(p.Add(a, v(u(l0))+v(k[29]))) = s
		f = l0 + b<<4
		h = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
		*J(p.Add(a, v(u(l0))+v(k[30]))) = h
		t = *J(p.Add(a, v(u(f))+24))
		*J(p.Add(a, v(u(l0))+v(k[31]))) = t
		l = *J(p.Add(a, v(u(l0))+v(k[32])))
		if base.B2i32(l == 0) == 0 {
			n = base.F64_div(base.F64_convert_i64_u(h), base.F64_convert_i64_u(l))
		} else {
			n = d(0)
		}
		*D(p.Add(a, v(u(l0))+v(k[33]))) = n
		g = 0
	}
	return g
}
func Fn62868(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18642196), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 10
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18642264), 4)))))
		if e == 1024 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18642264), 4)))))
			b = d + f + -1024
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn62995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, e, l1, b)
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if f != 1 {
		c = 134
		goto b
	}
	Fn62994(m, l0, 18700992)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	c = 0
b:
	return c
c:
	return 0
}
func Fn63004(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18574916), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 8
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if e == 256 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
			b = d + f + -256
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63075(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18574916), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 8
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if e == 256 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
			b = d + f + -256
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63258(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18548596), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 12
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18548664), 4)))))
		if e == 4096 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18548664), 4)))))
			b = d + f + -4096
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, o, j, d, e, k, q, r, c, f, b, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto c
	}
	g = 0
	h = l1 + 24
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = l0 + 49
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6800, 4)))
	e = i(*B(p.Add(a, v(u(l0))+48)))
	k = *I(p.Add(a, v(u(l0))+44))
	if k != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == o {
		goto e
	}
	b = 0
a:
	if b == 0 {
		l = g
		goto f
	}
c:
	l = 1
f:
	return l
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch k + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	q = Fn9479(m, h, j, d)
	a = m.M
	b = base.B2i32(q == 0)
	goto a
g:
	r = Fn9479(m, h, j, d)
	a = m.M
	c = r
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn63291(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18548596), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 12
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18548664), 4)))))
		if e == 4096 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18548664), 4)))))
			b = d + f + -4096
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, o, j, d, e, k, q, r, c, f, b, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto c
	}
	g = 0
	h = l1 + 24
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	j = l0 + 49
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6800, 4)))
	e = i(*B(p.Add(a, v(u(l0))+48)))
	k = *I(p.Add(a, v(u(l0))+44))
	if k != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == o {
		goto e
	}
	b = 0
a:
	if b == 0 {
		l = g
		goto f
	}
c:
	l = 1
f:
	return l
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch k + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	q = Fn9479(m, h, j, d)
	a = m.M
	b = base.B2i32(q == 0)
	goto a
g:
	r = Fn9479(m, h, j, d)
	a = m.M
	c = r
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn63309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, o, j, d, e, k, q, r, c, f, b, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = l0 + 49
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	e = i(*B(p.Add(a, v(u(l0))+48)))
	k = *I(p.Add(a, v(u(l0))+44))
	if k != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == o {
		goto e
	}
	b = 0
a:
	if b == 0 {
		l = g
		goto f
	}
c:
	l = 1
f:
	return l
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch k + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	q = Fn9479(m, h, j, d)
	a = m.M
	b = base.B2i32(q == 0)
	goto a
g:
	r = Fn9479(m, h, j, d)
	a = m.M
	c = r
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn63418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, e, j, k, g, h, l, n, r, s, b, f, c, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	j = base.B2i32(e == d)
	k = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	l = *I(p.Add(a, v(u(l0))+44))
	if l != 0 {
		goto e
	}
	n = j & h
	if e == d {
		f = n
		goto b
	}
	if h != 0 {
		f = n
		goto b
	}
	if g == e {
		goto f
	}
	c = 0
a:
	if c == 0 {
		o = d
		goto g
	}
d:
	o = 1
g:
	return o
b:
	c = f
	goto a
e:
	if h == 0 {
		goto h
	}
	b = j ^ 1
c:
	switch l + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
f:
	r = Fn9479(m, l1, k, g)
	a = m.M
	c = base.B2i32(r == 0)
	goto a
h:
	if e == d {
		b = -1
		goto c
	}
	s = Fn9479(m, l1, k, g)
	a = m.M
	b = s
	goto c
k:
	f = base.B2i32(0 < b)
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
}
func Fn63441(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18542416), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 7
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18542484), 4)))))
		if e == 128 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18542484), 4)))))
			b = d + f + -128
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63482(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18570640), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 10
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18570708), 4)))))
		if e == 1024 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18570708), 4)))))
			b = d + f + -1024
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63629(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18536752), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 10
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18536820), 4)))))
		if e == 1024 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18536820), 4)))))
			b = d + f + -1024
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, o, j, d, e, k, q, r, c, f, b, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto c
	}
	g = 0
	h = l1 + 32
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 4)))
	j = l0 + 49
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	e = i(*B(p.Add(a, v(u(l0))+48)))
	k = *I(p.Add(a, v(u(l0))+44))
	if k != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == o {
		goto e
	}
	b = 0
a:
	if b == 0 {
		l = g
		goto f
	}
c:
	l = 1
f:
	return l
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch k + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	q = Fn9479(m, h, j, d)
	a = m.M
	b = base.B2i32(q == 0)
	goto a
g:
	r = Fn9479(m, h, j, d)
	a = m.M
	c = r
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn63666(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18574916), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 8
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if e == 256 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18574984), 4)))))
			b = d + f + -256
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63687(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11566272
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+428)) = c
		*B(p.Add(a, v(u(l0))+432)) = b(c)
		e = *I(p.Add(a, v(u(l0))+416))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, v(u(l0))+416)) = 0
	}
	return l0
}
func Fn63696(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11566396
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+232)) = c
		*B(p.Add(a, v(u(l0))+236)) = b(c)
		e = *I(p.Add(a, v(u(l0))+220))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, v(u(l0))+220)) = 0
	}
	return l0
}
func Fn63703(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 244)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15050548
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 232, 8))) = c
	*I(p.Add(b, u(a))) = 11566528
	*I(p.Add(b, v(u(a))+8)) = a + 232
	return a
}
func Fn63810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4))) = l2
	c = Fn52206(m, l2, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+528)) = c
	if l2 == 0 {
	} else {
		base.MemoryCopy(m, c, l1, l2)
	}
	return
}
func Fn63816(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 1312)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15051316
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 1304, 8))) = c
	*I(p.Add(b, u(a))) = 11568332
	*I(p.Add(b, v(u(a))+8)) = a + 1304
	return a
}
func Fn63831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, c i
	d = Fn23808(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		c = 137
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, g, l1, b)
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1304, 4)))
	Fn63822(m, l0, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
b:
	return c
a:
	return 0
}
func Fn63856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, o, j, d, e, k, q, r, c, f, b, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = l0 + 49
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	e = i(*B(p.Add(a, v(u(l0))+48)))
	k = *I(p.Add(a, v(u(l0))+44))
	if k != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == o {
		goto e
	}
	b = 0
a:
	if b == 0 {
		l = g
		goto f
	}
c:
	l = 1
f:
	return l
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch k + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	q = Fn9479(m, h, j, d)
	a = m.M
	b = base.B2i32(q == 0)
	goto a
g:
	r = Fn9479(m, h, j, d)
	a = m.M
	c = r
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn63887(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18528172), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 7
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18528240), 4)))))
		if e == 128 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18528240), 4)))))
			b = d + f + -128
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63970(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18532452), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 7
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18532520), 4)))))
		if e == 128 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18532520), 4)))))
			b = d + f + -128
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn63997(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18569436), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 8
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18569504), 4)))))
		if e == 256 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18569504), 4)))))
			b = d + f + -256
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn64001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto a
	}
	c = 0
	e = Fn63404(m, l0+36, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+4))
	if u(g) < 2 {
		goto a
	}
	h = Fn63391(m, l0+696, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		b = c
		goto c
	}
a:
	b = 1
c:
	return b
b:
	return 0
}
func Fn64036(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18569436), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 8
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18569504), 4)))))
		if e == 256 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18569504), 4)))))
			b = d + f + -256
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn64128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, o, E, g, q, F, h, r, G, H, s, K, c, t, f, l i
	var d, L, n, N, O, P, w, x, Q, R, y, S, T, z, A, V i
	var C, e i
	var W, X j
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	if o == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, E, l1, o)
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	q = 0
	if 33554431 < u(g) {
		c = q
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(g)>>22)&1020+i(k[34]))), 0, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F+i(u(g)>>8)&65532, i(148), 4)))))
	if h == 0 {
		goto e
	}
	r = g & 1023
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(G) <= u(r) {
		c = q
		goto b
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	s = H + r*72
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4)))))
	if K&3 == 2 {
		c = s
		goto b
	}
e:
	c = 0
b:
	if c == 0 {
		return 134
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	f = 134
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if u(d) < u(l) {
		e = f
		goto a
	}
	L = *I(p.Add(a, k[35]))
	if u(l+L<<8) <= u(d) {
		e = f
		goto a
	}
	if d == 0 {
		e = f
		goto a
	}
	if (d-l)&255 != 0 {
		e = f
		goto a
	}
	n = d + 24
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if N != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+24)) = n
c:
	y = 128
g:
	W = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(l0))+32)) = W
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n+y)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	z = Fn61831(m, 18574840, T)
	a = m.M
	if z != 0 {
		goto h
	}
	A = 0
i:
	*B(p.Add(a, v(u(l0))+40)) = b(A)
	if t&3 != 2 {
		e = f
		goto a
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	if t == V {
		goto j
	}
	C = 134
k:
	e = C
a:
	return e
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4)))
	P = Fn27273(m)
	a = m.M
	w = *I(p.Add(a, v(u(d))+156))
	if u(P+-1) < u(O) {
		goto l
	}
	x = n
m:
	*I(p.Add(a, v(u(l0))+24)) = x
	if w == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(d))+164))
	R = Fn27273(m)
	a = m.M
	if u(R+-1) < u(Q) {
		y = 136
		goto g
	}
	goto c
l:
	x = w
	goto m
h:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 504, 8)))
	*J(p.Add(a, v(u(l0))+48)) = X
	A = 1
	goto i
j:
	C = 0
	goto k
}
func Fn64133(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18543116), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 10
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18543184), 4)))))
		if e == 1024 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18543184), 4)))))
			b = d + f + -1024
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn64145(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18547392), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 8
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18547460), 4)))))
		if e == 256 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18547460), 4)))))
			b = d + f + -256
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn64175(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18565160), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 10
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18565228), 4)))))
		if e == 1024 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18565228), 4)))))
			b = d + f + -1024
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn64226(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18609248), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 13
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18609316), 4)))))
		if e == 8192 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18609316), 4)))))
			b = d + f + -8192
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn64243(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18576120), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 12
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18576188), 4)))))
		if e == 4096 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18576188), 4)))))
			b = d + f + -4096
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn64272(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18576120), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 12
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18576188), 4)))))
		if e == 4096 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18576188), 4)))))
			b = d + f + -4096
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn64288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, e, j, k, g, h, l, n, r, s, b, f, c, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q == 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	j = base.B2i32(e == d)
	k = l0 + 49
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	h = i(*B(p.Add(a, v(u(l0))+48)))
	l = *I(p.Add(a, v(u(l0))+44))
	if l != 0 {
		goto e
	}
	n = j & h
	if e == d {
		f = n
		goto b
	}
	if h != 0 {
		f = n
		goto b
	}
	if g == e {
		goto f
	}
	c = 0
a:
	if c == 0 {
		o = d
		goto g
	}
d:
	o = 1
g:
	return o
b:
	c = f
	goto a
e:
	if h == 0 {
		goto h
	}
	b = j ^ 1
c:
	switch l + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
f:
	r = Fn9479(m, l1, k, g)
	a = m.M
	c = base.B2i32(r == 0)
	goto a
h:
	if e == d {
		b = -1
		goto c
	}
	s = Fn9479(m, l1, k, g)
	a = m.M
	b = s
	goto c
k:
	f = base.B2i32(0 < b)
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
}
func Fn64307(m *base.Module) int64 {
	var a, c, d, e, f, b i
	a = 0
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(18541724), 4)))))
	if c == a {
		b = a
	} else {
		d = c << 7
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18541792), 4)))))
		if e == 128 {
			b = d
		} else {
			f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18541792), 4)))))
			b = d + f + -128
		}
	}
	return base.I64_extend_i32_u(b)
}
func Fn64332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, g, n, h, d, e, j, o, q, c, f, b, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(l) < 2 {
		goto c
	}
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	h = l0 + 77
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	e = i(*B(p.Add(a, v(u(l0))+76)))
	j = *I(p.Add(a, v(u(l0))+72))
	if j != 0 {
		goto d
	}
	if e != 0 {
		f = g & e
		goto b
	}
	if d == n {
		goto e
	}
	b = 0
a:
	if b == 0 {
		k = g
		goto f
	}
c:
	k = 1
f:
	return k
b:
	b = f
	goto a
d:
	if e == 0 {
		goto g
	}
	c = 1
h:
	switch j + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
e:
	o = Fn9479(m, l1, h, d)
	a = m.M
	b = base.B2i32(o == 0)
	goto a
g:
	q = Fn9479(m, l1, h, d)
	a = m.M
	c = q
	goto h
k:
	f = base.B2i32(0 < c)
	goto b
l:
	b = i(u(c) >> 31)
	goto a
j:
	b = base.B2i32(c < 1)
	goto a
i:
	b = base.B2i32(-1 < c)
	goto a
}
func Fn64363(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 944, 4)))
	*I(p.Add(a, v(u(l0))+940)) = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4)))
	e = *I(p.Add(a, v(u(l0))+948))
	f = base.I32_div_s(d-e, i(56))
	if u(f) <= u(b) {
		c = 137
		goto a
	}
	*I(p.Add(a, v(u(l0))+944)) = b + 1
	g = Fn64364(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = g
a:
	return c
b:
	return 0
}
func Fn64484(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn64487(m, l0+12, b, (c-b)>>4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	e = Fn64478(m, l0+12)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return l0
	}
b:
	return 0
}
func Fn64485(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_ = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = 12
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = base.I32_div_s(d-b, c)
	Fn64488(m, l0+c, b, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = Fn64478(m, l0+12)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return l0
	}
b:
	return 0
}
func Fn64486(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn64489(m, l0+12, b, (c-b)>>3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	e = Fn64478(m, l0+12)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return l0
	}
b:
	return 0
}
func Fn64514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = f
	b = m.G0
	a = Fn64515(m, l0, l2, l3, l4)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn64516(m, a, l1)
	d = m.ExcPending
	if d == 0 {
		return a
	}
	e = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = Fn64517(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn64531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = f
	b = m.G0
	a = Fn64515(m, l0, l2, l3, l4)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn64532(m, a, l1)
	d = m.ExcPending
	if d == 0 {
		return a
	}
	e = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = Fn64517(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn64619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	d = Fn16065(m, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		b = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 16
		return d
	}
}
func Fn64692(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_ = f
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = Fn28317(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn24008(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = b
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
func Fn64763(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, f, g, h, e i
	b = 48
	for {
		c = l0 + b
		d = -1
		f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))))
		if d < f {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
			Fn9018(m, g, h&2147483647)
			a = m.M
		}
		e = b + -12
		if e != 0 {
			b = e
			continue
		}
		break
		break
	}
	return l0
}
func Fn64780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, b, l0, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		m.ExcPending = 0
		m.G0 = c
		Fn8954(m)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return f
	}
}
func Fn64781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i, i, i, i) i)(m, b, l0, l1, l4, l3, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		m.ExcPending = 0
		m.G0 = c
		Fn8954(m)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return base.B2i32(f == 0)
	}
}
func Fn64811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var c, b, d, e, f, a i
	c = m.G0
	b = 1
	if u(l2) < 64 {
		a = b
		goto a
	}
	if u(l4) < 64 {
		a = b
		goto a
	}
	d = Fn64816(m, l0, l1, l3)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	a = d
a:
	return a
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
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
func Fn65070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, d, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e&f != 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		h = m.T0[g].(func(*base.Module, i, i, i) i)(m, l0, c, d)
		a = m.M
		j = m.ExcPending
		if j != 0 {
			return 0
		}
		return base.B2i32(h != 0)
	}
	return 0
}
func Fn65125(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, k, c, f, l, e, n, g, o, q, r i
	j = m.G0
	d = Fn9798(m, 120)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = Fn12990(m, d)
	a = m.M
	f = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(f)
	*I(p.Add(a, u(c))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*I(p.Add(a, v(u(c))+48)) = f
	*I(p.Add(a, v(u(c))+44)) = 15060140
	l = 257
	*H(p.Add(a, v(u(c))+105)) = h(l)
	*I(p.Add(a, v(u(c))+80)) = 0
	e = 1
	*B(p.Add(a, v(u(c))+103)) = b(e)
	*B(p.Add(a, v(u(c))+64)) = b(e)
	*J(p.Add(a, v(u(c))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	n = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if n&4096 != 0 {
		goto c
	}
	g = 3
d:
	*I(p.Add(a, v(u(c))+52)) = g
b:
	o = Fn65119(m, l0, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return o
	}
a:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = e
	goto d
e:
	return 0
}
func Fn65185(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, c, a, d, g, h, e i
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	d = 1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = Fn9086(m, g, 6, d, a+12, 4)
	b = m.M
	m.G0 = a + c
	if h != 0 {
		e = -1
	} else {
		e = 0
	}
	return e
}
func Fn65199(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g i
	_ = d
	if l0 == 0 {
		goto b
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if c != 0 {
		goto c
	}
	d = Fn65198(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if b == 0 {
		goto d
	}
	Fn263(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+208)) = 0
d:
	Fn65174(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn65468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e i
	if u(l1) < 51130564 {
		goto a
	}
	Fn65469(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l1 * 84
	b = Fn9012(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + c
		return
	}
b:
	return
}
func Fn65484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	if u(l2) < u(l5) {
		a = l2
	} else {
		a = l5
	}
	if a == 0 {
	} else {
		base.MemoryCopy(m, l1, l4, a)
	}
	if l6&128 != 0 {
		b = l2 - a
		if b == 0 {
		} else {
			base.MemoryFill(m, l1+a, i(0), b)
		}
		return l2
	}
	return a
}
func Fn65515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	if u(l3) < u(l2+4) {
		e = -104
	} else {
		a = *I(p.Add(f, base.MemoryEA(m, v(u(l2)), 0, 4)))
		b = 24
		c = 65280
		d = 8
		*I(p.Add(f, base.MemoryEA(m, v(u(l1)), 0, 4))) = a<<(uint(b)%32) | a&c<<(uint(d)%32) | (i(u(a)>>(uint(d)%32))&c | i(u(a)>>(uint(b)%32)))
		e = 4
	}
	return e
}
func Fn65587(m *base.Module, l0 int32, l1 int32) int32 {
	var a i
	if 128 <= u(l1) {
		if 194 <= u(l1) {
			if 224 <= u(l1) {
				if 240 <= u(l1) {
					if u(l1) < 248 {
						a = 4
					} else {
						a = 0
					}
					return a
				}
				return 3
			}
			return 2
		}
		return 0
	}
	return 1
}
func Fn65804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	k := m.M
	var aa, d, aE, l, t, w, ab, ac, x, e, n, y, f, o, a, G i
	var I, aF, ad, b, ae, z, J, af, ag, ah, ai, K, q, A, aj, L i
	var N, ak, al, am, an, ao, r, ap, O, B, P, C, g, aq, Q, ar i
	var c, as, at, au, av, R, S, aw, ax, ay, U, az, aA, V, D, E i
	var F, aB, aC, W, X, s, Y, aG, aD, Z i
	_ = aE
	if !(u(l4) <= 12) {
		return -44
	}
	if !(5 <= u(l4)) {
		return -1
	}
	aa = 3
	if l3 != 0 {
		goto g
	}
	d = 512
h:
	aE = base.B2i32(u(d) <= u(l1))
	l = l3 + 1
	if l == 0 {
		goto b
	}
	t = 1
	w = l0 + l1 + -2
	ab = t << (uint(l4) % 32)
	ac = t
	x = l4 + t
	e = ab
	n = l4 + -5
	y = i(j(ab) | j(t))
	f = 4
	o = l0
	a = 0
i:
	if ac&1 == 0 {
		goto j
	}
	B = a
	P = n
	C = f
	g = o
c:
	aq = 1
	Q = i(*T(p.Add(k, base.MemoryEA(m, v(u(l2+B<<(uint(aq)%32))), 0, 2))))
	ar = Q >> 31
	c = y + (ar - (Q ^ ar))
	if c < aq {
		aD = -1
		goto k
	}
	as = 1
	at = e<<(uint(as)%32) + (y ^ -1)
	au = Q + as
	if au < e {
		goto l
	}
	av = at
m:
	R = av + au
	S = C + x - base.B2i32(R < at)
	if e <= c {
		az = x
		aA = e
		goto n
	}
	aw = x
	ax = e
o:
	ay = aw + -1
	U = i(u(ax) >> 1)
	if u(c) < u(U) {
		aw = ay
		ax = U
		goto o
	}
	az = ay
	aA = U
n:
	V = i(j(R<<(uint(C)%32)) + j(P))
	if 17 <= S {
		goto p
	}
	D = V
	E = S
	F = g
q:
	aB = B + 1
	if u(l) <= u(aB) {
		W = D
		X = E
		s = F
		Y = c
		goto d
	}
	aC = 1
	if c != aC {
		ac = base.B2i32(R != aC)
		x = az
		e = aA
		n = D
		y = c
		f = E
		o = F
		a = aB
		goto i
	}
	W = D
	X = E
	s = F
	Y = c
d:
	aG = base.I32_div_s(X+7, i(8))
	if Y != 1 {
		goto b
	}
	if u(d) <= u(l1) {
		goto r
	}
	if u(w) < u(s) {
		goto a
	}
r:
	*H(p.Add(k, base.MemoryEA(m, v(u(s)), 0, 2))) = h(W)
	aD = s + aG - l0
k:
	Z = aD
e:
	return Z
g:
	d = i(u((l3+1)*l4+6)>>(uint(aa)%32)) + aa
	goto h
b:
	Z = -1
	goto e
a:
	Z = -70
	goto e
j:
	if u(l) <= u(a) {
		b = a
		goto f
	}
	G = a
	I = l2 + a<<1
s:
	aF = i(*H(p.Add(k, base.MemoryEA(m, v(u(I)), 0, 2))))
	if aF != 0 {
		b = G
		goto f
	}
	ad = G + 1
	if l != ad {
		G = ad
		I = I + 2
		goto s
	}
t:
	W = n
	X = f
	s = o
	Y = y
	goto d
u:
	if u(a+24) <= u(b) {
		goto v
	}
	K = n
	q = o
	A = a
w:
	if u(b) < u(A+3) {
		ao = K
		r = f
		ap = A
		goto x
	}
	aj = K
	L = f
	N = A
y:
	ak = 3
	al = i(j(ak<<(uint(L)%32)) + j(aj))
	am = N + ak
	an = L + 2
	if u(N+6) <= u(b) {
		aj = al
		L = an
		N = am
		goto y
	}
	ao = al
	r = an
	ap = am
x:
	O = i(j((b-ap)<<(uint(r)%32)) + j(ao))
	if 15 <= r {
		goto z
	}
	B = b
	P = O
	C = r + 2
	g = q
	goto c
f:
	if b != l {
		goto u
	}
	goto t
v:
	ae = n
	z = o
	J = a
A:
	if u(d) <= u(l1) {
		goto B
	}
	if u(w) < u(z) {
		goto a
	}
B:
	af = i(j(ae) + j(i(65535)<<(uint(f)%32)))
	*H(p.Add(k, base.MemoryEA(m, v(u(z)), 0, 2))) = h(af)
	ag = z + 2
	ah = i(u(af) >> 16)
	ai = J + 24
	if u(J+48) <= u(b) {
		ae = ah
		z = ag
		J = ai
		goto A
	}
	K = ah
	q = ag
	A = ai
	goto w
z:
	if u(d) <= u(l1) {
		goto C
	}
	if u(w) < u(q) {
		goto a
	}
C:
	*H(p.Add(k, base.MemoryEA(m, v(u(q)), 0, 2))) = h(O)
	B = b
	P = i(u(O) >> 16)
	C = r + -14
	g = q + 2
	goto c
l:
	av = 0
	goto m
p:
	if u(d) <= u(l1) {
		goto D
	}
	if u(w) < u(g) {
		goto a
	}
D:
	*H(p.Add(k, base.MemoryEA(m, v(u(g)), 0, 2))) = h(V)
	D = i(u(V) >> 16)
	E = S + -16
	F = g + 2
	goto q
}
func Fn66308(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, l, d, x, c, y, z, n, A, e, o, q, f, g, r, C i
	var D i
	var E, F, s, h, k, t, G, H j
	w = m.G0
	l = 16
	d = w - l
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 47
	*I(p.Add(a, v(u(d))+8)) = 1138703
	E = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = E
	x = m.G0
	c = x - 32
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = F
	z = *I(p.Add(a, v(u(d))+4))
	n = c + l
	Fn66351(m, c+8, 7, base.I64_extend_i32_u(z+20), n)
	a = m.M
	s = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	A = Fn66350(m, 6, c, n)
	a = m.M
	if A == 0 {
		D = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(D)), 15248, 4))) = 0
	} else {
		h = *J(p.Add(a, v(u(c))+8))
		e = base.I32_wrap_i64(h)
		if e == 0 {
		} else {
			o = *I(p.Add(a, v(u(c))+16))
			if u(o) < u(e) {
			} else {
				if v(h) < 4294967296 {
				} else {
					q = base.I32_wrap_i64(j(v(h) >> 32))
					f = e
					k = base.I64_extend_i32_s(o - (e + q))
					g = q
					for {
						if g == 1 {
							t = 0
						} else {
							t = 128
						}
						G = t | k&127
						*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(G)
						r = g + -1
						if r != 0 {
							f = f + 1
							k = j(v(k) >> 7)
							g = r
							continue
						}
						break
						break
					}
				}
			}
		}
		C = *I(p.Add(a, v(u(l0))+4))
		H = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(C)), 15244, 8))) = H
	}
	m.G0 = c + 32
	m.G0 = d + 16
	return l0
}
func Fn66528(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, e, f, d, g, h, a i
	b = 1
	if l0 == 0 {
		a = b
	} else {
		e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 32, 4)))
		if e == 0 {
			a = b
		} else {
			f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 36, 4)))
			if f == 0 {
				a = b
			} else {
				d = *I(p.Add(c, v(u(l0))+28))
				if d == 0 {
					a = b
				} else {
					g = *I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4)))
					if g != l0 {
						a = b
					} else {
						h = *I(p.Add(c, base.MemoryEA(m, v(u(d)), 4, 4)))
						a = base.B2i32(u(h+-16212) < 4294967264)
					}
				}
			}
		}
	}
	return a
}
