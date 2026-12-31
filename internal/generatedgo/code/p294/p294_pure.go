package p294

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p293"
	"sync/atomic"
	p "unsafe"
)

func Fn389(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j i
	d = 0
	b = d
	c = d
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(f) <= u(c) {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+b)), 0, 4)))
	Fn3734(m, g, 528562, 1104)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	b = b + 4
	c = c + 1
	goto a
b:
	Fn3734(m, e, 528562, 1105)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*J(p.Add(a, v(u(l0))+24)) = 0
		return
	}
c:
	return
}
func Fn626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, l, n, o, q, r, s, c i
	_, _ = j, r
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2324, 4)))
	if d == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2328, 4)))
	if e == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	g = *I(p.Add(a, v(u(l0))+36))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, f, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	n = *I(p.Add(a, v(u(l0))+36))
	o = *I(p.Add(a, v(u(l0))+2328))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 1
a:
	return c
b:
	return 0
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, e, g, h, j, k, d, l, b i
	c = 1
	if l2 == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if f == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2256, 4)))
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 616, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 4)))
	if h != 0 {
		b = c
		goto a
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn2573(m, 523407, 1718, 314699)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 0
	Fn863(m, l0, 109, 310, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, c, e, a i
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1986, 1))))
	if d&8 != 0 {
	} else {
		c = *I(p.Add(b, v(u(l0))+604))
		e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 28, 4)))
		if e == 64 {
		} else {
			a = *I(p.Add(b, v(u(c))+24))
			if a == 4 {
			} else {
				if a == 1024 {
				} else {
					if a == 262144 {
					} else {
						if a == 4194304 {
						} else {
							if a == 8388608 {
							} else {
								*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 2200, 4))) = 1
							}
						}
					}
				}
			}
		}
	}
	return 1
}
func Fn786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, h, j, c, g, d i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 2 {
		d = e
	} else {
		b = *I(p.Add(a, u(l0)))
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		c = h<<8 | j
		if f+-2 != c {
			d = e
		} else {
			*I(p.Add(a, v(u(l0))+4)) = 0
			g = b + 2
			*I(p.Add(a, u(l0))) = g + c
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
			*I(p.Add(a, u(l1))) = g
			d = 1
		}
	}
	return d
}
func Fn811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, h, j, c, g, d i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 2 {
		d = e
	} else {
		b = *I(p.Add(a, u(l0)))
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		c = h<<8 | j
		if f+-2 != c {
			d = e
		} else {
			*I(p.Add(a, v(u(l0))+4)) = 0
			g = b + 2
			*I(p.Add(a, u(l0))) = g + c
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
			*I(p.Add(a, u(l1))) = g
			d = 1
		}
	}
	return d
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == 0 {
		goto b
	}
	b = 50
	c = 1280
c:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 523925, c, 537105)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, b, 110, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
d:
	return 1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if f == 0 {
		goto d
	}
	b = 47
	c = 1285
	goto c
a:
	return 0
}
func Fn897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, h, j, c, g, d i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(f) < 2 {
		d = e
	} else {
		b = *I(p.Add(a, u(l0)))
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		c = h<<8 | j
		if f+-2 != c {
			d = e
		} else {
			*I(p.Add(a, v(u(l0))+4)) = 0
			g = b + 2
			*I(p.Add(a, u(l0))) = g + c
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
			*I(p.Add(a, u(l1))) = g
			d = 1
		}
	}
	return d
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, j, b i
	if l1 != 771 {
		goto b
	}
	c = Fn958(m, l0, 772, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	if c == 0 {
		goto b
	}
	b = 1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return
b:
	if 770 < l1 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if g&8 != 0 {
		goto a
	}
	h = Fn958(m, l0, 771, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h == 0 {
		goto a
	}
	b = 2
	goto d
c:
	return
a:
	b = 0
	goto d
}
func Fn992(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, a i
	b = 0
	c = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch c + -22 {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 12:
		a = b
		goto a
	case 8, 9:
		goto c
	case 10:
		goto d
	case 11:
		goto e
	case 13:
		goto f
	case 14:
		goto g
	default:
	}
	if c != 48 {
		a = b
		goto a
	}
f:
	return 1
a:
	return a
g:
	a = 64
	goto a
e:
	return 65539
d:
	return 2048
c:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 2004, 4)))
	return e
b:
	return 131396
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, h, f, b, j, k, c, l, g i
	e = 0
	d = Fn1092(m, l1, l0, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		g = e
		goto c
	}
	if l2 == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if f != 0 {
		c = f
		goto b
	}
d:
	b = Fn1173(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn1146(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	return g
a:
	return 0
b:
	Fn1095(m, c, 16, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = c
	goto c
e:
	if l2 == 0 {
		c = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	c = b
	goto b
}
func Fn1206(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, j, c, k, l, n, b, o, d i
	if l0 == 0 {
		return 9490808
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn4149(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn4140(m, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn3098(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		d = c
		goto b
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 524159, 165, 447767)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 13, 229, b, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = b
b:
	return d
a:
	return 0
}
func Fn1483(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, a, b, f i
	var c, g, h j
	if l1 != 0 {
		e = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4)))
		a = e
		b = e<<2 + -4
		c = 0
		for {
			if a < 1 {
				break
			}
			f = *I(p.Add(d, u(l0)))
			g = j(*U(p.Add(d, base.MemoryEA(m, v(u(f+b)), 0, 4))))
			h = base.I64_rem_u_s(c<<32|g, base.I64_extend_i32_u(l1))
			a = a + -1
			b = b + -4
			c = h
			continue
			break
		}
		return base.I32_wrap_i64(c)
	}
	return -1
}
func Fn1495(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, g, a, e, f, h, j, b i
	d = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	if l0 == d {
		b = d
		goto a
	}
	if l1 == 0 {
		b = d
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 4, 4))) = l1
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 4))) = e
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == e {
		b = e
		goto a
	}
	h = Fn3458(m, f, a+4)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = h
a:
	m.G0 = a + 16
	return b
b:
	return 0
}
func Fn1536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, d, j i
	if l1 != 0 {
		c = l1
		goto b
	}
	c = 14758152
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	b = m.T0[e].(func(*base.Module, i) i)(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 531510, 191, 37514)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 14, 524302, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l0
	return b
a:
	return 0
}
func Fn1578(m *base.Module) {
	a := m.M
	var f, b, c, g, h, j, d, k, e i
	f = 0
	b = 1
	c = Fn4023(m, b, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17636716, 4))) = c
	if c != 0 {
		e = b
		goto b
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 530052, 104, 318012)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 14, 524303, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
b:
	*I(p.Add(a, base.MemoryEA(m, 0, 17636736, 4))) = e
	return
a:
	return
}
func Fn1763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j, k i
	_ = j
	b = Fn1769(m, 0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 527349, 361, 433268)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 10, 524298, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	*I(p.Add(a, v(u(b))+108)) = h + 1
	j = Fn3238(m, l0, 116, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 1
	}
a:
	return 0
}
func Fn1815(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, a, c, d, j, e, f, g i
	h = m.G0
	a = h - 16
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = a + 16
	return g
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	d = Fn1814(m, a+8, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	e = 0
	if e < d {
		goto d
	}
	f = e
e:
	g = f
	goto b
c:
	return 0
d:
	f = d
	goto e
}
func Fn1836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, n, e, c, o, f, g, h, q, j, k, b i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	c = -2
	o = *I(p.Add(a, v(u(l1))+20))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if d == 0 {
		b = c
		goto a
	}
	if e == 0 {
		b = c
		goto a
	}
	if f == 0 {
		b = c
		goto a
	}
	g = 0
	h = Fn2061(m, d, e, f, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h == 1 {
		goto c
	}
	j = -2
d:
	if h != 0 {
		goto e
	}
	k = 1
f:
	b = k
a:
	return b
b:
	return 0
c:
	j = g
	goto d
e:
	k = j
	goto f
}
func Fn1847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, j, d, c, k, e, l, n, f, o i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	b = Fn2038(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d != 0 {
		e = d
		goto b
	}
	c = Fn1985(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	if c == 0 {
		goto c
	}
	e = c
b:
	l = Fn2006(m, e, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		f = 1
		goto d
	}
c:
	f = 0
d:
	Fn2032(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return f
	}
a:
	return 0
}
func Fn1908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, f, g, k, l, n, o, d, h, q, r, s, t, c i
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if 1 < u(l1) {
		c = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if b == 0 {
		c = e
		goto a
	}
	f = 1
	g = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if k != f {
		d = g
		goto b
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n != 1 {
		d = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = base.B2i32(o == 0)
b:
	if d != 0 {
		c = f
		goto a
	}
	h = 1
	if l1 != h {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = q | 4096
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = r + 1
	return 1
a:
	return c
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = s & -4097
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = t + 1
	c = h
	goto a
}
func Fn1962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = Fn1369(m, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = Fn1369(m, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	q = Fn1369(m, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = s
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = t
	b = 1
b:
	return b
a:
	return 0
}
func Fn2077(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, h, d, a, j, e, f, b i
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(c, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h != 407 {
		b = 0
		goto a
	}
	d = 0
	a = d
b:
	if a == 24 {
		b = d
		goto a
	}
	j = *I(p.Add(c, base.MemoryEA(m, v(u(l0+44+a)), 0, 4)))
	if j == 0 {
		goto c
	}
	a = a + 4
	goto b
a:
	return b
c:
	if a == 8 {
		goto d
	}
	e = 0
e:
	if a == 16 {
		goto f
	}
	f = e
g:
	b = f
	goto a
d:
	e = 682
	goto e
f:
	f = 683
	goto g
}
func Fn2146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = Fn1369(m, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = Fn1369(m, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	q = Fn1369(m, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = s
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = t
	b = 1
b:
	return b
a:
	return 0
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, d, e, c, f, a i
	b = 1
	if l1 == 7 {
		a = b
		goto a
	}
	if l1 != 1 {
		goto c
	}
	if l3 == 0 {
		a = b
		goto a
	}
	if l3 == 9492524 {
		a = b
		goto a
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn2573(m, 527405, 907, 304946)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	c = 0
	Fn2574(m, 16, 138, c, c)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return 0
a:
	return a
c:
	a = -2
	goto a
b:
	return 0
}
func Fn2346(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g, h, d, j, k i
	if l0 == 0 {
		goto b
	}
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == b {
		d = b
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[f].(func(*base.Module, i))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	d = h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	Fn2364(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	Fn3734(m, l0, 531158, 309)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn2427(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, h, j, b, c, g, k i
	_ = k
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if d != 0 {
		b = 1
		c = d
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+48))
	if e != 0 {
		goto b
	}
	b = 1
	c = 0
a:
	g = 1
	k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), base.Ui32(g)))
	*I(p.Add(a, v(u(l0))+84)) = c + g
	return b
b:
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if f == 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l0))+84))
	b = f
	c = j
	goto a
c:
	return 0
}
func Fn2572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, h, f, j, d, g i
	c = l0 + l1<<2
	e = c + 192
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 1))))
	if h&1 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto b
	}
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(j)
	g = 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 4))) = g
b:
	return
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+256)) = d
	g = d
	goto c
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var a, e, f, d, g, h, j, k, l, n, c, o i
	a = Fn2607(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	*I(p.Add(b, v(u(a))+12)) = f | 1
	d = 0
	g = Fn2614(m, a, l4, l5)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	j = Fn2615(m, a, l0, l1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	l = Fn2617(m, a, l2, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = base.B2i32(l != 0)
b:
	Fn2608(m, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		return c
	}
a:
	return 0
}
func Fn2682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, e, g, a, f, b, h, j i
	d = 0
	if l0 == d {
		a = d
		goto a
	}
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		a = d
		goto a
	}
	g = *I(p.Add(c, base.MemoryEA(m, v(u(e)), 4, 4)))
	a = g
a:
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if u(l3) < u(a) {
		goto b
	}
	b = 0
c:
	if u(l3-a) < u(b) {
		goto b
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 248, 4)))
	m.T0[h].(func(*base.Module, i, i, i))(m, l2+b, l1+b, f)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	b = b + a
	goto c
b:
	return 1
d:
	return 0
}
func Fn2705(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, r, s, t, e, c, j, w, d, f, x, g, y, l, n i
	var z, o, A, q i
	if l0 == 0 {
		goto a
	}
	b = -128
c:
	h = b + 8
	if h != 0 {
		goto d
	}
	e = 0
e:
	if e != 0 {
		q = e
		goto f
	}
	c = -664
g:
	j = c + 8
	if j == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4)))
	d = w
	f = l0
h:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	g = Fn3556(m, x)
	a = m.M
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	l = Fn3556(m, y)
	a = m.M
	if g != l {
		o = l
		goto i
	}
	n = 1
	z = i(*B(p.Add(a, u(d))))
	if z != 0 {
		d = d + n
		f = f + n
		goto h
	}
	o = g
i:
	if g-o != 0 {
		c = j
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4)))
	q = A
f:
	return q
a:
	return 0
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
	e = t
	goto e
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4)))
	s = Fn9471(m, r, l0)
	a = m.M
	if s != 0 {
		b = h
		goto c
	}
	goto b
	goto b
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var d, a, e, c, f, g, h, j i
	d = m.G0
	a = d - 48
	m.G0 = a
	if l0 != 0 {
		goto b
	}
	c = 0
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*I(p.Add(b, v(u(a))+8)) = c
	f = Fn2753(m, a+8, l0, l1, l2, l3, l4, l5, l6)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(b, v(u(a))+28))
	Fn2754(m, h)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = a + 48
	return f
b:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = e
	goto c
a:
	return 0
}
func Fn2856(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g, h, d, j, k i
	if l0 == 0 {
		goto b
	}
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == b {
		d = b
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[f].(func(*base.Module, i))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	d = h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	Fn2868(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	Fn3734(m, l0, 531123, 276)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	c = Fn3225(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531098, 65, 26816)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 786691, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = l2
	Fn2957(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 1
	}
a:
	return 0
}
func Fn3270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c, k i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(l0))+64)) = d + 1
	e = *I(p.Add(a, v(u(l0))+60))
	f = Fn2998(m, b, e, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 531237, 2445, 133423)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 163, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
}
func Fn3294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h i
	if l0 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto c
	}
	Fn3353(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		goto c
	}
	*I(p.Add(a, u(l0))) = l1
	return 1
b:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 525369, 351, 86068)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 150, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return -2
c:
	*I(p.Add(a, u(l0))) = 0
	goto b
a:
	return 0
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var W, z, r, b, X, c, A, B, d, C, D, Y, E, Z, F, e i
	var s, G, t, f, aa, g, H, J, h, K, L, ab, N, ac, O, j i
	var w, ad, ae, af, P, x, l, ag, n, Q, R, o, S, T, ah, U i
	var ai, V, q, y, aj i
	_, _ = W, af
	W = 9391864
	if l4 == 0 {
		goto l
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if r != 0 {
		goto m
	}
	b = 1
n:
	X = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if r != X {
		e = b
		goto a
	}
	c = *I(p.Add(a, v(u(l4))+4))
	A = *I(p.Add(a, k[4]))
	if A < c {
		e = b
		goto a
	}
	if r != 0 {
		goto o
	}
	B = -1
p:
	if c < A {
		goto f
	}
	d = c<<2 + -4
	C = c + 1
q:
	D = C + -1
	if 1 <= D {
		goto r
	}
	s = 0
g:
	if s < 1 {
		goto d
	}
	if l4 == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
s:
	if l4 != 0 {
		goto u
	}
	G = base.B2i32(l2 != 0)
v:
	w = G
h:
	if -1 < w {
		goto d
	}
	ad = Fn1667(m, l5, l4, l3, l2, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto w
	}
	if ad == 0 {
		goto i
	}
	af = 9391864
	if l5 == 0 {
		goto x
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	if x != 0 {
		goto y
	}
	l = 1
z:
	ag = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if x != ag {
		q = l
		goto b
	}
	n = *I(p.Add(a, v(u(l5))+4))
	Q = *I(p.Add(a, k[4]))
	if Q < n {
		q = l
		goto b
	}
	if x != 0 {
		goto A
	}
	R = -1
B:
	if n < Q {
		goto e
	}
	o = n<<2 + -4
	S = n + 1
C:
	T = S + -1
	if 1 <= T {
		goto D
	}
	y = 0
j:
	if y != 0 {
		goto d
	}
	return 1
i:
	return 0
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	*I(p.Add(a, u(l6))) = aj | 8
	goto i
l:
	if l4 != 0 {
		goto E
	}
	z = 1
F:
	s = z
	goto g
E:
	z = -1
	goto F
m:
	b = -1
	goto n
a:
	s = e
	goto g
o:
	B = 1
	goto p
f:
	e = B
	goto a
r:
	Y = *I(p.Add(a, u(l4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y+d)), 0, 4)))
	Z = *I(p.Add(a, k[5]))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z+d)), 0, 4)))
	if u(F) < u(E) {
		e = b
		goto a
	}
	if u(F) <= u(E) {
		d = d + -4
		C = D
		goto q
	}
	goto f
t:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if t != 0 {
		goto G
	}
	f = 1
H:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if t != aa {
		j = f
		goto c
	}
	g = *I(p.Add(a, v(u(l4))+4))
	H = *I(p.Add(a, v(u(l2))+4))
	if H < g {
		j = f
		goto c
	}
	if t != 0 {
		goto I
	}
	J = -1
J:
	if g < H {
		goto k
	}
	h = g<<2 + -4
	K = g + 1
K:
	L = K + -1
	if 1 <= L {
		goto L
	}
	w = 0
	goto h
u:
	G = -1
	goto v
G:
	f = -1
	goto H
c:
	w = j
	goto h
I:
	J = 1
	goto J
k:
	j = J
	goto c
L:
	ab = *I(p.Add(a, u(l4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ab+h)), 0, 4)))
	ac = *I(p.Add(a, u(l2)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ac+h)), 0, 4)))
	if u(O) < u(N) {
		j = f
		goto c
	}
	if u(O) <= u(N) {
		h = h + -4
		K = L
		goto K
	}
	goto k
w:
	return 0
x:
	if l5 != 0 {
		goto M
	}
	P = 1
N:
	y = P
	goto j
M:
	P = -1
	goto N
y:
	l = -1
	goto z
b:
	y = q
	goto j
A:
	R = 1
	goto B
e:
	q = R
	goto b
D:
	ah = *I(p.Add(a, u(l5)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(ah+o)), 0, 4)))
	ai = *I(p.Add(a, k[5]))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(ai+o)), 0, 4)))
	if u(V) < u(U) {
		q = l
		goto b
	}
	if u(V) <= u(U) {
		o = o + -4
		S = T
		goto C
	}
	goto e
	goto e
}
func Fn3443(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != 0 {
		goto c
	}
	b = Fn2607(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = b
	if b == 0 {
		goto b
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g != 0 {
		goto d
	}
	c = Fn2607(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = c
	if c == 0 {
		goto b
	}
d:
	j = *I(p.Add(a, v(u(l0))+4))
	if j == 0 {
		goto e
	}
	return 1
b:
	return 0
a:
	return 0
e:
	d = Fn2607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	return base.B2i32(d != 0)
}
func Fn3449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	b = Fn3443(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = Fn2621(m, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = Fn2621(m, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l1))+4))
	q = Fn2621(m, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		s = *I(p.Add(a, u(l1)))
		*I(p.Add(a, u(l0))) = s
		return 1
	}
b:
	Fn3442(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
}
func Fn3543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, n, f, g, h, o, q, r, b, j, s, t, w, d, k i
	var x, y, e i
	_ = y
	c = 0
	if l0 == c {
		e = c
	} else {
		if l1 < 1 {
			e = c
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			n = Fn9558(m, l)
			a = m.M
			if base.B2i32(n == 0) == 0 {
				e = c
			} else {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				g = l1 + -1
				h = 0
				if f == h {
					b = h
				} else {
					if g < 0 {
						b = h
					} else {
						o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if o <= g {
							b = 0
						} else {
							q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
							r = *I(p.Add(a, base.MemoryEA(m, v(u(q+g<<2)), 0, 4)))
							b = r
						}
					}
				}
				if b != 0 {
					j = 0
					if b == j {
						d = j
					} else {
						if l2 < 0 {
							d = j
						} else {
							s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
							if s <= l2 {
								d = 0
							} else {
								t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
								w = *I(p.Add(a, base.MemoryEA(m, v(u(t+l2<<2)), 0, 4)))
								d = w
							}
						}
					}
					k = d
				} else {
					k = 0
				}
				x = *I(p.Add(a, v(u(l0))+8))
				y = Fn9562(m, x)
				a = m.M
				e = k
			}
		}
	}
	return e
}
func Fn3689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_ = c
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn1823(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn3734(m, e, 524883, 144)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Fn3734(m, g, 524883, 145)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	Fn4796(m, j, 1092)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, l1, 524883, 147)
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
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var f, b, c, g, h, d, a i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = 1
	if l2 == 0 {
		a = c
		goto a
	}
	g = Fn3770(m, l0, l2, b+12)
	e = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	a = 0
a:
	m.G0 = b + 16
	return a
c:
	d = *I(p.Add(e, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d == 0 {
		a = c
		goto a
	}
	if l2 == 0 {
		a = c
		goto a
	}
	base.MemoryFill(m, d, l1, l2)
	a = c
	goto a
b:
	return 0
}
func Fn3792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var f, b, c, g, h, d, a i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = 1
	if l2 == 0 {
		a = c
		goto a
	}
	g = Fn3770(m, l0, l2, b+12)
	e = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	a = 0
a:
	m.G0 = b + 16
	return a
c:
	d = *I(p.Add(e, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d == 0 {
		a = c
		goto a
	}
	if l2 == 0 {
		a = c
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	a = c
	goto a
b:
	return 0
}
func Fn3802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, c, d, e, b, f i
	a = Fn3803(m, l0, l1, l3, l3, l4, 0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 530304, 80, 298607)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 15, 786690, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, a+32, l2, l3)
c:
	return 1
a:
	return 0
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 529317, 83, 443738)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 15, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
c:
	Fn3884(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
		*I(p.Add(a, v(u(l0))+4)) = l1
		*I(p.Add(a, u(l0))) = 4
		return 1
	}
a:
	return 0
}
func Fn4189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, C, d, r, h, f, e, c, j, s, l, t, D, n, w, E i
	var o, F, x, G, H, J, k, K, L, N, y, O, P, Q, R, q i
	var z, A i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		goto a
	}
	A = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = A
	return
a:
	if l0 == 0 {
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if C&2 != 0 {
		d = 9582096
		goto d
	}
c:
	d = 9582176
d:
	r = 0
	h = g
	f = r
	e = r
e:
	c = l1 + e
	if h < 1 {
		goto f
	}
	j = l0 + 8 + f
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	l = s << 16
	if u(h) < 3 {
		goto g
	}
	t = 1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+t)), 0, 1))))
	n = 2
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+n)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(u(s)>>(uint(n)%32)))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(E)
	o = 63
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+w&o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(F)
	x = D << 8
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(u(w|x)>>6)&o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 1))) = b(G)
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(u(x|l)>>12)&o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 1))) = b(H)
h:
	h = h + -3
	f = f + 3
	e = e + 4
	goto e
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if Q&1 != 0 {
		q = e
		goto j
	}
	R = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))) = b(R)
	q = e + 1
j:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 1))) = b(z)
	*I(p.Add(a, u(l0))) = z
	A = q
	goto b
f:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(P)
	goto i
g:
	if g+-2 != f {
		k = l
		goto k
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+1)), 0, 1))))
	k = J<<8 | l
k:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(u(k)>>18))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(K)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(u(k)>>12)&63)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))) = b(L)
	if g+-1 == f {
		y = 61
		goto l
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(u(k)>>6)&63)), 0, 1))))
	y = N
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))) = b(y)
	O = 61
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(O)
	goto h
}
func Fn4372(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_ = k
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn4796(m, b, 1280)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn3459(m, d, 1281)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+8))
	Fn3453(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, l1, 520256, 233)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	if l2 == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = Fn4363(m, j, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn4672(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, h, g, d, e, j, k, l, c, n, o, q, r, s, t i
	var w, x i
	b = 0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if f != 0 {
		goto d
	}
	g = -1
e:
	if g <= b {
		goto f
	}
	d = *I(p.Add(a, v(u(l0))+76))
	e = 0
	if d == e {
		c = e
		goto b
	}
	if b < 0 {
		c = e
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j <= b {
		c = 0
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+b<<2)), 0, 4)))
	c = l
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn1463(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = b + 1
	goto c
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn1463(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn1463(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	Fn1463(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 1
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = h
	goto e
a:
	return 0
}
func Fn4746(m *base.Module, l0 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, i(0), i(76))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 28
	*J(p.Add(a, v(u(l0))+24)) = -4685344894838272089
	*J(p.Add(a, v(u(l0))+16)) = 7518782744944446257
	*J(p.Add(a, v(u(l0))+8)) = -644479594506691305
	*J(p.Add(a, u(l0))) = 3926247204440088280
	return 1
}
func Fn4747(m *base.Module, l0 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, i(0), i(76))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 32
	*J(p.Add(a, v(u(l0))+24)) = 6620516960021240235
	*J(p.Add(a, v(u(l0))+16)) = -7276294671082564993
	*J(p.Add(a, v(u(l0))+8)) = -6534734903820487822
	*J(p.Add(a, u(l0))) = -4942790177982912921
	return 1
}
func Fn4796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, f, g, e, h, j i
	if l0 == 0 {
		goto a
	}
	d = 0
	b = d
	c = d
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f <= c {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g+b)), 0, 4)))
	if e == 0 {
		goto d
	}
	m.T0[l1].(func(*base.Module, i))(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
d:
	b = b + 4
	c = c + 1
	goto b
a:
	return
c:
	Fn4778(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
e:
	return
}
func Fn4842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, h, d, j, e, k, l, f, n, g, o, q, b i
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = Fn3537(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	e = Fn3536(m, d, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		b = c
		goto b
	}
	if l0 != 0 {
		g = l0
		goto c
	}
	l = *I(p.Add(a, u(l5)))
	f = Fn4832(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	g = f
c:
	o = Fn4377(m, g, l2, e, l4, l1, 1370, 1371)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = o
b:
	return b
a:
	return 0
}
func Fn5383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		return -1
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if c == 0 {
		goto b
	}
	e = m.T0[c].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
b:
	d = *I(p.Add(a, v(u(b))+20))
	if d != 0 {
		goto c
	}
	return 1
a:
	return 0
c:
	g = m.T0[d].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, e, f, g, b, h, c, j, k, d i
	a = Fn4136(m, l1)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	Fn2571(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 532078, 184, 969499)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 11, 109, b, b)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	c = Fn5438(m, l0, a, l2, l3)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		d = c
		goto c
	}
	Fn1109(m, a)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
c:
	return d
a:
	return 0
}
func Fn5452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, q, h, d, e, r, s, t, c, w, x, j, f, y, k i
	var z, A, B, l, n, o i
	b = 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 0 {
		goto d
	}
	h = -1
e:
	if b < h {
		goto f
	}
	o = 0
g:
	return o
f:
	d = *I(p.Add(a, v(u(l0))+4))
	e = 0
	if d == e {
		c = e
		goto a
	}
	if b < 0 {
		c = e
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r <= b {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+b<<2)), 0, 4)))
	c = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if w != l1 {
		goto h
	}
	x = *I(p.Add(a, u(c)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	k = f - y
	if k != 0 {
		l = k
		goto b
	}
	if f != 0 {
		goto i
	}
	n = 0
j:
	if n == 0 {
		o = c
		goto g
	}
h:
	b = b + 1
	goto c
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = q
	goto e
b:
	n = l
	goto j
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	B = Fn9463(m, z, A, f)
	a = m.M
	l = B
	goto b
}
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, e, h, j, k, c, f, l, n, o i
	if -1 < l2 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = l2
		b = l2
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
		b = g
	}
	if l1 != 0 {
		f = l1
	} else {
		d = *I(p.Add(a, v(u(l0))+80))
		e = 0
		if d == e {
			c = e
		} else {
			if b < 0 {
				c = e
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				if h <= b {
					c = 0
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
					k = *I(p.Add(a, base.MemoryEA(m, v(u(j+b<<2)), 0, 4)))
					c = k
				}
			}
		}
		f = c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = f
	if l3 == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+96)) = l3
	}
	l = *I(p.Add(a, v(u(l0))+28))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, 0, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	return n
}
func Fn5496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 152, 520340, 2656)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 4))) = l0
	if l1 == 0 {
		goto b
	}
	c = Fn3747(m, l1, 520340, 2663)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 148, 4))) = c
	if c != 0 {
		goto b
	}
	Fn3734(m, a, 520340, 2665)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	return 0
b:
	return a
a:
	return 0
}
func Fn5528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, a, d, e, f i
	switch l2 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		goto c
	default:
	}
	if l2 == 16 {
		goto b
	}
c:
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 525528, 469, 250579)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 11, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn5529(m, l0+64, l0+68, l1, l2)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn5584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, d i
	if l0 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	Fn3734(m, e, 526274, 533)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = 0
	*I(p.Add(a, v(u(l0))+140)) = b
	if l2 == b {
		goto a
	}
	c = Fn3747(m, l2, 526274, 536)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+140)) = c
	if c == 0 {
		d = b
		goto c
	}
a:
	d = 1
c:
	return d
b:
	return 0
}
func Fn5660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, d i
	if l0 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	Fn3734(m, e, 531920, 144)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = 0
	*I(p.Add(a, v(u(l0))+220)) = b
	if l2 == b {
		goto a
	}
	c = Fn3747(m, l2, 531920, 147)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+220)) = c
	if c == 0 {
		d = b
		goto c
	}
a:
	d = 1
c:
	return d
b:
	return 0
}
func Fn5823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, f, c, d i
	a = Fn3731(m, 416, 521775, 34)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a == 0 {
		d = 0
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = i(u(l1) >> 3)
		*I(p.Add(b, v(u(a))+4)) = 9632144
		if l0 != 0 {
			f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
			c = f
		} else {
			c = 0
		}
		*I(p.Add(b, v(u(a))+16)) = l0
		*I(p.Add(b, v(u(a))+12)) = c
		d = a
	}
	return d
}
func Fn5923(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var a, f, g, h, d, j, k, l, n, o, e i
	a = Fn3731(m, 384, 524512, 58)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		if l2&512 == 0 {
		} else {
			g = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 80, 1))))
			h = g | 64
			*B(p.Add(c, v(u(a))+80)) = b(h)
		}
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 0
		*I(p.Add(c, v(u(a))+56)) = 65538
		d = 3
		*I(p.Add(c, v(u(a))+64)) = i(u(l1) >> (uint(d) % 32))
		*I(p.Add(c, v(u(a))+60)) = i(u(l0) >> (uint(d) % 32))
		*I(p.Add(c, v(u(a))+68)) = 8
		j = i(*B(p.Add(c, v(u(a))+80)))
		k = j | i(u(base.I32_wrap_i64(l2))>>(uint(d)%32))&32 | 1
		*B(p.Add(c, v(u(a))+80)) = b(k)
		l = i(*B(p.Add(c, v(u(a))+80)))
		n = *I(p.Add(c, v(u(a))+64))
		o = l&254 | base.B2i32(n == 4)
		*B(p.Add(c, v(u(a))+80)) = b(o)
		e = a
	}
	return e
}
func Fn6175(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, h, l, e i
	var n j
	_ = h
	a = Fn3731(m, 400, 521562, 680)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		g = 6
		base.MemoryFill(m, a, i(0), i(200))
		d = 0
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 396, 4))) = d
		*I(p.Add(c, v(u(a))+376)) = d
		*B(p.Add(c, v(u(a))+380)) = b(g)
		*I(p.Add(c, v(u(a))+372)) = 28
		*I(p.Add(c, v(u(a))+368)) = 144
		h = 0
		l = *I(p.Add(c, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(a+392)), 0, 4))) = l
		n = *J(p.Add(c, k[6]))
		*J(p.Add(c, v(u(a))+384)) = n
		e = a
	}
	return e
}
func Fn6183(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, h, l, e i
	var n j
	_ = h
	a = Fn3731(m, 400, 521562, 682)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		g = 6
		base.MemoryFill(m, a, i(0), i(200))
		d = 0
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 396, 4))) = d
		*I(p.Add(c, v(u(a))+376)) = d
		*B(p.Add(c, v(u(a))+380)) = b(g)
		*I(p.Add(c, v(u(a))+372)) = 32
		*I(p.Add(c, v(u(a))+368)) = 136
		h = 0
		l = *I(p.Add(c, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(a+392)), 0, 4))) = l
		n = *J(p.Add(c, k[6]))
		*J(p.Add(c, v(u(a))+384)) = n
		e = a
	}
	return e
}
func Fn6185(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, h, l, e i
	var n j
	_ = h
	a = Fn3731(m, 400, 521562, 684)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		g = 6
		base.MemoryFill(m, a, i(0), i(200))
		d = 0
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 396, 4))) = d
		*I(p.Add(c, v(u(a))+376)) = d
		*B(p.Add(c, v(u(a))+380)) = b(g)
		*I(p.Add(c, v(u(a))+372)) = 48
		*I(p.Add(c, v(u(a))+368)) = 104
		h = 0
		l = *I(p.Add(c, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(a+392)), 0, 4))) = l
		n = *J(p.Add(c, k[6]))
		*J(p.Add(c, v(u(a))+384)) = n
		e = a
	}
	return e
}
func Fn6187(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, h, l, e i
	var n j
	_ = h
	a = Fn3731(m, 400, 521562, 686)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		g = 6
		base.MemoryFill(m, a, i(0), i(200))
		d = 0
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 396, 4))) = d
		*I(p.Add(c, v(u(a))+376)) = d
		*B(p.Add(c, v(u(a))+380)) = b(g)
		*I(p.Add(c, v(u(a))+372)) = 64
		*I(p.Add(c, v(u(a))+368)) = 72
		h = 0
		l = *I(p.Add(c, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(a+392)), 0, 4))) = l
		n = *J(p.Add(c, k[6]))
		*J(p.Add(c, v(u(a))+384)) = n
		e = a
	}
	return e
}
func Fn6189(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, h, l, e i
	var n j
	_ = h
	a = Fn3731(m, 400, 521562, 688)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		g = 1
		base.MemoryFill(m, a, i(0), i(200))
		d = 0
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 396, 4))) = d
		*I(p.Add(c, v(u(a))+376)) = d
		*B(p.Add(c, v(u(a))+380)) = b(g)
		*I(p.Add(c, v(u(a))+372)) = 28
		*I(p.Add(c, v(u(a))+368)) = 144
		h = 0
		l = *I(p.Add(c, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(a+392)), 0, 4))) = l
		n = *J(p.Add(c, k[6]))
		*J(p.Add(c, v(u(a))+384)) = n
		e = a
	}
	return e
}
func Fn6191(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, h, l, e i
	var n j
	_ = h
	a = Fn3731(m, 400, 521562, 690)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		g = 1
		base.MemoryFill(m, a, i(0), i(200))
		d = 0
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 396, 4))) = d
		*I(p.Add(c, v(u(a))+376)) = d
		*B(p.Add(c, v(u(a))+380)) = b(g)
		*I(p.Add(c, v(u(a))+372)) = 32
		*I(p.Add(c, v(u(a))+368)) = 136
		h = 0
		l = *I(p.Add(c, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(a+392)), 0, 4))) = l
		n = *J(p.Add(c, k[6]))
		*J(p.Add(c, v(u(a))+384)) = n
		e = a
	}
	return e
}
func Fn6193(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, h, l, e i
	var n j
	_ = h
	a = Fn3731(m, 400, 521562, 692)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		g = 1
		base.MemoryFill(m, a, i(0), i(200))
		d = 0
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 396, 4))) = d
		*I(p.Add(c, v(u(a))+376)) = d
		*B(p.Add(c, v(u(a))+380)) = b(g)
		*I(p.Add(c, v(u(a))+372)) = 48
		*I(p.Add(c, v(u(a))+368)) = 104
		h = 0
		l = *I(p.Add(c, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(a+392)), 0, 4))) = l
		n = *J(p.Add(c, k[6]))
		*J(p.Add(c, v(u(a))+384)) = n
		e = a
	}
	return e
}
func Fn6195(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, h, l, e i
	var n j
	_ = h
	a = Fn3731(m, 400, 521562, 694)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		g = 1
		base.MemoryFill(m, a, i(0), i(200))
		d = 0
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 396, 4))) = d
		*I(p.Add(c, v(u(a))+376)) = d
		*B(p.Add(c, v(u(a))+380)) = b(g)
		*I(p.Add(c, v(u(a))+372)) = 64
		*I(p.Add(c, v(u(a))+368)) = 72
		h = 0
		l = *I(p.Add(c, base.MemoryEA(m, 0, 9640336, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(a+392)), 0, 4))) = l
		n = *J(p.Add(c, k[6]))
		*J(p.Add(c, v(u(a))+384)) = n
		e = a
	}
	return e
}
func Fn6222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 4
	c = Fn3819(m, l1, 155499)
	b = m.M
	if c == 0 {
		goto a
	}
	f = Fn3856(m, c, a+12, 256)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = a + 16
	return d
a:
	d = 1
	goto c
b:
	return 0
}
func Fn6308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 4
	c = Fn3819(m, l1, 155499)
	b = m.M
	if c == 0 {
		goto a
	}
	f = Fn3856(m, c, a+12, 256)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = a + 16
	return d
a:
	d = 1
	goto c
b:
	return 0
}
func Fn6346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 4
	c = Fn3819(m, l1, 155499)
	b = m.M
	if c == 0 {
		goto a
	}
	f = Fn3856(m, c, a+12, 256)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = a + 16
	return d
a:
	d = 1
	goto c
b:
	return 0
}
func Fn6354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 4
	c = Fn3819(m, l1, 155499)
	b = m.M
	if c == 0 {
		goto a
	}
	f = Fn3856(m, c, a+12, 256)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = a + 16
	return d
a:
	d = 1
	goto c
b:
	return 0
}
func Fn6834(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn3734(m, b, 527936, 280)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	Fn1721(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+8))
	Fn1721(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	Fn2603(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+24))
	l = *I(p.Add(a, v(u(l0))+28))
	Fn3736(m, k, l, 527936, 284)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3734(m, l0, 527936, 286)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
}
func Fn6896(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	b = Fn3731(m, 172, 528950, 47)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 528950, 49, 41669)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 786688, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = l0
	return b
a:
	return 0
}
func Fn6920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, d, e, f, g, h, j, b, k, l, n, o, c i
	a = 0
	d = Fn2735(m, l0, l1, l2, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		c = a
		goto b
	}
	f = Fn2814(m, l0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l4 == f {
		goto c
	}
	h = Fn2739(m, l0, l4)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h < 1 {
		c = a
		goto b
	}
c:
	b = 0
	k = Fn2735(m, l0, b, b, l3, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = b
		goto b
	}
	n = Fn2715(m, l0, 0)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	return c
a:
	return 0
}
func Fn7084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, g, e, f, h, j, a i
	b = 0
	if l1&7 == b {
		a = b
		goto a
	}
	if l0 == 0 {
		a = b
		goto a
	}
	c = l1 & 3
	d = Fn1651(m, l0, l2)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 0
	f = base.B2i32(c == 0) & base.B2i32(d != e)
	if c == e {
		a = f
		goto a
	}
	if d == 0 {
		a = f
		goto a
	}
	h = Fn1652(m, l0, l2, l1&1)
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	a = base.B2i32(h != 0)
a:
	return a
b:
	return 0
}
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, g, e, f, h, j, a i
	b = 0
	if l1&7 == b {
		a = b
		goto a
	}
	if l0 == 0 {
		a = b
		goto a
	}
	c = l1 & 3
	d = Fn1800(m, l0, l2)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 0
	f = base.B2i32(c == 0) & base.B2i32(d != e)
	if c == e {
		a = f
		goto a
	}
	if d == 0 {
		a = f
		goto a
	}
	h = Fn1776(m, l0, l2, l1&1)
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	a = base.B2i32(h != 0)
a:
	return a
b:
	return 0
}
func Fn7160(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var b, h, c, d, e, f, j, a i
	b = 0
	if l0 == b {
		a = b
		goto a
	}
	if l1&2 == 0 {
		goto c
	}
	h = i(*B(p.Add(g, base.MemoryEA(m, v(u(l0)), 8, 1))))
	c = 1
	d = h & c
	if l1&c == 0 {
		a = d
		goto a
	}
	e = 0
	if d == e {
		a = e
		goto a
	}
b:
	j = *I(p.Add(g, base.MemoryEA(m, v(u(l0)), 68, 4)))
	a = base.B2i32(j != 0)
a:
	return a
c:
	f = 1
	if l1&f == 0 {
		a = f
		goto a
	}
	goto b
	goto b
}
func Fn7167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, d, h, j, k, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	f = Fn3815(m, l1, l2, 532576, l0+9, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	if l3 == 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(l0))+68))
	if d == 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+72))
	j = Fn3815(m, l1, l2, 43428, d, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		c = b
		goto a
	}
c:
	c = 1
a:
	return c
b:
	return 0
}
func Fn7169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, c, a, e, f, g, h i
	if l0 != 0 {
		goto c
	}
	c = 0
d:
	a = Fn3731(m, 24, 522553, 525)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(b, v(u(a))+8)) = l3
	*I(p.Add(b, u(a))) = c
	f = Fn7170(m, a, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	return a
c:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = d
	goto d
b:
	return 0
a:
	return 0
e:
	Fn7174(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7273(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 20, 521429, 63)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn7263(m)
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
	Fn3734(m, a, 521429, 65)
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
func Fn7338(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, d, l, b i
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		b = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == 0 {
		b = c
		goto b
	}
	g = m.T0[f].(func(*base.Module, i) i)(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = c
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 528414, 70, 80142)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 182, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = d
b:
	return b
a:
	return 0
}
func Fn7375(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c i
	b = Fn3740(m, 356, 527762, 425)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = 111
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = b
		c = 2147483647
		*I(p.Add(a, v(u(l0))+92)) = c
		*J(p.Add(a, v(u(l0))+84)) = 9223372034707292159
		*I(p.Add(a, v(u(l0))+76)) = c
		*I(p.Add(a, v(u(l0))+68)) = 65536
		return 1
	}
	return 0
}
func Fn7379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, c, f, g, h, e, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	b = d + 131
	c = d + 20
	f = *I(p.Add(a, v(u(l0))+132))
	g = Fn7391(m, l0, b, 1, c, f, l1, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		return 0
	}
	e = *I(p.Add(a, v(u(l0))+132))
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, c, b, e)
b:
	j = *I(p.Add(a, v(u(l0))+132))
	k = Fn7392(m, l0, b, c, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
}
func Fn7416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, b, g i
	if l1 == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 530645, 51, 41777)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 229, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	b = Fn3731(m, 8, 530645, 55)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	*I(p.Add(a, u(b))) = l0
	return b
}
func Fn7459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != 16384 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	c = Fn7460(m, l0, 0, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return c
b:
	j = Fn7462(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
c:
	e = Fn7461(m, l0, l4, l5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if 1 <= e {
		goto d
	}
	return 0
a:
	return 0
d:
	g = Fn7460(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn7474(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	Fn2608(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+336))
	Fn2603(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	Fn3734(m, f, 528368, 623)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	Fn3734(m, h, 528368, 624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+8))
	Fn1783(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3734(m, l0, 528368, 626)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
}
func Fn7530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != 16384 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	c = Fn7531(m, l0, 0, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return c
b:
	j = Fn7533(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
c:
	e = Fn7532(m, l0, l4, l5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if 1 <= e {
		goto d
	}
	return 0
a:
	return 0
d:
	g = Fn7531(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn7544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, l, e, n, o, d i
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if f == 0 {
		d = c
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+16)))
	if g&1 != 0 {
		d = c
		goto a
	}
	h = Fn7536(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		goto c
	}
	e = 0
d:
	n = i(*B(p.Add(a, v(u(l0))+16)))
	o = n | 2
	*B(p.Add(a, v(u(l0))+16)) = b(o)
	d = e
a:
	return d
c:
	k = Fn7537(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		e = k
		goto d
	}
b:
	return 0
}
func Fn7762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn3819(m, l1, 384686)
	b = m.M
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 4
	if c == 0 {
		goto a
	}
	f = Fn3856(m, c, a+12, 32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = a + 16
	return d
a:
	d = 1
	goto c
b:
	return 0
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, j, k i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = i(*B(p.Add(a, v(u(l0))+80)))
	c = 1
	h = *I(p.Add(a, v(u(l0))+48))
	Fn4070(m, l2, l1, l3, f, l0+32, b+12, i(u(g)>>(uint(c)%32))&c, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	k = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+108)) = k
	m.G0 = b + 16
	return 1
}
func Fn7875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, j, k i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = i(*B(p.Add(a, v(u(l0))+80)))
	c = 1
	h = *I(p.Add(a, v(u(l0))+48))
	Fn4073(m, l2, l1, l3, f, l0+32, b+12, i(u(g)>>(uint(c)%32))&c, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	k = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+108)) = k
	m.G0 = b + 16
	return 1
}
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	m.T0[e].(func(*base.Module, i, i, i))(m, b+8, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = *I(p.Add(a, u(l2)))
	k = *I(p.Add(a, v(u(b))+8))
	m.G0 = b + 16
	return base.B2i32(h == g) & base.B2i32(k == j)
}
func Fn8007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g, h i
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if d != 0 {
		goto b
	}
	Fn8001(m, 63, 482084)
	a = m.M
	e = m.ExcPending
	if e != 0 {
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
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *I(p.Add(a, u(l1)))
	b = Fn9520(m, l0, f, 0)
	a = m.M
	if b == 0 {
		goto d
	}
	Fn8001(m, b, 476684)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
e:
	return
}
func Fn8525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	var f, g j
	b = Fn9012(m, 24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = -9223372011084972027
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = d
	f = *J(p.Add(a, base.MemoryEA(m, 0, 9689508, 8)))
	*J(p.Add(a, u(b))) = f
	g = *J(p.Add(a, base.MemoryEA(m, 0, 9689516, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	e = *I(p.Add(a, base.MemoryEA(m, 0, 9689524, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = e
	return
}
func Fn8540(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = c, g
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641623, 1))))
	if -1 < b {
	} else {
		c = 0
		d = *I(p.Add(a, k[7]))
		e = *I(p.Add(a, k[8]))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = i(*S(p.Add(a, k[9])))
	if -1 < f {
	} else {
		g = 0
		h = *I(p.Add(a, k[10]))
		j = *I(p.Add(a, k[11]))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	return
}
func Fn9005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, l, n, o, q, r, c i
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	d = Fn8999(m, l1, 9707264, 9707508, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f&(g^-1) != 0 {
		c = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if j != l {
		c = b
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	c = base.B2i32(o == r)
a:
	return c
b:
	return 0
}
func Fn9097(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, a, d, g, h, e i
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	d = Fn9148(m, l0, a+12)
	b = m.M
	if d == c {
		h = *I(p.Add(b, v(u(a))+12))
		e = h
	} else {
		g = m.G1
		*I(p.Add(b, base.MemoryEA(m, v(u(g+28)), 0, 4))) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn9188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn9137(m, l0, l1, l2, l3, a+12)
	b = m.M
	if c == 0 {
		g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
		d = g
	} else {
		f = m.G1
		*I(p.Add(b, base.MemoryEA(m, v(u(f+28)), 0, 4))) = c
		d = -1
	}
	m.G0 = a + 16
	return d
}
func Fn9206(m *base.Module) int32 {
	b := m.M
	var c, f, a, d, g, h, e i
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	d = Fn9165(m, a+12)
	b = m.M
	if d == c {
		h = *I(p.Add(b, v(u(a))+12))
		e = h
	} else {
		g = m.G1
		*I(p.Add(b, base.MemoryEA(m, v(u(g+28)), 0, 4))) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn9253(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, l i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if b != 0 {
		d = b
	} else {
		c = 17643464
		*I(p.Add(a, k[12])) = c
		d = c
	}
	e = l0 >> 31
	f = l0 ^ e - e
	if 79 < u(f) {
		g = 0
	} else {
		g = f
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(g<<1)), 9714976, 2))))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	l = Fn9270(m, h+9713392, j)
	a = m.M
	return l
}
func Fn9288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c i
	_ = g
	d = m.G0
	a = d - 144
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 32
	e = Fn9323(m, l0, l1, a+16, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if 0 <= e {
		g = *I(p.Add(b, v(u(a))+12))
		h = m.G1
		*I(p.Add(b, base.MemoryEA(m, v(u(h+28)), 0, 4))) = 58
		c = -1
	} else {
		c = -1
	}
	m.G0 = a + 144
	return c
}
func Fn9356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, c i
	d = m.G0
	a = d - 48
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 8))) = 268435456
	*J(p.Add(b, v(u(a))+12)) = 0
	*I(p.Add(b, v(u(a))+8)) = l1
	e = Fn9343(m, l0, a+8, a+28)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4)))
	m.G0 = a + 48
	if e < 0 {
		c = 4182
	} else {
		c = g
	}
	return c
}
func Fn9420(m *base.Module, l0 int32) {
	var t u
	a := m.M
	var w, x, y, z, d, h, c, j, A, k, l, n, b, o, B, q i
	var C, r, e, s, D, E, F, f, g, G, H, J, K, L, N i
	_, _, _ = D, J, K
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if w < 0 {
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+72))
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if x&-1073741825 != d {
		goto e
	}
	s = 0
f:
	D = Fn9397(m, l0, 0, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = F & -33
	if s == 0 {
		goto b
	}
	f = l0 + 72
g:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = 0
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(g), base.Ui32(G)))
	if g != H {
		goto g
	}
	if g&1073741824 == 0 {
		goto h
	}
	J = Fn9368(m, f, 1)
	a = m.M
h:
	return
b:
	return
d:
	K = Fn9397(m, l0, 0, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = N & -33
	goto b
e:
	h = 1
	c = l0 + 72
	j = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(j), base.Ui32(d)))
	if A == j {
		e = h
		goto c
	}
	k = 0
	l = d | 1073741824
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(l)))
	if n == k {
		e = h
		goto c
	}
	b = n
i:
	if b&1073741824 == 0 {
		goto j
	}
	q = b
k:
	Fn9503(m, c, 0, q, 1)
	a = m.M
l:
	C = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(C), base.Ui32(l)))
	if r != 0 {
		b = r
		goto i
	}
	e = 1
c:
	s = e
	goto f
j:
	o = b | 1073741824
	B = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(o)))
	if B != b {
		goto l
	}
	q = o
	goto k
a:
	return
}
func Fn9448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var D, a, h, U, j, E, F, k, V, l, G, H, n, W, o, J i
	var K, L, q, X, N, e, b, c, Y, s, y, Z, O, P, Q, z i
	var A, t, f, g, w, R, aa, S, C, x, r, T i
	D = 0
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 80, 4)))
	h = l2 + 256
	if a&3 == D {
		goto d
	}
	if h == 0 {
		goto d
	}
	U = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if U != 0 {
		goto f
	}
	f = a
	g = h
b:
	w = f
	R = g
g:
	aa = i(*B(p.Add(d, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aa != 0 {
		goto h
	}
	C = w
i:
	if C != 0 {
		goto j
	}
	x = h
k:
	if u(x) < u(l2) {
		goto l
	}
	r = l2
m:
	if r == 0 {
		goto n
	}
	base.MemoryCopy(m, l1, a, r)
n:
	T = a + x
	*I(p.Add(d, v(u(l0))+80)) = T
	*I(p.Add(d, v(u(l0))+8)) = T
	*I(p.Add(d, v(u(l0))+4)) = a + r
	return r
c:
	C = 0
	goto i
a:
	if e == 0 {
		goto c
	}
	Y = i(*B(p.Add(d, base.MemoryEA(m, v(u(b)), 0, 1))))
	if Y == 0 {
		A = b
		t = c
		goto e
	}
	if u(c) < 4 {
		A = b
		t = c
		goto e
	}
	s = b
	y = c
o:
	Z = *I(p.Add(d, base.MemoryEA(m, v(u(s)), 0, 4)))
	O = Z ^ 0
	P = -2139062144
	if (16843008-O|O)&P != P {
		f = s
		g = y
		goto b
	}
	Q = s + 4
	z = y + -4
	if 3 < u(z) {
		s = Q
		y = z
		goto o
	}
	A = Q
	t = z
e:
	if t == 0 {
		goto c
	}
	f = A
	g = t
	goto b
d:
	e = base.B2i32(h != D)
	b = a
	c = h
	goto a
f:
	j = l2 + 255
	E = 0
	F = base.B2i32(j != E)
	k = a + 1
	if k&3 == E {
		e = F
		b = k
		c = j
		goto a
	}
	if j == 0 {
		e = F
		b = k
		c = j
		goto a
	}
	V = i(*B(p.Add(d, base.MemoryEA(m, v(u(k)), 0, 1))))
	if V == 0 {
		f = k
		g = j
		goto b
	}
	l = l2 + 254
	G = 0
	H = base.B2i32(l != G)
	n = a + 2
	if n&3 == G {
		e = H
		b = n
		c = l
		goto a
	}
	if l == 0 {
		e = H
		b = n
		c = l
		goto a
	}
	W = i(*B(p.Add(d, base.MemoryEA(m, v(u(n)), 0, 1))))
	if W == 0 {
		f = n
		g = l
		goto b
	}
	o = l2 + 253
	J = 0
	K = base.B2i32(o != J)
	L = 3
	q = a + L
	if q&L == J {
		e = K
		b = q
		c = o
		goto a
	}
	if o == 0 {
		e = K
		b = q
		c = o
		goto a
	}
	X = i(*B(p.Add(d, base.MemoryEA(m, v(u(q)), 0, 1))))
	if X == 0 {
		f = q
		g = o
		goto b
	}
	N = l2 + 252
	e = base.B2i32(N != 0)
	b = a + 4
	c = N
	goto a
h:
	S = R + -1
	if S != 0 {
		w = w + 1
		R = S
		goto g
	}
	goto c
j:
	x = C - a
	goto k
l:
	r = x
	goto m
}
func Fn9551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	c = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*I(p.Add(a, v(u(b))+64)) = l0
	return
}
func Fn9686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	if l0 == 1 {
		goto a
	}
	d = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if e&1 == d {
		goto a
	}
	f = *I(p.Add(a, k[13]))
	if u(f) < 2 {
		goto b
	}
a:
	g = *I(p.Add(a, v(u(b))+12))
	Fn16066(m, l0, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	m.G0 = b + 16
	return
c:
	return
}
func Fn9901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f j
	var g, h, d, c, k, e i
	if l0 == l1 {
	} else {
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(h)
		d = 20
		c = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = k
			e = c + 4
			if e != 56 {
				c = e
				continue
			}
			break
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l0 + d
	}
	return l0
}
func Fn9923(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, g, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	f = i(*B(p.Add(a, v(u(l0))+40)))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		g = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, g)
		a = m.M
	}
	c = 0
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = e
	return l0 + 24
}
func Fn9993(m *base.Module, l0 int32) {
	a := m.M
	var f, b, d, c, g, e, h i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	if c != 0 {
		e = 62 - base.I32_clz(c)<<1
	} else {
		e = 0
	}
	Fn9994(m, d, d+c<<2, b+12, e, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn10063(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, c, h i
	d = m.G0
	Fn10054(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = d
		Fn8954(m)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if g != 1 {
		} else {
			c = 0
			*I(p.Add(a, v(u(l0))+36)) = c
			*B(p.Add(a, v(u(l0))+40)) = b(c)
			h = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, h)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		return l0
	}
}
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, d, k, l, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = b + l2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(c) <= u(f) {
		d = b
		goto a
	}
	g = Fn28752(m, l0, c+l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		e = 1
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+4))
	d = j
a:
	if l2 == 0 {
		goto d
	}
	k = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, k+d, l1, l2)
d:
	l = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l + l2
	e = 0
c:
	return e
b:
	return 0
}
func Fn10648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, l, n, o, e i
	var q d
	_ = h
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn52025(m, l1, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn10630(m, l0, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	n = m.T0[l].(func(*base.Module, i, d) i)(m, l0, q)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = b + 16
	if c != 0 {
		goto b
	}
	e = n
c:
	return e
a:
	return 0
b:
	e = c&1 ^ 3
	goto c
}
func Fn10681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, e, a, f, g, h, j i
	d = 0
	e = m.G0
	a = e - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = d
	*I(p.Add(c, v(u(a))+16)) = 9
	*B(p.Add(c, v(u(a))+20)) = b(d)
	*J(p.Add(c, v(u(a))+8)) = 1
	*I(p.Add(c, v(u(a))+24)) = a + 28
	f = Fn28816(m, l1, a+8)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn10675(m, l0, f)
	c = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 64
		return h
	}
a:
	return 0
}
func Fn10686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, e, a, f, g, h, j i
	d = 0
	e = m.G0
	a = e - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = d
	*I(p.Add(c, v(u(a))+16)) = 9
	*B(p.Add(c, v(u(a))+20)) = b(d)
	*J(p.Add(c, v(u(a))+8)) = 1
	*I(p.Add(c, v(u(a))+24)) = a + 28
	f = Fn10683(m, l0, a+8)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn27281(m, f, l1, l2)
	c = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 64
		return h
	}
a:
	return 0
}
func Fn10687(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, a, f, g, h, j i
	d = 0
	e = m.G0
	a = e - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = d
	*I(p.Add(c, v(u(a))+16)) = 9
	*B(p.Add(c, v(u(a))+20)) = b(d)
	*J(p.Add(c, v(u(a))+8)) = 1
	*I(p.Add(c, v(u(a))+24)) = a + 28
	f = Fn10683(m, l0, a+8)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn27287(m, f, l1)
	c = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 64
		return h
	}
a:
	return 0
}
func Fn10723(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, g, h, j, c, k, l, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if g != 1 {
		c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		k = i(*B(p.Add(a, u(b))))
		l = i(*B(p.Add(a, v(u(b))+1)))
		d = c&255<<16 | k | l<<8
		if c < 0 {
			e = d | -16777216
		} else {
			e = d
		}
		f = e
	} else {
		h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		f = h | j<<16
	}
	return base.F64_convert_i32_s(f)
}
func Fn10724(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, g, h, j, c, k, l, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if g != 1 {
		c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		k = i(*B(p.Add(a, u(b))))
		l = i(*B(p.Add(a, v(u(b))+1)))
		d = c&255<<16 | k | l<<8
		if c < 0 {
			e = d | -16777216
		} else {
			e = d
		}
		f = e
	} else {
		h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		f = h | j<<16
	}
	return base.I64_extend_i32_s(f)
}
func Fn10808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, r, e, c, s, f, t, w, d, g, k, l i
	var n, o j
	q = l3
	r = l4
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = n
	e = 0
	*H(p.Add(a, v(u(l0))+16)) = h(e)
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l5
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = e
	base.MemoryFill(m, l0+56, i(0), i(40))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	s = 1
	*B(p.Add(a, v(u(l0))+136)) = b(s)
	*J(p.Add(a, v(u(l0))+128)) = 0
	o = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = o
	*J(p.Add(a, v(u(l0))+112)) = o
	*H(p.Add(a, v(u(l0))+108)) = h(c)
	*B(p.Add(a, v(u(l0))+107)) = b(r)
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	*I(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, v(u(l0))+96)) = 19
	if l2 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	f = 0
	*H(p.Add(a, v(u(l0))+104)) = h(f)
	*I(p.Add(a, v(u(l0))+48)) = f
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(t)
	*I(p.Add(a, u(l0))) = 9768132
	w = *I(p.Add(a, v(u(l0))+100))
	d = i(*B(p.Add(a, v(u(l0))+107)))
	if d&4 != 0 {
		g = 9344
	} else {
		g = 1152
	}
	if d&8 != 0 {
		k = 128
	} else {
		k = g
	}
	if d != 0 {
		l = k
	} else {
		l = 128
	}
	*I(p.Add(a, v(u(l0))+100)) = w | l | 96
	return l0
}
func Fn10812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, h, c, e, k, l, n i
	f = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6328, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(d))+1764))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i, i, j))(m, e, l1, base.I64_extend_i32_u(c))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return base.B2i32(c == 0)
b:
	return 0
}
func Fn10934(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var f, c, b, d, e, g, h, k, l, n, o, q i
	f = m.G0
	c = 64
	b = f - c
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if l2 != 0 {
		goto b
	}
	e = -10
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	k = m.T0[h].(func(*base.Module, i, i, i, i, j) i)(m, d, b, c, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+144))
	o = Fn10933(m, l0, b, k, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 64
	return o
b:
	e = 10
	goto c
a:
	return 0
}
func Fn11131(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, d, g, e, h i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 144, 4)))
	a = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 28, 4)))
	c = a + -14
	if 5 < u(c) {
		goto a
	}
	if i(base.Ui32(i(57))>>(uint(c&255)%32))&1 != 0 {
		goto b
	}
a:
	if a < 17 {
		goto c
	}
	d = a + -226
d:
	e = d
e:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(e<<2+i(k[14]))), 0, 4)))
	return h
b:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(c<<2)), 9781176, 4)))
	e = g
	goto e
c:
	d = a
	goto d
}
func Fn11163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != e {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f != g {
		b = c
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if h != j {
		b = c
		goto a
	}
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 168, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 168, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = base.B2i32(n == s)
a:
	return b
b:
	return 0
}
func Fn11566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, k, d, l, n, o, q, f, e i
	var r, g j
	c = 1
	h = Fn12006(m, l0, l1, 0, c, c, 12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		e = c
		goto b
	}
	d = 1
	l = Fn12006(m, l0, l1, d, 2, d, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = d
		goto b
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(o)
	q = *I(p.Add(a, v(u(l0))+44))
	r = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 88, 4))))
	g = r * 3
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		goto c
	}
	f = base.I32_wrap_i64(g)
d:
	*I(p.Add(a, v(u(l0))+80)) = f
	e = 0
b:
	return e
a:
	return 0
c:
	f = -1
	goto d
}
func Fn11568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, k, d, l, n, o, q, f, e i
	var r, g j
	c = 1
	h = Fn12006(m, l0, l1, 0, c, c, 12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		e = c
		goto b
	}
	d = 1
	l = Fn12006(m, l0, l1, d, 2, d, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = d
		goto b
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(o)
	q = *I(p.Add(a, v(u(l0))+44))
	r = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 88, 4))))
	g = r * 7
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		goto c
	}
	f = base.I32_wrap_i64(g)
d:
	*I(p.Add(a, v(u(l0))+80)) = f
	e = 0
b:
	return e
a:
	return 0
c:
	f = -1
	goto d
}
func Fn11703(m *base.Module, l0 int32) float64 {
	a := m.M
	var h, c, j, e, k, l, f, n, o i
	var g d
	h = m.G0
	c = h - 48
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	f = m.T0[l].(func(*base.Module, i, i, i) i)(m, e, c+8, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return d(0)
	}
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	m.G0 = c + 48
	if f != 0 {
		g = d(0)
	} else {
		g = base.F64_convert_i32_u(o)
	}
	return g
}
func Fn12026(m *base.Module, l0 int32) {
	a := m.M
	var q, e, r, c, h, s, t, f, d, j, g, w, l, x, n, o i
	var y, z, A i
	_ = y
	q = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1435, 1))))
	if r&4 == 0 {
		goto b
	}
	c = 1365
	h = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1756, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	f = h
	d = -40
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 4)))
	if c < g {
		goto a
	}
	if j+g <= c {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	l = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+(c-g)<<(uint(l)%32)+f<<(uint(l)%32))), 0, 4)))
	o = x
d:
	y = Fn24115(m, e, c, h, 1, o, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
b:
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(A)
	return
f:
	o = 433701
	goto d
a:
	n = d + 4
	if n != 0 {
		f = j + f
		d = n
		goto c
	}
	goto f
e:
	return
}
func Fn12161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, g, h, e, j, k, l, n, f, o, q, r, c i
	d = 0
	b = 1
	g = Fn12006(m, l0, l1, d, -1, b, 5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = b
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if e == 0 {
		f = d
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+116))
	k = Fn12008(m, l1, e, j, 15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = b
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+128))
	f = n
c:
	o = *I(p.Add(a, v(u(l0))+116))
	q = Fn12049(m, f, o, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	return c
a:
	return 0
}
func Fn12164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, g, h, e, j, k, l, n, f, o, q, r, c i
	d = 0
	b = 1
	g = Fn12006(m, l0, l1, d, b, b, 5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = b
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if e == 0 {
		f = d
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+116))
	k = Fn12008(m, l1, e, j, 15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = b
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+128))
	f = n
c:
	o = *I(p.Add(a, v(u(l0))+116))
	q = Fn12049(m, f, o, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	return c
a:
	return 0
}
func Fn12168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if d != 243 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	if f == 243 {
		return 0
	}
a:
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 688, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		return 1
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	n = *I(p.Add(a, v(u(l0))+116))
	o = Fn12049(m, l, n, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return o
	}
b:
	return 0
}
func Fn12247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, l, A, d, C, f, D, b, g, n, o, E, h, q, r, s i
	var j, e, t, c, F, w, G, x, H, k, y i
	_ = C
	z = m.G0
	l = z - 16
	m.G0 = l
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	C = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = l1
d:
	D = *I(p.Add(a, v(u(l1))+4))
	if d < 0 {
		goto e
	}
	b = d
f:
	if 4 <= u(b) {
		goto g
	}
	e = f
	t = b
	c = b
h:
	switch t {
	default:
		k = c
	case 1:
		x = c
		goto a
	case 2:
		w = c
		goto b
	case 3:
		goto i
	}
j:
	y = (i(u(k)>>13) ^ k) * 1540483477
	m.G0 = l + 16
	return i(u(y)>>15) ^ y
c:
	f = A
	goto d
e:
	b = D
	goto f
g:
	g = f
	n = b
	o = b
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = 1540483477
	q = E * h
	r = (i(u(q)>>24)^q)*h ^ o*h
	s = g + 4
	j = n + -4
	if 3 < u(j) {
		g = s
		n = j
		o = r
		goto k
	}
	e = s
	t = j
	c = r
	goto h
a:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	k = (x ^ H) * 1540483477
	goto j
b:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	x = G<<8 ^ w
	goto a
i:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	w = F<<16 ^ c
	goto b
}
func Fn12273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, d, j, k, e, l, f, n, o, q, r, c i
	g = Fn12002(m, l0, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = 1
		goto b
	}
	d = 1
	j = Fn12267(m, l0, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = e
	l = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))) = b(base.B2i32(q == 9))
	c = e
b:
	return c
a:
	return 0
}
func Fn12290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, k, l, b, n, o, q i
	var c j
	_, _, _ = d, f, h
	d = Fn28764(m, l2, 1015363, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8)))
	f = Fn28764(m, l2, base.I32_wrap_i64(c), base.I32_wrap_i64(j(v(c)>>32)))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn28764(m, l2, 1020459, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+116))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 220, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn12584(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, b, g, h, k, l, c, n, o, q i
	var r, d, e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	r = m.T0[h].(func(*base.Module, i) j)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	d = m.T0[o].(func(*base.Module, i) j)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if r&-2305843009213693953 == 0 {
		goto b
	}
	e = d
c:
	return e
a:
	return 0
b:
	e = d | j(-9223372036854775807-1)
	goto c
}
func Fn12701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, e, j, k, f, l, n, o, c i
	d = 1
	g = Fn12006(m, l0, l1, 0, d, d, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = d
		goto b
	}
	e = 1
	j = Fn12006(m, l0, l1, e, 3, e, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = e
		goto b
	}
	f = 1
	l = Fn12006(m, l0, l1, 3, 4, f, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = f
		goto b
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(o)
	*I(p.Add(a, v(u(l0))+80)) = 21
	c = 0
b:
	return c
a:
	return 0
}
func Fn13047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, w, f, x, y, z, A, k, C, l, b, D, E, F, G, n i
	var J, o, q, K, L, r, s, d, g, N, O, c, P, Q, R, e i
	var h, S, T, t i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if j != w {
		t = l0
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 2))))
	k = 0
	C = m.G0
	l = 32
	b = C - l
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 524, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 120, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f + l
	Fn13918(m, b+12, b+28)
	a = m.M
	n = *I(p.Add(a, v(u(b))+16))
	J = *I(p.Add(a, v(u(b))+28))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	if n == o {
		h = k
		goto a
	}
	q = *I(p.Add(a, v(u(b))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	r = K + L<<2
	s = *I(p.Add(a, v(u(b))+24))
	d = n
	g = A - G
c:
	if g != 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(d)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+d&255<<2)), 0, 4)))
	h = O
a:
	m.G0 = b + 32
	S = Fn25174(m, f, y, h, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	t = S
b:
	return t
f:
	h = k
	goto a
d:
	c = d + 1
g:
	if s != c {
		goto h
	}
	e = s
i:
	*I(p.Add(a, v(u(b))+16)) = e
	if e != o {
		d = e
		g = g + -1
		goto c
	}
	goto f
j:
	e = c + 0
	goto i
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(c)>>6)&67108860)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+c&255<<2)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 109, 1))))
	if R != 0 {
		c = c + 1
		goto g
	}
	goto j
e:
	return 0
}
func Fn13081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, k, l, n, o i
	var q j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	c = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	*I(p.Add(a, v(u(l0))+80)) = h
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(k)
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(l)
	n = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(l0))+44)) = n
	q = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(l0))+48)) = q
	o = i(*B(p.Add(a, v(u(c))+98)))
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	return 0
}
func Fn13094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, c, j, k, l, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6340, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+d<<2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	return l
}
func Fn13114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, h, d, b, j, k, e, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		d = c
		goto a
	}
	f = Fn9899(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+4))
	d = h
a:
	b = d + -1
	*I(p.Add(a, v(u(l0))+4)) = b
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<(uint(e)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+b&255<<(uint(e)%32))), 0, 4))) = n
c:
	return
b:
	return
}
func Fn13150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, h, k i
	var l, e, n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 220, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	if b != d {
		goto a
	}
	l = *J(p.Add(a, v(u(c))+48))
	e = l
b:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = n | e
c:
	return 0
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 468, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 468, 4)))
	if h <= k {
		goto c
	}
	e = 4611686018427387904
	goto b
}
func Fn13198(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(e) < 256 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if f != 1 {
		goto b
	}
	c = 0
	*I(p.Add(a, v(u(l0))+36)) = c
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	g = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, g)
	a = m.M
	*I(p.Add(a, v(u(l0))+24)) = c
a:
	*I(p.Add(a, v(u(l0))+28)) = 0
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = d
	*I(p.Add(a, v(u(l0))+120)) = d
	*I(p.Add(a, v(u(l0))+240)) = 243
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	return
}
func Fn13355(m *base.Module, l0 int32) int32 {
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
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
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
func Fn13378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n, o, q, r, s, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 21 {
		b = c
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4)))
	if j != k {
		b = c
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, v(u(l0))+140))
	n = *I(p.Add(a, v(u(l1))+140))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, d, l, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = base.B2i32(r == 0)
b:
	return b
a:
	return 0
}
func Fn13449(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d, e, g, f, h i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 98, 1))))
	c = a + -14
	d = c & 255
	if 5 < u(d) {
		goto a
	}
	if i(base.Ui32(i(57))>>(uint(d)%32))&1 != 0 {
		goto b
	}
a:
	if u(a) < 17 {
		goto c
	}
	e = a + -226
d:
	f = e
e:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(f<<2+i(k[14]))), 0, 4)))
	return h
b:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(c&255<<2)), 9950832, 4)))
	f = g
	goto e
c:
	e = a
	goto d
}
func Fn13836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn13872(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn13877(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9950864
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	if d != 1 {
		goto a
	}
	e = i(*B(p.Add(a, v(u(b))+4)))
	if e&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, u(b)))
	if c == 0 {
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
	Fn9018(m, l0, 16)
	a = m.M
	return
b:
	return
}
func Fn13924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn13965(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn13931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, d, e, f, h, j, k, c, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != g {
		c = b
		goto a
	}
	d = b << 1
	e = 20
	if u(e) < u(d) {
		goto b
	}
	f = e
c:
	h = Fn13930(m, l0, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(l0))+8))
	c = k
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	n = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+c<<2)), 0, 4))) = l
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn13953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn13964(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn13954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn13965(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn13955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn13964(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn13967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn13969(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn14502(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g j
	var h, k, c, l, n, o, q, r, s i
	d = Fn7923(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(k)
	c = *I(p.Add(a, v(u(l0))+68))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = Fn7923(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 1
		*B(p.Add(a, v(u(l0))+32)) = b(s)
		f = *J(p.Add(a, v(u(l0))+40))
		*J(p.Add(a, v(u(l0))+40)) = e - d + f
		g = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = g + 1
		return o
	}
a:
	return 0
}
func Fn14514(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g j
	var h, k, c, l, n, o, q, r, s i
	d = Fn7923(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(k)
	c = *I(p.Add(a, v(u(l0))+68))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = Fn7923(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 1
		*B(p.Add(a, v(u(l0))+32)) = b(s)
		f = *J(p.Add(a, v(u(l0))+40))
		*J(p.Add(a, v(u(l0))+40)) = e - d + f
		g = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = g + 1
		return o
	}
a:
	return 0
}
func Fn14684(m *base.Module, l0 int32) {
	a := m.M
	var s, d, c, t, w, l, e, f, n, o, q, x, g, r i
	var k j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if s != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+40)) = -1
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8))) = k
	d = 0
	*I(p.Add(a, v(u(l0))+308)) = d
	*J(p.Add(a, v(u(l0))+296)) = k
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+304)), 0, 2))) = h(d)
	c = l0 + 320
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn22824(m, l0+340, w)
	a = m.M
	*I(p.Add(a, v(u(c))+20)) = l0 + 344
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = k
	Fn22823(m, l0+352)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(d)
	*H(p.Add(a, v(u(c))+16)) = h(d)
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 1))) = b(l)
	e = l0 + 220
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == l {
	} else {
		n = f + 8
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = n
		o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		q = 0
		*I(p.Add(a, u(f))) = q
		x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = x - n
		if o == q {
		} else {
			g = o
			for {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				Fn9058(m, g)
				a = m.M
				if r != 0 {
					g = r
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn14793(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n i
	_, _ = e, k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4)))
	if d == 64 {
		goto a
	}
	e = Fn13846(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+8))
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	k = Fn14789(m, g, j, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 1))) = b(n)
	return
b:
	return
}
func Fn15039(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, c, j, f, k, l, n, e, o, q, r, s, t, w, x i
	var y, z, g, A, C, D i
	_, _, _, _, _ = l, o, y, C, D
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = d + 396
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j&15 != 0 {
		goto c
	}
	f = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if k == f {
		goto d
	}
c:
	l = Fn9547(m, c, 0)
	a = m.M
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 468, 4)))
	e = 1
	*I(p.Add(a, v(u(d))+468)) = n + e
	o = Fn9550(m, c)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+h<<(uint(e)%32))), 0, 2))))
	s = i(*H(p.Add(a, v(u(d))+508)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))))
	if t != e {
		goto e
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
	return base.B2i32(r&s != 0)
a:
	C = Fn9517(m, d+420)
	a = m.M
	goto b
e:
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
func Fn15119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, e, z, f, A, o, B, g, C, q, D, c, E, d i
	var r, s, t, h, w, x, y, j, k i
	_, _ = A, C
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		goto d
	}
	n = l0 + 4
	j = n
	k = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = j
	return k
d:
	b = l
b:
	e = b + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	A = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	o = l2
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	C = base.B2i32(g < 0)
	if g < 0 {
		goto g
	}
	q = e
h:
	D = *I(p.Add(a, v(u(e))+4))
	if g < 0 {
		goto i
	}
	c = g
j:
	E = *I(p.Add(a, v(u(l2))+4))
	if f < 0 {
		goto k
	}
	d = f
l:
	if u(c) < u(d) {
		goto m
	}
	r = d
n:
	s = Fn9463(m, o, q, r)
	a = m.M
	if s != 0 {
		h = s
		goto c
	}
	if d == c {
		h = 0
		goto c
	}
	if u(d) < u(c) {
		goto o
	}
	t = 1
p:
	h = t
c:
	w = 0
	if -1 < base.I32_extend8_s(base.B2i32(w < h)-base.B2i32(h < w)) {
		goto q
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x != 0 {
		b = x
		goto b
	}
	j = b
	k = b
	goto a
r:
	j = b
	k = b + 4
	goto a
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if y != 0 {
		b = y
		goto b
	}
	goto r
e:
	o = z
	goto f
g:
	q = B
	goto h
i:
	c = D
	goto j
k:
	d = E
	goto l
m:
	r = c
	goto n
o:
	t = -1
	goto p
}
func Fn15196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, c, h i
	var k j
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+32))
		f = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = k
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = g
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))) = b(c)
	*B(p.Add(a, u(l1))) = b(c)
	Fn12986(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	return
}
func Fn15229(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, d, f, g i
	e = m.G0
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
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return l0
c:
	m.ExcPending = 0
	m.G0 = e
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
	return 0
}
func Fn15258(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, q, r, s, g, c, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -36
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+24))
				k = *I(p.Add(a, v(u(b))+32))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+23)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(b))+12))
				o = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			q = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < q {
			} else {
				r = *I(p.Add(a, u(b)))
				s = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, r, s&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, t-c)
		a = m.M
	}
	return l0
}
func Fn15294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, c, b, y, d, k, z, l, A, n, e, f, g, o, q i
	var r, s, t, h, w i
	j = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if c < j {
		goto b
	}
	b = c
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if d < 0 {
		goto d
	}
	k = d
e:
	if b != k {
		w = j
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+36))
	if c < 0 {
		goto g
	}
	l = l0 + 36
h:
	A = *I(p.Add(a, u(l1)))
	if d < 0 {
		goto i
	}
	n = l1
j:
	e = 0
	if b == e {
		h = e
		goto a
	}
	f = l
	g = n
	o = b
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto l
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto k
	}
	h = e
a:
	w = base.B2i32(h == 0)
f:
	return w
b:
	b = x
	goto c
d:
	k = y
	goto e
g:
	l = z
	goto h
i:
	n = A
	goto j
l:
	h = q - r
	goto a
}
func Fn15362(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, q, r, s, g, c, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -40
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+24))
				k = *I(p.Add(a, v(u(b))+32))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+23)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(b))+12))
				o = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			q = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < q {
			} else {
				r = *I(p.Add(a, u(b)))
				s = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, r, s&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, t-c)
		a = m.M
	}
	return l0
}
func Fn15837(m *base.Module) {
	a := m.M
	var h, b, d, c, e, f, g, j, l i
	h = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17821864, 4)))
	if b == h {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		if d == 0 {
		} else {
			c = d
			for {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn15787(m, c+8)
				a = m.M
				Fn9058(m, c)
				a = m.M
				if e != 0 {
					c = e
					continue
				}
				break
				break
			}
		}
		f = *I(p.Add(a, u(b)))
		g = 0
		*I(p.Add(a, u(b))) = g
		if f == g {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		j = 0
		l = *I(p.Add(a, k[17]))
		Fn9058(m, l)
		a = m.M
		*I(p.Add(a, k[17])) = j
	}
	return
}
func Fn15855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	var h j
	_ = f
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn15397(m, l0, 10)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		f = Fn15913(m, l0)
		a = m.M
		g = m.ExcPending
		if g != 0 {
		} else {
			{
				m.ExcTag = u(e)
				m.ExcVals[0] = v(h)
				m.ExcPending = 1
			}
		}
		return 0
	}
	return l0
}
func Fn15932(m *base.Module, l0 int32) {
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
				Fn9058(m, c)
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
func Fn15993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, C, U, j, D, E, k, V, l, F, G, n, W, o, H i
	var J, K, q, X, L, f, d, e, Y, r, x, Z, N, O, P, y i
	var z, s, g, h, t, Q, aa, R, w, S, T, A, ab i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
		return 17903322
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = 0
	if c&3 == C {
		goto d
	}
	if b == 0 {
		goto d
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if U != 0 {
		goto f
	}
	g = c
	h = b
b:
	t = g
	Q = h
g:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aa != 0 {
		goto h
	}
	w = t
i:
	S = w - c
	if w != 0 {
		goto j
	}
	T = b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = T
	if w != 0 {
		goto l
	}
	A = b
m:
	*I(p.Add(a, u(l0))) = c + A
	ab = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ab - A
	return c
c:
	w = 0
	goto i
a:
	if f == 0 {
		goto c
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if Y == 0 {
		z = d
		s = e
		goto e
	}
	if u(e) < 4 {
		z = d
		s = e
		goto e
	}
	r = d
	x = e
n:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	N = Z ^ 0
	O = -2139062144
	if (16843008-N|N)&O != O {
		g = r
		h = x
		goto b
	}
	P = r + 4
	y = x + -4
	if 3 < u(y) {
		r = P
		x = y
		goto n
	}
	z = P
	s = y
e:
	if s == 0 {
		goto c
	}
	g = z
	h = s
	goto b
d:
	f = base.B2i32(b != C)
	d = c
	e = b
	goto a
f:
	j = b + -1
	D = 0
	E = base.B2i32(j != D)
	k = c + 1
	if k&3 == D {
		f = E
		d = k
		e = j
		goto a
	}
	if j == 0 {
		f = E
		d = k
		e = j
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if V == 0 {
		g = k
		h = j
		goto b
	}
	l = b + -2
	F = 0
	G = base.B2i32(l != F)
	n = c + 2
	if n&3 == F {
		f = G
		d = n
		e = l
		goto a
	}
	if l == 0 {
		f = G
		d = n
		e = l
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if W == 0 {
		g = n
		h = l
		goto b
	}
	o = b + -3
	H = 0
	J = base.B2i32(o != H)
	K = 3
	q = c + K
	if q&K == H {
		f = J
		d = q
		e = o
		goto a
	}
	if o == 0 {
		f = J
		d = q
		e = o
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if X == 0 {
		g = q
		h = o
		goto b
	}
	L = b + -4
	f = base.B2i32(L != 0)
	d = c + 4
	e = L
	goto a
h:
	R = Q + -1
	if R != 0 {
		t = t + 1
		Q = R
		goto g
	}
	goto c
j:
	T = S
	goto k
l:
	A = S + 1
	goto m
}
func Fn16011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d i
	var k j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn16021(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = 0
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn16013(m, l0, h)
		a = m.M
		d = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = c
		if d == c {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn16045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var y u
	a := m.M
	var z, A, B, n, C, o, D, E, F, G, H, K, L, q, r, c i
	var d, e, g, h, b, N, s, k, t, l, O, P i
	var f, w, x j
	_, _ = z, P
	z = Fn9563(m, l0, 0)
	a = m.M
	A = Fn16032(m, l0, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	if A != 0 {
		h = 1
		goto c
	}
	n = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l2 == n {
		goto h
	}
	o = 8
i:
	D = Fn16027(m, C+o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if D != 0 {
		h = n
		goto c
	}
	F = 0
	f = *J(p.Add(a, base.MemoryEA(m, 0, 17708072, 8)))
	switch l2 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	h = F
c:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = 0
	k = b & 2147483647
	if k == 1 {
		goto l
	}
	t = b + -1
m:
	if k == 2147483647 {
		goto n
	}
	l = t
o:
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(l)))
	if b != O {
		goto c
	}
	if l != 0 {
		goto f
	}
	if N != 0 {
		goto p
	}
	if -1 < b {
		goto f
	}
p:
	P = Fn9368(m, l0, k)
	a = m.M
f:
	return h
e:
	return 0
h:
	o = 944
	goto i
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = 0
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = d
	g = c
	goto d
g:
	c = 52
	d = r
	e = 48
	goto b
k:
	if base.I32_wrap_i64(f)&1 == 0 {
		goto q
	}
	g = 60
	goto d
j:
	if base.I32_wrap_i64(f)&1 != 0 {
		g = 48
		goto d
	}
	w = f + -2
	if 4 < v(w) {
		goto a
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 3:
		goto a
	case 2:
		goto r
	case 4:
		goto s
	}
	G = *I(p.Add(a, v(u(l0))+40))
	r = G
	goto g
s:
	H = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = H
	c = 56
	d = l0 + 36
	e = 52
	goto b
r:
	r = l0 + 36
	goto g
q:
	x = f + -2
	if 4 < v(x) {
		goto a
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 3:
		goto a
	case 2:
		goto t
	case 4:
		goto u
	}
	K = *I(p.Add(a, v(u(l0))+40))
	q = K
v:
	c = 64
	d = q
	e = 60
	goto b
u:
	L = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = L
	c = 68
	d = l0 + 36
	e = 64
	goto b
t:
	q = l0 + 36
	goto v
l:
	t = s
	goto m
n:
	l = s
	goto o
}
func Fn16046(m *base.Module, l0 int32, l1 int32) int32 {
	var j u
	a := m.M
	var k, l, n, c, o, f, q, r, b, s, g, d, h, e, t, w i
	_, _ = k, w
	k = Fn9563(m, l0, 0)
	a = m.M
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = 0
	}
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l1 == 1 {
		goto e
	}
	f = 8
f:
	q = Fn16026(m, o+f, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
h:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+4))
	g = 0
	d = b & 2147483647
	if d == 1 {
		goto i
	}
	h = b + -1
j:
	if d == 2147483647 {
		goto k
	}
	e = h
l:
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(e)))
	if b != t {
		goto h
	}
	if e != 0 {
		goto b
	}
	if s != 0 {
		goto m
	}
	if -1 < b {
		goto b
	}
m:
	w = Fn9368(m, l0, d)
	a = m.M
b:
	return q
d:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17708032, 4)))
	c = n
	goto a
c:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17708036, 4)))
	c = l
	goto a
e:
	f = 944
	goto f
g:
	return 0
i:
	h = g
	goto j
k:
	e = g
	goto l
}
func Fn16111(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, g, c, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -24
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+12))
				k = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, u(b)))
				o = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, q-c)
		a = m.M
	}
	return l0
}
func Fn16199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	var h, k j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+12)) = c
		*B(p.Add(a, v(u(l0))+16)) = b(c)
		f = *I(p.Add(a, u(l0)))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, u(l0))) = 0
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = h
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	*B(p.Add(a, v(u(l0))+16)) = b(g)
	k = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = k
	d = 0
	*I(p.Add(a, v(u(l1))+12)) = d
	*B(p.Add(a, v(u(l1))+16)) = b(d)
	*J(p.Add(a, u(l1))) = 0
	return
}
func Fn16248(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, g, c, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -24
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+12))
				k = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, u(b)))
				o = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, q-c)
		a = m.M
	}
	return l0
}
func Fn16298(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, g, b, l, t, c, w, x, h, d, n, o, q, e, r, y i
	var j, z, A, B i
	var C f
	_, _ = z, A
	s = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17823764, 4)))
	if g == s {
	} else {
		b = g + 52
		l = 0
		t = m.G0
		c = t - 32
		m.G0 = c
		w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		if w == l {
			h = l
		} else {
			Fn16280(m, b)
			a = m.M
			x = *I(p.Add(a, v(u(b))+12))
			h = x
		}
		d = *I(p.Add(a, v(u(b))+4))
		n = *I(p.Add(a, u(b)))
		*J(p.Add(a, u(b))) = 0
		o = *I(p.Add(a, v(u(b))+8))
		q = 0
		*I(p.Add(a, v(u(b))+8)) = q
		C = *F(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		*J(p.Add(a, v(u(b))+12)) = 4575657221408423936
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
		*I(p.Add(a, v(u(c))+12)) = n
		*I(p.Add(a, v(u(c))+16)) = d
		*I(p.Add(a, v(u(c))+20)) = o
		*F(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = C
		if h == q {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
			r = d + -1
			if d&r != 0 {
				if u(e) < u(d) {
					j = e
				} else {
					y = base.I32_rem_u_s(e, d)
					j = y
				}
			} else {
				j = e & r
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(n+j<<2)), 0, 4))) = c + 20
		}
		z = Fn16281(m, c+12)
		a = m.M
		A = Fn16281(m, b)
		a = m.M
		m.G0 = c + 32
		Fn9018(m, g, 72)
		a = m.M
		B = 0
		*I(p.Add(a, k[18])) = B
	}
	return 0
}
func Fn16379(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, g, c, f i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = b
	d = 18399584
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = b
	g = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+12)) = g
	if e == b {
	} else {
		c = e
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	return
}
func Fn16474(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, c, k, l, n, o, d, q, r, s, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1707, 1))))
	if e != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(b))+220))
	g = *I(p.Add(a, v(u(l0))+4))
	h = Fn25199(m, f, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
b:
	return 1
a:
	return 0
}
func Fn16994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, b, d, j, e, k, l, f, n, g, o i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if !(1 <= h) {
		return 0
	}
	c = 0
	b = c
	d = c
a:
	j = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 768, 4)))
	f = m.T0[l].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = d + 1
	o = *I(p.Add(a, v(u(l0))+212))
	if g < o {
		b = b + 4
		d = g
		goto a
	}
c:
	return f
b:
	return 0
}
func Fn17006(m *base.Module, l0 int32) {
	a := m.M
	var h, j, k, d, l, n, o, q, c, e, f, g, r, s, t, w i
	var x, y, z, A, C, D, E, F, G i
	_, _ = o, E
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 776, 4)))
	m.T0[j].(func(*base.Module, i))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 136, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+112))
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f == e {
		goto b
	}
	g = f + e
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	t = r | s
	*B(p.Add(a, u(g))) = b(t)
c:
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 780, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn17004(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
b:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if w != 1 {
		goto d
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(x)
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = A
d:
	goto c
}
func Fn17054(m *base.Module, l0 int32) {
	a := m.M
	var e j
	var d, f, g, h, k, c i
	_ = h
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+352)), 0, 8))) = e
	d = *I(p.Add(a, v(u(l0))+160))
	if d == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+160)) = 0
a:
	c = 0
	*B(p.Add(a, v(u(l0))+210)) = b(c)
	*B(p.Add(a, v(u(l0))+208)) = b(c)
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+84)) = c
	return
b:
	return
}
func Fn17571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, e, f, g, l, n, o, c, q, h i
	var r j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != k {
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
	l = Fn17570(m, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		h = d
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+c<<3)), 0, 8))) = r
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn17678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, g, l, c, n, h, d, o, q, e, f, r, s, t i
	var w j
	k = m.G0
	b = k - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = *I(p.Add(a, u(l1)))
	if l == 0 {
		e = g
		goto a
	}
	c = g
c:
	n = Fn17640(m, l2, c)
	a = m.M
	if n != 0 {
		e = c
		goto a
	}
	h = 48
	d = c + h
	o = *I(p.Add(a, v(u(l1))+16))
	q = *I(p.Add(a, u(l1)))
	if d != o+q*h {
		c = d
		goto c
	}
	e = d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	r = *I(p.Add(a, v(u(l1))+16))
	s = *I(p.Add(a, u(l1)))
	if f == r+s*48 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 47, 1))))
	if t&1 == 0 {
		goto b
	}
	w = *J(p.Add(a, v(u(f))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = w
b:
	m.G0 = b + 16
	return
}
func Fn17686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, g, n, d, o, h, e, q, r, f, j, s, t, k i
	l = m.G0
	c = l - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	n = *I(p.Add(a, u(l1)))
	if n == 0 {
		f = g
		goto a
	}
	d = g
c:
	o = Fn17640(m, l2, d)
	a = m.M
	if o != 0 {
		f = d
		goto a
	}
	h = 48
	e = d + h
	q = *I(p.Add(a, v(u(l1))+16))
	r = *I(p.Add(a, u(l1)))
	if e != q+r*h {
		d = e
		goto c
	}
	f = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = f
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = *I(p.Add(a, v(u(l1))+16))
	t = *I(p.Add(a, u(l1)))
	if j == s+t*48 {
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 46, 2))))
	if k&8 == 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(base.B2i32(k == 10))
b:
	m.G0 = c + 16
	return
}
func Fn17767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, h, d, k, l i
	var n j
	_ = k
	e = l1
	c = Fn9012(m, 24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10038136
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	d = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = d
	if d == 17640232 {
	} else {
		k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	}
	n = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(e)
	l = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = c
	return
}
func Fn17773(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if e&2 != 0 {
		goto a
	}
	b = Fn9012(m, 12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	*I(p.Add(a, u(b))) = 10038964
	*I(p.Add(a, v(u(l0))+36)) = b
	h = *I(p.Add(a, v(u(l0))+16))
	d = h + 1
	*I(p.Add(a, v(u(l0))+16)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = b
a:
	return
b:
	return
}
func Fn17813(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, k, d, l, j, e, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
	} else {
		h = g
		for {
			b = h + -52
			*I(p.Add(a, v(u(l0))+8)) = b
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
			if c == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = c
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
				Fn9018(m, c, k-c)
				a = m.M
			}
			d = *I(p.Add(a, v(u(b))+16))
			if d == 0 {
			} else {
				*I(p.Add(a, v(u(b))+20)) = d
				l = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, d, l-d)
				a = m.M
			}
			j = *I(p.Add(a, v(u(l0))+8))
			if f != j {
				h = j
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, e, n-e)
		a = m.M
	}
	return l0
}
func Fn18124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, c, k, l, n, d, o, q i
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 1))) = b(e)
	*J(p.Add(a, v(u(l1))+88)) = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f&8 != 0 {
		goto b
	}
	g = Fn17717(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn18086(m, l0, l1, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+24)) = 20
	c = Fn17657(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))))
	if n&4096 != 0 {
		goto c
	}
	d = l
d:
	*I(p.Add(a, v(u(l1))+20)) = d
	return 0
b:
	o = Fn18087(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return o
	}
a:
	return 0
c:
	d = c
	goto d
}
func Fn18541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, g, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	d = 31
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 2))) = h(d)
	e = *I(p.Add(a, base.MemoryEA(m, 88, 15060140, 4)))
	c = e << 10
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			j = 251
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		} else {
			g = 250
			*B(p.Add(a, v(u(l0))+98)) = b(g)
		}
	} else {
		f = 15
		*B(p.Add(a, v(u(l0))+98)) = b(f)
	}
	return 0
}
func Fn18732(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j, k, l, n i
	_ = k
	d = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 4))) = c
	*I(p.Add(a, v(u(b))+288)) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 548, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, b, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn18733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, h, d, a, e, f, g, j i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto a
	}
	h = i(*H(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 2))))
	d = h & 65535
	a = c
b:
	e = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 2))))
	if u(e) <= u(d) {
		goto c
	}
	f = *I(p.Add(b, u(a)))
	if f != 0 {
		a = f
		goto b
	}
a:
	Fn12960(m, 444554)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return a + 20
c:
	if u(d) <= u(e) {
		goto e
	}
	g = *I(p.Add(b, v(u(a))+4))
	if g != 0 {
		a = g
		goto b
	}
	goto a
d:
	return 0
}
func Fn19154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, g j
	var c, d, k, o, q, l, r, e i
	f = 0
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	k = 0
	*I(p.Add(a, v(u(c))+112)) = k
	*I(p.Add(a, v(u(c))+120)) = l2
	o = 8
	*B(p.Add(a, v(u(c))+98)) = b(o)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(q)
	n = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	g = n * 21
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		l = -1
	} else {
		l = base.I32_wrap_i64(g)
	}
	*I(p.Add(a, v(u(c))+80)) = l
	r = 8
	*B(p.Add(a, v(u(c))+98)) = b(r)
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 2))) = h(e)
	*B(p.Add(a, v(u(c))+104)) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*B(p.Add(a, v(u(c))+132)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = l1
	*I(p.Add(a, u(c))) = 9752504
	return c
}
func Fn19189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_, _, _ = b, f, k
	b = Fn28764(m, l2, 1476922, 16)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	Fn25513(m, d, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn28764(m, l2, 1553874, 4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto b
	}
	Fn19183(m, l0, l1, l2, l3)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
b:
	k = Fn28764(m, l2, 1017719, 50)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
}
func Fn19373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var e, a, f, c, g, h, k i
	var d j
	_ = h
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, f, 9685386)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = d
	h = Fn12356(m, c, a, l2, l3, l4, l5)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn20451(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, g, c, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -24
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+12))
				k = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, u(b)))
				o = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, q-c)
		a = m.M
	}
	return l0
}
func Fn20468(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, k, l, y, g, n, h, o, c, z, e, A, q, B i
	var r, C, s, D, d, E, F, t i
	var f j
	_ = A
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = f
	*J(p.Add(a, v(u(b))+8)) = f
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14775900, 4)))
	if l == 14775904 {
		d = w
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if g != 0 {
		goto b
	}
	n = 84561
c:
	if g != 0 {
		goto d
	}
	h = 7
e:
	o = 0
	c = l
f:
	if c == 0 {
		d = o
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	A = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	q = e
h:
	if h != q {
		goto i
	}
	B = *I(p.Add(a, v(u(c))+8))
	if e < 0 {
		goto j
	}
	r = c + 8
k:
	C = Fn9463(m, r, n, h)
	a = m.M
	if C == 0 {
		goto l
	}
i:
	s = *I(p.Add(a, v(u(c))+4))
	if s != 14775904 {
		c = s
		goto f
	}
	d = o
a:
	if d != 0 {
		t = d
		goto m
	}
	*J(p.Add(a, u(b))) = f
	*J(p.Add(a, v(u(b))+16)) = f
	E = Fn20466(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto n
	}
	t = E
m:
	m.G0 = b + 32
	return t
b:
	n = y
	goto c
d:
	h = g
	goto e
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = D
	goto a
g:
	q = z
	goto h
j:
	r = B
	goto k
n:
	return 0
}
func Fn20608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn20607(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn20658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, d, e, h, f, j, k, l, n i
	c = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l3
	g = 1
	*B(p.Add(a, v(u(l0))+3)) = b(g)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 4)))
	f = base.B2i32(h&l4 == 0)
	*B(p.Add(a, v(u(l0))+2)) = b(f)
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 10214465, 1))))
	k = Fn20659(m, e, l3, l0, f, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	if k != 0 {
	} else {
		n = 1
		*B(p.Add(a, u(l0))) = b(n)
	}
	return
}
func Fn20745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, b, j, k, d, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != e {
		b = c
		goto a
	}
	f = Fn20746(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+8))
	b = h
a:
	*I(p.Add(a, v(u(l0))+8)) = b + 1
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<(uint(d)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+b&255<<(uint(d)%32))), 0, 4))) = n
c:
	return
b:
	return
}
func Fn20757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, b, j, k, d, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != e {
		b = c
		goto a
	}
	f = Fn20746(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+8))
	b = h
a:
	*I(p.Add(a, v(u(l0))+8)) = b + 1
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<(uint(d)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+b&255<<(uint(d)%32))), 0, 4))) = n
c:
	return
b:
	return
}
func Fn20767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn21308(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn20772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn20771(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn20774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn21309(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn20863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn21301(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn20901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, n, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 980, 4))) = g
	h = Fn16390(m, c, 20000, b+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = 1
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = Fn10178(m, k, l1)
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
func Fn20908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, n, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 980, 4))) = g
	h = Fn16390(m, c, 20000, b+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = 1
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = Fn10178(m, k, l1)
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
func Fn20923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn21302(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn20939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn21312(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn21524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j, k i
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn9798(m, 128)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = Fn11994(m, c, l1, l2, f, 4, 3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	j = Fn12334(m, l0, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(c == 0)
a:
	return 0
}
func Fn21924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn21949(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn22039(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h, j, k i
	_, _ = f, j
	d = m.G0
	a = d - 272
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = e
	*I(p.Add(b, u(a))) = l0
	f = Fn9423(m, a+16, 256, 1515640, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = a + 16
	h = Fn9478(m, c)
	b = m.M
	j = Fn9639(m, l1, c, h)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 272
		return
	}
a:
	return
}
func Fn22221(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = *I(p.Add(a, v(u(l0))+16))
	d = (c-b)>>2 + -1
	if d != 0 {
		e = c + -4
		*I(p.Add(a, v(u(l0))+20)) = e
		f = 2
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<(uint(f)%32))), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
		Fn22213(m, l0, 0, (e-b)>>(uint(f)%32))
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		return
	}
	*I(p.Add(a, v(u(l0))+20)) = c + -4
	return
}
func Fn22237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d i
	var k j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn22319(m, l0, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = 0
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9622(m, l0, h)
		a = m.M
		d = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = c
		if d == c {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn22238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d i
	var k j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn22320(m, l0, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = 0
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9621(m, l0, h)
		a = m.M
		d = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = c
		if d == c {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn22258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, k, b, l, n, c, o, h, q, j, d, r, s, t, w i
	var x, y, e i
	_ = x
	f = 0
	g = l0 + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 4, 4)))
	if k == f {
		goto b
	}
	b = k
	l = g
d:
	n = Fn28863(m, b, b+16, l1)
	a = m.M
	if n != 0 {
		goto e
	}
	c = b
f:
	if n != 0 {
		goto g
	}
	o = 0
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4)))
	if h != 0 {
		b = h
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	q = Fn28863(m, h, l1, c+16)
	a = m.M
	if q == 0 {
		j = c
		goto i
	}
b:
	j = g
i:
	if j == l0+12 {
		e = f
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	if d == 0 {
		e = f
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t != 5 {
		e = 1
		goto a
	}
	x = Fn9696(m, l2, d+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	e = 0
a:
	return e
e:
	c = l
	goto f
g:
	o = 4
	goto h
c:
	return 0
}
func Fn22311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, o, d, q, f, r, h, j, e, g, k, l i
	_ = q
	c = Fn9646(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	q = base.B2i32(d < 0)
	if d < 0 {
		f = o
	} else {
		f = d
	}
	if f == 0 {
	} else {
		r = *I(p.Add(a, u(c)))
		if d < 0 {
			h = r
		} else {
			h = c
		}
		j = f
		e = h
		for {
			g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if u(g+-65) < 26 {
				k = g | 32
			} else {
				k = g
			}
			*B(p.Add(a, u(e))) = b(k)
			l = j + -1
			if l != 0 {
				j = l
				e = e + 1
				continue
			}
			break
			break
		}
	}
	return
}
func Fn22350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, b, c, h, j, k, l, n, o, q, r i
	d = Fn24124(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	b = base.I32_rotl(g+-512, i(23))
	c = Fn24176(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 76, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+1740))
	q = Fn22351(m, f+5216, l1, l2, l3, base.B2i32(u(b) < 8)&i(base.Ui32(i(139))>>(uint(b&255)%32)), l, o)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
}
func Fn22362(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, l, d, n, e, f, o, g, h, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn28744(m, k+5216)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = c
	d = *I(p.Add(a, v(u(l0))+12))
	if c == -1 {
		f = 1
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5300, 1))))
		if o == 2 {
			g = f
		} else {
			g = -1
		}
		h = f
		j = g
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5232, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = n
		e = 0
		h = e
		j = e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))) = b(h)
	return j
}
func Fn22493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn22496(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn22494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn22495(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn22545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn22567(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn22577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn22576(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn22602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = (b-c)>>2 + -1
	if l1 != d {
		*I(p.Add(a, v(u(l0))+8)) = b + -4
		e = 2
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c+d<<(uint(e)%32))), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+l1<<(uint(e)%32))), 0, 4))) = f
		Fn22606(m, l0, l1)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		return
	}
	*I(p.Add(a, v(u(l0))+8)) = b + -4
	return
}
func Fn22616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn22626(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn22627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn22626(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn22696(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10271252
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn59102(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+24))
		f = *I(p.Add(a, v(u(l0))+32))
		Fn9018(m, e, f<<1)
		a = m.M
	}
	g = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+12))
		j = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, h, j<<1)
		a = m.M
	}
	return l0
}
func Fn22700(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var r, c, g, s, h, k, l, n, d, t, b, o, q, w, x i
	var e, f, y j
	_, _ = t, w
	r = m.G0
	c = r - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l1
	g = l0 + 48
	Fn8039(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = l0 + 36
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k != 0 {
		goto c
	}
d:
	Fn8040(m, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = c + 16
		return
	}
b:
	return
c:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	l = l0 + 40
	n = l
	d = k
e:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	t = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto f
	}
	b = d
g:
	if v(f) < v(e) {
		goto h
	}
	o = 0
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
	if q != 0 {
		n = b
		d = q
		goto e
	}
	if b == l {
		goto a
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if v(e) < v(y) {
		goto a
	}
	w = Fn22729(m, h, b)
	a = m.M
	Fn9018(m, b, 24)
	a = m.M
a:
	goto d
f:
	b = n
	goto g
h:
	o = 4
	goto i
}
func Fn22854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, e, z, f, A, o, B, g, C, q, D, c, E, d i
	var r, s, t, h, w, x, y, j, k i
	_, _ = A, C
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		goto d
	}
	n = l0 + 4
	j = n
	k = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = j
	return k
d:
	b = l
b:
	e = b + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	A = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	o = l2
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	C = base.B2i32(g < 0)
	if g < 0 {
		goto g
	}
	q = e
h:
	D = *I(p.Add(a, v(u(e))+4))
	if g < 0 {
		goto i
	}
	c = g
j:
	E = *I(p.Add(a, v(u(l2))+4))
	if f < 0 {
		goto k
	}
	d = f
l:
	if u(c) < u(d) {
		goto m
	}
	r = d
n:
	s = Fn9463(m, o, q, r)
	a = m.M
	if s != 0 {
		h = s
		goto c
	}
	if d == c {
		h = 0
		goto c
	}
	if u(d) < u(c) {
		goto o
	}
	t = 1
p:
	h = t
c:
	w = 0
	if -1 < base.I32_extend8_s(base.B2i32(w < h)-base.B2i32(h < w)) {
		goto q
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x != 0 {
		b = x
		goto b
	}
	j = b
	k = b
	goto a
r:
	j = b
	k = b + 4
	goto a
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if y != 0 {
		b = y
		goto b
	}
	goto r
e:
	o = z
	goto f
g:
	q = B
	goto h
i:
	c = D
	goto j
k:
	d = E
	goto l
m:
	r = c
	goto n
o:
	t = -1
	goto p
}
func Fn23105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d i
	var k j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn23108(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = 0
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn15338(m, l0, h)
		a = m.M
		d = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = c
		if d == c {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn23237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn23206(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn23206(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1108, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(b))+1084)) = f
	g = *I(p.Add(a, v(u(l1))+v(k[19])))
	h = Fn26115(m, l1, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	c = 0
	*I(p.Add(a, v(u(b))+1084)) = c
	*I(p.Add(a, v(u(b))+1108)) = c
	*I(p.Add(a, v(u(l1))+v(k[19]))) = g
	l = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l + 1
	return base.B2i32(h != c)
}
func Fn23272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, l, n, o, q, r, e, s, t, w, x, y, c, f, g i
	var h, z, A, C, D, E, F, G, H i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = j + d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<2)), 0, 4)))
	e = Fn23120(m, l1, d, r, l0+108)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	if e == 0 {
	} else {
		t = *I(p.Add(a, v(u(l1))+v(k[20])))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
		y = *I(p.Add(a, v(u(l0))+104))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(x+y<<2)), 0, 4)))
		f = 0
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if g == f {
			D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
			if D != 1 {
			} else {
				E = 1
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(E)
				F = m.G1
				G = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
				H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6244, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = H
			}
		} else {
			h = g + f
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
			C = z | A
			*B(p.Add(a, u(h))) = b(C)
		}
	}
	return e
}
func Fn23280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = e
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1352, 4)))
	if u(f) <= u(b) {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+1348))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+b<<2)), 0, 4)))
	if c == 0 {
		goto a
	}
	if l2 == c {
		goto a
	}
	if l0 == c {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	d = m.T0[j].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if d != b {
		b = d
		goto b
	}
a:
	return b
c:
	return 0
}
func Fn23433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn23450(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn23451(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn23452(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn23453(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, d, o, f, g, b, h, q, r, s, j, t, c, k, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+100))
	d = 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+d<<2)), 0, 4)))
	f = o + 8
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if b == 0 {
		goto e
	}
	if l1 == b {
		c = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h != q {
		c = 0
		goto a
	}
	switch h {
	case 0:
		goto f
	case 1:
		goto g
	default:
		c = 1
	}
a:
	k = c
h:
	if k == 0 {
		f = g
		goto d
	}
	return 1
b:
	return 0
e:
	l = d + 1
	if l != e {
		d = l
		goto c
	}
	goto b
g:
	j = 4
	t = Fn9471(m, l1+j, b+j)
	a = m.M
	c = base.B2i32(t == 0)
	goto a
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	k = base.B2i32(r == s)
	goto h
}
func Fn23447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, e, f, g, l, n, o, c, q, h i
	var r j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != k {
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
	l = Fn23454(m, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		h = d
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+c<<3)), 0, 8))) = r
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn21301(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn23852(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn21302(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn23862(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	_ = k
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4)))
	k = Fn14830(m, d, l0+8, 1, e, f, g, h, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn23877(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, c, g i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	Fn15659(m, a+14, e, 859234, 12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 1))))
	if c != 0 {
		goto b
	}
	*I(p.Add(b, u(a))) = 859234
	Fn52178(m, 1227, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return c ^ 1
a:
	return 0
}
func Fn23892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	var h j
	_ = f
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn23905(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		f = Fn24015(m, l0)
		a = m.M
		g = m.ExcPending
		if g != 0 {
		} else {
			{
				m.ExcTag = u(e)
				m.ExcVals[0] = v(h)
				m.ExcPending = 1
			}
		}
		return 0
	}
	return l0
}
func Fn23909(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 10282272
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15035(m, f+776, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = b + 16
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
func Fn23921(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, k, d, l, c i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 609, 1))))
	if e != 0 {
		c = 1
	} else {
		b = 0
		f = *I(p.Add(a, v(u(l0))+144))
		g = *I(p.Add(a, v(u(l0))+172))
		if base.B2i32(f != b)&base.B2i32(g == b) != 0 {
			c = b
		} else {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1070, 1))))
			if h&1 != 0 {
				c = b
			} else {
				j = *I(p.Add(a, v(u(l0))+120))
				if j != 0 {
					c = b
				} else {
					k = *I(p.Add(a, v(u(l0))+432))
					if k == 1 {
						c = b
					} else {
						d = *I(p.Add(a, v(u(l0))+196))
						if d == 0 {
							c = b
						} else {
							l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 1))))
							c = l
						}
					}
				}
			}
		}
	}
	return c & 1
}
func Fn23956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d i
	var k j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn22167(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = 0
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn23958(m, l0, h)
		a = m.M
		d = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = c
		if d == c {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn24116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, q, d, c, f, e, r, g, s, h, j, t, w, l i
	var x, y i
	_, _ = t, x
	n = m.G0
	b = n - 528
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	d = 0
	c = -40
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[15]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[16]))), 0, 4)))
	if l1 < e {
		goto a
	}
	if f+e <= l1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+(l1-e)<<(uint(g)%32)+d<<(uint(g)%32))), 0, 4)))
	j = s
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = l2
	t = Fn9444(m, b, 512, j, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	l = 0
	x = Fn24115(m, l0, l1, l, 2, b, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	m.G0 = b + 528
	return
e:
	j = 433701
	goto d
a:
	h = c + 4
	if h != 0 {
		d = f + d
		c = h
		goto c
	}
	goto e
b:
	return
}
func Fn24117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, q, d, c, f, e, r, g, s, h, j, t, w, l i
	var x, y i
	_, _ = t, x
	n = m.G0
	b = n - 528
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	d = 0
	c = -40
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[15]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[16]))), 0, 4)))
	if l1 < e {
		goto a
	}
	if f+e <= l1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+(l1-e)<<(uint(g)%32)+d<<(uint(g)%32))), 0, 4)))
	j = s
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = l2
	t = Fn9444(m, b, 512, j, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	l = 0
	x = Fn24115(m, l0, l1, l, 1, b, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	m.G0 = b + 528
	return
e:
	j = 433701
	goto d
a:
	h = c + 4
	if h != 0 {
		d = f + d
		c = h
		goto c
	}
	goto e
b:
	return
}
func Fn24134(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g i
	c = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4))) = l0
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4404, 1))) = b(d)
	e = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(e+380)), 0, 4))) = l0 + 12
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+376)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6204, 4))) = g
	return
}
func Fn24159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, f, g, h, j, c, k, e, l, n, o, q i
	_, _ = n, q
	d = l3
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f != l1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g != l2 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h&255 == d {
		goto b
	}
a:
	j = *I(p.Add(a, u(l0)))
	c = j + 3268
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if k&15 != 0 {
		goto c
	}
	e = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if l == e {
		goto d
	}
c:
	n = Fn9547(m, c, 0)
	a = m.M
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	o = *I(p.Add(a, u(l0)))
	q = Fn9550(m, o+3268)
	a = m.M
b:
	return
}
func Fn24178(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h, l i
	var n, o, q, r, s j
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
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		h = base.I32_div_s(g, i(1000))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_extend_i32_s(h)
	}
	m.G0 = c + 16
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1376, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4560, 8)))
	if v(o*1000000+q) <= v(r+s) {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 4)))
		*I(p.Add(a, v(u(l0))+v(k[21]))) = l | 2048
	}
	m.G0 = b + 16
	return
}
func Fn24266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, e, f, g, l, n, o, c, q, h i
	var r j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != k {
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
	l = Fn24777(m, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		h = d
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+c<<3)), 0, 8))) = r
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn24278(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, o, f, g j
	var a, k, d, q, l, r, s, n i
	e = 0
	a = Fn12992(m, l0, l1)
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
	*I(p.Add(c, u(a))) = 9755912
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = g
	return a
}
func Fn24279(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, o, f, g j
	var a, k, d, q, l, r, s, n i
	e = 0
	a = Fn12992(m, l0, l1)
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
func Fn24294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn24776(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn24365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn24776(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn24371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn24714(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn24372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn24714(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn24382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn24453(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn24385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn24453(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn24399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn24417(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn24446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, k, d i
	var l j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, f, 20000, b+15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if c != 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 164, 4))) = k
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
		*J(p.Add(a, v(u(d))+136)) = l | 128
	}
	m.G0 = b + 16
	return c
}
func Fn24597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn21312(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn24846(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, c, k, l, n i
	d = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn8160(m, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	c = b + j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn8069(m, c, k|4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn25168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn25183(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn25229(m *base.Module, l0 int32) int32 {
	var b, c, d, e, f, g, a i
	b = 1
	c = Fn9471(m, l0, 1062372)
	if c == 0 {
		a = b
	} else {
		d = Fn9471(m, l0, 296396)
		if d == 0 {
			a = b
		} else {
			e = Fn9471(m, l0, 438301)
			if e == 0 {
				a = b
			} else {
				f = Fn9471(m, l0, 1032005)
				if f == 0 {
					a = b
				} else {
					g = Fn9471(m, l0, 1031668)
					a = base.B2i32(g == 0)
				}
			}
		}
	}
	return a
}
func Fn25541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, g, d, h, j, k, l, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 4)))
	if c == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if f != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, v(u(l0))+1084))
	if b == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 252, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	d = 0
	if l2 == d {
		e = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 256, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	return 0
b:
	return e
a:
	j = *I(p.Add(a, v(u(l0))+228))
	k = Fn25542(m, j, l1, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		e = k
		goto b
	}
	return 0
}
func Fn25570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, j, k, l, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(l1))+4))
	b = c
c:
	if g == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = Fn9471(m, f, h)
	a = m.M
	if j != 0 {
		goto b
	}
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	l = Fn9471(m, e, k)
	a = m.M
	if l != 0 {
		goto b
	}
	return b
a:
	return 0
b:
	d = *I(p.Add(a, u(b)))
	if d != 0 {
		b = d
		goto c
	}
	goto a
	goto a
}
func Fn25581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, e, f, g, l, n, o, c, q, h i
	var r j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != k {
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
	l = Fn24777(m, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		h = d
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+c<<3)), 0, 8))) = r
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn25691(m *base.Module, l0 int32) {
	a := m.M
	var h, k, l, d, n, o i
	var c, e, b, f, g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	k = *I(p.Add(a, v(u(l0))+72))
	if h == k {
	} else {
		l = *I(p.Add(a, u(l0)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 524, 4)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
		if 1 < v(c) {
			b = c
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 484, 4)))
			if o != 2 {
				b = c
			} else {
				e = 2
				*J(p.Add(a, v(u(l0))+200)) = e
				b = e
			}
		}
		f = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
		if v(f) < v(b) {
			g = f
		} else {
			g = b
		}
		*J(p.Add(a, v(u(l0))+200)) = g
	}
	return
}
func Fn25715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, h, j, k, l, c, b, n d
	var o f
	var q i
	if l1 != 0 {
		h = *D(p.Add(a, base.MemoryEA(m, v(u(l0+-144)), 0, 8)))
		j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(l0+-152)), 0, 8)))
		l = *D(p.Add(a, u(l0)))
		c = base.F64_add(h, j)
		b = base.F64_mul(k, l)
	} else {
		e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		g = *D(p.Add(a, u(l0)))
		c = e
		b = g
	}
	o = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = base.F64_mul(b, base.F64_promote_f32(o))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = base.F64_add(c, base.F64_mul(b, n))
	return
}
func Fn25824(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, b, h, e, j, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		d = c
		b = g + 24
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if h == 0 {
			} else {
				*I(p.Add(a, u(b))) = 0
			}
			e = b + -16
			j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if j == 0 {
			} else {
				*I(p.Add(a, u(e))) = 0
			}
			f = d + -1
			if f != 0 {
				d = f
				b = b + 64
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	return
}
func Fn25825(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, b, e, h, j, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		d = c
		b = g + 56
		for {
			e = b + 16
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if h == 0 {
			} else {
				*I(p.Add(a, u(e))) = 0
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if j == 0 {
			} else {
				*I(p.Add(a, u(b))) = 0
			}
			f = d + -1
			if f != 0 {
				d = f
				b = b + 80
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	return
}
func Fn25921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 2 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	Fn25945(m, j, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return 1
a:
	return 0
}
func Fn25923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 2 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	Fn25945(m, j, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return 1
a:
	return 0
}
func Fn25939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n i
	_ = l
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	m.T0[f].(func(*base.Module, i, i, i))(m, b, l0, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if h != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = Fn25827(m, k+64, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return 0
a:
	return 0
}
func Fn25947(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, b i
	var r j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 2 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 672, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 19 {
		b = 2
		goto c
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	r = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = base.I32_wrap_i64(base.I64_popcnt(r))
c:
	return b
a:
	return 0
}
func Fn25954(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g i
	var h, k, d, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	e = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(b))+32)) = l0
	*I(p.Add(a, v(u(b))+36)) = c
	f = *I(p.Add(a, v(u(l0))+36))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = *I(p.Add(a, v(u(l0))+32))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	d = h | k
	*J(p.Add(a, v(u(l0))+8)) = d
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = l | d
	Fn25958(m, l0, b)
	a = m.M
	*I(p.Add(a, v(u(l0))+32)) = b
	return
}
func Fn25955(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g i
	var h, k, d, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	*I(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(b))+36)) = l0
	*I(p.Add(a, v(u(b))+32)) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	g = *I(p.Add(a, v(u(l0))+32))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	d = h | k
	*J(p.Add(a, v(u(l0))+8)) = d
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = l | d
	Fn25958(m, l0, b)
	a = m.M
	*I(p.Add(a, v(u(l0))+36)) = b
	return
}
func Fn26017(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, e, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	if u(f-c) < 16 {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = c + 16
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
	g = Fn52150(m, b, 16)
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
func Fn26202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, c, k, l, n, b, o, d, e, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	j = *I(p.Add(a, v(u(l0))+204))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	k = *I(p.Add(a, v(u(l0))+68))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 256, 4)))
	b = m.T0[n].(func(*base.Module, i, i) i)(m, c, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = base.I64_extend_i32_u(b)
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 2))))
	e = b & d
	f = 1
	if u(e) < u(h) {
		g = e
	} else {
		g = b & (i(u(d+f)>>(uint(f)%32)) + -1)
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	return 0
}
func Fn26240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, d, e, h, j, k, l, n, f, o i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = l1
	b = 1
b:
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = Fn9694(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	f = m.T0[n].(func(*base.Module, i, i, i) i)(m, d, l0, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if u(b) < u(g) {
		c = e
		b = b + 1
		goto b
	}
c:
	return base.B2i32(f == 0)
a:
	return 0
}
func Fn26263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, h, j, c, d, k, e i
	b = Fn26249(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b != 0 {
		e = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+l1<<2)), 0, 4)))
	if j != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	c = -4
e:
	if l3 != 0 {
		goto f
	}
	d = c
g:
	return d
a:
	return e
b:
	return 0
c:
	if l2 != l3 {
		goto h
	}
	return -2
d:
	c = 4
	goto e
f:
	d = 0
	goto g
h:
	if l2 != 0 {
		goto i
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+l1*20)), 16, 1))))
	if k != 0 {
		return -3
	}
i:
	e = 2
	goto a
}
func Fn26329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, k, t, l, w, x, g, n, d, y, z, e, A, f, C i
	var o, h, j, D, E, F, q, G, H, r, J, K i
	_, _, _, _ = x, A, E, K
	if l0 != 0 {
		goto c
	}
	c = 0
d:
	if l2 == 0 {
		goto e
	}
	k = 17906692
	t = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if t&15 != 0 {
		goto f
	}
	l = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if w == l {
		goto g
	}
f:
	x = Fn9547(m, k, 0)
	a = m.M
g:
	g = l1
	n = l2
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if d == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if y == 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4)))
	e = *I(p.Add(a, v(u(c))+240))
	A = base.B2i32(e < 0)
	if e < 0 {
		goto i
	}
	f = c + 244
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	if e < 0 {
		goto k
	}
	o = e
l:
	h = o << 2
m:
	if u(f+h) < u(f) {
		goto b
	}
	j = h + -4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j+f)), 0, 4)))
	if d != D {
		h = j
		goto m
	}
	E = Fn26324(m, c+236, j>>2)
	a = m.M
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	q = F + -1
	*I(p.Add(a, v(u(d))+20)) = q
	G = *I(p.Add(a, v(u(d))+16))
	if G != 2 {
		goto a
	}
	if q != 0 {
		goto a
	}
	H = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(H)
a:
	r = n + -1
	if r != 0 {
		g = g + 4
		n = r
		goto h
	}
	Fn26326(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	K = Fn9550(m, 17906692)
	a = m.M
e:
	return
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c = s
	goto d
i:
	f = z
	goto j
k:
	o = C
	goto l
n:
	return
}
func Fn26334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d i
	var k j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn26372(m, l0, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = 0
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn26356(m, h)
		a = m.M
		d = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = c
		if d == c {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn26347(m *base.Module) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	_ = c
	c = 0
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17906060, 4)))
	b = *I(p.Add(a, k[22]))
	if u(e-b) < 976 {
		f = Fn52150(m, 17906052, 976)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			m.ExcPending = 0
			m.G0 = d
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
	} else {
		*I(p.Add(a, k[22])) = b + 976
		return b
	}
}
func Fn26549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn26548(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn26658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, h, e, c, j, k, l, n i
	_, _ = g, k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 852, 4)))
	if d == 0 {
		goto b
	}
	g = Fn28764(m, l1, 1530034, 13)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+816))
	if e != 0 {
		goto c
	}
	c = 9359917
d:
	j = Fn9478(m, c)
	a = m.M
	k = Fn28764(m, l1, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn26656(m, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return base.B2i32(d != 0)
a:
	return 0
c:
	c = e
	goto d
}
func Fn26729(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k i
	var l, n j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn26730(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 1 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	g = *I(p.Add(a, v(u(l0))+8))
	n = Fn25291(m, g, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = n
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn26751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	if l3 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	if b != l3 {
		goto b
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4))) = l2
	c = *I(p.Add(a, v(u(l0))+524))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, l2, l1, l0+32, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return f
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
c:
	return 0
}
func Fn26886(m *base.Module) {
	a := m.M
	var c, b, d, e i
	var f j
	_ = e
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17906800, 4)))
	*J(p.Add(a, base.MemoryEA(m, 0, 17906800, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17906808, 4)))
	*I(p.Add(a, k[23])) = c
	if b == c {
	} else {
		Fn9018(m, b, d-b)
		a = m.M
	}
	e = 0
	f = *J(p.Add(a, base.MemoryEA(m, 0, 17906816, 8)))
	*J(p.Add(a, k[24])) = f + 1
	return
}
func Fn27018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, b, k, c, l, e, d, f, n, o, g i
	_ = k
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h != 1 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	k = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	if c == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+8))
	if b < 0 {
		goto d
	}
	e = l1 + 8
e:
	d = e
	f = c << 2
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn27016(m, l0, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	g = f + -4
	if g != 0 {
		d = d + 4
		f = g
		goto f
	}
a:
	return
b:
	c = j
	goto c
d:
	e = l
	goto e
g:
	return
}
func Fn27057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, e, f, g, k, l, n, c, o, q, h i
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
	k = Fn27050(m, l0, g)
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4))) = q
	h = 0
e:
	return h
b:
	g = e
	goto c
d:
	return 0
}
func Fn27080(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, j, c, k, l, n, o, q, r, s, t i
	var w, x i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn27080(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn27080(m, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+28))
				Fn9058(m, g)
				a = m.M
			}
			h = i(*S(p.Add(a, v(u(b))+27)))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, j)
				a = m.M
			}
			Fn9018(m, b, 40)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn27080(m, k)
			a = m.M
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn27080(m, l)
			a = m.M
			n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
			if -1 < n {
			} else {
				o = *I(p.Add(a, v(u(c))+28))
				Fn9058(m, o)
				a = m.M
			}
			q = i(*S(p.Add(a, v(u(c))+27)))
			if -1 < q {
			} else {
				r = *I(p.Add(a, v(u(c))+16))
				Fn9058(m, r)
				a = m.M
			}
			Fn9018(m, c, 40)
			a = m.M
		}
		s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
		if -1 < s {
		} else {
			t = *I(p.Add(a, v(u(l0))+28))
			Fn9058(m, t)
			a = m.M
		}
		w = i(*S(p.Add(a, v(u(l0))+27)))
		if -1 < w {
		} else {
			x = *I(p.Add(a, v(u(l0))+16))
			Fn9058(m, x)
			a = m.M
		}
		Fn9018(m, l0, 40)
		a = m.M
	}
	return
}
func Fn27273(m *base.Module) int32 {
	b := m.M
	var c, a, d i
	c = m.G1
	a = *I(p.Add(b, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	if a != 0 {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 1968, 4)))
		return d
	}
	return 0
}
func Fn27319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, l, d, n, o, e, q, b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 13 {
		b = c
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if k != 1 {
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 1))))
	if l != 1 {
		b = c
		goto a
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if d != 0 {
		e = d
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+128))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	e = o
d:
	q = *I(p.Add(a, u(l1)))
	b = base.B2i32(e == q)
a:
	return b
b:
	return 0
}
func Fn27332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, c, k, l, n, o, d, q, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 360, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		b = 0
		goto b
	}
	j = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, c, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = j
		goto b
	}
	d = 0
	Fn52178(m, 1435, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 1
b:
	return b
a:
	return 0
}
func Fn27375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, c, b, g, h, j, k, d, e i
	f = m.G0
	c = 1
	if l2 != 0 {
		goto a
	}
	if l3 != 0 {
		goto a
	}
	if l4 == 0 {
		e = c
		goto c
	}
a:
	b = Fn27374(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b == 0 {
		d = c
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	h = Fn27373(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = h
d:
	e = d
c:
	return e
b:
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
e:
	return 0
}
func Fn27454(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, k, e, l, n, o i
	var q, r j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	d = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if q&r != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 284, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, e, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	return d
b:
	return 0
}
func Fn27513(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, q, r, s, g, c, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -36
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+24))
				k = *I(p.Add(a, v(u(b))+32))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+23)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(b))+12))
				o = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			q = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < q {
			} else {
				r = *I(p.Add(a, u(b)))
				s = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, r, s&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, t-c)
		a = m.M
	}
	return l0
}
func Fn27627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, d, j, k, l, e, f, n, b i
	c = 1
	g = Fn27620(m, c, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		b = c
		goto a
	}
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(j+-2) < 3 {
		b = d
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4584, 4)))
	if k == 0 {
		goto c
	}
	e = 1686
d:
	f = 0
	Fn52178(m, e, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = 1
a:
	return b
b:
	return 0
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if l&1 == 0 {
		b = d
		goto a
	}
	e = 1685
	goto d
}
func Fn27641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, f, g, c i
	var h j
	d = m.G0
	a = d - 16
	m.G0 = a
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if h == 2 {
		c = 1
		goto a
	}
	e = 0
	f = *I(p.Add(b, base.MemoryEA(m, 0, 18367208, 4)))
	if f != 2 {
		c = e
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 152727
	Fn52178(m, 1290, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	return 0
}
func Fn27706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, l, n, o, b i
	var q j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	switch e {
	case 0:
		d = 1
		goto b
	case 1:
		goto c
	default:
	}
d:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if g&1 != 0 {
		b = 0
		goto a
	}
	c = 0
	h = *I(p.Add(a, v(u(l1))+v(k[25])))
	if h != 0 {
		b = c
		goto a
	}
	d = c
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	n = Fn14832(m, l1, l, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	b = n
a:
	return b
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l1+f+1336)), 0, 4))) = u(q)
	goto d
e:
	return 0
}
func Fn27715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, j, k, d, l, e, f, n, b i
	c = 1
	g = Fn27620(m, l2, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(j+-2) < 3 {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4584, 4)))
	if k == 0 {
		goto c
	}
	e = 1695
d:
	f = 0
	Fn52178(m, e, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = 1
a:
	return b
b:
	return 0
c:
	d = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if l&1 == d {
		b = d
		goto a
	}
	e = 1694
	goto d
}
func Fn27755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, j, k, l, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = 1
	f = Fn27756(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1084, 4)))
	if j != 0 {
		goto c
	}
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	Fn52178(m, 1838, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn27763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, d, h, c, j, k, l, e, n, o, q, r, s, b i
	f = Fn23811(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	d = 0
	Fn52178(m, 3911, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 1
c:
	c = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if j == 0 {
		b = c
		goto b
	}
	k = Fn27756(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		b = c
		goto b
	}
	e = *I(p.Add(a, v(u(l2))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 84, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = c
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	b = base.B2i32(s == 0)
b:
	return b
a:
	return 0
}
func Fn27967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, d j
	var b, h i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 976, 8)))
	b = *I(p.Add(a, v(u(l0))+116))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 1))))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if h == base.B2i32(e != 0) {
		g = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[26]))), 0, 8)))
		d = g & (c ^ -1)
	} else {
		f = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[26]))), 0, 8)))
		d = f | c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[26]))), 0, 8))) = d
	return 0
}
func Fn28243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k i
	var d j
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9144, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 300, 4)))
	*J(p.Add(a, u(b))) = d
	h = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, c, b, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = b + 16
	return h
}
func Fn28400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 960, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1460, 4)))
	d = *I(p.Add(a, v(u(l2))+964))
	if u(d) < u(c+b) {
		f = *I(p.Add(a, v(u(l2))+1012))
		g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l2+920, l0, b)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return base.B2i32(g != 0)
	}
	if b == 0 {
	} else {
		base.MemoryCopy(m, c, l0, b)
	}
	e = *I(p.Add(a, v(u(l2))+960))
	*I(p.Add(a, v(u(l2))+960)) = e + b
	return 0
}
func Fn28429(m *base.Module, l0 int32) {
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
				Fn9058(m, c)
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
func Fn28506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	var h j
	_ = f
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn28534(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		f = Fn28532(m, l0)
		a = m.M
		g = m.ExcPending
		if g != 0 {
		} else {
			{
				m.ExcTag = u(e)
				m.ExcVals[0] = v(h)
				m.ExcPending = 1
			}
		}
		return 0
	}
	return l0
}
func Fn28756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, c, j, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l2) < u(e) {
		goto b
	}
	f = Fn28750(m, l0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f != 0 {
		d = 1
		goto d
	}
b:
	*I(p.Add(a, v(u(l0))+4)) = l2
	if l2 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, h, l1, l2)
a:
	c = 0
	j = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(j+l2)), 0, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+8)) = l3
	d = c
d:
	return d
c:
	return 0
}
func Fn28930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, e, c, d, f, h i
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	d = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	if c == d {
		f = 0
	} else {
		f = 62 - base.I32_clz((c-d)>>2)<<1
	}
	Fn28873(m, d, c, b+12, f, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn28989(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, t, w, g, b, x, e, y, h, j, k, d, z, l, n i
	var o, q, r, A, C, f i
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch t + -1 {
	case 0:
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		f = base.B2i32(w == 0)
	case 1:
		g = c + 8
		b = 1
		x = *I(p.Add(a, u(l0)))
		if x == 4 {
			q = b
			r = 0
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
			if y != 1 {
				if u(b) < u(e) {
					j = b
				} else {
					j = e
				}
				k = j
			} else {
				if u(e) < u(b) {
					h = b + (e ^ -1)
				} else {
					h = 0
				}
				k = h
			}
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
			if z != 1 {
				if u(b) < u(d) {
					n = b
				} else {
					n = d
				}
				o = n
			} else {
				if u(d) < u(b) {
					l = b + (d ^ -1)
				} else {
					l = 0
				}
				o = l
			}
			q = o + base.B2i32(u(d) < u(b))
			r = k
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = q
		*I(p.Add(a, u(g))) = r
		A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		f = base.B2i32(u(A) < u(C))
	default:
		f = 0
	}
	m.G0 = c + 16
	return f
}
func Fn29108(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, n, d, g, h, k, l, o, q i
	var r, s j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	e = (b-c)>>2 + -1
	if l1 == e {
		*I(p.Add(a, v(u(l0))+4)) = b + -4
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = b + -4
	f = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+e<<(uint(f)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l1<<(uint(f)%32))), 0, 4))) = n
	d = *I(p.Add(a, u(l0)))
	if l1 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+(l1<<1+-2)&-4)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	k = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+l1<<(uint(k)%32))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	if o != k {
		goto b
	}
	if h != 2 {
		goto a
	}
c:
	Fn29105(m, l0, l1)
	a = m.M
d:
	return
a:
	q = *I(p.Add(a, v(u(l0))+4))
	Fn29113(m, l0, l1, (q-d)>>2)
	a = m.M
	goto d
b:
	if h == 2 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 8)))
	if r <= s {
		goto c
	}
	goto a
	goto a
}
func Fn29199(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var b, k, d, l, n, c, o, g, e, h, f, q, r i
	_ = r
	b = l0 + 16
	k = Fn9563(m, b, 0)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn29177(m, l0, l)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn29177(m, l0, n)
	a = m.M
	Fn9018(m, d, 28)
	a = m.M
b:
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	if k != 0 {
		goto a
	}
c:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = 0
	e = c & 2147483647
	if e == 1 {
		goto d
	}
	h = c + -1
e:
	if e == 2147483647 {
		goto f
	}
	f = h
g:
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != q {
		goto c
	}
	if f != 0 {
		goto a
	}
	if o != 0 {
		goto h
	}
	if -1 < c {
		goto a
	}
h:
	r = Fn9368(m, b, e)
	a = m.M
a:
	return 0
d:
	h = g
	goto e
f:
	f = g
	goto g
}
func Fn29288(m *base.Module, l0 int32) {
	a := m.M
	var h, b, e, c, f, g i
	var j, k, l, n d
	h = m.G0
	b = h - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	e = b + 16
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	l = *D(p.Add(a, u(f)))
	*D(p.Add(a, v(u(c))+8)) = l
	n = *D(p.Add(a, u(g)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = n
	m.G0 = b + 32
	return
}
func Fn29300(m *base.Module, l0 int32) {
	a := m.M
	var h, b, e, c, f, g i
	var j, k, l, n d
	h = m.G0
	b = h - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	e = b + 16
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	l = *D(p.Add(a, u(f)))
	*D(p.Add(a, v(u(c))+8)) = l
	n = *D(p.Add(a, u(g)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = n
	m.G0 = b + 32
	return
}
func Fn29315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, f, e, s, t, w, x, g, b i
	var h, y, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j != k {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if l != n {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if o == q {
		goto b
	}
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	s = Fn29370(m, l1+56, e+8)
	a = m.M
	m.G0 = e + f
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+48))
	w = *I(p.Add(a, v(u(l1))+48))
	if t+1 != w {
		c = d
		goto a
	}
b:
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	h = b + 16
	Fn29877(m, l0, h)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	y = Fn29840(m, h, b)
	a = m.M
	m.G0 = b + g
	c = y
a:
	return c
}
func Fn29321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, f, e, s, t, w, x, g, b i
	var h, y, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if j != k {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if l != n {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if o == q {
		goto b
	}
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	s = Fn29370(m, l1+112, e+8)
	a = m.M
	m.G0 = e + f
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+104))
	w = *I(p.Add(a, v(u(l1))+104))
	if t+1 != w {
		c = d
		goto a
	}
b:
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	h = b + 16
	Fn29877(m, l0, h)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	y = Fn29840(m, h, b)
	a = m.M
	m.G0 = b + g
	c = y
a:
	return c
}
func Fn29338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, f, e, s, t, w, x, g, b i
	var h, y, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j != k {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if l != n {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if o == q {
		goto b
	}
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	s = Fn29370(m, l1+56, e+8)
	a = m.M
	m.G0 = e + f
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+48))
	w = *I(p.Add(a, v(u(l1))+48))
	if t+1 != w {
		c = d
		goto a
	}
b:
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	h = b + 16
	Fn29877(m, l0, h)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	y = Fn29840(m, h, b)
	a = m.M
	m.G0 = b + g
	c = y
a:
	return c
}
func Fn29345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, f, e, s, t, w, x, g, b i
	var h, y, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if j != k {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if l != n {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	if o == q {
		goto b
	}
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	s = Fn29370(m, l1+120, e+8)
	a = m.M
	m.G0 = e + f
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+112))
	w = *I(p.Add(a, v(u(l1))+112))
	if t+1 != w {
		c = d
		goto a
	}
b:
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	h = b + 16
	Fn29877(m, l0, h)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	y = Fn29840(m, h, b)
	a = m.M
	m.G0 = b + g
	c = y
a:
	return c
}
func Fn29373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, o, q, e, c, r, f, s, g, d, t, h, u, j, v i
	var k, l, n i
	a = l0
	b = l2
	for {
		o = base.B2i32(a == l1)
		if a == l1 {
			break
		}
		q = m.G0
		e = 16
		c = q - e
		m.G0 = c
		r = Fn29441(m, a, b, c+15)
		m.G0 = c + e
		if r == 0 {
			break
		}
		f = 8
		s = m.G0
		g = 16
		d = s - g
		m.G0 = d
		t = Fn29441(m, a+f, b+f, d+15)
		m.G0 = d + g
		if t == 0 {
			break
		}
		n = 0
		h = 16
		u = Fn29788(m, a+h, b+h)
		if u == n {
			k = n
		} else {
			j = 24
			v = Fn29788(m, a+j, b+j)
			k = v
		}
		if k == 0 {
			break
		}
		l = 32
		a = a + l
		b = b + l
		continue
		break
	}
	return o
}
func Fn29385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, g, f, t, w, x, h, y, b i
	var z, A, j, c i
	var B, C d
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if k != l {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if n != o {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if q == r {
		goto b
	}
	s = m.G0
	g = 16
	f = s - g
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	t = Fn29370(m, l1+56, f+8)
	a = m.M
	m.G0 = f + g
	if t == 0 {
		c = e
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+48))
	x = *I(p.Add(a, v(u(l1))+48))
	if w+1 != x {
		c = e
		goto a
	}
b:
	h = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	B = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	C = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(b))) = C
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == h {
		j = h
		goto c
	}
	A = Fn29652(m, l0, l1)
	a = m.M
	j = A
c:
	m.G0 = b + 16
	c = j
a:
	return c
}
func Fn29392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, g, f, t, w, x, h, y, b i
	var z, A, j, c i
	var B, C d
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if k != l {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if n != o {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	if q == r {
		goto b
	}
	s = m.G0
	g = 16
	f = s - g
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	t = Fn29370(m, l1+120, f+8)
	a = m.M
	m.G0 = f + g
	if t == 0 {
		c = e
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+112))
	x = *I(p.Add(a, v(u(l1))+112))
	if w+1 != x {
		c = e
		goto a
	}
b:
	h = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	B = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	C = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(b))) = C
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == h {
		j = h
		goto c
	}
	A = Fn29652(m, l0, l1)
	a = m.M
	j = A
c:
	m.G0 = b + 16
	c = j
a:
	return c
}
func Fn29541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	Fn29567(m, l0+32, l1, l2, b+15)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn29570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, e, g i
	var j, k d
	f = m.G0
	b = f - 48
	m.G0 = b
	c = Fn29583(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = j
	*I(p.Add(a, u(c))) = 1
	k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	base.MemoryFill(m, b+8, i(0), i(40))
	g = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 2))) = h(g)
	base.MemoryCopy(m, l0+154, b+6, i(42))
	m.G0 = b + 48
	return
}
func Fn29580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, e, l, c, n, o, q, d, f, g, r, h, k, s, t i
	var x, y, z, A, C, D j
	w = m.G0
	e = w - 160
	m.G0 = e
	l = 8
	c = Fn29583(m, e+l)
	a = m.M
	n = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	Fn29616(m, l2, c+l, l3, l4)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(n)
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(c))+40)) = x
	o = 48
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = A
	q = 72
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = D
	d = l0 + 152
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, u(l1)))
	if f|g != 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		k = *I(p.Add(a, v(u(l1))+4))
		if h|k != 0 {
			if f|k != 0 {
				if h|g != 0 {
					if f != 0 {
						if g != 0 {
							if h != 0 {
								if k != 0 {
									t = -1
									Fn29609(m, d, l1, 105, t, t)
									a = m.M
								} else {
									Fn29615(m, d, l1)
									a = m.M
								}
							} else {
								Fn29614(m, d, l1)
								a = m.M
							}
						} else {
							Fn29613(m, d, l1, 65, -1, 0)
							a = m.M
						}
					} else {
						Fn29613(m, d, l1, 66, 0, -1)
						a = m.M
					}
				} else {
					Fn29612(m, d, l1, 97, -1, 1)
					a = m.M
				}
			} else {
				Fn29611(m, d, l1, 97, 1, -1)
				a = m.M
			}
		} else {
			s = 1
			Fn29610(m, d, l1, 116, s, s)
			a = m.M
		}
	} else {
		r = -1
		Fn29609(m, d, l1, 102, r, r)
		a = m.M
	}
	base.MemoryCopy(m, l0, e+8, i(152))
	m.G0 = e + 160
	return
}
func Fn29581(m *base.Module, l0 int32) {
	a := m.M
	var g, o, d, f, c, k, q, l, r i
	var e, n j
	g = 0
	o = m.G0
	d = o - 48
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	f = g
	for {
		c = l0 + f
		k = 56
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = e
		n = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = e
		q = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(q)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = n
		l = f + k
		if l != 112 {
			f = l
			continue
		}
		break
		break
	}
	base.MemoryFill(m, d+8, i(0), i(40))
	r = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 2))) = h(r)
	base.MemoryCopy(m, l0+154, d+6, i(42))
	m.G0 = d + 48
	return
}
func Fn29597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 48
	m.G0 = a
	Fn29601(m, l0, l1, l2, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	base.MemoryFill(m, a+8, i(0), i(40))
	e = 48
	*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 152, 2))) = h(e)
	base.MemoryCopy(m, l0+154, a+6, i(42))
	m.G0 = a + 48
	return
}
func Fn29611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, d, g, c i
	var h, k j
	e = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l4
	*I(p.Add(a, v(u(l0))+4)) = l3
	f = 0
	*B(p.Add(a, v(u(l0))+1)) = b(f)
	*B(p.Add(a, u(l0))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l4
	*I(p.Add(a, v(u(l0))+36)) = l3
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+20)) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = k
	d = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g == d {
		c = d
	} else {
		c = -1
	}
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	return
}
func Fn29612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, d, e, h, c i
	var k, l j
	f = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l4
	*I(p.Add(a, v(u(l0))+4)) = l3
	g = 0
	*B(p.Add(a, v(u(l0))+1)) = b(g)
	*B(p.Add(a, u(l0))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l4
	*I(p.Add(a, v(u(l0))+36)) = l3
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+20)) = k
	d = l1 + 8
	l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = l
	e = 1
	h = *I(p.Add(a, u(d)))
	if h == e {
		c = e
	} else {
		c = -1
	}
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	return
}
func Fn29843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, h, c, n, b, o, q, r, j, f, s i
	var t, k, e, w, x, g, y d
	l = m.G0
	h = 16
	c = l - h
	m.G0 = c
	n = m.G0
	b = n - h
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_abs(t)
	*J(p.Add(a, u(b))) = 4614256656552045848
	o = Fn29370(m, b+8, b)
	a = m.M
	if o != 0 {
		g = d(3.141592653589793)
		goto a
	}
	k = d(3.141592653589793)
	e = *D(p.Add(a, u(l0)))
	if base.F64_gt(e, k) == 0 {
		goto d
	}
	w = Fn11973(m, base.F64_add(e, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(l0))) = base.F64_add(w, d(-3.141592653589793))
	*J(p.Add(a, v(u(b))+8)) = -4609115380302729960
	q = Fn29370(m, l0, b+8)
	a = m.M
	if q != 0 {
		g = k
		goto a
	}
b:
	m.G0 = b + 16
	if l2 == 0 {
		goto c
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_abs(y)
	*J(p.Add(a, u(c))) = 4609753056924675352
	r = m.G0
	j = 16
	f = r - j
	m.G0 = f
	s = Fn29441(m, c+8, c, f+15)
	a = m.M
	m.G0 = f + j
	if s == 0 {
		goto c
	}
	*J(p.Add(a, u(l0))) = 0
c:
	m.G0 = c + 16
	return
a:
	*D(p.Add(a, u(l0))) = g
	goto b
d:
	if base.F64_lt(e, d(-3.141592653589793)) == 0 {
		goto b
	}
	x = Fn11973(m, base.F64_add(e, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	g = base.F64_add(x, d(3.141592653589793))
	goto a
}
func Fn29888(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn29876(m, l2, b, b+16, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn30047(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, e, g i
	var j, k d
	f = m.G0
	b = f - 48
	m.G0 = b
	c = Fn30059(m, l0)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = j
	*I(p.Add(a, u(c))) = 1
	k = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	base.MemoryFill(m, b+8, i(0), i(40))
	g = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 2))) = h(g)
	base.MemoryCopy(m, l0+154, b+6, i(42))
	m.G0 = b + 48
	return
}
func Fn30056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, e, l, c, n, o, q, d, f, g, r, h, k, s, t i
	var x, y, z, A, C, D j
	w = m.G0
	e = w - 160
	m.G0 = e
	l = 8
	c = Fn30059(m, e+l)
	a = m.M
	n = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	Fn30091(m, l2, c+l, l3, l4)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(n)
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(c))+40)) = x
	o = 48
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8))) = y
	q = 56
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	*J(p.Add(a, v(u(c))+64)) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = D
	d = l0 + 152
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, u(l1)))
	if f|g != 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		k = *I(p.Add(a, v(u(l1))+4))
		if h|k != 0 {
			if f|k != 0 {
				if h|g != 0 {
					if f != 0 {
						if g != 0 {
							if h != 0 {
								if k != 0 {
									t = -1
									Fn29609(m, d, l1, 105, t, t)
									a = m.M
								} else {
									Fn29615(m, d, l1)
									a = m.M
								}
							} else {
								Fn29614(m, d, l1)
								a = m.M
							}
						} else {
							Fn29613(m, d, l1, 65, -1, 0)
							a = m.M
						}
					} else {
						Fn29613(m, d, l1, 66, 0, -1)
						a = m.M
					}
				} else {
					Fn29612(m, d, l1, 97, -1, 1)
					a = m.M
				}
			} else {
				Fn29611(m, d, l1, 97, 1, -1)
				a = m.M
			}
		} else {
			s = 1
			Fn29610(m, d, l1, 116, s, s)
			a = m.M
		}
	} else {
		r = -1
		Fn29609(m, d, l1, 102, r, r)
		a = m.M
	}
	base.MemoryCopy(m, l0, e+8, i(152))
	m.G0 = e + 160
	return
}
func Fn30057(m *base.Module, l0 int32) {
	a := m.M
	var g, o, d, f, c, k, q, l, r i
	var e, n j
	g = 0
	o = m.G0
	d = o - 48
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	f = g
	for {
		c = l0 + f
		k = 56
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = e
		n = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = e
		q = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(q)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = n
		l = f + k
		if l != 112 {
			f = l
			continue
		}
		break
		break
	}
	base.MemoryFill(m, d+8, i(0), i(40))
	r = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 2))) = h(r)
	base.MemoryCopy(m, l0+154, d+6, i(42))
	m.G0 = d + 48
	return
}
func Fn30061(m *base.Module, l0 int32) {
	c := m.M
	var g, a, b, e, f d
	g = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a = g
	for {
		if base.F64_gt(a, d(3.141592653589793)) != 0 {
			f = base.F64_add(a, d(-6.283185307179586))
			*D(p.Add(c, u(l0))) = f
			a = f
			continue
		}
		break
		break
	}
	b = a
	for {
		if base.F64_le(b, d(-3.141592653589793)) == 0 {
			break
		}
		e = base.F64_add(b, d(6.283185307179586))
		*D(p.Add(c, u(l0))) = e
		b = e
		continue
		break
	}
	return
}
func Fn30062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 48
	m.G0 = a
	Fn30070(m, l0, l1, l2, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	base.MemoryFill(m, a+8, i(0), i(40))
	e = 48
	*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 152, 2))) = h(e)
	base.MemoryCopy(m, l0+154, a+6, i(42))
	m.G0 = a + 48
	return
}
func Fn30072(m *base.Module, l0 int32) float64 {
	f := m.M
	var z, k, g i
	var A, B, C, E, F, b, c, q, a, r, e, s, t, h, w, n d
	var x, y, l d
	var o j
	z = m.G0
	k = z - 16
	m.G0 = k
	*J(p.Add(f, base.MemoryEA(m, v(u(k)), 8, 8))) = 0
	A = Fn30085(m, l0+64, k+8, l0+88, l0+104, l0+32)
	f = m.M
	B = *D(p.Add(f, base.MemoryEA(m, v(u(l0)), 0, 8)))
	C = *D(p.Add(f, base.MemoryEA(m, v(u(l0)), 88, 8)))
	E = *D(p.Add(f, v(u(l0))+48))
	F = *D(p.Add(f, base.MemoryEA(m, v(u(l0)), 104, 8)))
	b = base.F64_div(base.F64_mul(C, E), F)
	o = base.I64_reinterpret_f64(b)
	g = base.I32_wrap_i64(j(v(o)>>32)) & 2147483647
	if u(g) < 1072693248 {
		goto c
	}
	if g+-1072693248|base.I32_wrap_i64(o) != 0 {
		goto d
	}
	l = base.F64_add(base.F64_mul(b, d(1.5707963267948966)), d(7.52316384526264e-37))
a:
	m.G0 = k + 16
	return base.F64_add(A, base.F64_sub(B, l))
c:
	if 1071644671 < u(g) {
		goto e
	}
	if u(g+-1048576) < 1044381696 {
		y = b
		goto b
	}
	c = base.F64_mul(b, b)
	l = base.F64_add(base.F64_mul(b, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), b)
	goto a
d:
	l = base.F64_div(d(0), base.F64_sub(b, b))
	goto a
b:
	l = y
	goto a
e:
	q = d(1)
	a = base.F64_mul(base.F64_sub(q, base.F64_abs(b)), d(0.5))
	r = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), q))
	e = base.F64_sqrt(a)
	if u(g) < 1072640819 {
		goto f
	}
	s = base.F64_add(base.F64_mul(e, r), e)
	n = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(s, s), d(-6.123233995736766e-17)))
g:
	if o < 0 {
		goto h
	}
	x = n
i:
	y = x
	goto b
f:
	t = d(0.7853981633974483)
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & -4294967296)
	w = base.F64_div(base.F64_sub(a, base.F64_mul(h, h)), base.F64_add(e, h))
	n = base.F64_add(base.F64_sub(base.F64_sub(t, base.F64_add(h, h)), base.F64_sub(base.F64_mul(base.F64_add(e, e), r), base.F64_sub(d(6.123233995736766e-17), base.F64_add(w, w)))), t)
	goto g
h:
	x = base.F64_neg(n)
	goto i
}
func Fn30288(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, c, k, d, e, l, f, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		g = 0
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+12))
	if j == 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	if b < 1 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	if c == 0-k {
		goto d
	}
	d = 1
e:
	return d
a:
	return g
b:
	l = *I(p.Add(a, u(l0)))
	if l != 0 {
		goto f
	}
	f = -1
g:
	g = f
	goto a
c:
	if c != 0 {
		goto h
	}
	e = -1
i:
	return e
d:
	d = -1
	goto e
h:
	e = 1
	goto i
f:
	f = 1
	goto g
}
func Fn30698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, b, j, e, k, f, g i
	var l, n, o, q d
	h = m.G0
	c = 16
	b = h - c
	m.G0 = b
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(b))) = n
	j = m.G0
	e = j - c
	m.G0 = e
	k = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	if k != 0 {
		g = 0
	} else {
		o = *D(p.Add(a, v(u(l0))+16))
		q = *D(p.Add(a, v(u(l1))+16))
		if base.F64_lt(o, q) != 0 {
			f = 0 - l2
		} else {
			f = l2
		}
		g = f
	}
	m.G0 = b + 16
	return g
}
func Fn30740(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var j, k, c i
	var l, e, f, g, n, h, o, q, r, s, t d
	j = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(j)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	f = base.F64_sub(l, e)
	*D(p.Add(a, v(u(c))+8)) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	h = base.F64_sub(g, n)
	*D(p.Add(a, u(c))) = h
	*D(p.Add(a, v(u(c))+16)) = base.F64_sub(base.F64_mul(e, base.F64_neg(h)), base.F64_mul(f, g))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	q = *D(p.Add(a, v(u(c))+8))
	r = *D(p.Add(a, v(u(l2))+8))
	s = *D(p.Add(a, u(c)))
	t = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + 32
	return base.F64_add(t, base.F64_add(base.F64_mul(s, r), base.F64_mul(o, q)))
}
func Fn30763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, j, d, e, f, k, l, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if b != c {
		return base.B2i32(b < c)
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if h != j {
		g = 1
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	if d == e {
		goto b
	}
	return base.B2i32(d < e)
a:
	return g
b:
	f = 32
	k = Fn30765(m, l0+f)
	a = m.M
	l = Fn30765(m, l1+f)
	a = m.M
	g = base.B2i32(k < l)
	goto a
}
func Fn30813(m *base.Module, l0 int32) {
	a := m.M
	var h, b, e, c, f, g i
	var j, k, l, n d
	h = m.G0
	b = h - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	e = b + 16
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = k
	l = *D(p.Add(a, u(f)))
	*D(p.Add(a, v(u(c))+16)) = l
	n = *D(p.Add(a, u(g)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = n
	m.G0 = b + 32
	return
}
func Fn30900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	Fn30926(m, l0+32, l1, l2, b+15)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn31078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn31478(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn31141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	Fn31167(m, l0+32, l1, l2, b+15)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn31226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	Fn31241(m, l0+32, l1, l2, b+15)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn31274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	Fn31290(m, l0+32, l1, l2, b+15)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn31345(m *base.Module, l0 float64) int32 {
	a := m.M
	var b, c, e, f i
	var g d
	b = base.AtomicLoad32_8u(m, i(0), i(18367680))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 18367680)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367672, 8))) = 4636737291354636288
	Fn8949(m, 18367680)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *D(p.Add(a, base.MemoryEA(m, 0, 18367672, 8)))
	return base.F64_gt(l0, base.F64_div(d(1), g))
b:
	return 0
}
func Fn31439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, f, j, a, k, g, h, c, d i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != 0 {
		goto d
	}
	f = l0 + 4
	c = f
	d = f
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	return d
d:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a = e
b:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if k <= j {
		goto e
	}
	g = *I(p.Add(b, u(a)))
	if g != 0 {
		a = g
		goto b
	}
	c = a
	d = a
	goto a
c:
	c = a
	d = a + 4
	goto a
e:
	h = *I(p.Add(b, v(u(a))+4))
	if h != 0 {
		a = h
		goto b
	}
	goto c
	goto c
}
func Fn31933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn31985(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn32109(m *base.Module, l0 int32) {
	a := m.M
	var o, b, c, h, q, d, j, r, s, t, k, w, x, y, l, z i
	var A, e, B, f, C, D, g, n, E, F i
	_, _ = t, F
	o = m.G0
	b = o - 32
	m.G0 = b
	c = l0 + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h != q {
		goto d
	}
	Fn31810(m, l0+28)
	a = m.M
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	t = Fn31807(m, b+8, r, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = j
	*I(p.Add(a, u(b))) = j
	k = *I(p.Add(a, v(u(d))+32))
	*I(p.Add(a, v(u(b))+24)) = k
	*I(p.Add(a, v(u(b))+20)) = k
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(b)))
	if w != x {
		l = 0
		goto f
	}
	y = Fn31809(m, l0+28, b+20)
	a = m.M
	l = y
f:
	if l == 0 {
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z + 44
	A = m.G0
	e = A - 32
	m.G0 = e
	B = *I(p.Add(a, u(l0)))
	f = B
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == C {
		goto a
	}
	D = Fn32113(m, f)
	a = m.M
	g = *I(p.Add(a, u(l0)))
	if D == 0 {
		goto c
	}
	n = g + 44
	*I(p.Add(a, u(l0))) = n
	f = n
	goto g
d:
	*I(p.Add(a, u(c))) = h + 24
	goto e
b:
	m.G0 = b + 32
	return
a:
	m.G0 = e + 32
	goto b
c:
	E = *I(p.Add(a, v(u(l0))+4))
	if g == E {
		goto a
	}
	Fn31799(m, e, g)
	a = m.M
	F = Fn32114(m, l0+8, e)
	a = m.M
	goto a
	goto c
}
func Fn32138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, h, j, k, l i
	var e, n, o d
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(e, n) == 0 {
		goto b
	}
	*D(p.Add(a, v(u(l1))+8)) = e
b:
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_gt(e, o) == 0 {
		goto c
	}
	*D(p.Add(a, v(u(l1))+32)) = e
c:
	Fn30828(m, l1, c)
	a = m.M
	j = Fn32146(m, l2, b+12)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(b))+12))
		c = l + 24
		goto a
	}
	return
}
func Fn32223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, h, j, k, l i
	var e, n, o d
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(e, n) == 0 {
		goto b
	}
	*D(p.Add(a, v(u(l1))+8)) = e
b:
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_gt(e, o) == 0 {
		goto c
	}
	*D(p.Add(a, v(u(l1))+32)) = e
c:
	Fn30828(m, l1, c)
	a = m.M
	j = Fn32146(m, l2, b+12)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(b))+12))
		c = l + 24
		goto a
	}
	return
}
func Fn32230(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = d + 24
	e = *I(p.Add(a, u(l0)))
	Fn32198(m, b+8, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if g != h {
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j + 20
	Fn32265(m, l0)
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
}
func Fn32294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, h, j, k, l i
	var e, n, o d
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_lt(e, n) == 0 {
		goto b
	}
	*D(p.Add(a, u(l1))) = e
b:
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_gt(e, o) == 0 {
		goto c
	}
	*D(p.Add(a, v(u(l1))+16)) = e
c:
	Fn32293(m, l1, c)
	a = m.M
	j = Fn32146(m, l2, b+12)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(b))+12))
		c = l + 24
		goto a
	}
	return
}
func Fn32295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j i
	_ = g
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
	Fn29492(m, l1, c)
	a = m.M
	Fn29493(m, l1, c)
	a = m.M
	g = Fn32299(m, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		j = *I(p.Add(a, v(u(b))+12))
		c = j + 40
		goto a
	}
	return
}
func Fn32407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn32476(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn32437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	Fn32447(m, l0+32, l1, l2, b+15)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn32596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn32623(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn32800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, j, d, e, f, k, l, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if b != c {
		return base.B2i32(b < c)
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if h != j {
		g = 1
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	if d == e {
		goto b
	}
	return base.B2i32(d < e)
a:
	return g
b:
	f = 32
	k = Fn32802(m, l0+f)
	a = m.M
	l = Fn32802(m, l1+f)
	a = m.M
	g = base.B2i32(k < l)
	goto a
}
func Fn32850(m *base.Module, l0 int32) {
	a := m.M
	var h, b, e, c, f, g i
	var j, k, l, n d
	h = m.G0
	b = h - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	e = b + 16
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = k
	l = *D(p.Add(a, u(f)))
	*D(p.Add(a, v(u(c))+16)) = l
	n = *D(p.Add(a, u(g)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = n
	m.G0 = b + 32
	return
}
func Fn33111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn33419(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn33740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	b = Fn7941(m, l0+4, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9707120
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = -1
	*J(p.Add(a, v(u(l0))+24)) = -4294967296
	*J(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, u(l0))) = 10842332
	*I(p.Add(a, u(b))) = 10842356
	*I(p.Add(a, v(u(l0))+12)) = 10842376
	return l0
}
func Fn33758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	b = Fn7938(m, l0+4, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706820
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = -1
	*J(p.Add(a, v(u(l0))+24)) = -4294967296
	*J(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, u(l0))) = 10842472
	*I(p.Add(a, u(b))) = 10842496
	*I(p.Add(a, v(u(l0))+12)) = 10842516
	return l0
}
func Fn33772(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, c, e, a, h, j, k, f i
	var q, l, r, n, s, o d
	g = 0
	c = l2
	e = g
	a = g
	for {
		if a != 2 {
			q = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
			if a != 0 {
				l = q
			} else {
				l = d(1)
			}
			h = 3
			j = e - a + 2
			r = *D(p.Add(b, u(l0)))
			k = l1 + j<<(uint(h)%32)
			n = d(0)
			for {
				f = k + -8
				s = *D(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 8)))
				o = base.F64_add(base.F64_mul(n, r), s)
				if f != l1+e<<(uint(h)%32) {
					k = f
					n = o
					continue
				}
				break
				break
			}
			*D(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8))) = base.F64_mul(l, o)
			c = c + 8
			e = j
			a = a + 1
			continue
		}
		break
		break
	}
	return
}
func Fn33805(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, c, k, d, e, l, f, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		g = 0
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+12))
	if j == 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	if b < 1 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	if c == 0-k {
		goto d
	}
	d = 1
e:
	return d
a:
	return g
b:
	l = *I(p.Add(a, u(l0)))
	if l != 0 {
		goto f
	}
	f = -1
g:
	g = f
	goto a
c:
	if c != 0 {
		goto h
	}
	e = -1
i:
	return e
d:
	d = -1
	goto e
h:
	e = 1
	goto i
f:
	f = 1
	goto g
}
func Fn33883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn33935(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn34059(m *base.Module, l0 int32) {
	a := m.M
	var o, b, c, h, q, d, j, r, s, t, k, w, x, y, l, z i
	var A, e, B, f, C, D, g, n, E, F i
	_, _ = t, F
	o = m.G0
	b = o - 32
	m.G0 = b
	c = l0 + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h != q {
		goto d
	}
	Fn33721(m, l0+28)
	a = m.M
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	t = Fn33718(m, b+8, r, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = j
	*I(p.Add(a, u(b))) = j
	k = *I(p.Add(a, v(u(d))+32))
	*I(p.Add(a, v(u(b))+24)) = k
	*I(p.Add(a, v(u(b))+20)) = k
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, u(b)))
	if w != x {
		l = 0
		goto f
	}
	y = Fn33720(m, l0+28, b+20)
	a = m.M
	l = y
f:
	if l == 0 {
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = z + 44
	A = m.G0
	e = A - 32
	m.G0 = e
	B = *I(p.Add(a, u(l0)))
	f = B
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == C {
		goto a
	}
	D = Fn34063(m, f)
	a = m.M
	g = *I(p.Add(a, u(l0)))
	if D == 0 {
		goto c
	}
	n = g + 44
	*I(p.Add(a, u(l0))) = n
	f = n
	goto g
d:
	*I(p.Add(a, u(c))) = h + 24
	goto e
b:
	m.G0 = b + 32
	return
a:
	m.G0 = e + 32
	goto b
c:
	E = *I(p.Add(a, v(u(l0))+4))
	if g == E {
		goto a
	}
	Fn33713(m, e, g)
	a = m.M
	F = Fn34064(m, l0+8, e)
	a = m.M
	goto a
	goto c
}
func Fn34088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn34096(m, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn34097(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 24
		goto a
	}
b:
	return
}
func Fn34143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	var f, g j
	c = m.G0
	a = c - 32
	m.G0 = a
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = g
	d = Fn34144(m, l1, l2, a+16, a+15, a+14, a+13)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 32
	return d
}
func Fn34182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn34096(m, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn34097(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 24
		goto a
	}
b:
	return
}
func Fn34189(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = d + 24
	e = *I(p.Add(a, u(l0)))
	Fn34157(m, b+8, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if g != h {
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j + 20
	Fn34225(m, l0)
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
}
func Fn34281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn34286(m, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn34097(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 24
		goto a
	}
b:
	return
}
func Fn34282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn29964(m, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn34287(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 40
		goto a
	}
b:
	return
}
func Fn34395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn34460(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn34580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn34607(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn35423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	Fn35442(m, l0+32, l1, l2, b+15)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn35454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, b, j, e, k, f, g i
	var l, n, o, q d
	h = m.G0
	c = 16
	b = h - c
	m.G0 = b
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(b))) = n
	j = m.G0
	e = j - c
	m.G0 = e
	k = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	if k != 0 {
		g = 0
	} else {
		o = *D(p.Add(a, v(u(l0))+8))
		q = *D(p.Add(a, v(u(l1))+16))
		if base.F64_lt(o, q) != 0 {
			f = 0 - l2
		} else {
			f = l2
		}
		g = f
	}
	m.G0 = b + 16
	return g
}
func Fn35468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, h, j, k, l i
	var e, n, o d
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(e, n) == 0 {
		goto b
	}
	*D(p.Add(a, v(u(l1))+8)) = e
b:
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_gt(e, o) == 0 {
		goto c
	}
	*D(p.Add(a, v(u(l1))+32)) = e
c:
	Fn30828(m, l1, c)
	a = m.M
	j = Fn32146(m, l2, b+12)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(b))+12))
		c = l + 24
		goto a
	}
	return
}
func Fn35558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	Fn35576(m, l0+32, l1, l2, b+15)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn35606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, e i
	var k, l d
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != g {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = Fn35386(m, b, l1, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	return 0
}
func Fn35643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, e i
	var k, l d
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != g {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = Fn35505(m, b, l1, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	return 0
}
func Fn35656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, h, j, k, l i
	var e, n, o d
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		m.G0 = b + 16
		return
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(e, n) == 0 {
		goto b
	}
	*D(p.Add(a, v(u(l1))+8)) = e
b:
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_gt(e, o) == 0 {
		goto c
	}
	*D(p.Add(a, v(u(l1))+32)) = e
c:
	Fn30828(m, l1, c)
	a = m.M
	j = Fn32146(m, l2, b+12)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(b))+12))
		c = l + 24
		goto a
	}
	return
}
func Fn35842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn34096(m, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn34097(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 24
		goto a
	}
b:
	return
}
func Fn35945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, e i
	var k, l d
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != g {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = Fn35785(m, b, l1, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	return 0
}
func Fn35982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, e i
	var k, l d
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != g {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = Fn35880(m, b, l1, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	return 0
}
func Fn35995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
		m.G0 = b + 16
		return
	}
	Fn34096(m, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn34097(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k + 24
		goto a
	}
b:
	return
}
func Fn36089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn36502(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn36109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn36370(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn36115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn36461(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn36136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn36328(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn36157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn36196(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn36163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, d, g, e i
	f = m.G0
	a = f - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l5
	*I(p.Add(b, v(u(a))+20)) = l4
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	g = base.I32_div_s(c-d, i(20))
	if c == d {
		e = 0
	} else {
		e = 62 - base.I32_clz(g)<<1
	}
	Fn36287(m, d, c, a+8, e, 1)
	b = m.M
	m.G0 = a + 32
	return
}
func Fn36689(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, g, b, d, e, h, a i
	f = Fn36688(m, l0)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		a = 1
		goto a
	}
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 15 < u(b) {
		goto c
	}
	if i(1)<<(uint(b)%32)&33599 != 0 {
		goto d
	}
c:
	d = 0
	e = b + -246
	if 8 < u(e) {
		a = d
		goto a
	}
	if i(1)<<(uint(e)%32)&505 == 0 {
		a = d
		goto a
	}
d:
	h = *I(p.Add(c, v(u(l0))+44))
	a = base.B2i32(h != 15060140)
a:
	return a
b:
	return 0
}
func Fn36799(m *base.Module, l0 int32) {
	a := m.M
	var d, e, k, f, c, l, g, n, h, j, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		f = k
		for {
			if f == e {
				break
			}
			c = f + -20
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
			if l != 1 {
			} else {
				g = 0
				*I(p.Add(a, v(u(c))+12)) = g
				*B(p.Add(a, v(u(c))+16)) = b(g)
				n = *I(p.Add(a, u(c)))
				Fn9058(m, n)
				a = m.M
				*J(p.Add(a, u(c))) = 0
			}
			f = c
			continue
			break
		}
		*I(p.Add(a, v(u(d))+4)) = e
		h = *I(p.Add(a, u(l0)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
		Fn9018(m, j, o-j)
		a = m.M
	}
	return
}
func Fn37046(m *base.Module, l0 int32, l1 int32) {
	var c, a, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	_, _, _, _ = e, g, l, o
	c = m.G0
	a = c - 32
	m.G0 = a
	b = Fn23507(m, a, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn23509(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn23509(m, l1, b)
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = Fn23508(m, b)
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	l = Fn23508(m, b)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn37192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, g, f, t, w, x, h, y, b i
	var z, A, j, c i
	var B, C d
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if k != l {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if n != o {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if q == r {
		goto b
	}
	s = m.G0
	g = 16
	f = s - g
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	t = Fn29370(m, l1+56, f+8)
	a = m.M
	m.G0 = f + g
	if t == 0 {
		c = e
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+48))
	x = *I(p.Add(a, v(u(l1))+48))
	if w+1 != x {
		c = e
		goto a
	}
b:
	h = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	B = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	C = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(b))) = C
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == h {
		j = h
		goto c
	}
	A = Fn29652(m, l0, l1)
	a = m.M
	j = A
c:
	m.G0 = b + 16
	c = j
a:
	return c
}
func Fn37198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, g, f, t, w, x, h, y, b i
	var z, A, j, c i
	var B, C d
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if k != l {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if n != o {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if q == r {
		goto b
	}
	s = m.G0
	g = 16
	f = s - g
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	t = Fn29370(m, l1+112, f+8)
	a = m.M
	m.G0 = f + g
	if t == 0 {
		c = e
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+104))
	x = *I(p.Add(a, v(u(l1))+104))
	if w+1 != x {
		c = e
		goto a
	}
b:
	h = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	B = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	C = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(b))) = C
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == h {
		j = h
		goto c
	}
	A = Fn29652(m, l0, l1)
	a = m.M
	j = A
c:
	m.G0 = b + 16
	c = j
a:
	return c
}
func Fn37282(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, d, e, j, f, g, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		d = h
		for {
			if d == c {
				break
			}
			e = d + -12
			j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			Fn37283(m, j)
			a = m.M
			d = e
			continue
			break
		}
		*I(p.Add(a, v(u(b))+4)) = c
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
		Fn9018(m, g, k-g)
		a = m.M
	}
	return
}
func Fn37437(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, d, e, j, f, g, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		d = h
		for {
			if d == c {
				break
			}
			e = d + -12
			j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			Fn37438(m, j)
			a = m.M
			d = e
			continue
			break
		}
		*I(p.Add(a, v(u(b))+4)) = c
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
		Fn9018(m, g, k-g)
		a = m.M
	}
	return
}
func Fn37616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, e, f, q, r, s, b, h, j, g i
	var k, l, t, n, w, x, y, z, c d
	if l0 != 0 {
		g = l0
		goto a
	}
	if u(l4) < 2 {
		goto d
	}
	o = Fn30960(m, l2)
	a = m.M
	if o == 2 {
		g = 0
		goto a
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	switch l4 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	b = q
b:
	k = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	n = *D(p.Add(a, v(u(b))+8))
	if base.F64_ne(t, n) != 0 {
		goto g
	}
	w = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(w, l) != 0 {
		c = k
		goto c
	}
g:
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_ne(x, n) != 0 {
		goto h
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_eq(y, l) != 0 {
		c = k
		goto c
	}
h:
	z = Fn30740(m, e, f, b)
	a = m.M
	c = z
c:
	if base.F64_gt(c, d(0)) != 0 {
		goto i
	}
	h = -1
j:
	if base.F64_eq(c, d(0)) != 0 {
		goto k
	}
	j = h
l:
	g = j
a:
	return g
f:
	s = Fn30923(m, l2)
	a = m.M
	b = s
	goto b
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	b = r
	goto b
i:
	h = 1
	goto j
k:
	j = 0
	goto l
}
func Fn37901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, g, f, t, w, x, h, y, b i
	var z, A, j, c i
	var B, C d
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if k != l {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if n != o {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if q == r {
		goto b
	}
	s = m.G0
	g = 16
	f = s - g
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	t = Fn29370(m, l1+56, f+8)
	a = m.M
	m.G0 = f + g
	if t == 0 {
		c = e
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+48))
	x = *I(p.Add(a, v(u(l1))+48))
	if w+1 != x {
		c = e
		goto a
	}
b:
	h = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	B = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	C = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(b))) = C
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == h {
		j = h
		goto c
	}
	A = Fn29652(m, l0, l1)
	a = m.M
	j = A
c:
	m.G0 = b + 16
	c = j
a:
	return c
}
func Fn37967(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, d, c i
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 1))))
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if b == 84 {
		d = 255
		return base.B2i32(a&d == 84) | base.B2i32(u((a+-48)&d) < 10)
	}
	if b != 70 {
		c = 255
		return base.B2i32(u((b+-58)&c) < 246) | base.B2i32(a&c == b&c)
	}
	return base.B2i32(a&255 == 70)
}
func Fn37968(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, d, c i
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 1, 1))))
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if b == 84 {
		d = 255
		return base.B2i32(a&d == 84) | base.B2i32(u((a+-48)&d) < 10)
	}
	if b != 70 {
		c = 255
		return base.B2i32(u((b+-58)&c) < 246) | base.B2i32(a&c == b&c)
	}
	return base.B2i32(a&255 == 70)
}
func Fn37969(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, d, c i
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 2, 1))))
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if b == 84 {
		d = 255
		return base.B2i32(a&d == 84) | base.B2i32(u((a+-48)&d) < 10)
	}
	if b != 70 {
		c = 255
		return base.B2i32(u((b+-58)&c) < 246) | base.B2i32(a&c == b&c)
	}
	return base.B2i32(a&255 == 70)
}
func Fn37970(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, d, c i
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 3, 1))))
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if b == 84 {
		d = 255
		return base.B2i32(a&d == 84) | base.B2i32(u((a+-48)&d) < 10)
	}
	if b != 70 {
		c = 255
		return base.B2i32(u((b+-58)&c) < 246) | base.B2i32(a&c == b&c)
	}
	return base.B2i32(a&255 == 70)
}
func Fn37971(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, d, c i
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 4, 1))))
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b == 84 {
		d = 255
		return base.B2i32(a&d == 84) | base.B2i32(u((a+-48)&d) < 10)
	}
	if b != 70 {
		c = 255
		return base.B2i32(u((b+-58)&c) < 246) | base.B2i32(a&c == b&c)
	}
	return base.B2i32(a&255 == 70)
}
func Fn37972(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, d, c i
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 5, 1))))
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if b == 84 {
		d = 255
		return base.B2i32(a&d == 84) | base.B2i32(u((a+-48)&d) < 10)
	}
	if b != 70 {
		c = 255
		return base.B2i32(u((b+-58)&c) < 246) | base.B2i32(a&c == b&c)
	}
	return base.B2i32(a&255 == 70)
}
func Fn37973(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, d, c i
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 6, 1))))
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 6, 1))))
	if b == 84 {
		d = 255
		return base.B2i32(a&d == 84) | base.B2i32(u((a+-48)&d) < 10)
	}
	if b != 70 {
		c = 255
		return base.B2i32(u((b+-58)&c) < 246) | base.B2i32(a&c == b&c)
	}
	return base.B2i32(a&255 == 70)
}
func Fn37974(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, d, c i
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 7, 1))))
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if b == 84 {
		d = 255
		return base.B2i32(a&d == 84) | base.B2i32(u((a+-48)&d) < 10)
	}
	if b != 70 {
		c = 255
		return base.B2i32(u((b+-58)&c) < 246) | base.B2i32(a&c == b&c)
	}
	return base.B2i32(a&255 == 70)
}
func Fn37975(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, d, c i
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 8, 1))))
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if b == 84 {
		d = 255
		return base.B2i32(a&d == 84) | base.B2i32(u((a+-48)&d) < 10)
	}
	if b != 70 {
		c = 255
		return base.B2i32(u((b+-58)&c) < 246) | base.B2i32(a&c == b&c)
	}
	return base.B2i32(a&255 == 70)
}
func Fn38166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, g, f, t, w, x, h, y, b i
	var z, A, j, c i
	var B, C d
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if k != l {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if n != o {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if q == r {
		goto b
	}
	s = m.G0
	g = 16
	f = s - g
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	t = Fn29370(m, l1+56, f+8)
	a = m.M
	m.G0 = f + g
	if t == 0 {
		c = e
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+48))
	x = *I(p.Add(a, v(u(l1))+48))
	if w+1 != x {
		c = e
		goto a
	}
b:
	h = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	B = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	C = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(b))) = C
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == h {
		j = h
		goto c
	}
	A = Fn29652(m, l0, l1)
	a = m.M
	j = A
c:
	m.G0 = b + 16
	c = j
a:
	return c
}
func Fn38473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, f, e, s, t, w, x, g, b i
	var h, y, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j != k {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if l != n {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if o == q {
		goto b
	}
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	s = Fn29370(m, l1+56, e+8)
	a = m.M
	m.G0 = e + f
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+48))
	w = *I(p.Add(a, v(u(l1))+48))
	if t+1 != w {
		c = d
		goto a
	}
b:
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	h = b + 16
	Fn29877(m, l0, h)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	y = Fn29840(m, h, b)
	a = m.M
	m.G0 = b + g
	c = y
a:
	return c
}
func Fn38527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, f, e, s, t, w, x, g, b i
	var h, y, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j != k {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if l != n {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if o == q {
		goto b
	}
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	s = Fn29370(m, l1+56, e+8)
	a = m.M
	m.G0 = e + f
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+48))
	w = *I(p.Add(a, v(u(l1))+48))
	if t+1 != w {
		c = d
		goto a
	}
b:
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	h = b + 16
	Fn29877(m, l0, h)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	y = Fn29840(m, h, b)
	a = m.M
	m.G0 = b + g
	c = y
a:
	return c
}
func Fn38757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, g, f, t, w, x, h, y, b i
	var z, A, j, c i
	var B, C d
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if k != l {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if n != o {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if q == r {
		goto b
	}
	s = m.G0
	g = 16
	f = s - g
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	t = Fn29370(m, l1+56, f+8)
	a = m.M
	m.G0 = f + g
	if t == 0 {
		c = e
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+48))
	x = *I(p.Add(a, v(u(l1))+48))
	if w+1 != x {
		c = e
		goto a
	}
b:
	h = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	B = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	C = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(b))) = C
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == h {
		j = h
		goto c
	}
	A = Fn29652(m, l0, l1)
	a = m.M
	j = A
c:
	m.G0 = b + 16
	c = j
a:
	return c
}
func Fn39000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, f, e, s, t, w, x, g, b i
	var h, y, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j != k {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if l != n {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if o == q {
		goto b
	}
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	s = Fn29370(m, l1+56, e+8)
	a = m.M
	m.G0 = e + f
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+48))
	w = *I(p.Add(a, v(u(l1))+48))
	if t+1 != w {
		c = d
		goto a
	}
b:
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	h = b + 16
	Fn29877(m, l0, h)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	y = Fn29840(m, h, b)
	a = m.M
	m.G0 = b + g
	c = y
a:
	return c
}
func Fn39359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, f, e, s, t, w, x, g, b i
	var h, y, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j != k {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if l != n {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if o == q {
		goto b
	}
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	s = Fn29370(m, l1+56, e+8)
	a = m.M
	m.G0 = e + f
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+48))
	w = *I(p.Add(a, v(u(l1))+48))
	if t+1 != w {
		c = d
		goto a
	}
b:
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	h = b + 16
	Fn29877(m, l0, h)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	y = Fn29840(m, h, b)
	a = m.M
	m.G0 = b + g
	c = y
a:
	return c
}
func Fn39361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, q, r, f, e, s, t, w, x, g, b i
	var h, y, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if j != k {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if l != n {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	if o == q {
		goto b
	}
	r = m.G0
	f = 16
	e = r - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	s = Fn29370(m, l1+120, e+8)
	a = m.M
	m.G0 = e + f
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+112))
	w = *I(p.Add(a, v(u(l1))+112))
	if t+1 != w {
		c = d
		goto a
	}
b:
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	h = b + 16
	Fn29877(m, l0, h)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	y = Fn29840(m, h, b)
	a = m.M
	m.G0 = b + g
	c = y
a:
	return c
}
func Fn39759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, j, k i
	var l d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 33, 1))))
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, v(u(b))+32)))
	if f != 0 {
		goto a
	}
	l = *D(p.Add(a, v(u(b))+24))
	if base.F64_lt(l, d(0)) == 0 {
		goto c
	}
a:
	c = Fn9036(m, 4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10889380
	Fn9040(m, c, 10755200, 3542)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = Fn39779(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
b:
	return 0
}
func Fn39764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, j, k i
	var l d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 33, 1))))
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, v(u(b))+32)))
	if f != 0 {
		goto a
	}
	l = *D(p.Add(a, v(u(b))+24))
	if base.F64_lt(l, d(0)) == 0 {
		goto c
	}
a:
	c = Fn9036(m, 4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10889380
	Fn9040(m, c, 10755200, 3542)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = Fn39765(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
b:
	return 0
}
func Fn39895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, g, h, j, k, c, l, n, o, q, r, d, s, e, f i
	b = Fn39900(m, l0, l1, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = *I(p.Add(a, u(l2)))
	if h == j {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = k + -28
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn39901(m, l0, b, l2, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	e = *I(p.Add(a, v(u(b))+28))
	if e < d {
		goto c
	}
	f = s - e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = f
	return
a:
	return
c:
	f = d
	goto d
}
func Fn39935(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, h, e, c, j, k, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	b = f
	d = g
b:
	if b == d {
		goto a
	}
	h = b + 4
	e = d
	c = h
c:
	if c != e {
		goto d
	}
	b = h
	d = e
	goto b
a:
	return
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn39856(m, l1, j, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+4))
		e = n
		c = c + 4
		goto c
	}
	return
}
func Fn40012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, h, e, c, j, k, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	b = f
	d = g
b:
	if b == d {
		goto a
	}
	h = b + 4
	e = d
	c = h
c:
	if c != e {
		goto d
	}
	b = h
	d = e
	goto b
a:
	return
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn39887(m, l1, j, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+4))
		e = n
		c = c + 4
		goto c
	}
	return
}
func Fn40162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) float64 {
	b := m.M
	var h, o, q, k, c, e, z, A, B, f, C, r, a, E, F d
	var w, s j
	var t, x, y, l, g, n i
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	q = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = base.F64_sub(base.F64_mul(h, o), base.F64_mul(q, k))
	e = base.F64_add(base.F64_mul(h, k), base.F64_mul(o, q))
	if base.F64_eq(e, e)&base.F64_eq(c, c) != 0 {
		goto c
	}
	a = base.F64_add(c, e)
a:
	E = *D(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 8)))
	F = *D(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 8)))
	return base.F64_mul(base.F64_mul(E, F), base.F64_add(a, base.F64_mul(base.F64_sub(base.F64_mul(o, base.F64_add(k, k)), base.F64_mul(q, base.F64_add(h, h))), d(-0.5))))
c:
	w = base.I64_reinterpret_f64(e)
	t = base.I32_wrap_i64(j(v(w) >> 32))
	x = base.I32_wrap_i64(w)
	if t+-1072693248|x == 0 {
		z = Fn11980(m, c)
		b = m.M
		a = z
		goto a
	}
	y = i(u(t)>>30) & 2
	s = base.I64_reinterpret_f64(c)
	l = y | base.I32_wrap_i64(j(v(s)>>63))
	g = base.I32_wrap_i64(j(v(s)>>32)) & 2147483647
	if g|base.I32_wrap_i64(s) != 0 {
		goto d
	}
	switch l {
	default:
		r = c
	case 2:
		goto e
	case 3:
		goto f
	}
b:
	a = r
	goto a
d:
	n = t & 2147483647
	if n|x != 0 {
		goto g
	}
	a = base.F64_copysign(d(1.5707963267948966), c)
	goto a
f:
	a = d(-3.141592653589793)
	goto a
e:
	a = d(3.141592653589793)
	goto a
g:
	if n != 2146435072 {
		goto h
	}
	if g == 2146435072 {
		A = *D(p.Add(b, base.MemoryEA(m, v(u(l<<3)), 9826144, 8)))
		a = A
		goto a
	}
	C = *D(p.Add(b, base.MemoryEA(m, v(u(l<<3)), 9826176, 8)))
	r = C
	goto b
h:
	if g == 2146435072 {
		goto i
	}
	if u(g) <= u(n+67108864) {
		goto j
	}
i:
	a = base.F64_copysign(d(1.5707963267948966), c)
	goto a
j:
	if y == 0 {
		goto k
	}
	if u(g+67108864) < u(n) {
		f = d(0)
		goto l
	}
k:
	B = Fn11980(m, base.F64_abs(base.F64_div(c, e)))
	b = m.M
	f = B
l:
	switch l {
	default:
		r = f
		goto b
	case 1:
		goto m
	case 2:
		goto n
	case 3:
	}
	a = base.F64_add(base.F64_add(f, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
n:
	a = base.F64_sub(d(3.141592653589793), base.F64_add(f, d(-1.2246467991473532e-16)))
	goto a
m:
	a = base.F64_neg(f)
	goto a
}
func Fn40186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, h, e, c, j, k, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	b = f
	d = g
b:
	if b == d {
		goto a
	}
	h = b + 4
	e = d
	c = h
c:
	if c != e {
		goto d
	}
	b = h
	d = e
	goto b
a:
	return
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn40098(m, l1, j, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+4))
		e = n
		c = c + 4
		goto c
	}
	return
}
func Fn40269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, h, e, c, j, k, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	b = f
	d = g
b:
	if b == d {
		goto a
	}
	h = b + 4
	e = d
	c = h
c:
	if c != e {
		goto d
	}
	b = h
	d = e
	goto b
a:
	return
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn40126(m, l1, j, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+4))
		e = n
		c = c + 4
		goto c
	}
	return
}
func Fn40368(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var c, f, g, h, j, a, k, l, e, n i
	var o d
	c = l1 + 4
	f = Fn40484(m, l0, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		e = c
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(b, v(u(l1))+28))
	a = j
c:
	if a != h {
		goto d
	}
	return d(0)
b:
	o = Fn40485(m, l0, e)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		return o
	}
a:
	return d(0)
d:
	k = Fn40484(m, l0, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < k {
		e = a
		goto b
	}
	a = a + 24
	goto c
}
func Fn40378(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*I(p.Add(a, v(u(b))+20)) = l2
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn40589(m, l0, l1, b+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn40588(m, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn40438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, e i
	var k, l d
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != g {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = Fn40830(m, b, l1, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	return 0
}
func Fn40494(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, j, k, l, e, n, o, f, q, r, s, t, d, g i
	var w, x i
	h = m.G0
	b = h - 48
	m.G0 = b
	c = l0 + 8
	Fn40498(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn40480(m, b, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n != o {
		d = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if f != q {
		d = e
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if f != r {
		goto c
	}
	g = 1
d:
	if g == 0 {
		goto e
	}
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = w + 44
	Fn40500(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.G0 = b + 48
	return
a:
	return
b:
	g = d
	goto d
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	d = base.B2i32(s == t)
	goto b
}
func Fn40736(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, c, k, d, e, l, f, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		g = 0
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+12))
	if j == 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	if b < 1 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	if c == 0-k {
		goto d
	}
	d = 1
e:
	return d
a:
	return g
b:
	l = *I(p.Add(a, u(l0)))
	if l != 0 {
		goto f
	}
	f = -1
g:
	g = f
	goto a
c:
	if c != 0 {
		goto h
	}
	e = -1
i:
	return e
d:
	d = -1
	goto e
h:
	e = 1
	goto i
f:
	f = 1
	goto g
}
func Fn40747(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, j, k, l, e, n, o, f, q, r, s, t, d, g i
	var w, x i
	h = m.G0
	b = h - 48
	m.G0 = b
	c = l0 + 8
	Fn40751(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn40441(m, b, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n != o {
		d = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if f != q {
		d = e
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if f != r {
		goto c
	}
	g = 1
d:
	if g == 0 {
		goto e
	}
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = w + 44
	Fn40753(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.G0 = b + 48
	return
a:
	return
b:
	g = d
	goto d
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	d = base.B2i32(s == t)
	goto b
}
func Fn40789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, e, g, h, j, k, l i
	f = m.G0
	d = 32
	c = f - d
	m.G0 = c
	e = l0 + d
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if g != 0 {
		goto b
	}
	Fn40793(m, l1, l0, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = 1
	*B(p.Add(a, v(u(l0))+48)) = b(j)
c:
	m.G0 = c + 32
	return
b:
	Fn40794(m, l1, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn29964(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	return
}
func Fn40970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, e i
	var k, l d
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != g {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = Fn40931(m, b, l1, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	return 0
}
func Fn41656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, h, e, c, j, k, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	b = f
	d = g
b:
	if b == d {
		goto a
	}
	h = b + 4
	e = d
	c = h
c:
	if c != e {
		goto d
	}
	b = h
	d = e
	goto b
a:
	return
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41651(m, l1, j, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+4))
		e = n
		c = c + 4
		goto c
	}
	return
}
func Fn41697(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, h, e, c, j, k, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	b = f
	d = g
b:
	if b == d {
		goto a
	}
	h = b + 4
	e = d
	c = h
c:
	if c != e {
		goto d
	}
	b = h
	d = e
	goto b
a:
	return
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41643(m, l1, j, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+4))
		e = n
		c = c + 4
		goto c
	}
	return
}
func Fn41745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, h, e, c, j, k, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	b = f
	d = g
b:
	if b == d {
		goto a
	}
	h = b + 4
	e = d
	c = h
c:
	if c != e {
		goto d
	}
	b = h
	d = e
	goto b
a:
	return
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41740(m, l1, j, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+4))
		e = n
		c = c + 4
		goto c
	}
	return
}
func Fn41786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, d, h, e, c, j, k, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	b = f
	d = g
b:
	if b == d {
		goto a
	}
	h = b + 4
	e = d
	c = h
c:
	if c != e {
		goto d
	}
	b = h
	d = e
	goto b
a:
	return
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn41732(m, l1, j, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l0))+4))
		e = n
		c = c + 4
		goto c
	}
	return
}
func Fn41885(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, d, f, g i
	e = m.G0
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
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 0
b:
	return l0
c:
	m.ExcPending = 0
	m.G0 = e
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
	return 0
}
func Fn41899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, k, c, f, l, b, g, n, o, h, q i
	var r d
	j = m.G0
	e = j - 16
	m.G0 = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = k
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		b = f
		goto b
	}
	l = Fn41846(m, c, l1)
	a = m.M
	if l == 0 {
		goto c
	}
	b = c
b:
	g = *I(p.Add(a, v(u(l0))+4))
	if b == g {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if o < 0 {
		goto e
	}
	h = b + 12
f:
	Fn41902(m, e, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = r
d:
	m.G0 = e + 16
	return base.B2i32(b != g)
c:
	c = c + 24
	goto a
e:
	h = n
	goto f
g:
	return 0
}
func Fn41916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962936
	b = Fn7941(m, l0+4, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10892444
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = -1
	*J(p.Add(a, v(u(l0))+24)) = -4294967296
	*J(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, u(l0))) = 10892384
	*I(p.Add(a, u(b))) = 10892408
	*I(p.Add(a, v(u(l0))+12)) = 10892428
	return l0
}
func Fn42046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, k i
	var l j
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
		k = 256
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 2))) = h(k)
		*I(p.Add(a, u(b))) = 10899052
		return b
	}
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 304)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42318(m *base.Module, l0 int32, l1 float64, l2 int32) float64 {
	a := m.M
	var n, g, h, k, l, o, b, q, r, s, t, e d
	var w, c, f, x i
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	g = d(1)
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	k = base.F64_mul(l1, h)
	l = d(0.5)
	o = Fn9793(m, base.F64_div(base.F64_sub(g, k), base.F64_add(k, g)), base.F64_mul(h, l))
	a = m.M
	b = base.F64_mul(base.F64_sub(d(1.5707963267948966), n), l)
	w = m.G0
	c = w - 16
	m.G0 = c
	f = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(f) {
		if u(f) < 2146435072 {
			x = Fn11984(m, b, c)
			a = m.M
			r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			t = Fn11988(m, r, s, x&1)
			a = m.M
			e = t
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(f) < 1044381696 {
			e = b
		} else {
			q = Fn11988(m, b, d(0), 0)
			a = m.M
			e = q
		}
	}
	m.G0 = c + 16
	return base.F64_div(e, o)
}
func Fn42415(m *base.Module, l0 int32) {
	a := m.M
	var f, d, b, e, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		b = *I(p.Add(a, v(u(l0))+4))
		if b < 0 {
			c = i(u(0-b)>>1) - d
		} else {
			e = 1
			c = 0 - (d + i(u(b+e)>>(uint(e)%32)))
		}
		*I(p.Add(a, v(u(l0))+8)) = c
		*I(p.Add(a, u(l0))) = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0 - (b + c)
	}
	return
}
func Fn42566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, h, b, k, l, e, n, f, c i
	var o j
	g = m.G0
	d = Fn9012(m, 320)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn41958(m, d, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = 8
		n = m.G0
		f = 16
		c = n - f
		m.G0 = c
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 4609753056924675352
		Fn42315(m, b+e, b+296, c+e)
		a = m.M
		m.G0 = c + f
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10942856
		return b
	}
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, d, 320)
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
func Fn42883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, l, R, x, y, S, T, U, V, f, W, z, A, X, Y, Z d
	var aa, g, ab, ac, n, k, ad, ae, af, ag, b, ah, B, C, ai, aj d
	var ak, al, c, am, an, ao, o, ap, G, e, aq d
	var ar, q, H, as, at, r, I, au, av, s, J, aw, ax, t, K, ay i
	var L, O, P, E, w, F i
	var Q, N j
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ar = m.G0
	q = ar - 16
	m.G0 = q
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto g
	}
	if u(H) < 1044816030 {
		f = d(1)
		goto b
	}
	R = Fn11982(m, l, d(0))
	a = m.M
	f = R
b:
	m.G0 = q + 16
	at = m.G0
	r = at - 16
	m.G0 = r
	I = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(I) {
		goto h
	}
	if u(I) < 1045430272 {
		g = h
		goto c
	}
	W = Fn11985(m, h, d(0), 0)
	a = m.M
	g = W
c:
	m.G0 = r + 16
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(f, g), ab)
	ac = *D(p.Add(a, v(u(l1))+72))
	n = *D(p.Add(a, u(l2)))
	k = *D(p.Add(a, u(l3)))
	av = m.G0
	s = av - 16
	m.G0 = s
	J = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(J) {
		goto i
	}
	if u(J) < 1044381696 {
		b = k
		goto e
	}
	ad = Fn11988(m, k, d(0), 0)
	a = m.M
	b = ad
e:
	m.G0 = s + 16
	ax = m.G0
	t = ax - 16
	m.G0 = t
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto j
	}
	if u(K) < 1044816030 {
		c = d(1)
		goto d
	}
	ah = Fn11982(m, n, d(0))
	a = m.M
	c = ah
d:
	m.G0 = t + 16
	if base.F64_eq(c, c)&base.F64_eq(b, b) != 0 {
		goto k
	}
	e = base.F64_add(b, c)
a:
	aq = *D(p.Add(a, v(u(l1))+96))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(aq, base.F64_sub(e, ac))
	return
g:
	if !(u(H) < 2146435072) {
		f = base.F64_sub(l, l)
		goto b
	}
	as = Fn11984(m, l, q)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	y = *D(p.Add(a, u(q)))
	switch as & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	S = Fn11982(m, y, x)
	a = m.M
	f = S
	goto b
n:
	V = Fn11985(m, y, x, 1)
	a = m.M
	f = V
	goto b
m:
	U = Fn11982(m, y, x)
	a = m.M
	f = base.F64_neg(U)
	goto b
l:
	T = Fn11985(m, y, x, 1)
	a = m.M
	f = base.F64_neg(T)
	goto b
h:
	if !(u(I) < 2146435072) {
		g = base.F64_sub(h, h)
		goto c
	}
	au = Fn11984(m, h, r)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	A = *D(p.Add(a, u(r)))
	switch au & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	X = Fn11985(m, A, z, 1)
	a = m.M
	g = X
	goto c
q:
	aa = Fn11982(m, A, z)
	a = m.M
	g = base.F64_neg(aa)
	goto c
p:
	Z = Fn11985(m, A, z, 1)
	a = m.M
	g = base.F64_neg(Z)
	goto c
o:
	Y = Fn11982(m, A, z)
	a = m.M
	g = Y
	goto c
i:
	if !(u(J) < 2146435072) {
		b = base.F64_sub(k, k)
		goto e
	}
	aw = Fn11984(m, k, s)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	ag = Fn11988(m, ae, af, aw&1)
	a = m.M
	b = ag
	goto e
j:
	if !(u(K) < 2146435072) {
		c = base.F64_sub(n, n)
		goto d
	}
	ay = Fn11984(m, n, t)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	C = *D(p.Add(a, u(t)))
	switch ay & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	ai = Fn11982(m, C, B)
	a = m.M
	c = ai
	goto d
t:
	al = Fn11985(m, C, B, 1)
	a = m.M
	c = al
	goto d
s:
	ak = Fn11982(m, C, B)
	a = m.M
	c = base.F64_neg(ak)
	goto d
r:
	aj = Fn11985(m, C, B, 1)
	a = m.M
	c = base.F64_neg(aj)
	goto d
k:
	Q = base.I64_reinterpret_f64(c)
	L = base.I32_wrap_i64(j(v(Q) >> 32))
	O = base.I32_wrap_i64(Q)
	if L+-1072693248|O == 0 {
		am = Fn11980(m, b)
		a = m.M
		e = am
		goto a
	}
	P = i(u(L)>>30) & 2
	N = base.I64_reinterpret_f64(b)
	E = P | base.I32_wrap_i64(j(v(N)>>63))
	w = base.I32_wrap_i64(j(v(N)>>32)) & 2147483647
	if w|base.I32_wrap_i64(N) != 0 {
		goto u
	}
	switch E {
	default:
		G = b
	case 2:
		goto v
	case 3:
		goto w
	}
f:
	e = G
	goto a
u:
	F = L & 2147483647
	if F|O != 0 {
		goto x
	}
	e = base.F64_copysign(d(1.5707963267948966), b)
	goto a
w:
	e = d(-3.141592653589793)
	goto a
v:
	e = d(3.141592653589793)
	goto a
x:
	if F != 2146435072 {
		goto y
	}
	if w == 2146435072 {
		an = *D(p.Add(a, base.MemoryEA(m, v(u(E<<3)), 9826144, 8)))
		e = an
		goto a
	}
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(E<<3)), 9826176, 8)))
	G = ap
	goto f
y:
	if w == 2146435072 {
		goto z
	}
	if u(w) <= u(F+67108864) {
		goto A
	}
z:
	e = base.F64_copysign(d(1.5707963267948966), b)
	goto a
A:
	if P == 0 {
		goto B
	}
	if u(w+67108864) < u(F) {
		o = d(0)
		goto C
	}
B:
	ao = Fn11980(m, base.F64_abs(base.F64_div(b, c)))
	a = m.M
	o = ao
C:
	switch E {
	default:
		G = o
		goto f
	case 1:
		goto D
	case 2:
		goto E
	case 3:
	}
	e = base.F64_add(base.F64_add(o, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
E:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(o, d(-1.2246467991473532e-16)))
	goto a
D:
	e = base.F64_neg(o)
	goto a
}
func Fn43555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, r, s, b i
	var t j
	_, _ = l, t
	c = Fn43948(m, l0+8, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		b = 1
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	t = m.T0[f].(func(*base.Module, i) j)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
b:
	return b
a:
	return 0
}
func Fn43734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, k, l, n, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = 1
		goto b
	}
	Fn43659(m, b+14, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	d = n
b:
	m.G0 = b + 16
	return d & 1
a:
	return 0
}
func Fn43761(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, h, c, j, k, d i
	if l0 == 0 {
		goto b
	}
	a = l0
c:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 4)))
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1070, 1))))
	if f&1 != 0 {
		goto a
	}
	g = *I(p.Add(b, v(u(a))+120))
	h = *I(p.Add(b, v(u(a))+156))
	if g|h != 0 {
		goto a
	}
	c = *I(p.Add(b, v(u(a))+100))
	if c == 0 {
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 172, 4)))
	if j == 0 {
		goto a
	}
	k = *I(p.Add(b, v(u(a))+436))
	if k <= 5 {
		goto a
	}
	return 1
b:
	return 0
a:
	d = *I(p.Add(b, v(u(a))+4))
	if d != 0 {
		a = d
		goto c
	}
	goto b
	goto b
}
func Fn43904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l i
	Fn43905(m, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if d == 0 {
		goto d
	}
	e = Fn43898(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	switch e {
	case 0:
		goto c
	default:
	case 2:
		goto b
	}
d:
	g = *I(p.Add(a, u(l0)))
	if g != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+24)) = 5
b:
	Fn43830(m, l0+64, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 1
	*B(p.Add(a, v(u(l0))+20)) = b(l)
c:
	return l0
a:
	return 0
e:
	h = Fn43900(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn44059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, e, b, g, h, j, k, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if f != 3 {
		b = 0
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4)))
	if e == 1237 {
		c = 1
		goto a
	}
	b = e
b:
	g = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18385180, 1))))
	if h != 1 {
		c = g
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18385184, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+i(u(b)>>3))), 0, 1))))
	c = i(u(k)>>(uint(b&7)%32)) & 1
a:
	return c
}
func Fn44119(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, e, c, l, f, g, n, o, h, q, r, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1184, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8260, 1))))
	if j != 1 {
		d = 0
		goto b
	}
	e = 0
	c = *I(p.Add(a, v(u(b))+v(k[27])))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = *I(p.Add(a, v(u(c))+4))
	if f < e {
		goto c
	}
	g = f
d:
	if g == 0 {
		d = e
		goto b
	}
	n = Fn45067(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+v(k[27])))
	Fn45068(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn45069(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = n
b:
	return d
c:
	g = l
	goto d
a:
	return 0
}
func Fn44147(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, o, f, q, e, r, g, s, k, t, w, x i
	var c, l, n j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	o = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(q)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	r = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if r&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	s = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = t
	*I(p.Add(a, v(u(k))+8)) = l0
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = n
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = l1
	*J(p.Add(a, v(u(l0))+120)) = n
	*I(p.Add(a, u(l0))) = 9950068
	w = 5
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	x = 1
	*H(p.Add(a, v(u(l0))+103)) = h(x)
	*I(p.Add(a, v(u(l0))+80)) = 17
	return l0
}
func Fn44194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	var h j
	_ = f
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn44642(m, l0, 10)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		f = Fn44643(m, l0)
		a = m.M
		g = m.ExcPending
		if g != 0 {
		} else {
			{
				m.ExcTag = u(e)
				m.ExcVals[0] = v(h)
				m.ExcPending = 1
			}
		}
		return 0
	}
	return l0
}
func Fn44213(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	switch b + -2 {
	case 0:
		goto b
	default:
	case 2:
		goto c
	}
a:
	*I(p.Add(a, v(u(l0))+200)) = 0
	return
b:
	d = *I(p.Add(a, v(u(l0))+136))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 372, 4)))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	Fn9058(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = 0
	*J(p.Add(a, v(u(l0))+288)) = 274877906944
	goto a
c:
	Fn45056(m, l0+172)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		goto a
	}
	return
}
func Fn44281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l, n i
	var o j
	_ = o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 104, 1))))
	if e&1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2448, 4)))
		*I(p.Add(a, v(u(b))+2448)) = f + 1
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6208, 4)))
		o = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, g&63*1680, i(17711336), 8))), base.Ui64(j(1))))
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 7
	l = Fn44212(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	return l
}
func Fn44296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, k, l, n i
	var o j
	_ = o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 104, 1))))
	if e&1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2436, 4)))
		*I(p.Add(a, v(u(b))+2436)) = f + 1
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6208, 4)))
		o = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, g&63*1680, i(17711312), 8))), base.Ui64(j(1))))
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 4
	l = Fn44212(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	return l
}
func Fn44491(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if d != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	c = l0 + -120
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11147704
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-28)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	return c
}
func Fn44630(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn44661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var b, a, c, d, e, f, g, h, k i
	var l j
	_, _ = f, h
	b = m.G0
	a = b - 480
	m.G0 = a
	Fn44341(m, a, l0+-92)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn44662(m, l0, l1, l2, a)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	h = Fn44347(m, a)
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 480
		return
	}
a:
	return
b:
	e = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	f = Fn44347(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	goto a
}
func Fn44724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var o u
	a := m.M
	var d, q, h, r, s, c, j, l, n, e, t, w, x, f, g, y i
	var z, A i
	_, _, _, _ = s, w, z, A
	d = l0 + 240
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if q&15 != 0 {
		goto a
	}
	h = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if r == h {
		goto b
	}
a:
	s = Fn9547(m, d, 0)
	a = m.M
b:
	if l1 == 0 {
		goto c
	}
	c = l1
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 6856, 8))) = 0
	j = 0
	*B(p.Add(a, v(u(c))+1188)) = b(j)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[28]))), 0, 4))) = j
	l = *I(p.Add(a, v(u(c))+v(k[29])))
	if l != 0 {
		c = l
		goto d
	}
c:
	if l2 == 4 {
		goto e
	}
	n = 136
f:
	e = l0 + n
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t != 0 {
		goto g
	}
	w = Fn9521(m, e, -1)
	a = m.M
h:
	A = Fn9550(m, d)
	a = m.M
	return
e:
	n = 188
	goto f
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if x == 0 {
		goto i
	}
	f = e + 8
j:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(g), base.Ui32(g+1)))
	if g != y {
		goto j
	}
	z = Fn9368(m, f, 2147483647)
	a = m.M
i:
	goto h
}
func Fn44744(m *base.Module) int32 {
	a := m.M
	var c, e, f, g, b i
	c = base.AtomicLoad32_8u(m, i(0), i(18380624))
	if c&1 != 0 {
		goto a
	}
	e = Fn8947(m, 18380624)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18380620, 4))) = 64
	Fn8949(m, 18380624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18380620, 4)))
	return b * base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(d(8), base.F64_convert_i32_u(b))))
b:
	return 0
}
func Fn44782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, b, h, d, e i
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901720, 4)))
	c = Fn52209(m, f, l2, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		return 1
	}
	b = Fn9012(m, 12)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = b
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
		e = 4
		*I(p.Add(a, v(u(l1))+4)) = b + e
		*I(p.Add(a, u(b))) = d
		*I(p.Add(a, v(u(b))+4)) = l1 + e
		return 0
	}
a:
	return 0
}
func Fn44862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d i
	var k j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn44873(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = 0
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn44860(m, l0, h)
		a = m.M
		d = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = c
		if d == c {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn44940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d i
	var k j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn44953(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = 0
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn44947(m, l0, h)
		a = m.M
		d = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = c
		if d == c {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn44997(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = c, g
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380735, 1))))
	if -1 < b {
	} else {
		c = 0
		d = *I(p.Add(a, k[30]))
		e = *I(p.Add(a, k[31]))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = i(*S(p.Add(a, k[32])))
	if -1 < f {
	} else {
		g = 0
		h = *I(p.Add(a, k[33]))
		j = *I(p.Add(a, k[34]))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	return
}
func Fn45087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, h, d, j, e, k, l, n, o, f i
	_ = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	b = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	h = base.B2i32(c < b)
	if c < b {
		goto b
	}
	d = l1
c:
	j = *I(p.Add(a, v(u(l1))+4))
	if c < b {
		goto d
	}
	e = c
e:
	k = Fn2778(m, 9486960, 9491600, b, d, e, 1, l0+12, l0+44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		f = 1
		goto f
	}
	n = Fn45088(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
f:
	return f
b:
	d = g
	goto c
d:
	e = j
	goto e
a:
	return 0
}
func Fn45095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, h, d, j, e, k, l, n, o, f i
	_ = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	b = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	h = base.B2i32(c < b)
	if c < b {
		goto b
	}
	d = l1
c:
	j = *I(p.Add(a, v(u(l1))+4))
	if c < b {
		goto d
	}
	e = c
e:
	k = Fn2778(m, 9486960, 9491600, b, d, e, 1, l0+12, l0+44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		f = 1
		goto f
	}
	n = Fn45096(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
f:
	return f
b:
	d = g
	goto c
d:
	e = j
	goto e
a:
	return 0
}
func Fn45159(m *base.Module) int32 {
	a := m.M
	var c, e, f, g, b i
	c = base.AtomicLoad32_8u(m, i(0), i(18381536))
	if c&1 != 0 {
		goto a
	}
	e = Fn8947(m, 18381536)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18381532, 4))) = 64
	Fn8949(m, 18381536)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18381532, 4)))
	return b * base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(d(4), base.F64_convert_i32_u(b))))
b:
	return 0
}
func Fn45161(m *base.Module) int32 {
	a := m.M
	var c, e, f, g, b i
	c = base.AtomicLoad32_8u(m, i(0), i(18381536))
	if c&1 != 0 {
		goto a
	}
	e = Fn8947(m, 18381536)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18381532, 4))) = 64
	Fn8949(m, 18381536)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18381532, 4)))
	return b * base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(d(1), base.F64_convert_i32_u(b))))
b:
	return 0
}
func Fn45188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, k, l, d, b, e, f, g i
	var n j
	h = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, u(l0))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+8)) = c
	Fn45198(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		l = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = h
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if d == 0 {
		} else {
			b = d
			for {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				Fn9058(m, b)
				a = m.M
				if e != 0 {
					b = e
					continue
				}
				break
				break
			}
		}
		f = *I(p.Add(a, u(l0)))
		g = 0
		*I(p.Add(a, u(l0))) = g
		if f == g {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(n)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn45261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, e, z, f, A, o, B, g, C, q, D, c, E, d i
	var r, s, t, h, w, x, y, j, k i
	_, _ = A, C
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		goto d
	}
	n = l0 + 4
	j = n
	k = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = j
	return k
d:
	b = l
b:
	e = b + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	A = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	o = l2
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	C = base.B2i32(g < 0)
	if g < 0 {
		goto g
	}
	q = e
h:
	D = *I(p.Add(a, v(u(e))+4))
	if g < 0 {
		goto i
	}
	c = g
j:
	E = *I(p.Add(a, v(u(l2))+4))
	if f < 0 {
		goto k
	}
	d = f
l:
	if u(c) < u(d) {
		goto m
	}
	r = d
n:
	s = Fn9463(m, o, q, r)
	a = m.M
	if s != 0 {
		h = s
		goto c
	}
	if d == c {
		h = 0
		goto c
	}
	if u(d) < u(c) {
		goto o
	}
	t = 1
p:
	h = t
c:
	w = 0
	if -1 < base.I32_extend8_s(base.B2i32(w < h)-base.B2i32(h < w)) {
		goto q
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x != 0 {
		b = x
		goto b
	}
	j = b
	k = b
	goto a
r:
	j = b
	k = b + 4
	goto a
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if y != 0 {
		b = y
		goto b
	}
	goto r
e:
	o = z
	goto f
g:
	q = B
	goto h
i:
	c = D
	goto j
k:
	d = E
	goto l
m:
	r = c
	goto n
o:
	t = -1
	goto p
}
func Fn45377(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, q, r, s, t, w, x i
	var g, c, y i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -56
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+44))
				k = *I(p.Add(a, v(u(b))+52))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+39)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(b))+28))
				o = *I(p.Add(a, v(u(b))+36))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			q = i(*S(p.Add(a, v(u(b))+23)))
			if -1 < q {
			} else {
				r = *I(p.Add(a, v(u(b))+12))
				s = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, r, s&2147483647)
				a = m.M
			}
			t = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < t {
			} else {
				w = *I(p.Add(a, u(b)))
				x = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, w, x&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, y-c)
		a = m.M
	}
	return l0
}
func Fn45380(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, h, g, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		goto a
	}
	e = d
b:
	f = e + -72
	*I(p.Add(a, v(u(l0))+8)) = f
	Fn45324(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if c != g {
		e = g
		goto b
	}
a:
	b = *I(p.Add(a, u(l0)))
	if b == 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, b, j-b)
	a = m.M
d:
	return l0
c:
	return 0
}
func Fn45452(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11016868
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	f = *I(p.Add(a, v(u(l0))+64))
	Fn9058(m, f)
	a = m.M
	g = *I(p.Add(a, v(u(l0))+56))
	Fn9058(m, g)
	a = m.M
	h = *I(p.Add(a, v(u(l0))+48))
	Fn9058(m, h)
	a = m.M
	j = Fn45449(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
b:
	return 0
}
func Fn45508(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, x, y, z, d, A, C, D, E, F, G j
	var f, h, H, k, g, l, n, K, c, o, q, r, s, t, w i
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = e
	f = 0
	*I(p.Add(a, v(u(l0))+40)) = f
	*I(p.Add(a, v(u(l0))+12)) = 5
	*B(p.Add(a, v(u(l0))+8)) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = f
	*I(p.Add(a, u(l0))) = 11017148
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 1))) = b(f)
	h = 16
	H = m.G0
	k = 32
	g = H - k
	l = g + h
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = e
	w = 24
	n = g + w
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = e
	x = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = x
	y = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = y
	z = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = z
	*I(p.Add(a, v(u(l0))+92)) = 0
	K = m.G0
	c = K - 48
	o = c + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = d
	q = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	r = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = d
	s = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	t = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	A = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = A
	C = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = D
	E = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = E
	F = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 8))) = F
	G = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 8))) = G
	return l0
}
func Fn45540(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, q, r, s, t, w, x i
	var g, c, y i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -64
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+44))
				k = *I(p.Add(a, v(u(b))+52))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+39)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(b))+28))
				o = *I(p.Add(a, v(u(b))+36))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			q = i(*S(p.Add(a, v(u(b))+23)))
			if -1 < q {
			} else {
				r = *I(p.Add(a, v(u(b))+12))
				s = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, r, s&2147483647)
				a = m.M
			}
			t = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < t {
			} else {
				w = *I(p.Add(a, u(b)))
				x = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, w, x&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, y-c)
		a = m.M
	}
	return l0
}
func Fn45620(m *base.Module, l0 int32) {
	a := m.M
	var o, b, c, d, e, f, g, h, j, k, l, q, n i
	o = m.G0
	b = o - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
	} else {
		e = d
		for {
			f = e + -12
			*I(p.Add(a, v(u(l0))+8)) = f
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
			g = b + 12
			h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			if j == 0 {
			} else {
				Fn14958(m, h, j)
				a = m.M
				k = *I(p.Add(a, u(g)))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
				Fn9018(m, l, q-l)
				a = m.M
			}
			n = *I(p.Add(a, v(u(l0))+8))
			if c != n {
				e = n
				continue
			}
			break
			break
		}
	}
	m.G0 = b + 16
	return
}
func Fn45644(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, g, h, n, j, c, l, o, q i
	_, _ = o, q
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5244, 4)))
	if e == d {
		c = d
		goto a
	}
	f = 0
	b = e
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = 0
	Fn23927(m, h, b, 1, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = f + 1
	if g != 0 {
		f = j
		b = g
		goto b
	}
	c = j
a:
	l = 0
	*I(p.Add(a, v(u(l0))+v(k[35]))) = l
	o = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(17704320), 4))), base.Ui32(c)))
	q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(5252), 4))), base.Ui32(c)))
	return
c:
	return
}
func Fn45657(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, c, k, d, l, e, n, f, o, q i
	_ = g
	g = Fn52159(m, l0, 0, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(u(j+31)>>3) & 536870908
	if c == 0 {
	} else {
		k = *I(p.Add(a, u(l0)))
		base.MemoryFill(m, k, i(255), c)
	}
	d = *I(p.Add(a, u(l0)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = 254
	n = l & e
	*B(p.Add(a, u(d))) = b(n)
	f = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	q = o & e
	*B(p.Add(a, v(u(f))+1)) = b(q)
	return
}
func Fn45712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, l, n, o, q, c i
	b = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d < b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1512, 4)))
	f = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, l1, 0, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		c = b
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+8))
	if k < 13 {
		c = b
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l1, 12, l0+1516)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = o
a:
	return c
b:
	return 0
}
func Fn45778(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, a, b, d, e, f, g, h, k, l i
	var n j
	_, _ = g, k
	c = m.G0
	a = c - 288
	m.G0 = a
	b = Fn43690(m, a, l2, -1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn45779(m, l0, b, l1)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	k = Fn43695(m, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = a + 288
	return
b:
	f = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = Fn43695(m, b)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn45849(m *base.Module) {
	a := m.M
	var f, b, g, c, h, d, j, l, e, n i
	_, _ = l, n
	f = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	if b == 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6321, 1))))
	if g != 1 {
		goto a
	}
	c = b + 3128
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if h&15 != 0 {
		goto b
	}
	d = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if j == d {
		goto c
	}
b:
	l = Fn9547(m, c, 0)
	a = m.M
c:
	e = 0
	*I(p.Add(a, v(u(b))+v(k[36]))) = e
	*I(p.Add(a, v(u(b))+v(k[37]))) = e
	n = Fn9550(m, c)
	a = m.M
a:
	return
}
func Fn45883(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, e, f, j, k, l, n, b i
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if g != 64 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+1184))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14180, 4)))
	if h == 0 {
		b = c
		goto a
	}
	e = 0
	f = Fn8999(m, d, 11017748, 11017924, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 14180, 4)))
	l = Fn45878(m, k, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6280, 4))) = 4
	b = 1
a:
	return b
b:
	return 0
}
func Fn45887(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, j, d i
	e = m.G0
	b = 32
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[38]))), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[39]))), 0, 4)))
	m.T0[c].(func(*base.Module, i))(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	d = b + -16
	if d != 0 {
		b = d
		goto a
	}
	return
c:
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
	return
}
func Fn45910(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, c, d, e, a, k, l, n, f, g i
	var o j
	_ = k
	h = m.G0
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == 0 {
		g = c
		goto a
	}
	d = l1 * 56
	e = d
	a = c
b:
	k = Fn45921(m, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = e + -56
	if f != 0 {
		e = f
		a = a + 56
		goto b
	}
	g = c + d
a:
	*I(p.Add(b, v(u(l0))+4)) = g
	return
c:
	n = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = a
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	return
}
func Fn45923(m *base.Module) int32 {
	a := m.M
	var c, e, f, g, b i
	c = base.AtomicLoad32_8u(m, i(0), i(18385252))
	if c&1 != 0 {
		goto a
	}
	e = Fn8947(m, 18385252)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385248, 4))) = 64
	Fn8949(m, 18385252)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385248, 4)))
	return b * base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(d(4), base.F64_convert_i32_u(b))))
b:
	return 0
}
func Fn45927(m *base.Module) int32 {
	a := m.M
	var c, e, f, g, b i
	c = base.AtomicLoad32_8u(m, i(0), i(18385252))
	if c&1 != 0 {
		goto a
	}
	e = Fn8947(m, 18385252)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385248, 4))) = 64
	Fn8949(m, 18385252)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385248, 4)))
	return b * base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(d(4), base.F64_convert_i32_u(b))))
b:
	return 0
}
func Fn46181(m *base.Module, l0 int32) {
	a := m.M
	var k, d, e, f, b, g, h, c, l, n, o, q, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if k == d {
		goto a
	}
	e = 0
	f = d
	b = e
	g = e
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+b)), 0, 4)))
	c = g + 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, h, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, u(l0)))
	if u(c) < u((q-j)>>2) {
		f = j
		b = b + 4
		g = c
		goto b
	}
a:
	return
c:
	return
}
func Fn46406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, l, aC, aD, z, n, aE, X, e, c, b, f, Y, Z, aa, A i
	var ab, ac, ad, aF, C, o, ae, D, q, E, r, aG, af, F, G, s i
	var H, J, t, aH, ag, ah, K, d, g, ai, L, aj, N, O, ak, aI i
	var al, k, w, x, P, am, aJ, Q, an, R, aK, ao, T, aL, ap, y i
	var aq, ar, V, as, aM, at i
	var aN, au, av, aw, ax, W, ay, az, aA, h j
	aB = m.G0
	l = aB - 16
	m.G0 = l
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if aD < 0 {
		goto l
	}
	z = l0
m:
	n = l + 12
	aE = m.G0
	X = aE - 16
	e = z
n:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if c == 9 {
		goto d
	}
	if c == 32 {
		goto d
	}
	if c == 0 {
		goto o
	}
	b = e + 65535
	f = X + 12
	if c != 45 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = -1
	Y = e + 1
	if Y == b {
		y = f
		goto c
	}
	A = Y
	ab = 8
	ac = 368547758
	ad = 92233720
q:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	C = aF
	o = A
	ae = ab
	D = ac
	q = ad
r:
	if C&255 != 48 {
		goto s
	}
	E = o
t:
	r = E + 1
	if r != b {
		goto u
	}
	V = 0
	as = b
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = as
	if c == 45 {
		goto w
	}
	aA = base.I64_extend_i32_u(V)
x:
	h = aA
a:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	at = base.B2i32(4294967295 < v(h)) | base.B2i32(aM != 0)
	if at != 0 {
		goto y
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(h)
y:
	m.G0 = l + 16
	return at
l:
	z = aC
	goto m
e:
	V = aq
	as = ar
	goto v
b:
	*I(p.Add(a, u(n))) = 34
	if c == 45 {
		goto z
	}
	az = -1
A:
	h = az
	goto a
f:
	h = ay
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 33
	ay = 0
	goto f
o:
	y = X + 12
	goto c
d:
	e = e + 1
	goto n
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	Z = i(*B(p.Add(a, u(e))))
	if Z != 43 {
		C = Z
		o = e
		ae = 15
		D = 737095516
		q = 184467440
		goto r
	}
	aa = e + 1
	if aa == b {
		y = f
		goto c
	}
	A = aa
	ab = 15
	ac = 737095516
	ad = 184467440
	goto q
g:
	if u(b) < u(G) {
		goto B
	}
	H = G
C:
	if s == H {
		d = F
		g = s
		goto D
	}
	J = F
	t = s
E:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ag = (aH + -48) & 255
	if 9 < u(ag) {
		aq = J
		ar = t
		goto e
	}
	ah = J*10 + ag
	K = t + 1
	if K != H {
		J = ah
		t = K
		goto E
	}
	d = ah
	g = K
D:
	if g == b {
		aq = d
		ar = g
		goto e
	}
	ai = g + 9
	if u(b) < u(ai) {
		goto F
	}
	L = ai
G:
	aj = 0
	N = aj
	O = aj
H:
	ak = g + N
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	al = (aI + -48) & 255
	if 9 < u(al) {
		P = ak
		am = O
		goto I
	}
	k = O*10 + al
	w = N + 1
	x = g + w
	if x != L {
		N = w
		O = k
		goto H
	}
	if L != b {
		goto J
	}
	if w == 9 {
		goto h
	}
	P = x
	am = k
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = P
	aN = j(*U(p.Add(a, base.MemoryEA(m, v(u((P-g)<<2)), 14720672, 4))))
	au = aN*base.I64_extend_i32_u(d) + base.I64_extend_i32_u(am)
	if c == 45 {
		goto K
	}
	av = au
L:
	h = av
	goto a
s:
	af = C + -48
	if 9 < u(af&255) {
		y = f
		goto c
	}
	F = af & 255
	G = o + 9
	s = o + 1
	goto g
M:
	F = 0
	G = E + 10
	s = r
	goto g
u:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aG == 48 {
		E = r
		goto t
	}
	goto M
B:
	H = b
	goto C
F:
	L = b
	goto G
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = R
	W = base.I64_extend_i32_u(k)*10 + base.I64_extend_i32_u(d)*10000000000 + base.I64_extend_i32_u(Q)&255
	if c != 45 {
		ay = W
		goto f
	}
	if 9223372036854775808 < v(W) {
		goto b
	}
	h = 0 - W
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = x
	aw = base.I64_extend_i32_u(d)*1000000000 + base.I64_extend_i32_u(k)
	if c == 45 {
		goto N
	}
	ax = aw
O:
	h = ax
	goto a
J:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	Q = aJ + -48
	if 9 < u(Q&255) {
		goto h
	}
	an = g + w
	R = an + 1
	if R == b {
		goto i
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	ao = aK + -48
	if 9 < u(ao&255) {
		goto i
	}
	T = an + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = T
	if T == b {
		goto P
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if u((aL+-48)&255) < 10 {
		goto b
	}
	if u(d) <= u(q) {
		goto j
	}
	goto b
K:
	av = 0 - au
	goto L
j:
	ap = ao + Q*10
	if d != q {
		goto k
	}
	if u(D) < u(k) {
		goto b
	}
	if k != D {
		goto k
	}
	if u(ae) < u(ap&255) {
		goto b
	}
k:
	h = base.I64_extend_i32_u(k)*100 + base.I64_extend_i32_u(d)*100000000000 + base.I64_extend_i32_u(ap)&255
	goto a
P:
	if u(q) < u(d) {
		goto b
	}
	goto j
N:
	ax = 0 - aw
	goto O
z:
	az = j(-9223372036854775807 - 1)
	goto A
w:
	aA = base.I64_extend_i32_s(0 - V)
	goto x
}
func Fn46621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, h, k, l, n, e, d, o, q, r i
	var s j
	_ = k
	f = m.G0
	c = Fn9012(m, 44)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	k = Fn46614(m, c+16, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = r
	return
a:
	return
b:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	e = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = e
	if d == e {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if o != 1 {
		goto d
	}
	Fn46609(m, d+16)
	a = m.M
d:
	Fn9018(m, d, 44)
	a = m.M
c:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn46900(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, b, d, f, c, g, h, j i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = Fn46901(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + h
	Fn46851(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn46954(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, b, d, f, c, g, h, j i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = Fn46955(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + h
	Fn46851(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn46965(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, b, d, f, c, g, h, j i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = Fn46966(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + h
	Fn46851(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn46977(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, b, d, f, c, g, h, j i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = Fn46978(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + h
	Fn46851(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn47854(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j, k, l, n, o, q i
	_, _, _, _ = g, k, l, o
	d = m.G0
	b = 18388452
	e = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if e&15 != 0 {
		goto b
	}
	c = 0
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if f == c {
		goto c
	}
b:
	g = Fn9547(m, b, 0)
	a = m.M
c:
	Fn47086(m, 18388412)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	j = 18388452
	k = Fn9550(m, j)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, 18388452, 0, 4)))
	o = Fn47087(m, 18388412)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
d:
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
	return
}
func Fn48852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, t, k, b, c, e, f, l, g, n, o, d, q, r, h, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = l1 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k != 0 {
		b = k
	} else {
		b = j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	*I(p.Add(a, v(u(l0))+4)) = b
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		if c != 0 {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			if b != e {
				o = 0
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = o
				if e == o {
					h = c
				} else {
					d = e
					for {
						q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
						if q != 0 {
							d = q
							continue
						}
						r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
						if r != 0 {
							d = r
							continue
						}
						break
						break
					}
					h = d
				}
			} else {
				*I(p.Add(a, u(c))) = 0
				f = c
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
					if l == 0 {
						h = f
						break
					}
					g = l
					for {
						n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if n != 0 {
							g = n
							continue
						}
						break
						break
					}
					f = g
					continue
					break
				}
			}
			s = h
		} else {
			s = 0
		}
		*I(p.Add(a, v(u(l0))+4)) = s
	}
	return l0
}
func Fn48854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, e, z, f, A, o, B, g, C, q, D, c, E, d i
	var r, s, t, h, w, x, y, j, k i
	_, _ = A, C
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		goto d
	}
	n = l0 + 4
	j = n
	k = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = j
	return k
d:
	b = l
b:
	e = b + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	A = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	o = l2
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	C = base.B2i32(g < 0)
	if g < 0 {
		goto g
	}
	q = e
h:
	D = *I(p.Add(a, v(u(e))+4))
	if g < 0 {
		goto i
	}
	c = g
j:
	E = *I(p.Add(a, v(u(l2))+4))
	if f < 0 {
		goto k
	}
	d = f
l:
	if u(c) < u(d) {
		goto m
	}
	r = d
n:
	s = Fn9463(m, o, q, r)
	a = m.M
	if s != 0 {
		h = s
		goto c
	}
	if d == c {
		h = 0
		goto c
	}
	if u(d) < u(c) {
		goto o
	}
	t = 1
p:
	h = t
c:
	w = 0
	if -1 < base.I32_extend8_s(base.B2i32(w < h)-base.B2i32(h < w)) {
		goto q
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x != 0 {
		b = x
		goto b
	}
	j = b
	k = b
	goto a
r:
	j = b
	k = b + 4
	goto a
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if y != 0 {
		b = y
		goto b
	}
	goto r
e:
	o = z
	goto f
g:
	q = B
	goto h
i:
	c = D
	goto j
k:
	d = E
	goto l
m:
	r = c
	goto n
o:
	t = -1
	goto p
}
func Fn49979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, d, f, g, h, b, k, l i
	var n j
	_ = f
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, u(l0))) = 11021644
	c = l0 + 8
	*I(p.Add(a, v(u(l0))+4)) = c
	d = l0 + 4
	f = Fn48792(m, l0+16, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if b == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46564(m, d, k)
			a = m.M
			l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46564(m, d, l)
			a = m.M
			Fn46582(m, b+16)
			a = m.M
			Fn9018(m, b, 40)
			a = m.M
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(n)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	return l0
}
func Fn50366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, l, c, n, o, q, r, s, t, w i
	var x i
	var y j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-28)), 0, 4)))
	b = l0 + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	y = m.T0[g].(func(*base.Module, i) j)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-48)), 0, 4)))
	c = b + l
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
func Fn50687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, e, k, l, n, o, q, r, b i
	var s, t d
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 1 {
		b = c
		goto a
	}
	e = 8
	k = Fn50686(m, l0+e, l1+e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		b = c
		goto a
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	if base.F64_ne(s, t) != 0 {
		b = c
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 1))))
	if n != o {
		b = c
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 121, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 121, 1))))
	b = base.B2i32(q == r)
a:
	return b
b:
	return 0
}
func Fn51319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn8999(m, l1, 11105116, 11107924, -1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn46205(m, l0+388, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn51303(m, l0, d, h)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
}
func Fn51504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = b, h
	b = Fn46689(m, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn48765(m, l2, l0+8, 265285, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn48764(m, l2, l0+12, 399297, 8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn48767(m, l2, l0+24, 537621, 15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = g + -8
	h = Fn48911(m, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn51573(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, g, c, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -48
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+32))
				Fn9058(m, j)
				a = m.M
			}
			k = i(*S(p.Add(a, v(u(b))+19)))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(b))+8))
				Fn9058(m, l)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, n-c)
		a = m.M
	}
	return l0
}
func Fn52078(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var b, d, e, f, g, c, h, k, l, n, o, q i
	var r j
	_, _ = f, l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	f = m.T0[e].(func(*base.Module, i, j) i)(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if c == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	l = m.T0[k].(func(*base.Module, i, j) i)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *I(p.Add(a, v(u(l0))+132))
	r = Fn52220(m, o, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return r
	}
a:
	return 0
}
func Fn52140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, t, b, c, j, k, l, d, e, n, o, f, g, w, q, x i
	var r, s, y, z i
	h = 0
	t = m.G0
	b = t - 528
	m.G0 = b
	c = b + 16
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if j == h {
		f = h
	} else {
		k = 0
		l = j
		d = l1
		for {
			if l&255 == 47 {
				e = d
			} else {
				e = k
			}
			n = d + 1
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			if o != 0 {
				k = e
				l = o
				d = n
				continue
			}
			break
			break
		}
		f = e
	}
	if f != 0 {
		g = f - l1 + 1
	} else {
		g = 0
	}
	w = Fn52068(m, c, l1, l1+g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = w - c
	q = l1 + g
	x = Fn9478(m, q)
	a = m.M
	r = Fn9485(m, q, 46, x+1)
	a = m.M
	if r != 0 {
		s = r
	} else {
		s = 9359917
	}
	y = Fn52070(m, l0, l0, c, s, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	m.G0 = b + 528
	return y
}
func Fn52235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, g, c, h, d i
	var k, l j
	e = m.G0
	a = e - 144
	m.G0 = a
	f = Fn9214(m, l0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	c = 0
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	d = base.B2i32(f == c) & base.B2i32(h&57344 == 40960)
	if l1 == c {
	} else {
		if d != 0 {
		} else {
			k = *J(p.Add(b, u(a)))
			*J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
			l = *J(p.Add(b, v(u(a))+8))
			*J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8))) = l
		}
	}
	m.G0 = a + 144
	return d
}
func Fn52365(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g i
	_, _ = c, f
	b = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18401000, 4))) = 18401004
	*J(p.Add(a, base.MemoryEA(m, 0, 18401004, 8))) = 0
	c = Fn9255(m, 22577, b, 1024)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18401012, 4))) = 18401016
	*J(p.Add(a, base.MemoryEA(m, 0, 18401016, 8))) = 0
	f = Fn9255(m, 22578, e, 1024)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn52387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, o, q, r, c i
	_ = l
	if 2 < l0 {
		c = 1
		goto b
	}
	d = 0
	e = Fn52386(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == l0 {
		c = d
		goto b
	}
	g = Fn52388(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = d
		goto b
	}
	j = Fn2553(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn52388(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2562(m, j, l1, 511)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 511, 1))) = b(q)
	Fn2549(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 1
b:
	return c
a:
	return 0
}
func Fn52434(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
	} else {
		b = d
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if c == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
				f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
				Fn9018(m, c, f-c)
				a = m.M
			}
			Fn9018(m, b, 16)
			a = m.M
			if e != 0 {
				b = e
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 0
	return
}
func Fn52448(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	_ = f
	c = m.G0
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, 512737, 71)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	Fn9018(m, l0, 8)
	a = m.M
a:
	return
c:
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
func Fn52453(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	_ = f
	c = m.G0
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, 512737, 71)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	Fn9018(m, l0, 12)
	a = m.M
a:
	return
c:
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
func Fn52520(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	_ = f
	c = m.G0
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, 512737, 71)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	Fn9018(m, l0, 8)
	a = m.M
a:
	return
c:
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
func Fn52525(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	_ = f
	c = m.G0
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, 512737, 71)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	Fn9018(m, l0, 12)
	a = m.M
a:
	return
c:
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
func Fn52531(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, b, c, l, d, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11144352
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 63, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+52))
		g = *I(p.Add(a, v(u(l0))+60))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+51)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+40))
		k = *I(p.Add(a, v(u(l0))+48))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	b = l0 + 16
	c = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn52466(m, b, l)
	a = m.M
	d = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = c
	if d == c {
	} else {
		n = *I(p.Add(a, v(u(b))+4))
		Fn9018(m, d, n<<2)
		a = m.M
	}
	return l0
}
func Fn52533(m *base.Module) {
	a := m.M
	var d, f, b, g, h, j, e, c, l, n, o i
	_ = o
	d = 18402916
	f = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18402920, 4)))
	if b == f {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn52534(m, d, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn52534(m, d, h)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	j = 0
	*I(p.Add(a, k[40])) = 18402920
	*J(p.Add(a, base.MemoryEA(m, 0, 18402920, 8))) = 0
	e = 18402928
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18402932, 4)))
	if c == j {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn52535(m, e, l)
		a = m.M
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn52535(m, e, n)
		a = m.M
		Fn9018(m, c, 24)
		a = m.M
	}
	o = 0
	*I(p.Add(a, k[41])) = 18402932
	*J(p.Add(a, base.MemoryEA(m, 0, 18402932, 8))) = 0
	return
}
func Fn52539(m *base.Module, l0 int32) int32 {
	var w u
	a := m.M
	var h, l, n, e, o, k, x, c, q, r, s, y, z, b, A, f i
	var t, d, g j
	_ = x
	h = 1
	if l0 == 0 {
		f = h
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18402932, 4)))
	if n == l {
		b = l
		goto b
	}
	e = n
	o = 18402932
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	x = base.B2i32(u(k) < u(l0))
	if u(k) < u(l0) {
		goto d
	}
	c = e
e:
	if u(k) < u(l0) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	s = 0
	if c == 18402932 {
		b = s
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l0) < u(y) {
		b = s
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = z
b:
	if b == 0 {
		f = h
		goto a
	}
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, b, i(8), 8)))))
	if t == 0 {
		f = h
		goto a
	}
	d = t
h:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	g = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, b, i(8), 8))), base.Ui64(d), base.Ui64(d+-1)))
	A = base.B2i32(g == d)
	if g == d {
		goto i
	}
	if g != 0 {
		d = g
		goto h
	}
i:
	f = A ^ 1
a:
	return f
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn52556(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g i
	_, _ = c, f
	b = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18402916, 4))) = 18402920
	*J(p.Add(a, base.MemoryEA(m, 0, 18402920, 8))) = 0
	c = Fn9255(m, 22651, b, 1024)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18402928, 4))) = 18402932
	*J(p.Add(a, base.MemoryEA(m, 0, 18402932, 8))) = 0
	f = Fn9255(m, 22652, e, 1024)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn52658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var b, a, c, d, e, f, g, h, k i
	var l j
	_, _ = f, h
	b = m.G0
	a = b - 480
	m.G0 = a
	Fn44341(m, a, l0+-92)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn52659(m, l0, l1, l2, a)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	h = Fn44347(m, a)
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 480
		return
	}
a:
	return
b:
	e = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	f = Fn44347(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	goto a
}
func Fn52713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, w, x, y, e, W, z, A, f, B, C, b, c, D, E i
	var F, G, H, g, X, J, K, h, j, L, N, O, k, P, Y, Q i
	var R, l, S, Z, n, T, d, U, aa, o, q, r, ab, V i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != -1 {
		B = s
	} else {
		t = 0
		w = *I(p.Add(a, v(u(l0))+8))
		x = *I(p.Add(a, v(u(l0))+12))
		if w == x {
			f = t
		} else {
			y = t
			e = w
			for {
				W = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
				z = W + y
				A = e + 12
				if A != x {
					y = z
					e = A
					continue
				}
				break
				break
			}
			f = z
		}
		*I(p.Add(a, v(u(l0))+16)) = f
		B = f
	}
	C = B + l1
	b = l0 + 4
	c = l0 + 20
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if D != -1 {
		j = D
	} else {
		E = 0
		F = *I(p.Add(a, v(u(b))+4))
		G = *I(p.Add(a, v(u(b))+8))
		if F == G {
			h = E
		} else {
			H = E
			g = F
			for {
				X = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
				J = X + H
				K = g + 12
				if K != G {
					H = J
					g = K
					continue
				}
				break
				break
			}
			h = J
		}
		*I(p.Add(a, v(u(b))+12)) = h
		j = h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if L != -1 {
		S = L
	} else {
		N = *I(p.Add(a, v(u(c))+4))
		O = *I(p.Add(a, v(u(c))+8))
		if N != O {
			k = N
			P = 0
			for {
				Y = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
				Q = Y + P
				R = k + 12
				if R != O {
					k = R
					P = Q
					continue
				}
				break
				break
			}
			l = Q
		} else {
			l = 0
		}
		*I(p.Add(a, v(u(c))+12)) = l
		S = l
	}
	Z = Fn24215(m, b, c)
	a = m.M
	n = Z + j
	T = S + j
	if u(T) < u(C) {
		d = T
	} else {
		d = C
	}
	if u(n) <= u(d) {
		q = n
	} else {
		U = n
		for {
			aa = Fn24216(m, b, c)
			a = m.M
			o = U - aa
			if u(d) < u(o) {
				U = o
				continue
			}
			break
			break
		}
		q = o
	}
	if u(d) <= u(q) {
	} else {
		r = q
		for {
			ab = Fn24217(m, b, c, d-r)
			a = m.M
			V = ab + r
			if u(V) < u(d) {
				r = V
				continue
			}
			break
			break
		}
	}
	return
}
func Fn52813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, j, e, f, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if h&1 != 0 {
		d = 4
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 432, 4)))
		if b&4096 != 0 {
			c = 2
		} else {
			c = i(u(b)>>11) & 4
		}
		d = c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))) = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 348, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 352, 4)))
	if e == 1 {
		f = 2
	} else {
		f = 0
	}
	if e == 2 {
		g = 4
	} else {
		g = f
	}
	*I(p.Add(a, v(u(l0))+228)) = g
	return
}
func Fn52815(m *base.Module, l0 int32) {
	a := m.M
	var f, e, j, o, q, r, k, s, l, g, t, w, c, d, x, y i
	var n, z, h, A i
	_ = A
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	e = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 49, 1))))
	if o&128 != 0 {
		c = e
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 412, 1))))
	if q != 0 {
		c = e
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 264, 4)))
	if k != 0 {
		g = k
		goto c
	}
	s = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	if l == 0 {
		goto d
	}
	g = l
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 5848, 4)))
	if t != 0 {
		c = e
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6048, 1))))
	if w != 0 {
		c = e
		goto a
	}
d:
	c = 0
a:
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 239, 1))))
	if x != 1 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4)))
	if y != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4)))
	if n == 0 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6321, 1))))
	if z != 0 {
		goto b
	}
e:
	h = 0
	*B(p.Add(a, v(u(d))+239)) = b(h)
	*I(p.Add(a, v(u(d))+240)) = h
	A = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18426988), 4))), base.Ui32(i(1))))
b:
	return
}
func Fn52821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, g, z, A, h, C, l, D, c, e, E, n, o, F, G, H i
	var K, L, N, q, r, O, P, Q, s, R, t, S, d, f, T, w i
	var x, U, V, W, X, Y i
	var Z, aa j
	y = m.G0
	g = y - 16
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4604, 4)))
	A = *I(p.Add(a, v(u(l1))+v(k[42])))
	if A < 0 {
		h = z
	} else {
		h = l1 + 4604
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = h + C*36
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l+0)), 12, 4)))
	if D != 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
		e = l + 8
		E = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(E)
		*I(p.Add(a, v(u(e))+4)) = l0
		n = c + 16
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		if o == e {
		} else {
			*I(p.Add(a, u(e))) = o
		}
		*I(p.Add(a, u(n))) = e
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
		if F != 0 {
		} else {
			G = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(c+0)), 8, 1))) = b(G)
		}
		H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
		if H != -1 {
		} else {
			*I(p.Add(a, v(u(c))+40)) = 1
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = 20
			Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6184, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = 7235411361152596301
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = Z
			K = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
			*I(p.Add(a, v(u(c))+60)) = K
		}
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 225, 1))))
	if L != 0 {
	} else {
		N = i(*B(p.Add(a, v(u(l1))+1442)))
		if N&24 == 0 {
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 4)))
			r = 1
			*I(p.Add(a, v(u(l1))+v(k[21]))) = q | r
			O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6232, 1))))
			if O != r {
			} else {
				*I(p.Add(a, v(u(l1))+v(k[21]))) = q | 8193
			}
			P = *I(p.Add(a, v(u(l1))+v(k[43])))
			Q = *I(p.Add(a, v(u(l1))+v(k[42])))
			if Q < 0 {
				s = P
			} else {
				s = l1 + 4604
			}
			R = *I(p.Add(a, v(u(l0))+8))
			t = s + R*36
			S = *I(p.Add(a, base.MemoryEA(m, v(u(t+12)), 12, 4)))
			if S != 0 {
			} else {
				d = *I(p.Add(a, v(u(l1))+v(k[44])))
				f = t + 20
				T = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))) = b(T)
				*I(p.Add(a, v(u(f))+4)) = l0
				w = d + 32
				x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
				if x == f {
				} else {
					*I(p.Add(a, u(f))) = x
				}
				*I(p.Add(a, u(w))) = f
				U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
				if U != 0 {
				} else {
					V = 1
					*B(p.Add(a, base.MemoryEA(m, v(u(d+16)), 8, 1))) = b(V)
				}
				W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
				if W != -1 {
				} else {
					*I(p.Add(a, v(u(d))+40)) = 1
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 8))) = 20
					aa = *J(p.Add(a, v(u(l1))+v(k[45])))
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 8))) = 7235411361152596301
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = aa
					X = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
					*I(p.Add(a, v(u(d))+60)) = X
				}
			}
		}
	}
	Y = 1
	*B(p.Add(a, v(u(l2))+225)) = b(Y)
	m.G0 = g + 16
	return
}
func Fn52909(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 384, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4)))
	if f != 12231 {
		goto b
	}
	Fn57561(m, c+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1145, 1))) = b(h)
	*J(p.Add(a, u(c))) = 0
a:
	j = 0
	*B(p.Add(a, v(u(l0))+257)) = b(j)
	*I(p.Add(a, v(u(l0))+276)) = 64
	Fn14793(m, l0+472)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
c:
	return 0
}
func Fn52910(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, d, g, h, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 1
	if u(c) < 15 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 12899
	d = 0
	Fn52178(m, 1178, d, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = d
c:
	m.G0 = a + 16
	return e
a:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(c<<2)), 11150472, 4)))
	e = h
	goto c
b:
	return 0
}
func Fn52953(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, k, l, d, e, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4)))
	if u(f) <= 1017 {
		g = *I(p.Add(a, u(l0)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 372, 4)))
		k = Fn52954(m, g, h, j)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		if k == 0 {
			d = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = d
			e = *I(p.Add(a, v(u(l0))+4))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 428, 4)))
			*I(p.Add(a, v(u(e))+428)) = n + 1
			return d
		}
		return 124
	}
	return 185
}
func Fn53001(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 1))))
		if e&1 == 0 {
			Fn58989(m, 460164, 518332, 17148)
			a = m.M
			g = m.ExcPending
			if g != 0 {
				return d(0)
			}
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
			return base.F64_convert_i32_u(f)
		}
	} else {
		h = *J(p.Add(a, v(u(l0))+48))
		return base.F64_add(base.F64_mul(base.F64_convert_i64_u(h), d(0.000244140625)), d(2))
	}
}
func Fn53262(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l i
	_ = d
	Fn8032(m, l0+20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = base.AtomicFence(m)
	b = 0
	e = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(18517124), 4))), base.Ui32(i(1))))
	if e <= b {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14844844, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	m.T0[g].(func(*base.Module))(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j == 0 {
		goto c
	}
	Fn61459(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	return
a:
	return
b:
	Fn58989(m, 1084101, 340155, 225)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53263(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, b, g, h, j, k, l i
	d = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400900, 1))))
	if e == d {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn61427(m, c, f, l0, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 8))) = 0
d:
	h = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(h+544)), 0, 4))) = b
	if b == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18527928, 4)))
	k = Fn9565(m)
	a = m.M
	if j == k {
		goto a
	}
	Fn52240(m, b+2164)
	a = m.M
a:
	return
c:
	Fn58989(m, 93254, 340155, 90)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn53337(m *base.Module, l0 int32) {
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
func Fn53349(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = c, g
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 18405971, 1))))
	if -1 < b {
	} else {
		c = 0
		d = *I(p.Add(a, k[46]))
		e = *I(p.Add(a, k[47]))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = i(*S(p.Add(a, k[48])))
	if -1 < f {
	} else {
		g = 0
		h = *I(p.Add(a, k[49]))
		j = *I(p.Add(a, k[50]))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	return
}
func Fn53350(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = c, g
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 18405999, 1))))
	if -1 < b {
	} else {
		c = 0
		d = *I(p.Add(a, k[51]))
		e = *I(p.Add(a, k[52]))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = i(*S(p.Add(a, k[53])))
	if -1 < f {
	} else {
		g = 0
		h = *I(p.Add(a, k[54]))
		j = *I(p.Add(a, k[55]))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	return
}
func Fn53394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, x, j, l, c, e, o, y, k, z, q, r, f, g, A, n i
	var B, s, b, C, D, E, t, F, h, G, w i
	_, _ = D, G
	d = 0
	x = m.G0
	j = x - 16
	m.G0 = j
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = l1
	l = l0 + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if c == d {
		b = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 4)))
	o = base.I32_popcnt(c)
	if 1 < u(o) {
		goto d
	}
	k = (c + -1) & e
b:
	z = *I(p.Add(a, u(l)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z+k<<2)), 0, 4)))
	if q == 0 {
		b = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == 0 {
		b = d
		goto a
	}
	f = r
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto f
	}
	if 1 < u(o) {
		goto g
	}
	n = g & (c + -1)
c:
	if n != k {
		b = d
		goto a
	}
h:
	s = *I(p.Add(a, u(f)))
	if s != 0 {
		f = s
		goto e
	}
	b = d
a:
	if b == 0 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	D = Fn53370(m, l0+24, C+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	t = 0
	F = m.G0
	h = F - 16
	m.G0 = h
	G = *I(p.Add(a, u(b)))
	Fn53611(m, h+4, l, b)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, v(u(h))+4)) = t
	if w == t {
		goto k
	}
	Fn9018(m, w, 16)
	a = m.M
k:
	m.G0 = h + 16
i:
	m.G0 = j + 16
	return
d:
	if u(e) < u(c) {
		k = e
		goto b
	}
	y = base.I32_rem_u_s(e, c)
	k = y
	goto b
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if B != e {
		goto h
	}
	b = f
	goto a
g:
	if u(g) < u(c) {
		n = g
		goto c
	}
	A = base.I32_rem_u_s(g, c)
	n = A
	goto c
j:
	return
}
func Fn53418(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, e, c, h, j, k, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		goto a
	}
	c = d
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	Fn53416(m, h, j, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	f = c + 4
	if f != e {
		c = f
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	return
}
func Fn53438(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	c = *I(p.Add(a, v(u(l0))+76))
	if b-c != 96 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if d != 0 {
		goto c
	}
	Fn53451(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 1
	base.AtomicStore32_8(m, l0, i(32), f)
	return
c:
	Fn58989(m, 1085059, 512239, 11852)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1076819, 512239, 11851)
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
func Fn53458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, c, k, y, d, b, z, l, A, n, e, f, g, o, q i
	var r, s, t, h, w i
	j = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < j {
		goto b
	}
	k = c
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if d < 0 {
		goto d
	}
	b = d
e:
	if u(k) < u(b) {
		w = j
		goto f
	}
	z = *I(p.Add(a, u(l1)))
	if d < 0 {
		goto g
	}
	l = l1
h:
	A = *I(p.Add(a, u(l0)))
	if c < 0 {
		goto i
	}
	n = l0
j:
	e = 0
	if b == e {
		h = e
		goto a
	}
	f = l
	g = n
	o = b
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto l
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto k
	}
	h = e
a:
	w = base.B2i32(h == 0)
f:
	return w
b:
	k = x
	goto c
d:
	b = y
	goto e
g:
	l = z
	goto h
i:
	n = A
	goto j
l:
	h = q - r
	goto a
}
func Fn53615(m *base.Module, l0 int32, l1 int32) {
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
func Fn53839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	var d, e, f, g, h j
	_, _, _, _, _ = d, e, f, g, h
	b = l0 + l1&63<<6 + 56
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4096, 4)))
	switch c + -1 {
	case 0, 1:
		e = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	case 2:
		f = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	case 3:
		g = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	case 4:
		h = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	default:
		d = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		return
	}
}
func Fn53896(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f i
	var g j
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn53888(m, l0+280, 23120, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 737
	*I(p.Add(b, v(u(a))+8)) = 505635
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 284, 4)))
	g = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = g
	Fn52839(m, e, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn54003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, q, d, c, e, f, r, s, t, w, x, y, l, n i
	var o, g, h j
	k = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	c = d + 12
	e = l2 + l3
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(f) < u(e) {
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		if r == 255 {
			*I(p.Add(a, u(c))) = f + 1
			t = Fn57533(m, c, e)
			a = m.M
			o = 0
			w = *I(p.Add(a, u(c)))
			if w == 0 {
				g = o
			} else {
				x = Fn57533(m, c, e)
				a = m.M
				y = *I(p.Add(a, u(c)))
				if y == 0 {
					g = o
				} else {
					g = base.I64_extend_i32_u(t)<<32 | base.I64_extend_i32_u(x)
				}
			}
			h = g
		} else {
			s = Fn57533(m, c, e)
			a = m.M
			h = base.I64_extend_i32_u(s)
		}
	} else {
		*I(p.Add(a, u(c))) = 0
		h = 0
	}
	l = *I(p.Add(a, v(u(d))+12))
	if l == 0 {
		n = k
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = h
		n = l - l2
	}
	m.G0 = d + 16
	return n
}
func Fn54286(m *base.Module, l0 int32) {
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
				Fn9058(m, c)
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
func Fn54758(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var b, c, e, d, f, g, h, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if b != 0 {
		d = b
		goto b
	}
	c = Fn54753(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+432)) = c
	d = c
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = Fn54759(m, l0, l1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+432))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	l = Fn54759(m, l0, l1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn54760(m, g, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn54760(m, l, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn54808(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, g, e, h, j, k, l, f, n, o i
	_ = n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if d != 0 {
		goto b
	}
	Fn58989(m, 1084238, 501720, 193)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = d + -1
	*I(p.Add(a, v(u(b))+8)) = e
	h = *I(p.Add(a, v(u(b))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn54799(m, h+j*e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+8))
	f = 0
	n = Fn54754(m, l, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
}
func Fn54970(m *base.Module) {
	var c, d, a, e, f, g, h i
	var b j
	_ = g
	c = Fn55076(m, 18408856, 11157588, 11157572, 11157581, 1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 10 {
		goto b
	}
	a = 0
	b = 0
	e = Fn55069(m, 18408856, a, 9223372036854775807, a, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 10 {
		goto b
	}
	g = Fn55077(m, 18408856, 49152)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn55027(m *base.Module, l0 int32) {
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
				Fn9058(m, c)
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
func Fn55197(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = *I(p.Add(a, v(u(l0))+16))
	if d+1 == (b-e)>>2 {
		*I(p.Add(a, v(u(l0))+20)) = b + -4
		return
	}
	Fn58989(m, 1468880, 339032, 110)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		m.ExcPending = 0
		m.G0 = c
		Fn8954(m)
		a = m.M
		g = m.ExcPending
		if g != 0 {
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
func Fn55230(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, h, j, g, b, k i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		goto a
	}
	e = d
b:
	f = e + -4
	*I(p.Add(a, v(u(l0))+8)) = f
	h = Fn8048(m, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if c != g {
		e = g
		goto b
	}
a:
	b = *I(p.Add(a, u(l0)))
	if b == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, b, k-b)
	a = m.M
d:
	return l0
c:
	return 0
}
func Fn55286(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, d, h, j, k, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == e {
		g = b
		goto b
	}
	f = e
c:
	d = f + -4
	Fn55283(m, d, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if d != b {
		f = d
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	g = k
b:
	*I(p.Add(a, v(u(c))+4)) = b
	Fn9058(m, g)
	a = m.M
a:
	return
d:
	return
}
func Fn55302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	Fn55300(m, l0+16)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if d == 0 {
	} else {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
		*J(p.Add(a, v(u(l0))+128)) = k + 1
	}
	e = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	*I(p.Add(a, v(u(l0))+8)) = b
	if b != 10 {
	} else {
		g = *I(p.Add(a, v(u(l0))+28))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
		h = *I(p.Add(a, v(u(l0))+32))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	}
	return b
}
func Fn55561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, f i
	var g, d, h, e, k j
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6772, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 416, 4)))
		if f == 0 {
		} else {
			g = *J(p.Add(a, v(u(b))+408))
			d = g + base.I64_extend_i32_u(c)
			h = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 420, 4))))
			e = d & (0 - h)
			*J(p.Add(a, v(u(b))+408)) = d - e
			k = *J(p.Add(a, v(u(b))+384))
			*J(p.Add(a, v(u(b))+384)) = j(v(e)>>20) + k
		}
	}
	*I(p.Add(a, v(u(l1))+48)) = 0
	return
}
func Fn55620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, j, e, f, k, b i
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch g + -2 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		b = c
	}
a:
	return b
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f+l1<<2)), 0, 4)))
	b = k
	goto a
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	e = *I(p.Add(a, v(u(l0))+312))
	if u((j-e)>>2) <= u(l1) {
		b = c
		goto a
	}
	f = e
	goto b
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	d = *I(p.Add(a, v(u(l0))+96))
	if u(l1) < u((h-d)>>2) {
		f = d
		goto b
	}
	b = c
	goto a
}
func Fn55732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, k, l, n, o, g, q, d i
	var f, r, s, e j
	b = 0
	if l3 == b {
		d = b
		goto a
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(64), 4)))))
	if h != 3 {
		d = b
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 472, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == -1 {
		goto c
	}
	f = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l != 20 {
		e = f
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if n != 0 {
		e = f
		goto b
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	if r != 7235411361152596301 {
		e = f
		goto b
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	e = s
b:
	if e != 0 {
		d = b
		goto a
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 204, 4)))
	if g == 4 {
		d = b
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 4)))
	d = base.B2i32(g|q&4 != 0)
a:
	return d
}
func Fn55787(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, d, g, c, e, h, j i
	f = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	c = d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e != 0 {
		c = e
		goto c
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = f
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
func Fn55798(m *base.Module, l0 int32, l1 int64) float32 {
	b := m.M
	var d, g, c f
	var h, a, e, j, k, l i
	d = f(0)
	h = m.G0
	a = h - 32
	m.G0 = a
	if l0 == 0 {
		c = d
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		c = d
		goto a
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = l1
	j = Fn59005(m, e, a+24, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		c = d
		goto a
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	g = *F(p.Add(b, base.MemoryEA(m, v(u(l)), 24, 4)))
	c = g
a:
	m.G0 = a + 32
	return c
b:
	return f(0)
}
func Fn55921(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, k, l, c, d, n i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn57884(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn57884(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn57884(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if d == 0 {
		goto b
	}
	Fn55925(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	b = 0
	*J(p.Add(a, u(l0))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	return
a:
	return
}
func Fn56011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, aM, l, aa, aN, g, ab, n, ac, o, q, ad, r, s, ae, t i
	var af, w, ag, ah, ai, aj, ak, aO, aP, al, x, y, am, z, an, A i
	var ao, ap, h, aQ, C, aR, aS, aT, aU, e, aV, c, f, aW, D, aX i
	var E, F, aY, aq, j, ar, aZ, a0, G, a1, as, H, J, at, K, au i
	var L, av, aw, ax, k, N, ay, O, P, az, Q, aA, R, aB, aC, a2 i
	var a3, S, T, aD, U, aE, V, aF, aG, W, X, aH, Y, aI, Z, aJ i
	var aK, d, a4 i
	Fn52906(m, l0, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto g
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	l = aM + 132
	aa = 0
	aN = m.G0
	g = aN - 16
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if u(n) <= u(ab) {
		ak = aa
		goto c
	}
	ac = 0
	o = ab
	q = -1
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if ad == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = ad
	r = 0
	s = g + 8
j:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if ae == 0 {
		goto k
	}
	t = 0
	af = q - r
l:
	w = 1
	ag = af + w
	if i(u(ae)>>(uint(t)%32))&w == 0 {
		t = t + w
		af = ag
		goto l
	}
	h = ag
d:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(aQ) <= u(h) {
		goto m
	}
	C = h
n:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	aS = *I(p.Add(a, v(u(l0))+504))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aR+C<<5)), 24, 4))) = aT
	aU = *I(p.Add(a, v(u(l0))+564))
	e = aU + 132
	aV = m.G0
	c = aV - 16
	f = C + 1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(aW) <= u(f) {
		d = -1
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aX = *I(p.Add(a, u(e)))
	E = i(u(f) >> 5)
	F = aX + E<<2
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = aY
	aq = 3
	j = i(u(f)>>(uint(aq)%32)) & aq
	if j == 0 {
		goto e
	}
	if j == 0 {
		goto e
	}
	base.MemoryFill(m, c+8, i(0), j)
e:
	ar = c + 8 | j
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	a0 = aZ & (i(255) << (uint(f&7) % 32))
	*B(p.Add(a, u(ar))) = b(a0)
	G = *I(p.Add(a, v(u(c))+8))
	if F != D {
		goto o
	}
	a1 = *I(p.Add(a, v(u(e))+8))
	as = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = G & (a1 ^ as)
	H = 0
	J = f&-32 + as
p:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+H)), 0, 1))))
	if at == 0 {
		goto q
	}
	K = 0
	au = J
r:
	L = 1
	av = au + L
	if i(u(at)>>(uint(K)%32))&L == 0 {
		K = K + L
		au = av
		goto r
	}
	d = av
a:
	a4 = *I(p.Add(a, v(u(l0))+572))
	if u(d) < u(a4) {
		C = d
		goto n
	}
m:
	return
g:
	return
f:
	h = -1
	goto d
c:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aP = *I(p.Add(a, v(u(l))+8))
	al = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = aO & (aP ^ al)
	x = aa
	y = ak + al
s:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+12+x)), 0, 1))))
	if am == 0 {
		goto t
	}
	z = 0
	an = y
u:
	A = 1
	ao = an + A
	if i(u(am)>>(uint(z)%32))&A == 0 {
		z = z + A
		an = ao
		goto u
	}
	h = ao
	goto d
v:
	ak = ai << 5
	goto c
i:
	ai = ac + 1
	aj = o + 4
	if u(aj) < u(n) {
		ac = ai
		o = aj
		q = q + 32
		goto h
	}
	goto v
k:
	ah = r + -8
	if ah != -32 {
		r = ah
		s = s + 1
		goto j
	}
	goto f
t:
	ap = x + 1
	if ap != 4 {
		x = ap
		y = y + 8
		goto s
	}
	goto f
b:
	d = -1
	goto a
o:
	if G != 0 {
		goto w
	}
	ax = F
	k = E<<5 | 31
x:
	N = ax + 4
	if u(D) <= u(N) {
		goto y
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if ay == 0 {
		ax = N
		k = k + 32
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ay
	O = 0
	P = k
z:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+O)), 0, 1))))
	if az == 0 {
		goto A
	}
	Q = 0
	aA = P
B:
	R = 1
	aB = aA + R
	if i(u(az)>>(uint(Q)%32))&R == 0 {
		Q = Q + R
		aA = aB
		goto B
	}
	d = aB
	goto a
q:
	aw = H + 1
	if aw != 4 {
		H = aw
		J = J + 8
		goto p
	}
	goto b
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = G
	W = 0
	X = E<<5 + -1
C:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+W)), 0, 1))))
	if aH == 0 {
		goto D
	}
	Y = 0
	aI = X
E:
	Z = 1
	aJ = aI + Z
	if i(u(aH)>>(uint(Y)%32))&Z == 0 {
		Y = Y + Z
		aI = aJ
		goto E
	}
	d = aJ
	goto a
y:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	a3 = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = a2 & (a3 ^ -1)
	S = 0
	T = c + 12
F:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aD == 0 {
		goto G
	}
	U = 0
	aE = k - S
H:
	V = 1
	aF = aE + V
	if i(u(aD)>>(uint(U)%32))&V == 0 {
		U = U + V
		aE = aF
		goto H
	}
	d = aF
	goto a
A:
	aC = O + 1
	if aC != 4 {
		O = aC
		P = P + 8
		goto z
	}
	goto b
G:
	aG = S + -8
	if aG != -32 {
		S = aG
		T = T + 1
		goto F
	}
	goto b
D:
	aK = W + 1
	if aK != 4 {
		W = aK
		X = X + 8
		goto C
	}
	goto b
	goto b
}
func Fn56055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, f, c, n, o, q, r, s, h, e, d, t, w, x, y, k i
	var z, A, C, D, E, l, F, G, K i
	var L, N j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if f == 0 {
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 2096, 8)))
	*J(p.Add(a, v(u(f))+2096)) = L + 1
a:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	Fn56006(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	q = Fn52911(m, l0, l1, l2+2, o+-2, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(s) <= u(c) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	e = h + c<<5
	d = *I(p.Add(a, v(u(l0))+504))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = w
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = N
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = x
	y = i(*B(p.Add(a, v(u(l0))+624)))
	if y != 0 {
		goto d
	}
	k = 0
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+k<<5)), 8, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = A
	C = *I(p.Add(a, v(u(l0))+504))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 1))))
	if D&1 != 0 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	l = E + i(u(c)>>3)
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	G = F & base.I32_rotl(i(-2), c&7)
	*B(p.Add(a, u(l))) = b(G)
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(K)
f:
	*I(p.Add(a, v(u(l0))+576)) = c
c:
	return q
b:
	return 0
d:
	k = c
	goto e
}
func Fn56181(m *base.Module, l0 int32) {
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
				Fn9058(m, c)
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
func Fn56270(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, d, h, j, k, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == e {
		g = b
		goto b
	}
	f = e
c:
	d = f + -176
	Fn56321(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if d != b {
		f = d
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	g = k
b:
	*I(p.Add(a, v(u(c))+4)) = b
	Fn9058(m, g)
	a = m.M
a:
	return
d:
	return
}
func Fn56293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, b, d, e, f, k, g, h, l, n, o, q i
	_, _ = l, q
	j = Fn9478(m, l0)
	a = m.M
	c = Fn9485(m, l0, 47, j+1)
	a = m.M
	if c != 0 {
		b = c - l0 + 1
	} else {
		b = 0
	}
	if b == 0 {
	} else {
		base.MemoryCopy(m, l1, l0, b)
	}
	d = l1 + b
	e = 47
	f = Fn9470(m, l2, e)
	a = m.M
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if k == e {
		g = f
	} else {
		g = 0
	}
	h = g + 1
	l = Fn9465(m, d, h)
	a = m.M
	n = Fn9478(m, h)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14853716, 4)))
	q = Fn9465(m, d+n, o)
	a = m.M
	return
}
func Fn56405(m *base.Module, l0 int32) {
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
func Fn56866(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	c = m.G1
	b = c + 516
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn56867(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, u(b))) = -1
	return
}
func Fn57157(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, d, g, c, e, h, j i
	f = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	c = d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e != 0 {
		c = e
		goto c
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = f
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
func Fn57214(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h i
	var k j
	_ = g
	d = m.G0
	b = d - 160
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if e == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+56)) = 0
	k = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, v(u(l0))+48)) = k
	c = Fn52838(m, b+8, 3, 13886)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	g = Fn59015(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
a:
	return
}
func Fn57220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, h, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn57221(m, l0, f)
		a = m.M
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn57221(m, l0, g)
		a = m.M
		Fn9058(m, b)
		a = m.M
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	e = l0 + 4
	if d != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
		*J(p.Add(a, v(u(l1))+4)) = 0
		*I(p.Add(a, u(l1))) = l1 + 4
		return
	}
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn57407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, j, k i
	_, _ = g, j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = Fn8033(m, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 4
	j = Fn54681(m, l0+c, l1+c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		return l0
	}
a:
	return 0
}
func Fn57435(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, g, c, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -24
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+12))
				k = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, u(b)))
				o = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, q-c)
		a = m.M
	}
	return l0
}
func Fn57565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, g, d, h i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	c = l1 + 128
	Fn58611(m, c, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn53755(m, l0, 8)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 128
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn57571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, e, f, j, k, b i
	c = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g&h == 0 {
		b = c
	} else {
		d = *I(p.Add(a, u(l1)))
		if d == 0 {
			b = c
		} else {
			e = *I(p.Add(a, u(l0)))
			f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
			if u(e) < u(f) {
				b = c
			} else {
				j = i(*H(p.Add(a, v(u(d))+12)))
				k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 1))))
				if u(f+(j|k<<16)&131071) <= u(e) {
					b = c
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
					b = 0
				}
			}
		}
	}
	return b
}
func Fn57581(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, d, h i
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 2))))
	c = 8
	if (b<<(uint(c)%32)|i(u(b)>>(uint(c)%32)))&65535 != 14 {
		d = -1
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))))
	if 2 <= u((e+-1)&255) {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	d = f<<8 | g
a:
	return d
b:
	Fn58989(m, 1427565, 515009, 1124)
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
func Fn57645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	switch l2 + -21 {
	case 0:
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		if g&1 != 0 {
			c = 18424748
		} else {
			c = 18424752
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		return h
	case 1:
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, v(u(l0))+4)) = d & -65
		if l1 != 0 {
			b = 18424748
		} else {
			b = 18424756
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		return e
	default:
		Fn58989(m, 0, 515009, 6802)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn57806(m *base.Module) int32 {
	a := m.M
	var k, l, g, b, h, c, n, o, d, e, f i
	var q j
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+40) <= v(q) {
		d = b
		e = h
		goto a
	}
	c = Fn59052(m, g, 36)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		f = k
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = o
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 40
	f = d + e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 29
	return f
b:
	return 0
}
func Fn57807(m *base.Module) int32 {
	a := m.M
	var k, l, g, b, h, c, n, o, d, e, f i
	var q j
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+40) <= v(q) {
		d = b
		e = h
		goto a
	}
	c = Fn59052(m, g, 36)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		f = k
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = o
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 40
	f = d + e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 26
	return f
b:
	return 0
}
func Fn57830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, f, j, k, e, g, l, n, h, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if f == 0 {
		c = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	k = *I(p.Add(a, v(u(d))+4))
	e = k
	g = f
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = Fn9471(m, l, l1)
	a = m.M
	if n == 0 {
		goto c
	}
	h = g + -1
	if h == 0 {
		c = b
		goto a
	}
	e = e + j
	g = h
	goto b
a:
	return c
c:
	c = e
	goto a
}
func Fn57831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, f, j, k, e, g, l, n, h, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if f == 0 {
		c = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	k = *I(p.Add(a, v(u(d))+4))
	e = k
	g = f
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = Fn9471(m, l, l1)
	a = m.M
	if n == 0 {
		goto c
	}
	h = g + -1
	if h == 0 {
		c = b
		goto a
	}
	e = e + j
	g = h
	goto b
a:
	return c
c:
	c = e
	goto a
}
func Fn57862(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, k, l, d, e, b i
	var n, f j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	n = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(g)+48) <= v(n) {
		d = c
		e = g
		goto a
	}
	h = Fn59052(m, l0, 48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	d = h
	e = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 48
	b = d + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = f
	*J(p.Add(a, v(u(b))+20)) = f
	return b
b:
	return 0
}
func Fn57890(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, g, d, h, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if e != 8476583 {
		Fn58989(m, 842102, 513991, 729)
		a = m.M
		j = m.ExcPending
		if j != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
		if f != 0 {
		} else {
			c = 1
			*B(p.Add(a, v(u(l0))+52)) = b(c)
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
			*I(p.Add(a, v(u(l1))+96)) = g + c
			d = *I(p.Add(a, v(u(l0))+44))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
			*I(p.Add(a, v(u(d))+44)) = h + c
		}
		*I(p.Add(a, v(u(l0))+48)) = 0
		return
	}
}
func Fn57978(m *base.Module, l0 int32) int32 {
	k := m.M
	var a, c, d, e, b, f, g, h, j i
	a = *I(p.Add(k, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = 24
	d = 65280
	e = 8
	if a<<(uint(c)%32)|a&d<<(uint(e)%32)|(i(u(a)>>(uint(e)%32))&d|i(u(a)>>(uint(c)%32))) != -1 {
		j = 0
	} else {
		b = *I(p.Add(k, v(u(l0))+8))
		f = 24
		g = 65280
		h = 8
		j = base.B2i32(b<<(uint(f)%32)|b&g<<(uint(h)%32)|(i(u(b)>>(uint(h)%32))&g|i(u(b)>>(uint(f)%32))) == -1)
	}
	return j
}
func Fn58088(m *base.Module, l0 int32) {
	a := m.M
	var d, l, e, f, c, n, g, o, q, A, r, h, s, t, w, b i
	var B, j, x, C, y, k, z i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if l == d {
			b = d
		} else {
			e = l
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
				if c == 0 {
				} else {
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
					if n == c {
						r = c
					} else {
						g = n
						for {
							o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
							if o == 0 {
							} else {
								Fn9058(m, o+-16)
								a = m.M
								*I(p.Add(a, v(u(g))+24)) = 0
							}
							q = *I(p.Add(a, v(u(g))+4))
							if q != c {
								g = q
								continue
							}
							break
							break
						}
						A = *I(p.Add(a, v(u(f))+4))
						r = A
					}
					Fn58136(m, r)
					a = m.M
					h = *I(p.Add(a, v(u(f))+4))
					if h == 0 {
					} else {
						Fn58136(m, h)
						a = m.M
						Fn9058(m, h)
						a = m.M
					}
					*I(p.Add(a, v(u(f))+4)) = 0
				}
				s = *I(p.Add(a, v(u(e))+8))
				if s == 0 {
				} else {
					Fn9058(m, s)
					a = m.M
				}
				t = *I(p.Add(a, v(u(e))+4))
				w = *I(p.Add(a, u(l0)))
				if t != w {
					e = t
					continue
				}
				break
				break
			}
			b = w
		}
		B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		if B == 0 {
		} else {
			*I(p.Add(a, v(u(b))+8)) = 0
			j = *I(p.Add(a, v(u(b))+4))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			C = *I(p.Add(a, u(b)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = y
			*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = x
			if j == b {
			} else {
				k = j
				for {
					z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
					Fn9018(m, k, 12)
					a = m.M
					if z != b {
						k = z
						continue
					}
					break
					break
				}
			}
		}
	}
	return
}
func Fn58089(m *base.Module, l0 int32) {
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
func Fn58136(m *base.Module, l0 int32) {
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
				Fn9018(m, c, 28)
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
func Fn58189(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, l, n, o i
	_, _ = g, n
	c = 1
	d = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), base.Ui32(c)))
	if d != c {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+376)), 0, 4)))
	g = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(492), 4))), base.Ui32(f)))
	h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(472), 4))), base.Ui32(i(1))))
	if h|268435456 != -1 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 500, 4)))
	Fn57688(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = o + 1
a:
	return
b:
	return
}
func Fn58267(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
		Fn9058(m, b)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+16)) = c
		Fn9058(m, c)
		a = m.M
	}
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = d
		Fn9058(m, d)
		a = m.M
	}
	return l0
}
func Fn58445(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.M
	var d, h, c j
	var e, k, a, f, l, n, g, o i
	d = 0
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		c = d
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	a = k
	f = e
b:
	l = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 2))))
	if l != l1 {
		goto c
	}
	n = i(*B(p.Add(b, base.MemoryEA(m, v(u(a+41)), 0, 1))))
	if n&32 == 0 {
		goto d
	}
c:
	g = f + -1
	if g != 0 {
		a = a + 96
		f = g
		goto b
	}
	c = d
a:
	return c
d:
	h = Fn58303(m, a+28)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		c = h
		goto a
	}
	return 0
}
func Fn58547(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, j, d i
	e = m.G0
	b = 168
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[57]))), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[58]))), 0, 4)))
	m.T0[c].(func(*base.Module, i))(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	d = b + -28
	if d != 0 {
		b = d
		goto a
	}
	return
c:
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
	return
}
func Fn58579(m *base.Module, l0 int32) {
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
				Fn9058(m, c)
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
func Fn58625(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g i
	var c, h j
	d = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = c
	Fn54028(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		h = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = d
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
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
func Fn58847(m *base.Module) {
	a := m.M
	var b, d, c, e, f, g, h i
	b = Fn9055(m, 12)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	c = Fn9036(m, 4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
	Fn9040(m, c, 9706744, 3542)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	g = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = g
	Fn58848(m, b, 128)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn58904(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, k, e, f, b i
	var l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	l = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(g)+40) <= v(l) {
		e = c
		f = g
		goto a
	}
	d = Fn59052(m, l0, 40)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	b = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 1
	*I(p.Add(a, u(b))) = 11
	return b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 40
	b = e + f
	goto d
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = k
	goto a
b:
	return 0
}
func Fn58939(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, h, j, f, k, g, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == d {
		g = b
		goto a
	}
	c = b
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e == 0 {
		goto c
	}
	h = Fn58940(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	Fn9058(m, h)
	a = m.M
c:
	f = c + 4
	if f != d {
		c = f
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+4))
	g = k
a:
	*I(p.Add(a, v(u(l0))+8)) = g
	Fn53150(m, l0+16)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
d:
	return
}
func Fn59067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e i
	var f j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	b = Fn9012(m, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		f = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		if l1 == 0 {
		} else {
			Fn9018(m, l1, 4)
			a = m.M
		}
		{
			m.ExcTag = u(e)
			m.ExcVals[0] = v(f)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, u(b))) = 11200864
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	return l0
}
func Fn59106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, j, b, k, l, n, e i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c < f {
		e = c
		goto a
	}
	d = 1
	if l0 == 0 {
		b = d
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 1919252592 {
		b = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if h != 0 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if j != 0 {
		goto c
	}
	b = 66306
b:
	*I(p.Add(a, u(l1))) = b
	return 0
a:
	return e
c:
	k = *I(p.Add(a, v(u(l0))+20))
	l = Fn59132(m, k, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = l
		goto a
	}
	return 0
}
func Fn59419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, b, k, f, c, g, h, d i
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e < j {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if k == 0 {
		goto a
	}
	f = Fn9478(m, b)
	a = m.M
	*I(p.Add(a, v(u(l0))+164)) = b + f + 1
	if l1 != 0 {
		g = f
		h = b
		goto b
	}
	d = b
c:
	return d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	d = h
	goto c
a:
	c = 0
	if l1 == c {
		d = c
		goto c
	}
	g = e
	h = c
	goto b
}
func Fn59472(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, n, f, g, b, o, h, j, k, c, q, l, d i
	a = 0
	if l1 < a {
		d = a
	} else {
		n = i(*S(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 1))))
		if n <= l1 {
			d = a
		} else {
			f = l0 + 1
			if l1 == 0 {
				c = f
			} else {
				g = l1 + 1
				b = f
				for {
					o = Fn9478(m, b)
					e = m.M
					h = 1
					j = b + o + h
					k = g + -1
					if u(h) < u(k) {
						g = k
						b = j
						continue
					}
					break
					break
				}
				c = j
			}
			q = i(*B(p.Add(e, base.MemoryEA(m, v(u(c)), 0, 1))))
			if q != 0 {
				l = c
			} else {
				l = 0
			}
			d = l
		}
	}
	return d
}
func Fn59616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < c {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	*I(p.Add(a, u(l0))) = l1
	if l1 == 0 {
		*I(p.Add(a, u(l2))) = 7
		return
	}
a:
	return
b:
	if l1 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
d:
	return
}
func Fn59619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	if u(c) < 20 {
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 5, 1))))
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 1))))
	if f != 78 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 9, 1))))
	if g != 114 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 10, 1))))
	if h != 109 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if j != 50 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	if k == 5 {
		b = 1
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn59620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < c {
		goto a
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if d == 2 {
		goto c
	}
	e = Fn60174(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	m.T0[l1].(func(*base.Module, i, i))(m, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	Fn60175(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return
a:
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		goto a
	}
	*I(p.Add(a, u(l3))) = b
	goto a
b:
	return
}
func Fn59636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, g, d, h, j, a i
	if u(l1) < 64512 {
		c = 0
		e = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 14, 2))))
		if u(l1) < u(e) {
			a = c
		} else {
			f = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 22, 2))))
			if u(f&65535) <= u(l1) {
				a = c
			} else {
				g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 4)))
				d = g + l1&65534
				h = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
				if h&128 == 0 {
					a = c
				} else {
					j = i(*B(p.Add(b, base.MemoryEA(m, v(u(d+-2)), 0, 1))))
					a = j
				}
			}
		}
	} else {
		a = i(u(l1) >> 1)
	}
	return a & 255
}
func Fn59664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, q, h, b, r, s, t, w, x, y, z, d, A, j, c i
	var k, C, D, E, l, F, G, f, n, e i
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))))
	if l1 < o {
		e = 1
		goto a
	}
	if 65535 < u(l1) {
		goto d
	}
	g = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(u(l1)>>8))), 0, 1))))
	if h == 0 {
		e = g
		goto a
	}
	if i(1)<<(uint(i(u(l1)>>5)&7)%32)&h == 0 {
		e = g
		goto a
	}
d:
	if l1&-1024 == 55296 {
		j = 1
		goto e
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 65535 < u(l1) {
		goto f
	}
	s = *I(p.Add(a, u(b)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l1)>>5)&134217726)), 0, 2))))
	d = l1&63 + t
b:
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+d<<1)), 0, 2))))
	j = A
e:
	c = j & 65535
	k = 1
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 2))))
	if u(c) < u(C) {
		f = k
		goto c
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if u(c) < u(D) {
		goto g
	}
	n = base.B2i32(u(c) < 64513) | base.B2i32(c == 65024)
h:
	e = n
a:
	return e
f:
	if 1114111 < u(l1) {
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l1 < w {
		goto j
	}
	x = *I(p.Add(a, v(u(b))+12))
	d = x + -2
	goto b
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = z + -1
	goto b
j:
	y = Fn60021(m, b, l1)
	a = m.M
	d = y
	goto b
c:
	n = f
	goto h
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = E + c&65534
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if F&128 == 0 {
		f = k
		goto c
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-2)), 0, 2))))
	f = base.B2i32(u(G) < 256)
	goto c
}
func Fn59665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, l, x, n, c, y, z, A, C, D, E, F, e, G, o, b i
	var J, f, K, q, L, N, r, j, O, s, t, k, P, g, d, h i
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if l1 < w {
		h = 1
		goto c
	}
	if 65535 < u(l1) {
		goto e
	}
	l = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(u(l1)>>8))), 0, 1))))
	if n == 0 {
		h = l
		goto c
	}
	if i(1)<<(uint(i(u(l1)>>5)&7)%32)&n == 0 {
		h = l
		goto c
	}
e:
	if l1&-1024 == 55296 {
		o = 1
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if 65535 < u(l1) {
		goto g
	}
	z = *I(p.Add(a, u(c)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+i(u(l1)>>5)&134217726)), 0, 2))))
	e = l1&63 + A
d:
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+e<<1)), 0, 2))))
	o = G
f:
	b = o & 65535
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 2))))
	if u(J) < u(b) {
		goto h
	}
	d = 1
a:
	h = d
c:
	return h
g:
	if 1114111 < u(l1) {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l1 < C {
		goto j
	}
	D = *I(p.Add(a, v(u(c))+12))
	e = D + -2
	goto d
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = F + -1
	goto d
j:
	E = Fn60021(m, c, l1)
	a = m.M
	e = E
	goto d
h:
	f = 1
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))))
	if b == K|f {
		g = f
		goto b
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if u(q) <= u(b) {
		goto k
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 2))))
	j = L
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(b) < u(j&65535) {
		goto m
	}
	s = q + b - j
n:
	t = O + s&65534
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if u(k) <= 511 {
		goto o
	}
	d = 0
	goto a
b:
	d = g
	goto a
k:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 2))))
	if !(u(b) < u(N)) {
		d = base.B2i32(u(b) < 64513) | base.B2i32(b == 65024)
		goto a
	}
	r = i(*H(p.Add(a, v(u(l0))+26)))
	if u(r) <= u(b) {
		j = r
		goto l
	}
	d = base.B2i32(u(b&6) < 3)
	goto a
o:
	if u(k) < 256 {
		g = f
		goto b
	}
	if k&128 == 0 {
		g = f
		goto b
	}
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+-2)), 0, 2))))
	g = base.B2i32(u(P) < 256)
	goto b
m:
	s = b
	goto n
}
func Fn59704(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, j, k, l, n, e i
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = Fn59703(m, b+12)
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
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, d+16, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn59733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, f, b, l, n, o, q, r, s, t, d, w, h, e, x i
	var j, y, z, c i
	g = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	f = *I(p.Add(a, v(u(l0))+4))
	if l1&-1024 == 55296 {
		h = 1
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if 65535 < u(l1) {
			if 1114111 < u(l1) {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
				d = t + -1
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				if l1 < q {
					s = Fn60021(m, b, l1)
					a = m.M
					d = s
				} else {
					r = *I(p.Add(a, v(u(b))+12))
					d = r + -2
				}
			}
		} else {
			n = *I(p.Add(a, u(b)))
			o = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+i(u(l1)>>5)&134217726)), 0, 2))))
			d = l1&63 + o
		}
		w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+d<<1)), 0, 2))))
		h = w
	}
	e = h & 65535
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 14, 2))))
	if u(x) <= u(e) {
		c = g
	} else {
		if e&1 == 0 {
			c = g
		} else {
			j = 1
			if k&255 == 0 {
				c = j
			} else {
				if e == 1 {
					c = j
				} else {
					y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
					z = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+e&65534)), 0, 2))))
					c = base.B2i32(u(z) < 512)
				}
			}
		}
	}
	return c
}
func Fn60017(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, j, k, l, n, o i
	_, _, _ = g, k, n
	c = m.G0
	a = c - 64
	m.G0 = a
	d = 2
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 2))) = h(d)
	*I(p.Add(b, u(a))) = 11515044
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(b, v(u(l0))+4))
	g = Fn60342(m, a, e, 0, f)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn60359(m, l1, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn60353(m, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn60052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, g, h, j, d, e i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if c < f {
		e = c
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(g)
	*J(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*J(p.Add(a, v(u(l0))+40)) = 1056964608
	Fn60053(m, l0, l4, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = *I(p.Add(a, u(l5)))
	if j < 1 {
		goto c
	}
	d = 0
d:
	e = d
a:
	return e
b:
	return 0
c:
	d = l0
	goto d
}
func Fn60138(m *base.Module, l0 int32) {
	a := m.M
	var g, d, e, b, f, c, h, j, n, k, l i
	if l0 == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if g == 0 {
		} else {
			e = l0
			f = g
			d = e
			b = f
			for {
				c = b
				for {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					n = Fn9471(m, h, j)
					a = m.M
					if n < 1 {
					} else {
						*I(p.Add(a, u(d))) = j
						*I(p.Add(a, u(c))) = h
					}
					k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
					if k != 0 {
						c = k
						continue
					}
					break
					break
				}
				l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if l != 0 {
					e = b
					f = l
					d = e
					b = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn60202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, f, q, r, c, g, s, t, h, w, x, j, y, d, l i
	var b, z, A, n i
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e < o {
		n = e
		goto c
	}
	if 26 < u(l0+-4096) {
		goto e
	}
	f = l0 * 12
	Fn60204(m, f+18477492, 24844, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[59]))), 0, 4)))
	return r
c:
	return n
e:
	c = 0
	if l0 < c {
		d = c
		goto b
	}
	if 75 < u(l0) {
		goto g
	}
	g = l0 * 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 11515204, 4)))
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[60]))), 0, 4)))
	b = t
a:
	z = Fn60205(m, b, l1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		n = z
		goto c
	}
f:
	return 0
d:
	b = 2
	goto a
h:
	if l0&2147483646 == 28672 {
		goto i
	}
	l = 0
j:
	b = l
	goto a
b:
	b = d
	goto a
g:
	if u(l0) < 4096 {
		d = c
		goto b
	}
	if 4122 < u(l0) {
		goto k
	}
	h = l0 * 20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[61]))), 0, 4)))
	if w != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[62]))), 0, 4)))
	b = x
	goto a
k:
	if !(16383 < u(l0)) {
		b = base.B2i32(l0&12287 == 8192)
		goto a
	}
	if 16397 < u(l0) {
		goto h
	}
	j = l0 + -16384
	if 13 <= u(j) {
		d = c
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 11516904, 4)))
	d = y
	goto b
i:
	l = 2
	goto j
}
func Fn60204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < c {
		goto a
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if d == 2 {
		goto c
	}
	e = Fn60174(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	m.T0[l1].(func(*base.Module, i, i))(m, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	Fn60175(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return
a:
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		goto a
	}
	*I(p.Add(a, u(l3))) = b
	goto a
b:
	return
}
func Fn60208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < c {
		goto a
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if d == 2 {
		goto c
	}
	e = Fn60174(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	m.T0[l1].(func(*base.Module, i, i))(m, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	Fn60175(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return
a:
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		goto a
	}
	*I(p.Add(a, u(l3))) = b
	goto a
b:
	return
}
func Fn60225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 5, 1))))
	b = 255
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 1))))
	f = i(*H(p.Add(a, u(l3))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 9, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 10, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	return base.B2i32((c|d)&b == 0) & base.B2i32(e&b == 69) & base.B2i32(19 < u(f)) & base.B2i32(g&b == 109) & base.B2i32(h&b == 111) & base.B2i32(j&b == 106) & base.B2i32(k&b == 1)
}
func Fn60242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, k, l, n i
	var o j
	_ = g
	c = m.G0
	b = Fn60392(m, 64)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))) = h(e)
	*I(p.Add(a, u(b))) = 11515044
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn60348(m, b, f, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	return
a:
	return
c:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn60281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, k, c, l, n, o i
	_ = n
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d|e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, v(u(l0))+20)))
	if f&1 != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Fn60279(m, l0, g, h, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+44))
	if b == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if k == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if c == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l == 0 {
		goto a
	}
	n = Fn60637(m, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn60351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var n, d, e, f, o, g, a, h, c, j, k, l, q, r i
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 16, 4)))
	d = i(*H(p.Add(b, v(u(l3))+4)))
	if d&2 != 0 {
		e = l3 + 6
	} else {
		e = n
	}
	f = 0
	o = *I(p.Add(b, v(u(l3))+8))
	g = base.I32_extend16_s(d)
	if g < f {
		a = o
	} else {
		a = g >> 5
	}
	if l4 < a {
		h = l4
	} else {
		h = a
	}
	if l4 < 0 {
		c = f
	} else {
		c = h
	}
	j = a - c
	if l5 < j {
		k = l5
	} else {
		k = j
	}
	if l5 < 0 {
		l = 0
	} else {
		l = k
	}
	q = Fn60381(m, l0, l1, l2, e, c, l)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	return q
}
func Fn60481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var a, d, h, b, j, c, k, l, e, f i
	_ = l
	a = l3
	d = l3 + l4<<2
a:
	h = base.I32_div_s((d-a)>>2, i(4))
	b = a + h<<3
	j = *I(p.Add(g, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = Fn9471(m, l0, l1+j)
	g = m.M
	if c != 0 {
		goto b
	}
	k = *I(p.Add(g, base.MemoryEA(m, v(u(b)), 4, 4)))
	return l2 + k
c:
	return 0
b:
	l = base.B2i32(c < 0)
	if c < 0 {
		goto d
	}
	e = b + 8
e:
	if c < 0 {
		goto f
	}
	f = d
g:
	if u(e) < u(f) {
		a = e
		d = f
		goto a
	}
	goto c
d:
	e = a
	goto e
f:
	f = b
	goto g
}
func Fn60605(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if d&32 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if b == 11206224 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto c
	}
	f = *I(p.Add(a, k[63]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
a:
	*I(p.Add(a, v(u(l0))+60)) = 0
b:
	return
c:
	Fn9058(m, b)
	a = m.M
	goto a
d:
	return
}
func Fn60828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, k, l, n, e i
	var o j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if c == 0 {
		goto c
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2136, 8)))
	*J(p.Add(a, v(u(c))+2136)) = o + 1
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+56))
	if l1 != g {
		goto a
	}
	d = Fn14727(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		e = d
		goto d
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	l = Fn61189(m, k, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = l
d:
	return e
b:
	return 0
}
func Fn60858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, k i
	var l, n j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
		if c == 0 {
		} else {
			l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2104, 8)))
			*J(p.Add(a, v(u(c))+2104)) = l + 1
		}
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	*I(p.Add(a, v(u(b))+300)) = e & 1025
	n = *J(p.Add(a, v(u(b))+232))
	f = *I(p.Add(a, u(b)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 492, 4)))
	h = m.T0[g].(func(*base.Module, i, i, j, i) i)(m, b, l1, n, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return h
}
func Fn61006(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, b, e, f, g, d i
	var h j
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 2))))
	b = i(*H(p.Add(a, v(u(l0))+6)))
	if b&128 == 0 {
		d = c
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
		d = c + g*31 + -336
	}
	if b&1024 == 0 {
		if b&168 != 0 {
			h = *J(p.Add(a, base.MemoryEA(m, 0, 14890232, 8)))
			return base.B2i32(v(h) < v(l1*base.I64_extend_i32_u(d)))
		}
		return 0
	}
	return 1
}
func Fn61131(m *base.Module, l0 int32) {
	a := m.M
	var c, h, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(c) < u(h) {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		*I(p.Add(a, v(u(l0))+8)) = c + 4
		d = 24
		e = 65280
		f = 8
		g = b<<(uint(d)%32) | b&e<<(uint(f)%32) | (i(u(b)>>(uint(f)%32))&e | i(u(b)>>(uint(d)%32)))
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 1
		g = 0
	}
	*I(p.Add(a, u(l0))) = g
	return
}
func Fn61205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, k, l i
	var d j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(e+l1<<3)), 0, 8)))
	if d != -1 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 4))) = -1
		g = 1
		*B(p.Add(a, v(u(l0))+564)) = b(g)
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
		k = Fn61206(m, l0, h+l1*68, d, 0)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		return k
	}
	f = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(f+496)), 0, 4))) = 137
	return -1
}
func Fn61260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, f, d, g, e, h, k, l i
	var n j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2128, 8)))
			*J(p.Add(a, v(u(b))+2128)) = n + 1
		}
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d != 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		k = Fn61188(m, h, l1, l2)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		return k
	}
	g = m.G1
	e = 133
	*I(p.Add(a, base.MemoryEA(m, v(u(g+496)), 0, 4))) = e
	return e
}
func Fn61427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var e, g, c, h, f, d, j, k, a i
	if l0 == 0 {
		return 0
	}
	e = 0
	g = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, e, i(18701376), 4)))))
	if u(g) < u(l0) {
		a = e
		goto a
	}
	c = 0
	h = *I(p.Add(b, base.MemoryEA(m, 0, 18701332, 4)))
	f = h + l0<<8 + -256
	if f == c {
		a = c
		goto a
	}
	d = Fn61822(m, f, l1, l2, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if d == 0 {
		a = c
		goto a
	}
	Fn62417(m, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	a = d
a:
	return a
b:
	return 0
}
func Fn61672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, f, o, g, b, h, j, k, c, l i
	d = l1 & 140654622
	e = l1 & 1057
	if l1&32 == 0 {
		k = d
		c = e
	} else {
		n = m.G1
		f = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
		if f != 0 {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
			b = base.B2i32(g == 8) | base.B2i32(g == 34)
		} else {
			b = 0
		}
		if b != 0 {
			h = d
		} else {
			h = 1
		}
		if b != 0 {
			j = e
		} else {
			j = l1 & 1025
		}
		k = h
		c = j
	}
	if l3 == 0 {
		if k != 0 {
			l = 1
		} else {
			l = 2
		}
		return l
	}
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
		return 2
	}
	return 1
}
func Fn61676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, f, o, g, b, h, j, c, k, l i
	d = l1 & 1071
	e = l1 & 140523536
	if l1&32 == 0 {
		c = d
		k = e
	} else {
		n = m.G1
		f = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
		if f != 0 {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
			b = base.B2i32(g == 8) | base.B2i32(g == 34)
		} else {
			b = 0
		}
		if b != 0 {
			h = e
		} else {
			h = 1
		}
		if b != 0 {
			j = d
		} else {
			j = l1 & 1039
		}
		c = j
		k = h
	}
	if l3 == 0 {
		if k != 0 {
			l = 1
		} else {
			l = 2
		}
		return l
	}
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
		return 2
	}
	return 1
}
func Fn61954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var P u
	a := m.M
	var e, d, Q, f, b, R, g, h, c, S i
	var k, T, V, W, X, l, Y, n, o, Z, aa, ab, ac, q, ad, r j
	var s, ae, af, ag, ah, t, ai, w, x, aj, ak, al, am, y, an, z j
	var A, ao, ap, aq, ar, C, as, D, E, at, au, av, aw, F, ax, G j
	var H, ay, az, aA, aB, I, aC, K, L, aD, aE, aF, aG, N, aH, O j
	if l2 == 0 {
	} else {
		e = l2
		d = l0 + 420
		for {
			P++
			if P&2047 == 0 {
				base.SpinRelax()
			}
			Q = 0
			f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
			if f == Q {
			} else {
				b = f + 200
				R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
				if R != 1 {
				} else {
					k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
					if k == 0 {
					} else {
						T = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
						*J(p.Add(a, u(l1))) = T + k
						V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
						W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
						*J(p.Add(a, v(u(l1))+8)) = V + W
						X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
						l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
						if v(X) <= v(l) {
						} else {
							*J(p.Add(a, v(u(l1))+16)) = l
						}
						Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
						n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
						if v(n) <= v(Y) {
						} else {
							*J(p.Add(a, v(u(l1))+24)) = n
						}
					}
					o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
					if o == 0 {
					} else {
						Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
						*J(p.Add(a, u(l1))) = Z + o
						aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
						ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
						*J(p.Add(a, v(u(l1))+8)) = aa + ab
						ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
						q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
						if v(ac) <= v(q) {
						} else {
							*J(p.Add(a, v(u(l1))+16)) = q
						}
						ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
						r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
						if v(r) <= v(ad) {
						} else {
							*J(p.Add(a, v(u(l1))+24)) = r
						}
					}
					s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
					if s == 0 {
					} else {
						ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
						*J(p.Add(a, u(l1))) = ae + s
						af = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
						ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
						*J(p.Add(a, v(u(l1))+8)) = af + ag
						ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
						t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
						if v(ah) <= v(t) {
						} else {
							*J(p.Add(a, v(u(l1))+16)) = t
						}
						ai = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
						w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
						if v(w) <= v(ai) {
						} else {
							*J(p.Add(a, v(u(l1))+24)) = w
						}
					}
					x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
					if x == 0 {
					} else {
						aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
						*J(p.Add(a, u(l1))) = aj + x
						ak = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
						al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
						*J(p.Add(a, v(u(l1))+8)) = ak + al
						am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
						y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
						if v(am) <= v(y) {
						} else {
							*J(p.Add(a, v(u(l1))+16)) = y
						}
						an = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
						z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
						if v(z) <= v(an) {
						} else {
							*J(p.Add(a, v(u(l1))+24)) = z
						}
					}
				}
			}
			g = e + -1
			if g != 0 {
				e = g
				d = d + 4
				continue
			}
			break
			break
		}
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(676), 4)))))
	if h == 0 {
	} else {
		c = h + 200
		S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		if S != 1 {
		} else {
			A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			if A == 0 {
			} else {
				ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				*J(p.Add(a, u(l1))) = ao + A
				ap = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
				aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
				*J(p.Add(a, v(u(l1))+8)) = ap + aq
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
				C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
				if v(ar) <= v(C) {
				} else {
					*J(p.Add(a, v(u(l1))+16)) = C
				}
				as = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
				D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
				if v(D) <= v(as) {
				} else {
					*J(p.Add(a, v(u(l1))+24)) = D
				}
			}
			E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
			if E == 0 {
			} else {
				at = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				*J(p.Add(a, u(l1))) = at + E
				au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
				av = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
				*J(p.Add(a, v(u(l1))+8)) = au + av
				aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
				F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
				if v(aw) <= v(F) {
				} else {
					*J(p.Add(a, v(u(l1))+16)) = F
				}
				ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
				G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
				if v(G) <= v(ax) {
				} else {
					*J(p.Add(a, v(u(l1))+24)) = G
				}
			}
			H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
			if H == 0 {
			} else {
				ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				*J(p.Add(a, u(l1))) = ay + H
				az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
				aA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
				*J(p.Add(a, v(u(l1))+8)) = az + aA
				aB = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
				I = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
				if v(aB) <= v(I) {
				} else {
					*J(p.Add(a, v(u(l1))+16)) = I
				}
				aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
				K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
				if v(K) <= v(aC) {
				} else {
					*J(p.Add(a, v(u(l1))+24)) = K
				}
			}
			L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
			if L == 0 {
			} else {
				aD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				*J(p.Add(a, u(l1))) = aD + L
				aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
				aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
				*J(p.Add(a, v(u(l1))+8)) = aE + aF
				aG = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
				N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
				if v(aG) <= v(N) {
				} else {
					*J(p.Add(a, v(u(l1))+16)) = N
				}
				aH = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
				O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
				if v(O) <= v(aH) {
				} else {
					*J(p.Add(a, v(u(l1))+24)) = O
				}
			}
		}
	}
	return
}
func Fn61963(m *base.Module) int64 {
	a := m.M
	var l, b, n, d, o, c, e, q i
	var f, g, h, r, s, t, w, x, k j
	l = m.G0
	b = l - 16
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 15041312, 1))))
	if n != 1 {
		k = 0
	} else {
		d = 0
		o = m.G0
		c = o - 16
		m.G0 = c
		e = Fn9115(m, d, 1, c+8)
		a = m.M
		if e == d {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
			f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			g = 1000000000
			h = base.I64_div_u_s(f, g)
			*J(p.Add(a, u(b))) = h
			r = f - h*g
			*U(p.Add(a, v(u(b))+8)) = u(r)
		} else {
			q = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = e
		}
		m.G0 = c + 16
		s = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
		t = base.I64_div_u_s(s, j(100))
		w = *J(p.Add(a, u(b)))
		x = base.I64_div_u_s(t+w*10000000, j(10))
		k = x
	}
	m.G0 = b + 16
	return k
}
func Fn62055(m *base.Module, l0 int32) {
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
func Fn62081(m *base.Module) {
	a := m.M
	var n, b, o, c, q, e, r, g, f, h, s, j, t, l, w, d i
	var x, y, z i
	_ = q
	n = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18699068, 4)))
	if b == n {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		c = *I(p.Add(a, v(u(b))+4))
		q = base.B2i32(c < 0)
		if c < 0 {
			e = o
		} else {
			e = c
		}
		if e == 0 {
			l = c
		} else {
			r = *I(p.Add(a, v(u(b))+8))
			if c < 0 {
				g = r
			} else {
				g = b + 8
			}
			f = g
			h = e << 2
			for {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				Fn9058(m, s)
				a = m.M
				j = h + -4
				if j != 0 {
					f = f + 4
					h = j
					continue
				}
				break
				break
			}
			t = *I(p.Add(a, v(u(b))+4))
			l = t
		}
		if l < 0 {
			*I(p.Add(a, v(u(b))+12)) = 0
		} else {
			*I(p.Add(a, v(u(b))+4)) = 0
		}
		w = 0
		d = *I(p.Add(a, k[64]))
		if d == w {
		} else {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			if -1 < x {
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				Fn9058(m, y)
				a = m.M
			}
			Fn9018(m, d, 48)
			a = m.M
		}
	}
	z = 0
	*I(p.Add(a, k[64])) = z
	return
}
func Fn62082(m *base.Module) {
	a := m.M
	var n, b, o, c, q, e, r, g, f, h, s, j, t, l, w, d i
	var x, y, z i
	_ = q
	n = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18699072, 4)))
	if b == n {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		c = *I(p.Add(a, v(u(b))+4))
		q = base.B2i32(c < 0)
		if c < 0 {
			e = o
		} else {
			e = c
		}
		if e == 0 {
			l = c
		} else {
			r = *I(p.Add(a, v(u(b))+8))
			if c < 0 {
				g = r
			} else {
				g = b + 8
			}
			f = g
			h = e << 2
			for {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				Fn9058(m, s)
				a = m.M
				j = h + -4
				if j != 0 {
					f = f + 4
					h = j
					continue
				}
				break
				break
			}
			t = *I(p.Add(a, v(u(b))+4))
			l = t
		}
		if l < 0 {
			*I(p.Add(a, v(u(b))+12)) = 0
		} else {
			*I(p.Add(a, v(u(b))+4)) = 0
		}
		w = 0
		d = *I(p.Add(a, k[65]))
		if d == w {
		} else {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			if -1 < x {
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				Fn9058(m, y)
				a = m.M
			}
			Fn9018(m, d, 48)
			a = m.M
		}
	}
	z = 0
	*I(p.Add(a, k[65])) = z
	return
}
func Fn62083(m *base.Module) {
	a := m.M
	var n, b, o, c, q, e, r, g, f, h, s, j, t, l, w, d i
	var x, y, z i
	_ = q
	n = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18699076, 4)))
	if b == n {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		c = *I(p.Add(a, v(u(b))+4))
		q = base.B2i32(c < 0)
		if c < 0 {
			e = o
		} else {
			e = c
		}
		if e == 0 {
			l = c
		} else {
			r = *I(p.Add(a, v(u(b))+8))
			if c < 0 {
				g = r
			} else {
				g = b + 8
			}
			f = g
			h = e << 2
			for {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				Fn9058(m, s)
				a = m.M
				j = h + -4
				if j != 0 {
					f = f + 4
					h = j
					continue
				}
				break
				break
			}
			t = *I(p.Add(a, v(u(b))+4))
			l = t
		}
		if l < 0 {
			*I(p.Add(a, v(u(b))+12)) = 0
		} else {
			*I(p.Add(a, v(u(b))+4)) = 0
		}
		w = 0
		d = *I(p.Add(a, k[66]))
		if d == w {
		} else {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			if -1 < x {
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				Fn9058(m, y)
				a = m.M
			}
			Fn9018(m, d, 48)
			a = m.M
		}
	}
	z = 0
	*I(p.Add(a, k[66])) = z
	return
}
func Fn62151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, k i
	var c j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = c
	*J(p.Add(b, u(a))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 96, 4)))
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
func Fn62309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if b == 0 {
	} else {
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = e + b
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
		*J(p.Add(a, v(u(l0))+16)) = f + g
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
		if v(h) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
		if v(d) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
	}
	return
}
func Fn62310(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if b == 0 {
	} else {
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = e + b
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
		*J(p.Add(a, v(u(l0))+16)) = f + g
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
		if v(h) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
		if v(d) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
	}
	return
}
func Fn62311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if b == 0 {
	} else {
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = e + b
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
		*J(p.Add(a, v(u(l0))+16)) = f + g
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
		if v(h) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
		if v(d) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
	}
	return
}
func Fn62535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, j, b, c, d, k, l, n, o, q, r, s, t i
	_, _, _, _, _ = k, l, n, o, r
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if e != 1 {
	} else {
		f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
		if -1 < f {
		} else {
			g = *I(p.Add(a, v(u(l1))+8))
			h = *I(p.Add(a, v(u(l1))+16))
			Fn9018(m, g, h&2147483647)
			a = m.M
		}
	}
	j = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = 20
	if l1 == 0 {
	} else {
		Fn9058(m, l1)
		a = m.M
		d = 1
		base.AtomicStore32_8(m, b, i(192), d)
		k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
		l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
		n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(c)))
		o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(c)))
		q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
		if q != 0 {
		} else {
			r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		s = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(c)))
		if u(c) <= u(s) {
		} else {
			t = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(t))
		}
	}
	return
}
func Fn63150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, B, o, e, l, q, C, D, E, r, s, F, G, t i
	var H, K, L, N, w, x, c i
	var O, n, y, z, f, A, P, g j
	d = 134
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(b) < u(h) {
		c = d
		goto a
	}
	B = *I(p.Add(a, k[67]))
	if u(h+B<<8) <= u(b) {
		c = d
		goto a
	}
	if b == 0 {
		c = d
		goto a
	}
	if (b-h)&255 != 0 {
		c = d
		goto a
	}
	o = l1 + 4
	O = *J(p.Add(a, v(u(l1))+16))
	e = l1 + 32
	l = b + 24
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if C != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l
b:
	t = 128
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = O
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = n
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l+t)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = H
	if n == 0 {
		goto c
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(z) < v(y) {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+12))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = f * z
	*J(p.Add(a, v(u(l0))+72)) = f * y
	A = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, v(u(l0))+64)) = f * A
	P = base.I64_div_u_s(A, n)
	*J(p.Add(a, v(u(l0))+80)) = f * P
f:
	if q&3 != 2 {
		x = 134
		goto g
	}
	L = 0
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if q == N {
		goto h
	}
	w = 134
i:
	x = w
g:
	c = x
a:
	return c
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	E = Fn27273(m)
	a = m.M
	r = *I(p.Add(a, v(u(b))+156))
	if u(E+-1) < u(D) {
		goto j
	}
	s = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = s
	if r == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(b))+164))
	G = Fn27273(m)
	a = m.M
	if u(G+-1) < u(F) {
		t = 136
		goto e
	}
	goto b
j:
	s = r
	goto k
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = g
	goto f
h:
	w = L
	goto i
}
func Fn63151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, B, o, e, l, q, C, D, E, r, s, F, G, t i
	var H, K, L, N, w, x, c i
	var O, n, y, z, f, A, P, g j
	d = 134
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(b) < u(h) {
		c = d
		goto a
	}
	B = *I(p.Add(a, k[68]))
	if u(h+B<<8) <= u(b) {
		c = d
		goto a
	}
	if b == 0 {
		c = d
		goto a
	}
	if (b-h)&255 != 0 {
		c = d
		goto a
	}
	o = l1 + 4
	O = *J(p.Add(a, v(u(l1))+16))
	e = l1 + 32
	l = b + 24
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if C != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l
b:
	t = 128
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = O
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = n
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l+t)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = H
	if n == 0 {
		goto c
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(z) < v(y) {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+12))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = f * z
	*J(p.Add(a, v(u(l0))+72)) = f * y
	A = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, v(u(l0))+64)) = f * A
	P = base.I64_div_u_s(A, n)
	*J(p.Add(a, v(u(l0))+80)) = f * P
f:
	if q&3 != 2 {
		x = 134
		goto g
	}
	L = 0
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if q == N {
		goto h
	}
	w = 134
i:
	x = w
g:
	c = x
a:
	return c
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	E = Fn27273(m)
	a = m.M
	r = *I(p.Add(a, v(u(b))+156))
	if u(E+-1) < u(D) {
		goto j
	}
	s = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = s
	if r == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(b))+164))
	G = Fn27273(m)
	a = m.M
	if u(G+-1) < u(F) {
		t = 136
		goto e
	}
	goto b
j:
	s = r
	goto k
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = g
	goto f
h:
	w = L
	goto i
}
func Fn63152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, B, o, e, l, q, C, D, E, r, s, F, G, t i
	var H, K, L, N, w, x, c i
	var O, n, y, z, f, A, P, g j
	d = 134
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(b) < u(h) {
		c = d
		goto a
	}
	B = *I(p.Add(a, k[69]))
	if u(h+B<<8) <= u(b) {
		c = d
		goto a
	}
	if b == 0 {
		c = d
		goto a
	}
	if (b-h)&255 != 0 {
		c = d
		goto a
	}
	o = l1 + 4
	O = *J(p.Add(a, v(u(l1))+16))
	e = l1 + 32
	l = b + 24
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if C != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l
b:
	t = 128
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = O
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = n
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l+t)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = H
	if n == 0 {
		goto c
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(z) < v(y) {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+12))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = f * z
	*J(p.Add(a, v(u(l0))+72)) = f * y
	A = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, v(u(l0))+64)) = f * A
	P = base.I64_div_u_s(A, n)
	*J(p.Add(a, v(u(l0))+80)) = f * P
f:
	if q&3 != 2 {
		x = 134
		goto g
	}
	L = 0
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if q == N {
		goto h
	}
	w = 134
i:
	x = w
g:
	c = x
a:
	return c
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	E = Fn27273(m)
	a = m.M
	r = *I(p.Add(a, v(u(b))+156))
	if u(E+-1) < u(D) {
		goto j
	}
	s = l
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = s
	if r == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(b))+164))
	G = Fn27273(m)
	a = m.M
	if u(G+-1) < u(F) {
		t = 136
		goto e
	}
	goto b
j:
	s = r
	goto k
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = g
	goto f
h:
	w = L
	goto i
}
func Fn63478(m *base.Module, l0 int32) {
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
func Fn64052(m *base.Module) int32 {
	a := m.M
	var n, c, f, o, g, q, r, s, t, e, d, w, h, x, y, j i
	var b, z, A, C, D, E, k, l, F i
	_, _, _ = r, w, F
	n = m.G0
	c = n - 16
	m.G0 = c
	f = 17820884
	o = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if o&15 != 0 {
		goto b
	}
	g = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if q == g {
		goto c
	}
b:
	r = Fn9547(m, f, 0)
	a = m.M
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9722668
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, s, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	e = 0
e:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18541104), 4)))))
	if d == 0 {
		goto a
	}
	w = 68
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	j = x + y*896
	if u(j) <= u(h) {
		goto a
	}
	b = h
f:
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+436, i(0), 4)))))
	if z&3 != 2 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+804)), 0, 4)))
	C = Fn62157(m, 18541648, A)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+808)), 0, 4)))
	E = Fn61787(m, 18542340, D)
	a = m.M
	Fn61621(m, b, C, E)
	a = m.M
g:
	k = b + 896
	if u(k) < u(j) {
		b = k
		goto f
	}
a:
	l = e + 1
	if l != 128 {
		e = l
		goto e
	}
	F = Fn9550(m, 17820884)
	a = m.M
	m.G0 = c + 16
	return 0
d:
	return 0
}
func Fn64259(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, h, j, k, l, n, o, q, r, s, g, c, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
	} else {
		f = e
		for {
			b = f + -36
			*I(p.Add(a, v(u(l0))+8)) = b
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+24))
				k = *I(p.Add(a, v(u(b))+32))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			l = i(*S(p.Add(a, v(u(b))+23)))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(b))+12))
				o = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			q = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < q {
			} else {
				r = *I(p.Add(a, u(b)))
				s = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, r, s&2147483647)
				a = m.M
			}
			g = *I(p.Add(a, v(u(l0))+8))
			if d != g {
				f = g
				continue
			}
			break
			break
		}
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, t-c)
		a = m.M
	}
	return l0
}
func Fn64483(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
		goto a
	}
	e = -12
	f = b - d + e
	g = base.I32_rem_u_s(f, i(12))
	*I(p.Add(a, v(u(l0))+8)) = b + (g - f) + e
a:
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = *I(p.Add(a, v(u(l0))+12))
	k = base.I32_div_s(j-c, i(12))
	Fn64488(m, h, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	return l0
c:
	return 0
}
func Fn64566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, o, E, q, d, r, s, t, X, Y, F, G, H, f, g, Z i
	var aa, ab, ac, I, w, b, x, y, h, z, ad, ae, J, K, L, N i
	var j, k, af, ag, ah, O, P, A, c, C, e, Q, R, S, T, l i
	var n, U, V, ai, W i
	if l0 != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	D = 0
f:
	return D
d:
	if l1 != 0 {
		goto g
	}
	return 1
e:
	D = -1
	goto f
g:
	if l2 != 0 {
		goto h
	}
	if l3 == 0 {
		goto i
	}
	o = 0
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if E == o {
		f = l1
		g = o
		goto a
	}
	q = l0 + 1
	d = l1
	r = E
j:
	s = r & 255
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if t != 0 {
		goto k
	}
	f = d
	g = s
a:
	Z = Fn9245(m, g)
	a = m.M
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ab = Fn9245(m, aa)
	a = m.M
	return Z - ab
h:
	if l3 == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	O = 0
n:
	return O
i:
	ac = Fn9471(m, l0, l1)
	a = m.M
	return ac
o:
	f = G
	g = o
	goto a
k:
	if r&255 == t {
		goto p
	}
	X = Fn9245(m, s)
	a = m.M
	Y = Fn9245(m, t)
	a = m.M
	if X != Y {
		f = d
		g = s
		goto a
	}
p:
	F = 1
	G = d + F
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if H != 0 {
		q = q + F
		d = G
		r = H
		goto j
	}
	goto o
l:
	if l2 != 0 {
		goto q
	}
	W = 0
r:
	return W
m:
	I = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if I == 0 {
		N = l1
		goto s
	}
	w = l0 + 1
	b = l1
	x = l2 + -1
	y = I
t:
	h = y & 255
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if z == 0 {
		j = b
		k = h
		goto b
	}
	if x == 0 {
		j = b
		k = h
		goto b
	}
	if y&255 == z {
		goto u
	}
	ad = Fn9245(m, h)
	a = m.M
	ae = Fn9245(m, z)
	a = m.M
	if ad != ae {
		j = b
		k = h
		goto b
	}
u:
	J = 1
	K = b + J
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if L != 0 {
		w = w + J
		b = K
		x = x + -1
		y = L
		goto t
	}
	N = K
s:
	j = N
	k = 0
b:
	af = Fn9245(m, k)
	a = m.M
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	ah = Fn9245(m, ag)
	a = m.M
	O = af - ah
	goto n
q:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if P != 0 {
		goto v
	}
	U = l1
	V = 0
w:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	W = V - ai
	goto r
v:
	A = l0 + 1
	c = l1
	C = l2 + -1
	e = P
x:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&255 != Q {
		l = c
		n = e
		goto c
	}
	if Q == 0 {
		l = c
		n = e
		goto c
	}
	if C == 0 {
		l = c
		n = e
		goto c
	}
	R = 1
	S = c + R
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if T != 0 {
		A = A + R
		c = S
		C = C + -1
		e = T
		goto x
	}
	l = S
	n = 0
c:
	U = l
	V = n & 255
	goto w
}
func Fn64629(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, h, j, k, g, c i
	_ = h
	d = -30
	if l0 == 0 {
		c = d
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		c = d
		goto a
	}
	e = 0
	*I(p.Add(a, u(l0))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == e {
		goto b
	}
	h = Fn52191(m, f, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	Fn9058(m, b)
	a = m.M
	if 128 < k {
		goto d
	}
	g = 0
e:
	c = g
a:
	return c
c:
	return 0
d:
	g = -50
	goto e
}
func Fn64646(m *base.Module) int32 {
	a := m.M
	var q, r, s, d, t, w, x, c, e, f, g, h, j, l, y, z i
	var n, o i
	_, _, _, _ = t, x, y, z
	q = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 23987832, 1))))
	if r == q {
		o = -1
		goto a
	}
	s = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 23987844, 4)))
	if d == s {
		goto b
	}
	t = Fn9563(m, d+73744, 0)
	a = m.M
	w = 0
	*B(p.Add(a, k[70])) = b(w)
	x = 23987844
	c = *I(p.Add(a, base.MemoryEA(m, 23987844, 0, 4)))
	if c == 0 {
		goto c
	}
	e = 0
	*I(p.Add(a, k[71])) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if f == e {
		goto d
	}
	g = f
e:
	h = g + -1
	*I(p.Add(a, v(u(c))+4)) = h
	Fn64648(m, c+16+h*144)
	a = m.M
	j = *I(p.Add(a, v(u(c))+4))
	if j != 0 {
		g = j
		goto e
	}
d:
	l = c + 73744
	y = Fn9562(m, l)
	a = m.M
	z = Fn9556(m, l)
	a = m.M
	Fn9058(m, c)
	a = m.M
c:
	return 0
a:
	return o
b:
	n = 0
	*B(p.Add(a, k[70])) = b(n)
	o = n
	goto a
}
func Fn64734(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c, d, e, f, g, h, k, b, l i
	var n j
	_, _ = c, f
	a = m.G0
	c = Fn28763(m, l0, l1)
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
	Fn52473(m, 446766)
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
func Fn64739(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, r, Q, s, f, t, w, x, g, y, c, z, R, S, A, C i
	var T, U, D, V, W, h, l, n, E, o, F, b, G, X, H, d i
	var e, K, L, q, N, O, Y, Z i
	var aa, ab j
	_, _, _, _, _, _ = Q, T, U, V, Y, Z
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906812, 1))))
	if P != 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r == 0 {
		goto b
	}
	Q = 0
	s = *I(p.Add(a, k[72]))
	f = *I(p.Add(a, k[73]))
	t = (s - f) >> 4
	w = 1
	if u(w) < u(t) {
		goto f
	}
	x = w
g:
	g = l0
	y = r
h:
	if s == f {
		goto a
	}
	c = f
	z = x
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	S = Fn9471(m, y, R)
	a = m.M
	if S == 0 {
		goto j
	}
	A = z + -1
	if A == 0 {
		goto a
	}
	c = c + 16
	z = A
	goto i
k:
	return 0
c:
	goto k
e:
	U = Fn9546(m, 17820884)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if D == 0 {
		goto l
	}
	V = 0
	W = *I(p.Add(a, k[72]))
	h = *I(p.Add(a, k[73]))
	l = (W - h) >> 4
	n = l0
	E = D
	o = i(u(l) >> 1)
m:
	if u(l) < 2 {
		q = o
		goto d
	}
	F = l
	b = o
	G = 0
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h+b<<4)), 0, 4)))
	H = Fn9471(m, E, X)
	a = m.M
	if 0 <= H {
		goto o
	}
	d = b
	e = G
p:
	K = 1
	L = i(u(d+e) >> (uint(K) % 32))
	if u(K) < u(d-e) {
		F = d
		b = L
		G = e
		goto n
	}
	N = L
q:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if O != 0 {
		n = n + 16
		E = O
		o = N
		goto m
	}
l:
	Fn26891(m)
	a = m.M
	Y = 0
	ab = *J(p.Add(a, base.MemoryEA(m, 0, 17906816, 8)))
	*J(p.Add(a, k[24])) = ab + 1
	Z = Fn9550(m, 17820884)
	a = m.M
	goto c
b:
	Fn26891(m)
	a = m.M
	T = 0
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 17906816, 8)))
	*J(p.Add(a, k[24])) = aa + 1
	goto c
f:
	x = t
	goto g
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if C != 0 {
		g = g + 16
		y = C
		goto h
	}
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+q<<4)), 8, 4))) = 0
	N = q
	goto q
o:
	if H == 0 {
		q = b
		goto d
	}
	d = F
	e = b
	goto p
}
func Fn64799(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, c, g i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	Fn15659(m, a+14, e, 859234, 12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 1))))
	if c != 0 {
		goto b
	}
	*I(p.Add(b, u(a))) = 859234
	Fn52178(m, 1227, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return c ^ 1
a:
	return 0
}
func Fn64800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, b i
	c = m.G0
	d = Fn64799(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		b = 1227
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17821152, 4)))
	g = Fn14662(m, l0, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 460, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l2)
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
func Fn64804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 476, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l2, l3, l4)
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
func Fn64852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, c, d, e, f, g, h, k, b, l i
	var n j
	_ = f
	a = m.G0
	c = Fn22943(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = c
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
	Fn52473(m, 95242)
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
func Fn64875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var e, c, d, f, g, h, k, l, n, o, q, r i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+l2<<2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if k != 1 {
		} else {
			l = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(l)
		}
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		h = f & (g ^ -1)
		*B(p.Add(a, u(d))) = b(h)
	}
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, j, i) i)(m, c, l3, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	return base.B2i32(q != 0)
}
func Fn64904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = *I(p.Add(a, k[74]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	l = m.T0[j].(func(*base.Module, i, i, i) i)(m, g, l1, l2)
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
func Fn64916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, b i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 23988132, 4)))
	e = Fn64897(m, d, 5)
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
	h = *I(p.Add(a, k[75]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = m.T0[j].(func(*base.Module, i, i, i) i)(m, g, l1, l2)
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
func Fn64964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, k, h, j, d, e i
	f = 1
	if l0 == 0 {
		e = f
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
			e = f
		} else {
			g = 0
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
			k = *I(p.Add(a, v(u(b))+44))
			if u(k) <= u(c) {
				d = g
			} else {
				h = 0
				j = *I(p.Add(a, v(u(b))+8))
				if j == h {
					d = h
				} else {
					*I(p.Add(a, v(u(b))+48)) = c + 1
					d = j + c*84
				}
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
			e = g
		}
	}
	return e
}
func Fn65132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, g, h, j, A, l, n, e, B, o, C, q, r, b, s i
	var t, D, c, w, x, y, f i
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	z = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6348, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	if j == 0 {
		l = l0
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	l = A
d:
	if h == 0 {
		goto b
	}
	n = h + 12
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if e == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if B != l {
		n = e
		goto e
	}
	w = 1
f:
	x = 1
	if w == 0 {
		f = x
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 4)))
	if l1|y == 0 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	if y != 0 {
		f = x
		goto c
	}
h:
	*I(p.Add(a, v(u(l0))+1432)) = l1
g:
	f = 0
c:
	return f
a:
	w = c
	goto f
b:
	o = *I(p.Add(a, v(u(g))+v(k[76])))
	if j == 0 {
		q = l0
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	q = C
i:
	if o == 0 {
		c = d
		goto a
	}
	r = o + 12
j:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = 0
	t = base.B2i32(b != s)
	if b == s {
		c = t
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if D != q {
		r = b
		goto j
	}
	c = t
	goto a
}
func Fn65135(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
		return 1
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	f = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < f {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, g, h&2147483647)
	a = m.M
c:
	Fn9018(m, l0, 28)
	a = m.M
	return 0
b:
	return 0
}
func Fn65229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, w, f, l, n, b, e, o, x, j, y, q, r, g, h, z i
	var k, A, s, c, B, t, C, D i
	d = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l1
	l = 12
	n = l0 + l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f+l)), 0, 4)))
	o = base.I32_popcnt(b)
	if 1 < u(o) {
		goto d
	}
	j = (b + -1) & e
b:
	y = *I(p.Add(a, u(n)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y+j<<2)), 0, 4)))
	if q == 0 {
		c = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == 0 {
		c = d
		goto a
	}
	g = r
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if e == h {
		goto f
	}
	if 1 < u(o) {
		goto g
	}
	k = h & (b + -1)
c:
	if k != j {
		c = d
		goto a
	}
h:
	s = *I(p.Add(a, u(g)))
	if s != 0 {
		g = s
		goto e
	}
	c = d
a:
	if c != 0 {
		goto i
	}
	t = 0
j:
	C = Fn65226(m, l0, t, f, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	m.G0 = f + 16
	return C
i:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	t = B
	goto j
d:
	if u(e) < u(b) {
		j = e
		goto b
	}
	x = base.I32_rem_u_s(e, b)
	j = x
	goto b
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if A != e {
		goto h
	}
	c = g
	goto a
g:
	if u(h) < u(b) {
		k = h
		goto c
	}
	z = base.I32_rem_u_s(h, b)
	k = z
	goto c
k:
	return 0
}
func Fn65240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, g, c, d, e, a i
	b = 0
	if l2-l1 < 2 {
		a = b
	} else {
		g = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1)), 0, 1))))
		if 88 < u((g+95)&255) {
			a = b
		} else {
			c = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1)), 1, 1))))
			if u((c+-64)&255) < 63 {
				a = 2
			} else {
				d = c & 255
				if u(d) < 161 {
					a = 0
				} else {
					if d == 255 {
						e = 0
					} else {
						e = 2
					}
					a = e
				}
			}
		}
	}
	return a
}
func Fn65305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, c, q, r, j, k, s, t, d, b, e, l, w, x, y, L i
	var z, N, A, C, f, g, n, o, D, E, h, F, G, H, J i
	K = m.G0
	c = K - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	q = c + 12
	r = c + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if l2 == 0 {
		n = j
		o = k
		goto a
	}
	if l4 == 0 {
		n = j
		o = k
		goto a
	}
	s = j + l4
	t = k + l2
	d = j
	b = k
d:
	e = Fn65293(m, b, b, t)
	a = m.M
	l = Fn65293(m, b, d, s)
	a = m.M
	if e == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	w = Fn65309(m, l0, b, e)
	a = m.M
	x = Fn65309(m, l0, d, l)
	a = m.M
	if w != x {
		goto e
	}
	f = d + l
	g = b + e
f:
	if u(t) <= u(g) {
		n = f
		o = g
		goto a
	}
	if u(f) < u(s) {
		d = f
		b = g
		goto d
	}
	n = f
	o = g
a:
	*I(p.Add(a, u(q))) = o
	*I(p.Add(a, u(r))) = n
	h = 0
b:
	m.G0 = c + 16
	F = l2 - l4
	if u(l4) < u(l2) {
		goto g
	}
	G = F
h:
	if l5 != 0 {
		goto i
	}
	H = F
j:
	if h != 0 {
		goto k
	}
	J = H
l:
	return J
m:
	if e != 0 {
		goto n
	}
	E = -1
o:
	h = E
	goto b
p:
	h = z - A
	goto b
e:
	if u(x) < u(w) {
		goto q
	}
	D = -1
r:
	h = D
	goto b
c:
	if l|e != 0 {
		goto m
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+L)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+N)), 0, 1))))
	if z != A {
		goto p
	}
	C = 1
	f = d + C
	g = b + C
	goto f
q:
	D = 1
	goto r
n:
	E = 1
	goto o
g:
	G = 0
	goto h
i:
	H = G
	goto j
k:
	J = h
	goto l
}
func Fn65312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, c, s, q, t, r, j, k, w, x, d, b, e, l, y, z i
	var A, K, C, L, D, E, f, g, n, o, F, G, h, H i
	J = m.G0
	c = J - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	s = c + 12
	q = Fn9478(m, l1)
	a = m.M
	t = c + 8
	r = Fn9478(m, l2)
	a = m.M
	j = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if q == 0 {
		n = j
		o = k
		goto a
	}
	if r == 0 {
		n = j
		o = k
		goto a
	}
	w = j + r
	x = k + q
	d = j
	b = k
d:
	e = Fn65293(m, b, b, x)
	a = m.M
	l = Fn65293(m, b, d, w)
	a = m.M
	if e == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	y = Fn65309(m, l0, b, e)
	a = m.M
	z = Fn65309(m, l0, d, l)
	a = m.M
	if y != z {
		goto e
	}
	f = d + l
	g = b + e
f:
	if u(x) <= u(g) {
		n = f
		o = g
		goto a
	}
	if u(f) < u(w) {
		d = f
		b = g
		goto d
	}
	n = f
	o = g
a:
	*I(p.Add(a, u(s))) = o
	*I(p.Add(a, u(t))) = n
	h = 0
b:
	m.G0 = c + 16
	if h != 0 {
		goto g
	}
	H = q - r
h:
	return H
i:
	if e != 0 {
		goto j
	}
	G = -1
k:
	h = G
	goto b
l:
	h = C - D
	goto b
e:
	if u(z) < u(y) {
		goto m
	}
	F = -1
n:
	h = F
	goto b
c:
	if l|e != 0 {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+K)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+L)), 0, 1))))
	if C != D {
		goto l
	}
	E = 1
	f = d + E
	g = b + E
	goto f
m:
	F = 1
	goto n
j:
	G = 1
	goto k
g:
	H = h
	goto h
}
func Fn65330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, e, g, a, f i
	if u(l2) < u(l3) {
		if u(l1) <= 65535 {
			d = 0
			e = *I(p.Add(c, base.MemoryEA(m, v(u(i(u(l1)>>6)&67108860)), 13437904, 4)))
			if e == d {
				a = d
			} else {
				g = i(*B(p.Add(c, base.MemoryEA(m, v(u(e+l1&255)), 0, 1))))
				a = g
			}
			*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a)
			f = 0
			return base.B2i32(l1 == f) | base.B2i32(a&255 != f)
		}
		return 0
	}
	return -101
}
func Fn65489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, e, a, j, k, f, l, g, h, c i
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4))) = d
	if l3 == d {
		c = l1
		goto a
	}
	e = l3
	a = l1
b:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 4, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, a, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if f != 0 {
		goto d
	}
	*I(p.Add(b, u(l4))) = base.B2i32(u(a) < u(l2))
	c = a
a:
	return c - l1
e:
	c = g
	goto a
d:
	g = a + f
	h = e + -1
	if h != 0 {
		e = h
		a = g
		goto b
	}
	goto e
c:
	return 0
}
func Fn65681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, e, a, c, f, g, d, h i
	if l1|l0 != 0 {
		b = l0*365 + l1*31 + l2 + -31
		if 2 < u(l1) {
			e = base.I32_div_s(l1<<2+23, i(-10))
			a = l0
			c = b + e
		} else {
			a = l0 + -1
			c = b
		}
		f = base.I32_div_s(a, i(4))
		g = base.I32_div_s(a, i(100))
		d = 3
		h = base.I32_div_s(g*d+d, i(-4))
		return f + c + h
	}
	return 0
}
func Fn65743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h j
	var b, c, d, k, l, e, f i
	if u(l2) < 16 {
		f = 0
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = g
	b = 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = h
	c = 16
	d = Fn65733(m, l0+c, l1+c, l2+-16, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	return d + 16
a:
	return f
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if l == 1 {
		goto d
	}
	e = 16
e:
	f = e
	goto a
b:
	return 0
d:
	e = 0
	goto e
}
func Fn65749(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	_ = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2460, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+724))
	if c == 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(l0))+728))
	m.T0[c].(func(*base.Module, i, i))(m, d, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2476, 4)))
	g = Fn65753(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.MemoryFill(m, l0+2460, i(0), i(36))
	return
c:
	Fn9058(m, b)
	a = m.M
	goto a
b:
	return
}
func Fn65976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b, f, g, d, e i
	if l2 != 0 {
		a = 1
	} else {
		a = 5
	}
	if u(l1) < u(a) {
		e = -72
	} else {
		b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+a+-1)), 0, 1))))
		f = *I(p.Add(c, base.MemoryEA(m, v(u(b&3<<2)), 14731184, 4)))
		g = *I(p.Add(c, base.MemoryEA(m, v(u(i(u(b)>>4)&12)), 14731200, 4)))
		d = b & 32
		e = f + a + g + base.B2i32(d == 0) + base.B2i32(u(b) < 64)&i(u(d)>>5)
	}
	return e
}
func Fn66125(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, f, g, h, b, c, k, l, n, o i
	var q, r j
	e = m.G1
	d = e + 576
	q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if q != r {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	b = f
b:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	if c == 0 {
		goto c
	}
	k = c + -12
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(k))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	return l + c
a:
	g = Fn66114(m, l0, 16)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
d:
	return 0
c:
	n = Fn66119(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	return n
}
func Fn66126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, f, g, h, k, l, d, n, o, q i
	var r, s j
	_ = l
	e = m.G1
	c = e + 576
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if r != s {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if u(l1) <= u(f-g) {
		goto c
	}
	h = Fn66115(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return h
b:
	o = Fn66113(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
c:
	l = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	n = d + l1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), u(n))
	return d
a:
	return 0
}
func Fn66400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, c, f, d, g, h, j, k, l i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b < e {
		goto b
	}
	c = b
c:
	f = c + -1
	if u(c) < u(f) {
		goto d
	}
	d = f
e:
	g = i(*B(p.Add(a, v(u(l1))+1)))
	if g&1 != 0 {
		goto f
	}
	Fn66403(m, l2, d, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn66403(m, l2, 1, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	c = e
	goto c
d:
	d = b
	goto e
f:
	Fn66403(m, l2, 1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn66403(m, l2, d, 32)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn66411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, f, g, h, k i
	var e j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = base.I32_wrap_i64(j(v(e) >> 32))
	if u(d) < u(c) {
		b = d
	} else {
		b = c
	}
	if b == 0 {
	} else {
		f = *I(p.Add(a, u(l0)))
		base.MemoryCopy(m, f, base.I32_wrap_i64(e), b)
	}
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = g + b
	h = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = h - b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = k + c
	return
}
func Fn66447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, k, e, l, r, n, s, t, w, b, f, o, x, y, z i
	var A, c, g, q i
	var B, C j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(l1))) = d
	if l0 != h {
		goto d
	}
	if l1 == l0 {
		goto e
	}
	k = l1
f:
	return k
d:
	if l1 == l0 {
		goto b
	}
	e = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if r != s {
		c = e
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+16))
	w = *I(p.Add(a, v(u(d))+16))
	if t != w {
		c = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if f == 0 {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if o != 0 {
		goto h
	}
g:
	if b != 0 {
		goto i
	}
	g = 1
c:
	if g == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(d))+4))
	if q == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l1))+4)) = q
	return l0
e:
	k = 0
	goto f
b:
	return l0
a:
	g = c
	goto c
h:
	if b == 0 {
		c = e
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if o != y {
		c = e
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if z != A {
		c = e
		goto a
	}
	B = *J(p.Add(a, u(f)))
	C = *J(p.Add(a, u(b)))
	c = base.B2i32(B == C)
	goto a
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = base.B2i32(x == 0)
	goto c
j:
	*I(p.Add(a, v(u(l1))+4)) = d
	goto b
}
func Fn66469(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, j, b, k, l, n, o i
	c = 0
	d = base.AtomicLoad32_8u(m, c, i(23992980))
	if d != 1 {
		b = c
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, 0, 23992972, 4)))
		f = m.G1
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f+376)), 0, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h+e<<2)), 0, 4)))
		b = j
	}
	k = base.AtomicLoad32_8u(m, b, i(316))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(308), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(312), 4)))))
	if k != 0 {
	} else {
		if l-n < 61 {
		} else {
			o = 1
			base.AtomicStore32_8(m, b, i(316), o)
		}
	}
	return
}
func Fn66498(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = 0
	c = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(i(1707250555))))
	if c == b {
		goto b
	}
	d = Fn66507(m, l0, 3, 14736528, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
b:
	f = Fn8051(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 23992964, 4))) = f
	h = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(221))))
	if h == 94570706 {
	}
c:
	return
a:
	return
}
