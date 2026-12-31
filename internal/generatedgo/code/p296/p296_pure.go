package p296

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p295"
	"sync/atomic"
	p "unsafe"
)

func Fn334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, b, l, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 604, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))))
	if f&8 == 0 {
		c = d
		goto b
	}
	g = Fn5219(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		c = d
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531362, 4692, 354832)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 20, 318, b, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = b
b:
	return c
a:
	return 0
}
func Fn496(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, e, f, c i
	if l0 == 0 {
		return 0
	}
	a = -368
a:
	b = a + 8
	if b == 0 {
		goto b
	}
	e = i(*H(p.Add(d, base.MemoryEA(m, v(u(a+i(k[0]))), 0, 2))))
	if e != l0 {
		a = b
		goto a
	}
	f = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[1]))), 0, 4)))
	return f
b:
	if l1 != 0 {
		goto c
	}
	c = 0
d:
	return c
c:
	c = l0 | 16777216
	goto d
}
func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, d, f, g, h, j, c i
	e = m.G0
	a = e - 16
	m.G0 = a
	d = 1
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = Fn3445(m, f, l1, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if 1 <= g {
		if l2 == 0 {
			c = d
		} else {
			j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
			*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
			c = d
		}
	} else {
		c = 0
	}
	m.G0 = a + 16
	return c
}
func Fn603(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d i
	b = Fn3730(m, 8, 532414, 24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = b
	c = Fn126(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	if c == 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	Fn3734(m, b, 532414, 32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, v(u(l0))+68)) = d
	return d
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	if u(l3) < 16385 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 532414, 617, 142737)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return -1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 1
	f = Fn608(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
}
func Fn665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, d, g, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < 2 {
		e = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		d = f << 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		*I(p.Add(a, v(u(l0))+4)) = c + -2
		*I(p.Add(a, u(l0))) = b + 2
		*I(p.Add(a, u(l1))) = d | g
		e = 1
	}
	return e
}
func Fn780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, d, g, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < 2 {
		e = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		d = f << 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		*I(p.Add(a, v(u(l0))+4)) = c + -2
		*I(p.Add(a, u(l0))) = b + 2
		*I(p.Add(a, u(l1))) = d | g
		e = 1
	}
	return e
}
func Fn821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, d, g, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < 2 {
		e = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		d = f << 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		*I(p.Add(a, v(u(l0))+4)) = c + -2
		*I(p.Add(a, u(l0))) = b + 2
		*I(p.Add(a, u(l1))) = d | g
		e = 1
	}
	return e
}
func Fn898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, d, g, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < 2 {
		e = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		d = f << 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		*I(p.Add(a, v(u(l0))+4)) = c + -2
		*I(p.Add(a, u(l0))) = b + 2
		*I(p.Add(a, u(l1))) = d | g
		e = 1
	}
	return e
}
func Fn900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, j, d i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == c {
		d = c
	} else {
		f = e + -1
		g = *I(p.Add(a, u(l0)))
		b = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		if u(f) < u(b) {
			d = c
		} else {
			*I(p.Add(a, v(u(l0))+4)) = f - b
			h = 1
			j = g + h
			*I(p.Add(a, u(l0))) = j + b
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = b
			*I(p.Add(a, u(l1))) = j
			d = h
		}
	}
	return d
}
func Fn940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, d, g, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < 2 {
		e = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		d = f << 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		*I(p.Add(a, v(u(l0))+4)) = c + -2
		*I(p.Add(a, u(l0))) = b + 2
		*I(p.Add(a, u(l1))) = d | g
		e = 1
	}
	return e
}
func Fn998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, d, g, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < 2 {
		e = 0
	} else {
		b = *I(p.Add(a, u(l0)))
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		d = f << 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		*I(p.Add(a, v(u(l0))+4)) = c + -2
		*I(p.Add(a, u(l0))) = b + 2
		*I(p.Add(a, u(l1))) = d | g
		e = 1
	}
	return e
}
func Fn1001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, j, d i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == c {
		d = c
	} else {
		f = e + -1
		g = *I(p.Add(a, u(l0)))
		b = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		if u(f) < u(b) {
			d = c
		} else {
			*I(p.Add(a, v(u(l0))+4)) = f - b
			h = 1
			j = g + h
			*I(p.Add(a, u(l0))) = j + b
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = b
			*I(p.Add(a, u(l1))) = j
			d = h
		}
	}
	return d
}
func Fn1067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, d, l, c i
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, u(l1)))
	h = Fn1068(m, l0, f, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = b
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = k & 128
	*I(p.Add(a, v(u(l0))+12)) = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = l&-129 | d
	c = 1
a:
	return c
b:
	return 0
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var f, a, b, g, h, c, d i
	f = m.G0
	a = f - 16
	m.G0 = a
	if 1 <= l2 {
		goto a
	}
	d = 0
b:
	m.G0 = a + 16
	return d
a:
	b = Fn1275(m, l0, l1, l2, a+12)
	e = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 12, 4)))
	if 0 < b {
		goto d
	}
	c = b
e:
	d = c
	goto b
c:
	return 0
d:
	c = h
	goto e
}
func Fn1284(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c i
	_ = e
	if l0 != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		e = Fn1277(m, l0, 7, 0, l0)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		b = *I(p.Add(a, v(u(l0))+44))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = b
		}
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = c
		}
		*J(p.Add(a, v(u(l0))+44)) = 0
		return d
	}
	return 0
}
func Fn1291(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 56, 527555, 39)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn3747(m, l1, 527555, 42)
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
	Fn3734(m, a, 527555, 43)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(b, u(a))) = l0
	return a
a:
	return 0
}
func Fn1586(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n i
	Fn1582(m, 1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17636716, 4)))
	Fn4024(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, k[2])) = e
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17636720, 4)))
	Fn4778(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, k[3])) = h
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17636740, 4)))
	Fn4778(m, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 0
		*I(p.Add(a, k[4])) = n
		return
	}
a:
	return
}
func Fn2056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531602, 563, 367536)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786689, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = m.T0[b].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531602, 573, 367555)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786689, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = m.T0[b].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 188, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 526073, 32, 27548)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 160, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	j = m.T0[b].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn2096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 192, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 526117, 43, 239433)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 170, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	j = m.T0[b].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn2106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if b == 0 {
		goto b
	}
	e = m.T0[b].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
b:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 525303, 31, 37967)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 152, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if b == 0 {
		goto b
	}
	e = m.T0[b].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
b:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 528475, 31, 26358)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 152, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return -1
	}
a:
	return 0
}
func Fn2148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, c, a, d, e, f i
	if l2 == 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
b:
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 526294, 492, 144559)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 16, 786690, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
c:
	e = Fn2065(m, l0, l1, l2, l3, 9391864, l4)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn2188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, z, aT, aU, A, aV, aW, ac, ad, b, c, aX, ae, af, D, ag i
	var ah, ai, aj, ak, al, am, an, n, ao, ap, aq, ar i
	var o, E, d, e, r, f, t, F, B, g, G, H, X, h, w, J j
	var s, l, q, K, L, N, O, C, P, Q, R, as, x, at, y, au j
	var S, av, T, aw, ax, V, aY, Z, Y, ay, az, aA, aB, aC, aD, aE j
	var aZ, aa, aF, aG, W, a0, aH, aI, a1, aJ, aK, aL, a2, aM, aN, aO j
	var a3, a4, aP, aQ, a5, aR, aS, a6, a7 j
	_ = aX
	ab = l1 + 40
	z = 0
	for {
		if z == 40 {
			break
		}
		aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1+z)), 0, 4)))
		aU = *I(p.Add(a, base.MemoryEA(m, v(u(ab+z)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 4))) = aT + aU
		z = z + 4
		continue
		break
	}
	A = 0
	for {
		if A == 40 {
			break
		}
		aV = *I(p.Add(a, base.MemoryEA(m, v(u(ab+A)), 0, 4)))
		aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+40+A)), 0, 4))) = aV - aW
		A = A + 4
		continue
		break
	}
	ac = 80
	base.MemoryCopy(m, l0+ac, l1+ac, i(40))
	ad = 120
	b = l0 + ad
	c = l1 + ad
	aX = 9451456
	ae = *I(p.Add(a, base.MemoryEA(m, 9451456, 4, 4)))
	o = base.I64_extend_i32_s(ae)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	D = 1
	E = base.I64_extend_i32_s(af << (uint(D) % 32))
	d = j(*I(p.Add(a, k[5])))
	e = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))))
	ag = *I(p.Add(a, base.MemoryEA(m, 9451456, 8, 4)))
	r = base.I64_extend_i32_s(ag)
	f = j(*I(p.Add(a, v(u(c))+16)))
	ah = *I(p.Add(a, base.MemoryEA(m, 9451456, 12, 4)))
	t = base.I64_extend_i32_s(ah)
	ai = *I(p.Add(a, v(u(c))+12))
	F = base.I64_extend_i32_s(ai << (uint(D) % 32))
	aj = *I(p.Add(a, base.MemoryEA(m, 9451456, 16, 4)))
	B = base.I64_extend_i32_s(aj)
	g = j(*I(p.Add(a, v(u(c))+8)))
	ak = *I(p.Add(a, base.MemoryEA(m, 9451456, 20, 4)))
	G = base.I64_extend_i32_s(ak)
	al = *I(p.Add(a, v(u(c))+4))
	H = base.I64_extend_i32_s(al << (uint(D) % 32))
	am = *I(p.Add(a, base.MemoryEA(m, 9451456, 24, 4)))
	X = base.I64_extend_i32_s(am)
	h = j(*I(p.Add(a, u(c))))
	an = *I(p.Add(a, base.MemoryEA(m, 9451456, 28, 4)))
	n = 19
	w = base.I64_extend_i32_s(an * n)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	J = base.I64_extend_i32_s(ao << (uint(D) % 32))
	ap = *I(p.Add(a, base.MemoryEA(m, 9451456, 32, 4)))
	s = base.I64_extend_i32_s(ap * n)
	l = j(*I(p.Add(a, v(u(c))+32)))
	aq = *I(p.Add(a, base.MemoryEA(m, 9451456, 36, 4)))
	q = base.I64_extend_i32_s(aq * n)
	ar = *I(p.Add(a, v(u(c))+28))
	K = base.I64_extend_i32_s(ar << (uint(D) % 32))
	L = base.I64_extend_i32_s(af)
	N = base.I64_extend_i32_s(ai)
	O = base.I64_extend_i32_s(al)
	C = base.I64_extend_i32_s(am * n)
	P = base.I64_extend_i32_s(ao)
	Q = base.I64_extend_i32_s(ar)
	R = base.I64_extend_i32_s(ak * n)
	as = o*F + d*f + r*g + t*H + B*h + R*J + C*l + w*K + s*e + q*E
	x = 33554432
	at = as + x
	y = 26
	au = o*f + d*L + r*N + t*g + B*O + G*h + C*P + w*l + s*Q + q*e + at>>(uint(y)%64)
	S = 16777216
	av = au + S
	T = 25
	aw = o*E + d*e + r*f + t*F + B*g + G*H + X*h + w*J + s*l + q*K + av>>(uint(T)%64)
	ax = aw + x
	V = 4227858432
	aY = aw - ax&V
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = u(aY)
	Z = base.I64_extend_i32_s(ah * n)
	Y = base.I64_extend_i32_s(aj * n)
	ay = base.I64_extend_i32_s(ag * n)
	az = base.I64_extend_i32_s(ae*n)*J + d*h + ay*l + Z*K + Y*e + R*E + C*f + w*F + s*g + q*H
	aA = az + x
	aB = o*h + d*O + ay*P + Z*l + Y*Q + R*e + C*L + w*f + s*N + q*g + aA>>(uint(y)%64)
	aC = aB + S
	aD = o*H + d*g + r*h + Z*J + l*Y + R*K + C*e + w*E + s*f + q*F + aC>>(uint(T)%64)
	aE = aD + x
	aZ = aD - aE&V
	*U(p.Add(a, v(u(b))+8)) = u(aZ)
	aa = base.I64_extend_i32_s(an)
	aF = o*e + d*Q + r*L + t*f + B*N + G*g + X*O + h*aa + s*P + q*l + ax>>(uint(y)%64)
	aG = aF + S
	W = 4261412864
	a0 = aF - aG&W
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = u(a0)
	aH = o*g + d*N + r*O + t*h + Y*P + R*l + C*Q + w*e + s*L + q*f + aE>>(uint(y)%64)
	aI = aH + S
	a1 = aH - aI&W
	*U(p.Add(a, v(u(b))+12)) = u(a1)
	aJ = base.I64_extend_i32_s(ap)
	aK = o*K + d*l + r*e + t*E + B*f + G*F + X*g + aa*H + h*aJ + q*J + aG>>(uint(T)%64)
	aL = aK + x
	a2 = aK - aL&V
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = u(a2)
	aM = -67108864
	aN = aI>>(uint(T)%64) + (as - at&aM)
	aO = aN + x
	a3 = au - av&W + j(v(aO)>>(uint(y)%64))
	*U(p.Add(a, v(u(b))+20)) = u(a3)
	a4 = aN - aO&V
	*U(p.Add(a, v(u(b))+16)) = u(a4)
	aP = o*l + d*P + r*Q + t*e + B*L + G*f + X*N + aa*g + aJ*O + h*base.I64_extend_i32_s(aq) + aL>>(uint(y)%64)
	aQ = aP + S
	a5 = aP - aQ&W
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = u(a5)
	aR = aQ>>(uint(T)%64)*19 + (az - aA&aM)
	aS = aR + x
	a6 = aB - aC&W + j(v(aS)>>(uint(y)%64))
	*U(p.Add(a, v(u(b))+4)) = u(a6)
	a7 = aR - aS&V
	*U(p.Add(a, u(b))) = u(a7)
	return
}
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, c, h, f, g, j i
	d = 0
	a = d
	for {
		if a == 40 {
			break
		}
		e = l0 + a
		c = l1 + a
		h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
		f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = (h ^ f) & (d - l2)
		*I(p.Add(b, u(e))) = g ^ f
		j = *I(p.Add(b, u(c)))
		*I(p.Add(b, u(c))) = j ^ g
		a = a + 4
		continue
		break
	}
	return
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, a, b i
	c = m.G0
	a = c - 64
	m.G0 = a
	b = l0 + 128
	Fn2196(m, a, b, l1+192)
	base.MemoryCopy(m, b, a, i(64))
	Fn2229(m, l0, l1, l2)
	m.G0 = a + 64
	return
}
func Fn2325(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, j, d i
	_ = e
	if l0 == 0 {
		return 1
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b)))
	if c != b {
		goto b
	}
	e = base.AtomicFence(m)
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = Fn1260(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 524791, 50)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = g
d:
	return d
b:
	if 1 < c {
		d = b
		goto d
	}
	goto c
a:
	return 0
}
func Fn2384(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[b].(func(*base.Module, i))(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
c:
	e = *I(p.Add(a, v(u(l0))+12))
	Fn4796(m, e, 727)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn3884(m, l0+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, l0, 527519, 673)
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
func Fn2418(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, b, g, d, h, j, l, n i
	_ = l
	e = Fn2429(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17636752, 4)))
	if c != 0 {
		d = c
		goto d
	}
	b = Fn4780(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, k[6])) = b
	if b == 0 {
		goto c
	}
	d = b
d:
	h = Fn4792(m, d, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	return 1
b:
	return 0
a:
	return 0
c:
	l = Fn2430(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2472(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, l i
	_ = l
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	e = Fn9564(m, d)
	a = m.M
	if base.B2i32(e == c) == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto c
	}
	Fn3459(m, b, 764)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	Fn3453(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
c:
	j = *I(p.Add(a, k[7]))
	l = Fn9562(m, j)
	a = m.M
b:
	return
a:
	return
}
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h i
	c = 0
	d = m.G0
	a = d - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+8)) = l0
	e = Fn2753(m, a+8, c, l1, l2, l3, l4, l5, l6)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, v(u(a))+28))
	Fn2754(m, g)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 48
		return e
	}
a:
	return 0
}
func Fn2902(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, v(u(l0))+12))
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	c = 0
c:
	g = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	m.T0[h].(func(*base.Module, i))(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
a:
	*I(p.Add(a, v(u(l0))+16)) = 0
	if e != d {
		goto e
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
e:
	return
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = f
	goto c
d:
	return
}
func Fn3251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, e, f, j, k, l, n, b i
	if l1 != 0 {
		goto c
	}
	c = 0
d:
	if c != 0 {
		e = 28
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if h != 0 {
		goto f
	}
	d = 28
g:
	e = d
e:
	f = 0
	j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(84), 4))), base.Ui32(i(1))))
	if base.B2i32(f < j) == 0 {
		b = f
		goto a
	}
	k = Fn3238(m, l0, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		b = 1
		goto a
	}
	Fn1721(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = 0
a:
	return b
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	c = base.B2i32(3 < g)
	goto d
f:
	d = 920
	goto g
b:
	return 0
}
func Fn3324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, j, c, d, e, k, l, n, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	g = *I(p.Add(a, v(u(l0))+72))
	h = Fn3241(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if c == 0 {
		goto c
	}
	d = 0
	e = Fn2821(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e < 1 {
		b = d
		goto b
	}
	if l4 != e {
		b = d
		goto b
	}
c:
	l = Fn1819(m, 0, l3, l4, l1, l2, h)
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
func Fn3381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, c, d, e, b, f, g, h i
	if l3 == 0 {
		goto b
	}
	a = Fn3098(m, l3)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 531420, 1620, 447923)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 152, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
c:
	g = Fn3368(m, l0, -1, l1, l2, 0, a)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn3482(m *base.Module) int32 {
	b := m.M
	var f, g, c, h, j, k, a, l, d, e i
	f = Fn4030(m, 17637400, 1034)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f == 0 {
		a = 0
	} else {
		c = 0
		h = *I(p.Add(b, base.MemoryEA(m, 0, 17637404, 4)))
		if h == c {
			a = c
		} else {
			j = *I(p.Add(b, base.MemoryEA(m, 17637396, 0, 4)))
			k = Fn9536(m, j)
			b = m.M
			a = k
		}
	}
	l = i(*B(p.Add(b, base.MemoryEA(m, 0, 17637224, 1))))
	if l&1 != 0 {
		d = 17637228
	} else {
		d = a
	}
	if a != 0 {
		e = a
	} else {
		e = d
	}
	return e
}
func Fn3517(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, e, f, b, g, c i
	a = l0 << 6
	e = Fn3732(m, a, 64, l1, 529714, 160)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	b = Fn3730(m, a, 529714, 164)
	d = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	if b != 0 {
		c = b
		goto b
	}
	return 0
b:
	if a == 0 {
		goto c
	}
	base.MemoryFill(m, c, i(0), a)
c:
	return c
a:
	return 0
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, g, s, h, j, e, k, f, c, l, n, o, q, t, r, w i
	a = 0
a:
	if l2 != a {
		goto b
	}
	h = l2
	j = l0 + l2
c:
	e = l2 - a
	k = 0
	f = e - base.B2i32(e != k)
	c = k
d:
	l = l1 + c
	n = j + c
	if f == c {
		goto e
	}
	o = i(*B(p.Add(d, base.MemoryEA(m, v(u(l)), 0, 1))))
	if o != 0 {
		goto f
	}
	q = c
g:
	t = 0
	*B(p.Add(d, base.MemoryEA(m, v(u(n)), 0, 1))) = b(t)
	r = q
h:
	w = Fn9478(m, l)
	d = m.M
	return w + r + h
i:
	h = a
	j = g
	goto c
b:
	g = l0 + a
	s = i(*B(p.Add(d, base.MemoryEA(m, v(u(g)), 0, 1))))
	if s == 0 {
		goto i
	}
	a = a + 1
	goto a
e:
	if e == 0 {
		r = f
		goto h
	}
	q = f
	goto g
f:
	*B(p.Add(d, base.MemoryEA(m, v(u(n)), 0, 1))) = b(o)
	c = c + 1
	goto d
}
func Fn4005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, d, r, c, s, e, t, f, g, w, h, x, y, z, A i
	var l, n, k, o, B i
	var C, D, E, F, G, H, K, L j
	b = Fn3731(m, 100, 529432, 92)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = l1
		*I(p.Add(a, v(u(b))+12)) = l0
		d = 9359917
		*I(p.Add(a, v(u(b))+8)) = d
		*I(p.Add(a, v(u(b))+4)) = d
		*I(p.Add(a, u(b))) = d
		r = m.G0
		c = r - 32
		m.G0 = c
		s = *I(p.Add(a, v(u(b))+12))
		if s != 0 {
			e = c + 12
			t = *I(p.Add(a, u(b)))
			f = 0
			Fn3862(m, e, 383724, t, f)
			a = m.M
			g = c + 28
			w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = w
			h = c + 20
			C = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = C
			D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
			*J(p.Add(a, v(u(b))+16)) = D
			x = *I(p.Add(a, v(u(b))+4))
			Fn3862(m, e, 389974, x, f)
			a = m.M
			y = *I(p.Add(a, u(g)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = y
			E = *J(p.Add(a, u(h)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8))) = E
			F = *J(p.Add(a, v(u(c))+12))
			*J(p.Add(a, v(u(b))+36)) = F
			z = *I(p.Add(a, v(u(b))+8))
			Fn3862(m, e, 498058, z, f)
			a = m.M
			A = *I(p.Add(a, u(g)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = A
			G = *J(p.Add(a, u(h)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = G
			H = *J(p.Add(a, v(u(c))+12))
			*J(p.Add(a, v(u(b))+56)) = H
			l = 3
		} else {
			l = 0
		}
		Fn3875(m, c+12)
		a = m.M
		n = 20
		k = b + l*n
		K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = K
		o = 32
		B = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+o)), 0, 4))) = B
		L = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(k+24)), 0, 8))) = L
		m.G0 = c + o
	}
	return b
}
func Fn4125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	*I(p.Add(b, v(u(a))+4)) = l0
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17638412, 4)))
	Fn3461(m, d, 1197, 1198, a+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn4178(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17638444, 4)))
	Fn4796(m, c, 1219)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, k[8]))
	Fn4778(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, k[9]))
	Fn4029(m, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = 0
		*I(p.Add(a, k[8])) = b
		*I(p.Add(a, k[10])) = b
		*I(p.Add(a, k[9])) = b
		return
	}
a:
	return
}
func Fn4248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, h, j, k, l i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = b + 12
	d = b + 8
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	}
	if d == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = *I(p.Add(a, v(u(b))+8))
	k = Fn4246(m, h, 9375696, l1, l2, j, 1, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 16
	return k
}
func Fn4307(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, d i
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == 0 {
		d = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn2714(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn3736(m, c, 4416, 530730, 97)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
	*I(p.Add(a, v(u(l0))+20)) = 0
	d = 1
a:
	return d
b:
	return 0
}
func Fn4480(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, g, h, j, k, d, l, n, o, q, r i
	_, _ = j, q
	b = Fn4476(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = b + 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = Fn9536(m, f)
	a = m.M
	h = *I(p.Add(a, u(c)))
	j = Fn9568(m, h, 0)
	a = m.M
	Fn4450(m, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = b + 24
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = Fn9536(m, l)
	a = m.M
	o = *I(p.Add(a, u(d)))
	q = Fn9568(m, o, 0)
	a = m.M
	Fn4450(m, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn4616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, j, d, e, b, f, g, n, o, q, c, r, k i
	h = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	j = Fn4797(m, l)
	a = m.M
	if h < j {
		d = j
	} else {
		d = h
	}
	if d != 0 {
		e = l1
		b = 0
		for {
			if d == b {
				k = 1
				break
			}
			f = *I(p.Add(a, v(u(l0))+76))
			g = 0
			if f == g {
				c = g
			} else {
				if b < 0 {
					c = g
				} else {
					n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if n <= b {
						c = 0
					} else {
						o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
						q = *I(p.Add(a, base.MemoryEA(m, v(u(o+b<<2)), 0, 4)))
						c = q
					}
				}
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = r
			e = e + 4
			b = b + 1
			continue
			break
		}
	} else {
		k = 0
	}
	return k
}
func Fn4756(m *base.Module, l0 int32) {
	var c, b, a i
	c = m.G0
	b = c - 208
	m.G0 = b
	a = 0
	for {
		if 23 < u(a) {
			break
		}
		Fn4757(m, b, l0, a)
		Fn4757(m, l0, b, a+1)
		a = a + 2
		continue
		break
	}
	m.G0 = b + 208
	return
}
func Fn4759(m *base.Module, l0 int64, l1 int32) int64 {
	var c, a, d, b, e, f i
	c = 1
	a = i(u(l1) >> (uint(c) % 32))
	d = base.I32_rotl(base.I32_wrap_i64(l0), a)
	b = base.I32_wrap_i64(j(v(l0) >> 32))
	if l1&c == 0 {
		e = d
		f = base.I32_rotl(b, a)
	} else {
		e = i(j(b<<(uint(a+1)%32)) | j(i(u(b)>>(uint(a^31)%32))))
		f = d
	}
	return base.I64_extend_i32_u(f)<<32 | base.I64_extend_i32_u(e)
}
func Fn5032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j, k, l i
	d = Fn1030(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	b = f
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d != g {
		b = b + 12
		goto b
	}
	h = Fn3747(m, c, 525506, 50)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
c:
	k = Fn5296(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
}
func Fn5089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, d, g, h, j, k, e, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch f {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = b
	}
a:
	return c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	c = 1
	goto a
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	e = k
	goto b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	e = d
	goto b
}
func Fn5294(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, b, 526028, 108)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, d, 526028, 109)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	Fn3734(m, f, 526028, 110)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, l0, 526028, 111)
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
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, j, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	if l2&196608 != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = a + 16
	return c
a:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn4149(m, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn5353(m, l1, f, a+12)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		c = h
		goto b
	}
c:
	return 0
}
func Fn5377(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d, f, g, h i
	c = 20
	a = Fn3731(m, c, 521849, c)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto b
	}
	f = m.T0[d].(func(*base.Module, i) i)(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	Fn3734(m, a, 521849, 27)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	return 0
b:
	return a
a:
	return 0
}
func Fn6107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, b i
	if l0 == 0 {
		return 0
	}
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == 0 {
		b = c
		goto a
	}
	d = Fn3819(m, l1, 133935)
	a = m.M
	if d == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if f != 5 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = *I(p.Add(a, v(u(d))+8))
	j = Fn4057(m, l0, 29, g, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = j
a:
	return b
b:
	return 0
}
func Fn6124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, b i
	if l0 == 0 {
		return 0
	}
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == 0 {
		b = c
		goto a
	}
	d = Fn3819(m, l1, 133935)
	a = m.M
	if d == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if f != 5 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = *I(p.Add(a, v(u(d))+8))
	j = Fn4745(m, l0, 29, g, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = j
a:
	return b
b:
	return 0
}
func Fn6300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, l, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	d = e & 61440
	if d == 4096 {
		goto c
	}
	if d != 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if g == 6 {
		goto b
	}
	b = c
a:
	return b
b:
	k = Fn4636(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	b = base.B2i32(k != 0)
	goto a
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if j != 912 {
		b = c
		goto a
	}
	goto b
d:
	return 0
}
func Fn7263(m *base.Module) int32 {
	b := m.M
	var a, e, c, f, g, d i
	a = Fn3730(m, 136, 530995, 58)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		d = 0
		goto b
	}
	c = Fn2713(m)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = c
	if c != 0 {
		goto c
	}
	Fn3734(m, a, 530995, 62)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	return d
a:
	return 0
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 132, 4))) = -1
	d = a
	goto b
}
func Fn7274(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn7273(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = Fn7267(m, f, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	c = 8
	k = Fn5709(m, b+c, l0+c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	return b
b:
	return 0
a:
	return 0
c:
	Fn7275(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7287(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, c, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn7285(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = Fn2745(m, f, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	c = 8
	k = Fn5709(m, b+c, l0+c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	return b
b:
	return 0
a:
	return 0
c:
	Fn7286(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, j, b, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = Fn2814(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l2 == e {
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 521386, 107, 26650)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 105, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	b = 0
	k = Fn2735(m, c, b, b, l1, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return base.B2i32(k != 0)
	}
a:
	return 0
}
func Fn7439(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, e, g, h, j, d, k, b i
	c = 1
	if l0 == 0 {
		b = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f != 0 {
		b = c
		goto b
	}
	e = Fn4025(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = e
	if e != 0 {
		b = c
		goto b
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 528096, 308, 352461)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 180, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = d
b:
	return b
a:
	return 0
}
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != 32768 {
		goto c
	}
	c = 0
	e = Fn7465(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		b = c
		goto b
	}
	g = Fn7461(m, l0, l3, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g < 1 {
		b = c
		goto b
	}
	j = Fn7466(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
b:
	return b
c:
	l = Fn7467(m, l0, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto b
	}
a:
	return 0
}
func Fn7535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != 32768 {
		goto c
	}
	c = 0
	e = Fn7536(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		b = c
		goto b
	}
	g = Fn7532(m, l0, l3, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g < 1 {
		b = c
		goto b
	}
	j = Fn7537(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
b:
	return b
c:
	l = Fn7538(m, l0, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto b
	}
a:
	return 0
}
func Fn7740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d i
	a = Fn7743(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		d = 0
		goto b
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	c = f + -16
	if 16 < u(c) {
		goto c
	}
	if i(1)<<(uint(c)%32)&65793 != 0 {
		goto d
	}
c:
	Fn7742(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	return d
a:
	return 0
d:
	*I(p.Add(b, v(u(a))+4)) = 2
	d = a
	goto b
}
func Fn7755(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, h, c, j, k, l, n, e, o, q, b i
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if f != 0 {
		b = d
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	switch g {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = d
	}
a:
	return b
c:
	c = 0
	j = *I(p.Add(a, v(u(l0))+12))
	k = Fn1277(m, j, 10, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		b = c
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	e = 0
	o = Fn1277(m, n, 2, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = base.B2i32(o != 0)
	goto a
d:
	h = *I(p.Add(a, v(u(l0))+16))
	return h
b:
	return 0
}
func Fn7798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, g, e, h, f, c i
	var k, l j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if u(l3) < u(d) {
	} else {
		b = 0
		for {
			if u(l3-d) < u(b) {
				break
			}
			g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
			e = 1
			h = m.G0
			f = 16
			c = h - f
			m.G0 = c
			k = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = k
			Fn3606(m, c+8, l0+128, i(u(g)>>(uint(e)%32))&e)
			a = m.M
			l = *J(p.Add(a, v(u(c))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8))) = l
			m.G0 = c + f
			b = b + d
			continue
			break
		}
	}
	return 1
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, v(u(l0))+48))
	Fn4107(m, l2, l1, l3, e, l0+32, b+12, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+108)) = h
	m.G0 = b + 16
	return 1
}
func Fn7956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var X, r, Y, x, Z, y, d, e, E, aa, j, F, G, k, ab, l i
	var H, J, n, ac, o, K, L, N, q, ad, O, f, a, b, ae, s i
	var z, af, P, Q, R, A, C, t, g, h, w, T, ag, U, D, V i
	var W i
	_ = Y
	X = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))))
	Y = base.B2i32(r < 0)
	if r < 0 {
		goto f
	}
	x = r
g:
	if u(x) <= u(l2) {
		W = -1
		goto h
	}
	Z = *I(p.Add(c, u(l0)))
	if r < 0 {
		goto i
	}
	y = l0
j:
	d = y + l2
	e = x - l2
	E = 0
	if d&3 == E {
		goto d
	}
	if e == 0 {
		goto d
	}
	aa = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aa != l1&255 {
		goto k
	}
	g = d
	h = e
b:
	w = g
	T = h
l:
	ag = i(*B(p.Add(c, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ag != l1&255 {
		goto m
	}
	D = w
n:
	if D != 0 {
		goto o
	}
	V = -1
p:
	W = V
h:
	return W
f:
	x = X
	goto g
i:
	y = Z
	goto j
c:
	D = 0
	goto n
a:
	if f == 0 {
		goto c
	}
	ae = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if ae == l1&255 {
		C = a
		t = b
		goto e
	}
	if u(b) < 4 {
		C = a
		t = b
		goto e
	}
	s = a
	z = b
q:
	af = *I(p.Add(c, base.MemoryEA(m, v(u(s)), 0, 4)))
	P = af ^ l1&255*16843009
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		g = s
		h = z
		goto b
	}
	R = s + 4
	A = z + -4
	if 3 < u(A) {
		s = R
		z = A
		goto q
	}
	C = R
	t = A
e:
	if t == 0 {
		goto c
	}
	g = C
	h = t
	goto b
d:
	f = base.B2i32(e != E)
	a = d
	b = e
	goto a
k:
	j = e + -1
	F = 0
	G = base.B2i32(j != F)
	k = d + 1
	if k&3 == F {
		f = G
		a = k
		b = j
		goto a
	}
	if j == 0 {
		f = G
		a = k
		b = j
		goto a
	}
	ab = i(*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ab == l1&255 {
		g = k
		h = j
		goto b
	}
	l = e + -2
	H = 0
	J = base.B2i32(l != H)
	n = d + 2
	if n&3 == H {
		f = J
		a = n
		b = l
		goto a
	}
	if l == 0 {
		f = J
		a = n
		b = l
		goto a
	}
	ac = i(*B(p.Add(c, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ac == l1&255 {
		g = n
		h = l
		goto b
	}
	o = e + -3
	K = 0
	L = base.B2i32(o != K)
	N = 3
	q = d + N
	if q&N == K {
		f = L
		a = q
		b = o
		goto a
	}
	if o == 0 {
		f = L
		a = q
		b = o
		goto a
	}
	ad = i(*B(p.Add(c, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ad == l1&255 {
		g = q
		h = o
		goto b
	}
	O = e + -4
	f = base.B2i32(O != 0)
	a = d + 4
	b = O
	goto a
m:
	U = T + -1
	if U != 0 {
		w = w + 1
		T = U
		goto l
	}
	goto c
o:
	V = D - y
	goto p
}
func Fn8154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, g, c, h, j, k, l, d, n, e, o i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if g < b {
		goto b
	}
	c = l1
c:
	h = Fn8152(m, l0+8, c, l2|8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	d = l0 + l
	if h != 0 {
		e = b
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	e = n | 4
d:
	Fn8069(m, d, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	c = f
	goto c
a:
	return
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, g, c, h, j, k, l, d, n, e, o i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if g < b {
		goto b
	}
	c = l1
c:
	h = Fn8152(m, l0+4, c, l2|16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	d = l0 + l
	if h != 0 {
		e = b
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	e = n | 4
d:
	Fn8069(m, d, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	c = f
	goto c
a:
	return
}
func Fn8170(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686584
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		d = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9686480
	e = Fn8423(m, l0+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	Fn9018(m, l0, 52)
	a = m.M
	return
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var Z, f, j, c, A, g, d, C, n, o, D, aa, E, ab, q, r i
	var ac, F, G, J, ad, K, ae, L, k, s, N, O, t, h, P, Q i
	var af, R, S, T, U, w, ag, V, ah, W, ai, x, y, aj, X, ak i
	var Y, al, am, z, l, e, an, ao i
	Z = m.G0
	f = Z - 16
	m.G0 = f
	j = f + 12
	c = f + 8
	A = 1114111
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l2
	if u(l3) <= u(l2) {
		goto d
	}
	g = l2
e:
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if u(d) <= u(A) {
		goto f
	}
	e = 2
a:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = an
	ao = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = ao
	m.G0 = f + 16
	return e
b:
	e = l
	goto a
d:
	l = 0
	goto b
f:
	if 127 < u(d) {
		goto g
	}
	C = 1
	n = *I(p.Add(a, u(c)))
	if l6-n < C {
		l = C
		goto b
	}
	*I(p.Add(a, u(c))) = n + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(d)
c:
	am = *I(p.Add(a, u(j)))
	z = am + 2
	*I(p.Add(a, u(j))) = z
	if u(z) < u(l3) {
		g = z
		goto e
	}
	goto d
g:
	if 2047 < u(d) {
		goto h
	}
	o = *I(p.Add(a, u(c)))
	if 2 <= l6-o {
		goto i
	}
	e = 1
	goto a
h:
	if 55295 < u(d) {
		goto j
	}
	q = *I(p.Add(a, u(c)))
	if 3 <= l6-q {
		goto k
	}
	e = 1
	goto a
i:
	D = 1
	*I(p.Add(a, u(c))) = o + D
	aa = i(u(d)>>6) | 192
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(aa)
	E = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = E + D
	ab = d&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ab)
	goto c
j:
	if 56319 < u(d) {
		goto l
	}
	L = 1
	if l3-g < 3 {
		l = L
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	if k&64512 == 56320 {
		goto m
	}
	e = 2
	goto a
k:
	r = 1
	*I(p.Add(a, u(c))) = q + r
	ac = i(u(d)>>12) | 224
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ac)
	F = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = F + r
	G = 63
	J = 128
	ad = i(u(d)>>6)&G | J
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ad)
	K = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = K + r
	ae = d&G | J
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ae)
	goto c
l:
	if 57344 <= u(d) {
		goto n
	}
	e = 2
	goto a
m:
	s = *I(p.Add(a, u(c)))
	if l6-s < 4 {
		l = L
		goto b
	}
	N = d & 960
	O = 10
	if !(u(N<<(uint(O)%32)|d<<(uint(O)%32)&64512|k&1023+65536) <= u(A)) {
		e = 2
		goto a
	}
	t = 2
	*I(p.Add(a, u(j))) = g + t
	h = 1
	*I(p.Add(a, u(c))) = s + h
	P = 6
	Q = i(u(N)>>(uint(P)%32)) + h
	af = i(u(Q)>>(uint(t)%32)) | 240
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(af)
	R = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = R + h
	S = 4
	T = 48
	U = 15
	w = 128
	ag = Q<<(uint(S)%32)&T | i(u(d)>>(uint(t)%32))&U | w
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(ag)
	V = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = V + h
	ah = i(u(k)>>(uint(P)%32))&U | d<<(uint(S)%32)&T | w
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(ah)
	W = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = W + h
	ai = k&63 | w
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(ai)
	goto c
n:
	x = *I(p.Add(a, u(c)))
	if !(3 <= l6-x) {
		e = 1
		goto a
	}
	y = 1
	*I(p.Add(a, u(c))) = x + y
	aj = i(u(d)>>12) | 224
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aj)
	X = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = X + y
	ak = i(u(d)>>6) & 191
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(ak)
	Y = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = Y + y
	al = d&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(al)
	goto c
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var R, j, y, q, k, T, c, d, g, e, z, A, C, l, D, E i
	var F, r, s, t, w, G, J, K, L, U, N, O, P, V, n, o i
	var Q, x, f, b, W, X i
	R = m.G0
	j = R - 16
	m.G0 = j
	y = j + 12
	q = j + 8
	k = 1114111
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = l2
	if !(l3-l2 < 3) {
	}
	if u(l3) <= u(l2) {
		goto e
	}
	T = *I(p.Add(a, u(q)))
	c = l2
	d = T
g:
	g = 1
	if u(l6) <= u(d) {
		f = g
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u(e) <= u(k) {
		goto h
	}
	b = 2
a:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = W
	X = *I(p.Add(a, v(u(j))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = X
	m.G0 = j + 16
	return b
b:
	b = f
	goto a
e:
	f = 0
	goto b
h:
	if base.I32_extend8_s(e) < 0 {
		goto i
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(e)
	n = d
	o = 1
c:
	Q = n + 2
	*I(p.Add(a, u(q))) = Q
	x = c + o
	*I(p.Add(a, u(y))) = x
	if u(x) < u(l3) {
		c = x
		d = Q
		goto g
	}
	goto e
i:
	if !(194 <= u(e)) {
		b = 2
		goto a
	}
	if 223 < u(e) {
		goto j
	}
	if l3-c < 2 {
		f = g
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if z&192 == 128 {
		goto k
	}
	b = 2
	goto a
j:
	if 239 < u(e) {
		goto l
	}
	C = l3 - c
	if C < 2 {
		f = g
		goto b
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	switch e + -224 {
	case 0:
		goto m
	default:
	case 13:
		goto n
	}
	if l <= -65 {
		goto d
	}
	b = 2
	goto a
k:
	A = z&63 | e<<6&1984
	if u(k) < u(A) {
		f = 2
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(A)
	n = d
	o = 2
	goto c
l:
	if u(e) <= 244 {
		goto o
	}
	b = 2
	goto a
d:
	if C == 2 {
		f = g
		goto b
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if D&192 == 128 {
		goto p
	}
	b = 2
	goto a
n:
	if l < -96 {
		goto d
	}
	b = 2
	goto a
m:
	if l&-32 == -96 {
		goto d
	}
	b = 2
	goto a
p:
	E = 63
	F = D&E | (l&E<<6 | e<<12)
	if u(k) < u(F&65535) {
		f = 2
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(F)
	n = d
	o = 3
	goto c
o:
	r = l3 - c
	if r < 2 {
		f = g
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	t = base.I32_extend8_s(s)
	switch e + -240 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	if !(t <= -65) {
		b = 2
		goto a
	}
f:
	if r == 2 {
		f = g
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if w&192 == 128 {
		goto s
	}
	b = 2
	goto a
r:
	if t < -112 {
		goto f
	}
	b = 2
	goto a
q:
	if u((t+112)&255) < 48 {
		goto f
	}
	b = 2
	goto a
s:
	if r == 3 {
		f = g
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if G&192 != 128 {
		b = 2
		goto a
	}
	if l6-d < 3 {
		f = g
		goto b
	}
	J = G & 63
	K = w << 6
	L = e & 7
	if u(k) < u(J|(K&4032|(s<<12&258048|L<<18))) {
		f = 2
		goto b
	}
	U = J | K&960 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))) = h(U)
	N = 4
	O = 2
	P = s << (uint(O) % 32)
	V = L<<8 | P&192 | P&60 | i(u(w)>>(uint(N)%32))&3 + 16320 | 55296
	*H(p.Add(a, u(d))) = h(V)
	n = d + O
	o = N
	goto c
}
func Fn8484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var Z, f, j, c, A, g, d, C, n, o, D, aa, E, ab, q, r i
	var ac, F, G, J, ad, K, ae, L, k, s, N, O, t, h, P, Q i
	var af, R, S, T, U, w, ag, V, ah, W, ai, x, y, aj, X, ak i
	var Y, al, am, z, l, e, an, ao i
	Z = m.G0
	f = Z - 16
	m.G0 = f
	j = f + 12
	c = f + 8
	A = 1114111
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l2
	if u(l3) <= u(l2) {
		goto d
	}
	g = l2
e:
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if u(d) <= u(A) {
		goto f
	}
	e = 2
a:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = an
	ao = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = ao
	m.G0 = f + 16
	return e
b:
	e = l
	goto a
d:
	l = 0
	goto b
f:
	if 127 < u(d) {
		goto g
	}
	C = 1
	n = *I(p.Add(a, u(c)))
	if l6-n < C {
		l = C
		goto b
	}
	*I(p.Add(a, u(c))) = n + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(d)
c:
	am = *I(p.Add(a, u(j)))
	z = am + 2
	*I(p.Add(a, u(j))) = z
	if u(z) < u(l3) {
		g = z
		goto e
	}
	goto d
g:
	if 2047 < u(d) {
		goto h
	}
	o = *I(p.Add(a, u(c)))
	if 2 <= l6-o {
		goto i
	}
	e = 1
	goto a
h:
	if 55295 < u(d) {
		goto j
	}
	q = *I(p.Add(a, u(c)))
	if 3 <= l6-q {
		goto k
	}
	e = 1
	goto a
i:
	D = 1
	*I(p.Add(a, u(c))) = o + D
	aa = i(u(d)>>6) | 192
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(aa)
	E = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = E + D
	ab = d&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ab)
	goto c
j:
	if 56319 < u(d) {
		goto l
	}
	L = 1
	if l3-g < 3 {
		l = L
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	if k&64512 == 56320 {
		goto m
	}
	e = 2
	goto a
k:
	r = 1
	*I(p.Add(a, u(c))) = q + r
	ac = i(u(d)>>12) | 224
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ac)
	F = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = F + r
	G = 63
	J = 128
	ad = i(u(d)>>6)&G | J
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ad)
	K = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = K + r
	ae = d&G | J
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ae)
	goto c
l:
	if 57344 <= u(d) {
		goto n
	}
	e = 2
	goto a
m:
	s = *I(p.Add(a, u(c)))
	if l6-s < 4 {
		l = L
		goto b
	}
	N = d & 960
	O = 10
	if !(u(N<<(uint(O)%32)|d<<(uint(O)%32)&64512|k&1023+65536) <= u(A)) {
		e = 2
		goto a
	}
	t = 2
	*I(p.Add(a, u(j))) = g + t
	h = 1
	*I(p.Add(a, u(c))) = s + h
	P = 6
	Q = i(u(N)>>(uint(P)%32)) + h
	af = i(u(Q)>>(uint(t)%32)) | 240
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(af)
	R = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = R + h
	S = 4
	T = 48
	U = 15
	w = 128
	ag = Q<<(uint(S)%32)&T | i(u(d)>>(uint(t)%32))&U | w
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(ag)
	V = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = V + h
	ah = i(u(k)>>(uint(P)%32))&U | d<<(uint(S)%32)&T | w
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(ah)
	W = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = W + h
	ai = k&63 | w
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(ai)
	goto c
n:
	x = *I(p.Add(a, u(c)))
	if !(3 <= l6-x) {
		e = 1
		goto a
	}
	y = 1
	*I(p.Add(a, u(c))) = x + y
	aj = i(u(d)>>12) | 224
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aj)
	X = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = X + y
	ak = i(u(d)>>6) & 191
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(ak)
	Y = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = Y + y
	al = d&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(al)
	goto c
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var R, j, y, q, k, T, c, d, g, e, z, A, C, l, D, E i
	var F, r, s, t, w, G, J, K, L, U, N, O, P, V, n, o i
	var Q, x, f, b, W, X i
	R = m.G0
	j = R - 16
	m.G0 = j
	y = j + 12
	q = j + 8
	k = 1114111
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = l2
	if !(l3-l2 < 3) {
	}
	if u(l3) <= u(l2) {
		goto e
	}
	T = *I(p.Add(a, u(q)))
	c = l2
	d = T
g:
	g = 1
	if u(l6) <= u(d) {
		f = g
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u(e) <= u(k) {
		goto h
	}
	b = 2
a:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = W
	X = *I(p.Add(a, v(u(j))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = X
	m.G0 = j + 16
	return b
b:
	b = f
	goto a
e:
	f = 0
	goto b
h:
	if base.I32_extend8_s(e) < 0 {
		goto i
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(e)
	n = d
	o = 1
c:
	Q = n + 2
	*I(p.Add(a, u(q))) = Q
	x = c + o
	*I(p.Add(a, u(y))) = x
	if u(x) < u(l3) {
		c = x
		d = Q
		goto g
	}
	goto e
i:
	if !(194 <= u(e)) {
		b = 2
		goto a
	}
	if 223 < u(e) {
		goto j
	}
	if l3-c < 2 {
		f = g
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if z&192 == 128 {
		goto k
	}
	b = 2
	goto a
j:
	if 239 < u(e) {
		goto l
	}
	C = l3 - c
	if C < 2 {
		f = g
		goto b
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	switch e + -224 {
	case 0:
		goto m
	default:
	case 13:
		goto n
	}
	if l <= -65 {
		goto d
	}
	b = 2
	goto a
k:
	A = z&63 | e<<6&1984
	if u(k) < u(A) {
		f = 2
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(A)
	n = d
	o = 2
	goto c
l:
	if u(e) <= 244 {
		goto o
	}
	b = 2
	goto a
d:
	if C == 2 {
		f = g
		goto b
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if D&192 == 128 {
		goto p
	}
	b = 2
	goto a
n:
	if l < -96 {
		goto d
	}
	b = 2
	goto a
m:
	if l&-32 == -96 {
		goto d
	}
	b = 2
	goto a
p:
	E = 63
	F = D&E | (l&E<<6 | e<<12)
	if u(k) < u(F&65535) {
		f = 2
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(F)
	n = d
	o = 3
	goto c
o:
	r = l3 - c
	if r < 2 {
		f = g
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	t = base.I32_extend8_s(s)
	switch e + -240 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	if !(t <= -65) {
		b = 2
		goto a
	}
f:
	if r == 2 {
		f = g
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if w&192 == 128 {
		goto s
	}
	b = 2
	goto a
r:
	if t < -112 {
		goto f
	}
	b = 2
	goto a
q:
	if u((t+112)&255) < 48 {
		goto f
	}
	b = 2
	goto a
s:
	if r == 3 {
		f = g
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if G&192 != 128 {
		b = 2
		goto a
	}
	if l6-d < 3 {
		f = g
		goto b
	}
	J = G & 63
	K = w << 6
	L = e & 7
	if u(k) < u(J|(K&4032|(s<<12&258048|L<<18))) {
		f = 2
		goto b
	}
	U = J | K&960 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))) = h(U)
	N = 4
	O = 2
	P = s << (uint(O) % 32)
	V = L<<8 | P&192 | P&60 | i(u(w)>>(uint(N)%32))&3 + 16320 | 55296
	*H(p.Add(a, u(d))) = h(V)
	n = d + O
	o = N
	goto c
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var L, g, w, r, j, N, c, k, e, h, f, x, y, z, A, l i
	var C, D, E, s, n, F, G, H, J, o, q, t, K, d, b, O i
	var P i
	L = m.G0
	g = L - 16
	m.G0 = g
	w = g + 12
	r = g + 8
	j = 1114111
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = l2
	if !(l3-l2 < 3) {
	}
	if u(l3) <= u(l2) {
		goto f
	}
	N = *I(p.Add(a, u(r)))
	c = l2
	k = N
g:
	e = 1
	if u(l6) <= u(k) {
		d = e
		goto b
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = h & 255
	if h < 0 {
		goto h
	}
	if u(j) < u(f) {
		goto i
	}
	o = 1
	q = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = q
	t = c + o
	*I(p.Add(a, u(w))) = t
	K = k + 4
	*I(p.Add(a, u(r))) = K
	if u(t) < u(l3) {
		c = t
		k = K
		goto g
	}
f:
	d = 0
b:
	b = d
a:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = O
	P = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = P
	m.G0 = g + 16
	return b
h:
	if 4294967234 <= u(h) {
		goto j
	}
	b = 2
	goto a
i:
	b = 2
	goto a
j:
	if 4294967263 < u(h) {
		goto k
	}
	if l3-c < 2 {
		d = e
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if x&192 != 128 {
		d = 2
		goto b
	}
	y = 2
	z = x&63 | f<<6&1984
	if u(z) <= u(j) {
		o = y
		q = z
		goto c
	}
	d = y
	goto b
k:
	if 4294967279 < u(h) {
		goto l
	}
	A = l3 - c
	if A < 2 {
		d = e
		goto b
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	switch f + -224 {
	case 0:
		goto m
	default:
	case 13:
		goto n
	}
	if l <= -65 {
		goto d
	}
	b = 2
	goto a
l:
	if u(h) <= 4294967284 {
		goto o
	}
	b = 2
	goto a
d:
	if A == 2 {
		d = e
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if C&192 == 128 {
		goto p
	}
	b = 2
	goto a
n:
	if l < -96 {
		goto d
	}
	b = 2
	goto a
m:
	if l&-32 == -96 {
		goto d
	}
	b = 2
	goto a
p:
	D = 63
	E = C&D | (l&D<<6 | f<<12&61440)
	if u(j) < u(E) {
		d = 2
		goto b
	}
	o = 3
	q = E
	goto c
o:
	s = l3 - c
	if s < 2 {
		d = e
		goto b
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	switch f + -240 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	if !(n <= -65) {
		b = 2
		goto a
	}
e:
	if s == 2 {
		d = e
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if F&192 == 128 {
		goto s
	}
	b = 2
	goto a
r:
	if n < -112 {
		goto e
	}
	b = 2
	goto a
q:
	if u((n+112)&255) < 48 {
		goto e
	}
	b = 2
	goto a
s:
	if s == 3 {
		d = e
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if G&192 != 128 {
		b = 2
		goto a
	}
	H = 63
	J = G&H | (F<<6&4032 | (n&H<<12 | f<<18&1835008))
	if u(j) < u(J) {
		d = 2
		goto b
	}
	o = 4
	q = J
	goto c
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var L, g, w, r, j, N, c, k, e, h, f, x, y, z, A, l i
	var C, D, E, s, n, F, G, H, J, o, q, t, K, d, b, O i
	var P i
	L = m.G0
	g = L - 16
	m.G0 = g
	w = g + 12
	r = g + 8
	j = 1114111
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = l2
	if !(l3-l2 < 3) {
	}
	if u(l3) <= u(l2) {
		goto f
	}
	N = *I(p.Add(a, u(r)))
	c = l2
	k = N
g:
	e = 1
	if u(l6) <= u(k) {
		d = e
		goto b
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = h & 255
	if h < 0 {
		goto h
	}
	if u(j) < u(f) {
		goto i
	}
	o = 1
	q = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = q
	t = c + o
	*I(p.Add(a, u(w))) = t
	K = k + 4
	*I(p.Add(a, u(r))) = K
	if u(t) < u(l3) {
		c = t
		k = K
		goto g
	}
f:
	d = 0
b:
	b = d
a:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = O
	P = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = P
	m.G0 = g + 16
	return b
h:
	if 4294967234 <= u(h) {
		goto j
	}
	b = 2
	goto a
i:
	b = 2
	goto a
j:
	if 4294967263 < u(h) {
		goto k
	}
	if l3-c < 2 {
		d = e
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if x&192 != 128 {
		d = 2
		goto b
	}
	y = 2
	z = x&63 | f<<6&1984
	if u(z) <= u(j) {
		o = y
		q = z
		goto c
	}
	d = y
	goto b
k:
	if 4294967279 < u(h) {
		goto l
	}
	A = l3 - c
	if A < 2 {
		d = e
		goto b
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	switch f + -224 {
	case 0:
		goto m
	default:
	case 13:
		goto n
	}
	if l <= -65 {
		goto d
	}
	b = 2
	goto a
l:
	if u(h) <= 4294967284 {
		goto o
	}
	b = 2
	goto a
d:
	if A == 2 {
		d = e
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if C&192 == 128 {
		goto p
	}
	b = 2
	goto a
n:
	if l < -96 {
		goto d
	}
	b = 2
	goto a
m:
	if l&-32 == -96 {
		goto d
	}
	b = 2
	goto a
p:
	D = 63
	E = C&D | (l&D<<6 | f<<12&61440)
	if u(j) < u(E) {
		d = 2
		goto b
	}
	o = 3
	q = E
	goto c
o:
	s = l3 - c
	if s < 2 {
		d = e
		goto b
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	switch f + -240 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	if !(n <= -65) {
		b = 2
		goto a
	}
e:
	if s == 2 {
		d = e
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if F&192 == 128 {
		goto s
	}
	b = 2
	goto a
r:
	if n < -112 {
		goto e
	}
	b = 2
	goto a
q:
	if u((n+112)&255) < 48 {
		goto e
	}
	b = 2
	goto a
s:
	if s == 3 {
		d = e
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if G&192 != 128 {
		b = 2
		goto a
	}
	H = 63
	J = G&H | (F<<6&4032 | (n&H<<12 | f<<18&1835008))
	if u(j) < u(J) {
		d = 2
		goto b
	}
	o = 4
	q = J
	goto c
}
func Fn8692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, g, h, k, l, n, o i
	var q j
	d = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e != 0 {
		goto a
	}
	f = 1
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	c = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	o = 0
	*B(p.Add(a, v(u(l0))+16)) = b(o)
a:
	return
b:
	l = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(n)
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	return
}
func Fn8693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, g, h, k, l, n, o i
	var q j
	d = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e != 0 {
		goto a
	}
	f = 1
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	c = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	o = 0
	*B(p.Add(a, v(u(l0))+16)) = b(o)
a:
	return
b:
	l = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(n)
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	return
}
func Fn8984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, j, k, l i
	_, _, _ = e, g, j
	d = m.G0
	c = d - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	e = Fn9405(m, 1542152, 11, 1, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	g = Fn9430(m, b, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn9389(m, 10, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9185(m)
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
}
func Fn9230(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 == 0 {
		return base.MemorySize(m) << 16
	}
	if l0&65535 != 0 {
		goto a
	}
	if l0 <= -1 {
		goto a
	}
	b = base.MemoryGrow(m, i(u(l0)>>16))
	a = m.M
	if b != -1 {
		goto b
	}
	c = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 48
	return -1
a:
	Fn9185(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b << 16
c:
	return 0
}
func Fn9250(m *base.Module) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 14761840, 4)))
	if b != -1 {
		goto a
	}
	Fn9251(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9302(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, o, f, q, g, h, c, r, s, j, l, n, t, w i
	d = l0 + 1
	if d == 0 {
		c = 9720192
		goto a
	}
	e = d
	b = 9720192
b:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if o == 0 {
		c = b
		goto a
	}
	f = 1
	q = Fn9478(m, b+f)
	a = m.M
	g = b + q + 2
	h = e + f
	if h != 0 {
		e = h
		b = g
		goto b
	}
	c = g
a:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	s = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if j != 0 {
		n = j
		goto c
	}
	l = 17643464
	*I(p.Add(a, k[11])) = l
	n = l
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	w = Fn9270(m, c+base.B2i32(r == s), t)
	a = m.M
	return w
}
func Fn9351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d, f i
	a = l1 + -1
	if 63 < u(a) {
		goto a
	}
	if 2 < u(l1+-32) {
		goto b
	}
a:
	e = m.G1
	c = 28
	*I(p.Add(b, base.MemoryEA(m, v(u(e+c)), 0, 4))) = c
	return -1
b:
	d = l0 + i(u(a)>>3)&536870908
	f = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(b, u(d))) = i(j(f) | j(i(1)<<(uint(a)%32)))
	return 0
}
func Fn9379(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, d, f, g, h, j, k, l, c i
	e = m.G0
	a = e - 16
	m.G0 = a
	d = -1
	f = Fn9378(m, l0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = d
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, a+15, 1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 1 {
		c = d
		goto b
	}
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	c = l
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn9514(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var O, j, P, c, Q, e, R, S, C, D, T, k, r, l, f, E i
	var V, W, F, s, n, g, G, H, o, h, t, J, w, X, Y, Z i
	var K, L, N, x, y, aa, ab, ac, ad, z, A, ae, af, ag, q, ah i
	_, _, _ = S, Z, ac
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if O != 0 {
		goto c
	}
	j = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = j
	Q = 32
	e = l0 + Q
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), base.Ui32(j), base.Ui32(i(1))))
	if R == j {
		goto d
	}
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(1)), base.Ui32(i(2))))
e:
	C = 0
	D = 2
	Fn9503(m, e, C, D, 1)
	a = m.M
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(C), base.Ui32(D)))
	if T != 0 {
		goto e
	}
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k == 0 {
		o = j
		h = k
		t = base.B2i32(k != 0)
		goto a
	}
	r = -1
	l = 0
	f = k
f:
	d++
	if d&8191 == 0 {
		base.SpinRelax()
	}
	E = 0
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(E), base.Ui32(i(1))))
	if V == E {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = c + 12
	W = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = W + 1
	s = r
	n = l
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = 0
	H = base.B2i32(g != G)
	if s == G {
		o = n
		h = g
		t = H
		goto a
	}
	if g != 0 {
		r = s
		l = n
		f = g
		goto f
	}
	o = n
	h = g
	t = H
a:
	if t == 0 {
		goto i
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if J == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = 0
j:
	*I(p.Add(a, v(u(h))+4)) = 0
k:
	*I(p.Add(a, v(u(l0))+20)) = h
l:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(w), base.Ui32(X)))
	if w != Y {
		goto l
	}
	if w != 2 {
		goto m
	}
	Z = Fn9368(m, e, 1)
	a = m.M
m:
	K = *I(p.Add(a, v(u(c))+12))
	if K == 0 {
		goto n
	}
	L = K
o:
	Fn9503(m, c+12, 0, L, 1)
	a = m.M
	N = *I(p.Add(a, v(u(c))+12))
	if N != 0 {
		L = N
		goto o
	}
n:
	if o == 0 {
		goto b
	}
	x = o + 12
p:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aa = 0
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), base.Ui32(y), base.Ui32(aa)))
	if y != ab {
		goto p
	}
	if y != 2 {
		goto b
	}
	ac = Fn9368(m, x, 1)
	a = m.M
b:
	m.G0 = c + 16
	return 0
c:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ad == 0 {
		goto q
	}
	z = l0 + 8
r:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(A), base.Ui32(A+1)))
	if A != ae {
		goto r
	}
	af = 0
	ag = m.G0
	q = ag - 16
	m.G0 = q
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 15, 1))) = b(af)
	ah = Fn9159(m, z, q+15)
	a = m.M
	if ah != 0 {
	}
s:
	m.G0 = q + 16
q:
	return 0
g:
	if l != 0 {
		goto t
	}
	F = f
u:
	s = r + -1
	n = F
	goto h
t:
	F = l
	goto u
i:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto k
	goto s
}
func Fn9630(m *base.Module) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j, l i
	_, _, _ = g, j, l
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn26617(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 115923
	Fn52178(m, 3707, 0, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return c ^ 1
b:
	g = Fn9546(m, 17697072)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17697892, 4)))
	if h != 0 {
		goto d
	}
	*I(p.Add(a, k[12])) = 12
d:
	j = Fn9514(m, 17697100)
	a = m.M
	l = Fn9550(m, 17697072)
	a = m.M
	goto c
a:
	return 0
}
func Fn9693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & -8
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn9794(m *base.Module, l0 int64) int32 {
	var b, c, a i
	var d j
	b = base.I32_wrap_i64(j(v(l0)>>52)) & 2047
	if u(b) < 1023 {
		a = 0
	} else {
		if 1075 < u(b) {
			a = 2
		} else {
			d = j(1) << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (d+-1)&l0 != 0 {
				a = 0
			} else {
				if d&l0 == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn9873(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, c, h, k, l i
	var n, o j
	Fn12015(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 191, 1))))
	if f != 1 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+184))
	if g == 0 {
		goto c
	}
b:
	c = *I(p.Add(a, v(u(b))+164))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 192, 4)))
	n = m.T0[k].(func(*base.Module, i) j)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	*J(p.Add(a, v(u(l0))+152)) = n & o
c:
	return
a:
	return
}
func Fn9881(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, h, k, f, l, n i
	var o, g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	c = 1
	d = l0 + b>>(uint(c)%32) + 168
	e = *I(p.Add(a, v(u(l0))+176))
	if b&c == 0 {
		f = e
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(h+e)), 0, 4)))
		f = k
	}
	l = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	o = j(*B(p.Add(a, v(u(l0))+106)))
	if l != 0 {
		g = o ^ 1
	} else {
		g = 0
	}
	return g
}
func Fn9898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & -8
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn9927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, j, k, l, n, c i
	b = 1
	e = Fn12006(m, l0, l1, 0, b, b, 8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = b
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))))
	if h != 243 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 98, 1))))
	if k == 243 {
		c = 0
		goto b
	}
c:
	l = Fn9928(m, l0, l1)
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
func Fn9992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f i
	var g, h j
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
		f = 0
		*B(p.Add(a, v(u(l0))+16)) = b(f)
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*J(p.Add(a, u(l0))) = g
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = h
	}
	return l0
}
func Fn10038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, d, k, l, n, e, o, f, q, r, s, t i
	var w j
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 152, 4)))
	d = m.T0[h].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	if d == c {
		goto a
	}
	if c == d {
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = w
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(n)
	e = 20
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))) = o
	f = e + 4
	if f != 56 {
		e = f
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0 + 28
a:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	m.T0[s].(func(*base.Module, i, i))(m, l0, q)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
b:
	return
}
func Fn10558(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, h, j, k, f, l, s, c, n, t, e, w, x, g, o i
	var y, q, z i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if r == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+136)) = 0
	}
	d = l0 + 112
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if h == 0 {
	} else {
		j = 0
		k = h
		f = j
		l = j
		for {
			s = *I(p.Add(a, v(u(d))+4))
			c = s + f
			n = c + 16
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			if t != 1 {
				g = k
			} else {
				e = 0
				*B(p.Add(a, u(n))) = b(e)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = e
				w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, w)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = e
				*I(p.Add(a, u(c))) = e
				x = *I(p.Add(a, v(u(d))+8))
				g = x
			}
			o = l + 1
			if u(o) < u(g) {
				k = g
				f = f + 20
				l = o
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(d))+8)) = 0
	}
	y = i(*B(p.Add(a, v(u(l0))+108)))
	if y != 1 {
	} else {
		q = 0
		*I(p.Add(a, v(u(l0))+104)) = q
		*B(p.Add(a, v(u(l0))+108)) = b(q)
		z = *I(p.Add(a, v(u(l0))+92))
		Fn9058(m, z)
		a = m.M
		*J(p.Add(a, v(u(l0))+92)) = 0
	}
	return l0
}
func Fn10662(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, b, e, f, g, h, j i
	var k d
	c = m.G0
	b = c - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 108, 15060140, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 92, 4)))
	k = m.T0[h].(func(*base.Module, i, i, i, i, i) d)(m, 15060140, e, f, b+8, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return d(0)
	}
	m.G0 = b + 16
	return k
}
func Fn10692(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.M
	var c, a, d, e, l, f, g, b, n, h, o i
	c = 255
	a = l1 & c
	d = i(u(l1)>>8)&c - a
	e = 9
	l = base.I32_div_s(d, e)
	f = base.I32_extend16_s(l)
	g = -9
	b = 2
	n = *I(p.Add(j, base.MemoryEA(m, v(u((f*g+d)<<(uint(b)%32)+i(k[13]))), 0, 4)))
	h = base.I32_div_u_s(a, e)
	o = *I(p.Add(j, base.MemoryEA(m, v(u((h*g+a)<<(uint(b)%32)+i(k[13]))), 0, 4)))
	return n + (f+h)<<(uint(b)%32) + o
}
func Fn10730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	var g j
	c = m.G0
	a = c - 16
	m.G0 = a
	d = Fn10627(m, l0, l3, l1, l2, a+8, 4294967295, -2147483648, 2147483647)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	*U(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4))) = u(g)
	m.G0 = a + 16
	return d
}
func Fn10742(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var d, e, f, g, k, l, b, n i
	var h, c j
	_ = k
	d = 0
	if -1 < l1 {
		c = l1
		b = d
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if l2 == e {
		c = l1
		b = d
		goto a
	}
	f = 1
	g = 0
	k = Fn10626(m, l0, f, 1264, f, g, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	h = 9223372036854775807
d:
	c = h
	b = 3
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = c
	return b
b:
	return 0
c:
	h = 0
	goto d
}
func Fn10976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = d + l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch e + -1 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	default:
		c = 0
	}
e:
	return c
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = k
	goto e
c:
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	return h | j<<16
b:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	return g
a:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	return f
}
func Fn10995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h, j, k i
	if 12 < u(l2) {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	b = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, d, i(0), b)
c:
	c = 0
	Fn52178(m, 1416, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 7
b:
	j = Fn10965(m, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn11046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, k, d, e, g, l, h, j i
	if l2 == 0 {
	} else {
		a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 156, 4)))
		if a == 0 {
		} else {
			if u(l2) < u(a) {
				f = l2
			} else {
				f = a
			}
			k = *I(p.Add(c, v(u(l0))+4))
			d = a + k + -1
			e = l1
			g = f
			for {
				l = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
				*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))) = b(l)
				h = -1
				j = g + h
				if j != 0 {
					d = d + h
					e = e + 1
					g = j
					continue
				}
				break
				break
			}
		}
	}
	return l2
}
func Fn11050(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var d, g, e, c, o, q j
	var r, k, l, s, t, n, w, x, y, f, z, A i
	_ = s
	d = -1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	g = j(*U(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))))
	if 63 < v(g) {
		goto b
	}
	e = d<<(uint(g)%64) ^ d
c:
	if v(l1) <= v(e) {
		c = l1
		n = 0
		goto d
	}
	k = 1
	l = 0
	s = Fn10626(m, l0, k, 1265, k, l, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	c = e & l1
	n = 4
d:
	w = *I(p.Add(a, v(u(l0))+156))
	switch w + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	case 7:
		goto j
	}
a:
	return n
b:
	e = d
	goto c
e:
	return 0
j:
	A = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = c
	goto a
i:
	z = *I(p.Add(a, v(u(l0))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = u(c)
	goto a
h:
	f = *I(p.Add(a, v(u(l0))+4))
	o = j(v(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(o)
	q = j(v(c) >> 8)
	*B(p.Add(a, v(u(f))+1)) = b(q)
	*B(p.Add(a, u(f))) = b(c)
	goto a
g:
	y = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))) = h(c)
	goto a
f:
	x = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(c)
	goto a
}
func Fn11129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, c, b, g, h, j, k, l, f, n i
	d = 0
	if l2 != 0 {
		e = 14770904
	} else {
		e = d
	}
	c = 0
	b = Fn10623(m, l0, d, l1, e, c, c, l3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4))) = l5
	*I(p.Add(a, u(b))) = 9767332
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 1))))
	if g&16 == c {
	} else {
		h = *I(p.Add(a, v(u(b))+100))
		*I(p.Add(a, v(u(b))+100)) = h | 128
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = 2
	j = *I(p.Add(a, v(u(b))+96))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 4)))
	l = base.I32_div_u_s(j, k)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = l
	if u(l1) < 256 {
		f = 1
	} else {
		f = 2
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = f
	*I(p.Add(a, u(b))) = 9770204
	if l4 == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 404, 4)))
		*I(p.Add(a, v(u(l4))+404)) = n + 1
	}
	return b
}
func Fn11607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, d, g i
	c = Fn11513(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if c != 0 {
	} else {
		f = 11
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(f)
		*J(p.Add(a, v(u(l0))+48)) = 4294967301
		*I(p.Add(a, v(u(l0))+44)) = 15078284
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
		g = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
		*I(p.Add(a, v(u(l0))+80)) = d + base.B2i32(d != 0) - g<<1 + 10
	}
	return c
}
func Fn12016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o i
	_, _, _ = g, j, n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 664, 4)))
	b = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn9478(m, b)
	a = m.M
	g = Fn28764(m, l2, b, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn9813(m, l2, 40)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn12017(m, l0, l1, l2, 0, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9813(m, l2, 41)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
}
func Fn12100(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g i
	var h, d j
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	f = 8
	*B(p.Add(a, v(u(l0))+98)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 2
	h = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	d = h * 21
	if base.I32_wrap_i64(j(v(d)>>32)) != 0 {
		c = -1
	} else {
		c = base.I32_wrap_i64(d)
	}
	*I(p.Add(a, v(u(l0))+80)) = c
	Fn12096(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn12121(m *base.Module, l0 int32) float64 {
	a := m.M
	var j, c, k, l, n, o, q, r, e i
	var f, g, h d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 4)))
	f = m.T0[l].(func(*base.Module, i) d)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return d(0)
	}
	g = d(0)
	o = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	e = base.F64_lt(f, g) | r
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e&1 != 0 {
		h = g
	} else {
		h = base.F64_sqrt(f)
	}
	return h
}
func Fn12201(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, d, f, g, c, h, k, l, n, o i
	var q j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 4)))
	c = m.T0[g].(func(*base.Module, i, i) i)(m, d, l0+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	k = 1
	*B(p.Add(a, v(u(l0))+106)) = b(k)
c:
	return 0
d:
	o = *I(p.Add(a, u(c)))
	q = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	return q
b:
	l = 0
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if n != 0 {
		goto d
	}
	goto c
a:
	return 0
}
func Fn12275(m *base.Module, l0 int32) int32 {
	var b, a i
	b = 2
	switch l0 {
	case 0:
		goto a
	case 1, 2, 3, 8, 9, 13, 16:
		a = b
		goto b
	case 4, 5:
		goto d
	case 6, 7, 10, 11, 12, 14, 15, 17, 18, 19:
		goto c
	default:
	}
	switch l0 + -244 {
	case 0:
		a = b
		goto b
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto c
	case 2:
		goto a
	default:
	}
	a = -1
b:
	return a
c:
	return 0
d:
	return 1
a:
	return 4
}
func Fn12416(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, f, g, h i
	var k, c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn12415(m, b, e, l0+106)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 0 {
		c = -1
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 1344, 8)))
		c = k
	}
	return c
}
func Fn12418(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, f, g, h i
	var k, c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn12415(m, b, e, l0+106)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 0 {
		c = -1
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 1384, 8)))
		c = k
	}
	return c
}
func Fn12419(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, f, g, h i
	var k, c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn12415(m, b, e, l0+106)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 0 {
		c = -1
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 1392, 8)))
		c = k
	}
	return c
}
func Fn12420(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, f, g, h i
	var k, c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn12415(m, b, e, l0+106)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 0 {
		c = -1
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 1400, 8)))
		c = k
	}
	return c
}
func Fn12421(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, f, g, h i
	var k, c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn12415(m, b, e, l0+106)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 0 {
		c = -1
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 1408, 8)))
		c = k
	}
	return c
}
func Fn12423(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, f, g, h i
	var k, c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn12415(m, b, e, l0+106)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 0 {
		c = -1
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 1424, 8)))
		c = k
	}
	return c
}
func Fn12425(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, f, g, h i
	var k, c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn12415(m, b, e, l0+106)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 0 {
		c = -1
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 1456, 8)))
		c = k
	}
	return c
}
func Fn12841(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, e, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-160)), 0, 4))) = 9948048
	c = l0 + -120
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f != 1 {
	} else {
		d = 0
		*B(p.Add(a, u(c))) = b(d)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-124)), 0, 4))) = d
		e = l0 + -136
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	}
	return
}
func Fn12878(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, h, j, d i
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = e
	*I(p.Add(a, v(u(l0))+84)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+188))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = d
	*I(p.Add(a, v(u(l0))+188)) = d
	*B(p.Add(a, v(u(l0))+172)) = b(d)
	return
b:
	return
}
func Fn13028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4)))
	m.T0[c].(func(*base.Module, i, i, i, i))(m, l0, l1, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l3 == 512 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if e == 0 {
		goto b
	}
	f = Fn28764(m, l2, 1529939, 4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+56))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn26873(m, l1, l2, h, j)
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
func Fn13033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, n, b, c, d i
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
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 664, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = l
b:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if b == 1 {
		goto c
	}
	c = 3815
d:
	if b != 0 {
		goto e
	}
	d = 3102
f:
	*I(p.Add(a, v(u(l1))+4)) = d
	return 1
a:
	return 0
c:
	c = 3769
	goto d
e:
	d = c
	goto f
}
func Fn13358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1690, 1))))
	if e != 1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return h
a:
	k = *I(p.Add(a, v(u(l0))+160))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return o
	}
b:
	return 0
}
func Fn13667(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, e, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-212)), 0, 4))) = 9948048
	c = l0 + -172
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f != 1 {
	} else {
		d = 0
		*B(p.Add(a, u(c))) = b(d)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-176)), 0, 4))) = d
		e = l0 + -188
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	}
	return
}
func Fn13735(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, e, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-120)), 0, 4))) = 9948048
	c = l0 + -80
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f != 1 {
	} else {
		d = 0
		*B(p.Add(a, u(c))) = b(d)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-84)), 0, 4))) = d
		e = l0 + -96
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	}
	return
}
func Fn13828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & -8
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn13859(m *base.Module, l0 int32) {
	a := m.M
	var d, g, e, b, c, j, k, l, n, o, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if d == e {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 732, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l != 20 {
		goto d
	}
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 2))) = h(o)
d:
	f = *I(p.Add(a, u(b)))
	if f != e {
		b = f
		goto b
	}
a:
	return
c:
	return
}
func Fn13876(m *base.Module, l0 int32) int32 {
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
	return l0
b:
	return 0
}
func Fn14677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	g = *I(p.Add(a, v(u(l0))+v(k[14])))
	if g < 0 {
		goto b
	}
	d = l0 + 4604
c:
	h = *I(p.Add(a, v(u(b))+8))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+h*36)), 0, 4)))
	if j == 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, i, i))(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
a:
	return 0
b:
	d = f
	goto c
d:
	return 0
}
func Fn14767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, k, l, n, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 212, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	l = m.T0[c].(func(*base.Module, i, i, i, i, i, i, i) i)(m, b, l0, f, g, h, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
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
func Fn15031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, F, o, g, c, h, G, d, w, x, H, e, y, j, J i
	var q, z, k, K, r, A, s, l, L, n, N, t, O, P, C, D i
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = f + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	d = (c + -1) & g
a:
	w = *I(p.Add(a, u(l0)))
	x = w + d<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = H
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != l1 {
		e = y
		goto h
	}
	if e == l0+8 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == d {
		goto c
	}
i:
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == d {
		goto c
	}
k:
	*I(p.Add(a, u(x))) = 0
c:
	A = 0
	s = *I(p.Add(a, u(l1)))
	if s == A {
		t = A
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == d {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = e
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(e))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, v(u(o))+4)) = l0
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = P + -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(f))+4)) = D
	if C == D {
		goto n
	}
	Fn9018(m, C, 20)
	a = m.M
n:
	m.G0 = f + 16
	return F
g:
	if u(g) < u(c) {
		d = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	d = G
	goto a
j:
	if u(j) < u(c) {
		q = j
		goto b
	}
	J = base.I32_rem_u_s(j, c)
	q = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto d
	}
	K = base.I32_rem_u_s(k, c)
	r = K
	goto d
m:
	if u(l) < u(c) {
		n = l
		goto f
	}
	L = base.I32_rem_u_s(l, c)
	n = L
	goto f
}
func Fn15151(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if e != 0 {
		c = 0
		goto a
	}
	f = *I(p.Add(b, v(u(l0))+v(k[15])))
	Fn15659(m, a+14, f, 859316, 22)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 1))))
	c = h ^ 1
a:
	m.G0 = a + 16
	return c & 1
b:
	return 0
}
func Fn15278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, k, l, c, b, d i
	var e, n j
	f = m.G0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = e
	*I(p.Add(a, v(u(l0))+4)) = l0
	*I(p.Add(a, u(l0))) = l0
	g = Fn9012(m, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		k = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		l = m.G0
		c = 16
		b = l - c
		m.G0 = b
		d = 12
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + d
		Fn15281(m, b+d)
		a = m.M
		Fn15282(m, l0)
		a = m.M
		m.G0 = b + c
		{
			m.ExcTag = u(k)
			m.ExcVals[0] = v(n)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = g
	return l0
}
func Fn15352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, g, h, k, l, n, e, c, o, q, r i
	var s j
	_, _ = k, q
	f = m.G0
	d = Fn9012(m, 52)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	k = Fn15512(m, d+16, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = 1
	*B(p.Add(a, v(u(l0))+8)) = b(r)
	return
a:
	return
b:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = e
	if c == e {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if o != 1 {
		goto d
	}
	q = Fn15513(m, c+16)
	a = m.M
d:
	Fn9018(m, c, 52)
	a = m.M
c:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn15701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	b = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = b
	switch b + -2 {
	case 0:
		goto b
	default:
	case 2:
		c = 0
		goto c
	}
	c = 1
c:
	return c
a:
	return 0
b:
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
}
func Fn15806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c j
	var e, f, g, b, h, d i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	e = base.I32_div_s(l3-l2, i(20))
	f = Fn15896(m, l0, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if f != 0 {
		goto b
	}
	b = l2
c:
	Fn15804(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = b + 20
	if d != l3 {
		b = d
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn15826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c j
	var e, f, g, b, h, k, d i
	_ = h
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	e = base.I32_div_s(l3-l2, i(36))
	f = Fn15906(m, l0, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if f != 0 {
		goto b
	}
	b = l2
c:
	h = Fn15833(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = b + 36
	if d != l3 {
		b = d
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn15840(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn15819(m, l0, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn15819(m, l0, e)
		a = m.M
		f = Fn15513(m, b+16)
		a = m.M
		Fn9018(m, b, 56)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn15819(m, l0, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn15819(m, l0, h)
		a = m.M
		j = Fn15513(m, c+16)
		a = m.M
		Fn9018(m, c, 56)
		a = m.M
	}
	return l0
}
func Fn15864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, d, e, f, j, c, k, t, l, n, o, q, w, x, y, z i
	var b, g, h, r i
	if l1 == l0 {
		r = l0
	} else {
		s = base.I32_div_s(l1-l0, i(232))
		d = l0
		e = s
		for {
			f = i(u(e) >> 1)
			j = 232
			c = d + f*j
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
			if t == 0 {
				if k == 0 {
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
					b = base.B2i32(u(z) < u(y))
				} else {
					b = 0
				}
			} else {
				if k != 0 {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					if l == n {
						o = *I(p.Add(a, v(u(l2))+12))
						q = *I(p.Add(a, v(u(c))+12))
						if o != q {
							b = base.B2i32(q < o)
						} else {
							w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
							x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
							b = base.B2i32(u(x) < u(w))
						}
					} else {
						b = base.B2i32(l < n)
					}
				} else {
					b = 1
				}
			}
			if b != 0 {
				g = d
			} else {
				g = c + j
			}
			if b != 0 {
				h = f
			} else {
				h = e + (f ^ -1)
			}
			if h != 0 {
				d = g
				e = h
				continue
			}
			break
			break
		}
		r = g
	}
	return r
}
func Fn15904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c j
	var e, f, g, b, h, k, d i
	_ = h
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	e = base.I32_div_s(l3-l2, i(60))
	f = Fn15909(m, l0, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if f != 0 {
		goto b
	}
	b = l2
c:
	h = Fn15829(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = b + 60
	if d != l3 {
		b = d
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn15992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, e, T, j, C, D, k, U, l, E, F, n, V, o, G i
	var H, J, q, W, K, f, c, d, X, r, x, Y, L, N, O, y i
	var z, s, g, h, t, P, Z, Q, A, R, aa, ab, S i
	w = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b&3 == w {
		goto d
	}
	if e == 0 {
		goto d
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if T != 0 {
		goto f
	}
	g = b
	h = e
b:
	t = g
	P = h
g:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if Z != 0 {
		goto h
	}
	A = t
i:
	if A == 0 {
		S = w
		goto j
	}
	R = A - b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = R
	aa = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = aa + (R ^ -1)
	ab = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l0))) = b + ab + 1
	S = b
j:
	return S
c:
	A = 0
	goto i
a:
	if f == 0 {
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if X == 0 {
		z = c
		s = d
		goto e
	}
	if u(d) < 4 {
		z = c
		s = d
		goto e
	}
	r = c
	x = d
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	L = Y ^ 0
	N = -2139062144
	if (16843008-L|L)&N != N {
		g = r
		h = x
		goto b
	}
	O = r + 4
	y = x + -4
	if 3 < u(y) {
		r = O
		x = y
		goto k
	}
	z = O
	s = y
e:
	if s == 0 {
		goto c
	}
	g = z
	h = s
	goto b
d:
	f = base.B2i32(e != w)
	c = b
	d = e
	goto a
f:
	j = e + -1
	C = 0
	D = base.B2i32(j != C)
	k = b + 1
	if k&3 == C {
		f = D
		c = k
		d = j
		goto a
	}
	if j == 0 {
		f = D
		c = k
		d = j
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if U == 0 {
		g = k
		h = j
		goto b
	}
	l = e + -2
	E = 0
	F = base.B2i32(l != E)
	n = b + 2
	if n&3 == E {
		f = F
		c = n
		d = l
		goto a
	}
	if l == 0 {
		f = F
		c = n
		d = l
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if V == 0 {
		g = n
		h = l
		goto b
	}
	o = e + -3
	G = 0
	H = base.B2i32(o != G)
	J = 3
	q = b + J
	if q&J == G {
		f = H
		c = q
		d = o
		goto a
	}
	if o == 0 {
		f = H
		c = q
		d = o
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if W == 0 {
		g = q
		h = o
		goto b
	}
	K = e + -4
	f = base.B2i32(K != 0)
	c = b + 4
	d = K
	goto a
h:
	Q = P + -1
	if Q != 0 {
		t = t + 1
		P = Q
		goto g
	}
	goto c
	goto c
}
func Fn16172(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn16172(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn16172(m, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+20))
				h = *I(p.Add(a, v(u(b))+28))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn16172(m, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn16172(m, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+20))
				o = *I(p.Add(a, v(u(c))+28))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l0))+20))
			s = *I(p.Add(a, v(u(l0))+28))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l0, 32)
		a = m.M
	}
	return
}
func Fn16190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c j
	var e, f, g, b, h, k, d i
	_ = h
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	e = base.I32_div_s(l3-l2, i(232))
	f = Fn15935(m, l0, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if f != 0 {
		goto b
	}
	b = l2
c:
	h = Fn15862(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = b + 232
	if d != l3 {
		b = d
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn16235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & -8
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn16378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+12)) = 0
	*I(p.Add(a, v(u(l0))+8)) = l1
	*J(p.Add(a, u(l0))) = 0
	Fn16380(m, l0, 10)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		d = i(m.ExcTag)
		e = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
		{
			m.ExcTag = u(d)
			m.ExcVals[0] = v(e)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn16609(m *base.Module) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 8)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn16610(m, a, 366471)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 9707132, 3546)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn16725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c, o, q, r, s i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if d != 1 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return j
a:
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 152, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
b:
	return 0
}
func Fn16732(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, c i
	_ = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = 0
	d = *I(p.Add(a, v(u(l0))+160))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
func Fn16850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & -8
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn16926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g i
	var d j
	e = m.G0
	a = e - 16
	m.G0 = a
	d = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = d
	*J(p.Add(b, u(a))) = d
	c = Fn16687(m, l0, l1, a, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn16927(m, l0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn16927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, b, k, l, n, o, q, r i
	_, _ = h, q
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	d = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 664, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if b == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 664, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, b, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn16963(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn16963(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn16963(m, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn16963(m, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn16963(m, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l0))+16))
			s = *I(p.Add(a, v(u(l0))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l0, 32)
		a = m.M
	}
	return
}
func Fn16991(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, h, e, j, k, l, f, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if g < 1 {
		goto a
	}
	c = 0
	b = c
	d = c
b:
	h = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 776, 4)))
	m.T0[k].(func(*base.Module, i))(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = d + 1
	n = *I(p.Add(a, v(u(l0))+212))
	if f < n {
		b = b + 4
		d = f
		goto b
	}
a:
	return
c:
	return
}
func Fn17060(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, c i
	_ = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8))) = 0
	d = *I(p.Add(a, v(u(l0))+160))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
func Fn17278(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, c, h i
	_ = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+708)) = 0
	}
	e = Fn17277(m, l0+20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, v(u(l0))+16)))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+12)) = c
		*B(p.Add(a, v(u(l0))+16)) = b(c)
		h = *I(p.Add(a, u(l0)))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, u(l0))) = 0
	}
	return l0
}
func Fn17707(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825752))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825752)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825744, 8))) = 5
	*I(p.Add(a, k[16])) = 10040616
	Fn8949(m, 17825752)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825736
b:
	return 0
}
func Fn17795(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
		Fn9018(m, b, d-b)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+16))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+20)) = c
		e = *I(p.Add(a, v(u(l0))+24))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn17846(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038720
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	Fn9018(m, l0, 24)
	a = m.M
	return
a:
	return
}
func Fn17912(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825160))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825160)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825152, 8))) = 9
	*I(p.Add(a, k[17])) = 10039959
	Fn8949(m, 17825160)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825144
b:
	return 0
}
func Fn17918(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825184))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825184)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825176, 8))) = 11
	*I(p.Add(a, k[18])) = 10039969
	Fn8949(m, 17825184)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825168
b:
	return 0
}
func Fn17921(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825208))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825208)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825200, 8))) = 12
	*I(p.Add(a, k[19])) = 10039981
	Fn8949(m, 17825208)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825192
b:
	return 0
}
func Fn17922(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825232))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825232)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825224, 8))) = 12
	*I(p.Add(a, k[20])) = 10039994
	Fn8949(m, 17825232)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825216
b:
	return 0
}
func Fn17923(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825256))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825256)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825248, 8))) = 10
	*I(p.Add(a, k[21])) = 10040007
	Fn8949(m, 17825256)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825240
b:
	return 0
}
func Fn17924(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825280))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825280)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825272, 8))) = 17
	*I(p.Add(a, k[22])) = 10040032
	Fn8949(m, 17825280)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825264
b:
	return 0
}
func Fn17925(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825304))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825304)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825296, 8))) = 10
	*I(p.Add(a, k[23])) = 10040050
	Fn8949(m, 17825304)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825288
b:
	return 0
}
func Fn17926(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825328))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825328)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825320, 8))) = 11
	*I(p.Add(a, k[24])) = 10040061
	Fn8949(m, 17825328)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825312
b:
	return 0
}
func Fn17927(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825352))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825352)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825344, 8))) = 19
	*I(p.Add(a, k[25])) = 10040080
	Fn8949(m, 17825352)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825336
b:
	return 0
}
func Fn17928(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825376))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825376)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825368, 8))) = 17
	*I(p.Add(a, k[26])) = 10040112
	Fn8949(m, 17825376)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825360
b:
	return 0
}
func Fn17929(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825400))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825400)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825392, 8))) = 12
	*I(p.Add(a, k[27])) = 10040130
	Fn8949(m, 17825400)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825384
b:
	return 0
}
func Fn17930(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825424))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825424)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825416, 8))) = 11
	*I(p.Add(a, k[28])) = 10040143
	Fn8949(m, 17825424)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825408
b:
	return 0
}
func Fn17931(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825448))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825448)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825440, 8))) = 15
	*I(p.Add(a, k[29])) = 10040160
	Fn8949(m, 17825448)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825432
b:
	return 0
}
func Fn17932(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825472))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825472)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825464, 8))) = 11
	*I(p.Add(a, k[30])) = 10040176
	Fn8949(m, 17825472)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825456
b:
	return 0
}
func Fn17933(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825496))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825496)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825488, 8))) = 20
	*I(p.Add(a, k[31])) = 10040192
	Fn8949(m, 17825496)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825480
b:
	return 0
}
func Fn17934(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825520))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825520)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825512, 8))) = 4
	*I(p.Add(a, k[32])) = 10040213
	Fn8949(m, 17825520)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825504
b:
	return 0
}
func Fn17949(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825776))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825776)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825768, 8))) = 6
	*I(p.Add(a, k[33])) = 10040622
	Fn8949(m, 17825776)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 17825760
b:
	return 0
}
func Fn18097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b&1008 != 512 {
		goto b
	}
	c = Fn17792(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return c
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e != 0 {
		goto c
	}
	f = Fn18098(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	h = Fn18099(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
}
func Fn18209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, d, f, g, h, j, k i
	_ = j
	e = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1072, 4)))
	if d != 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1076, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
		j = Fn28756(m, l1, d, g, h)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		return l1
	}
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	return 0
}
func Fn18215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j i
	d = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(d)
	e = *I(p.Add(a, v(u(l0))+44))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	c = f * 288
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			j = 251
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		} else {
			h = 250
			*B(p.Add(a, v(u(l0))+98)) = b(h)
		}
	} else {
		g = 15
		*B(p.Add(a, v(u(l0))+98)) = b(g)
	}
	return 0
}
func Fn18598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & -8
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn18708(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn18708(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn18708(m, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+20))
				h = *I(p.Add(a, v(u(b))+28))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18708(m, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn18708(m, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+20))
				o = *I(p.Add(a, v(u(c))+28))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l0))+20))
			s = *I(p.Add(a, v(u(l0))+28))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l0, 32)
		a = m.M
	}
	return
}
func Fn18742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn18742(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn18742(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18742(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn18742(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+16))
			s = *I(p.Add(a, v(u(l1))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn18749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn18749(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn18749(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn18749(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn18749(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+16))
			s = *I(p.Add(a, v(u(l1))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn19156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, d, f, g, a i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(b, v(u(l0))+4))
	d = (l1 + 7) & -8
	if u(e-c) < u(d) {
		goto b
	}
	*I(p.Add(b, v(u(l0))+4)) = c + d
	a = c
c:
	if l1 == 0 {
		goto a
	}
	if a == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	base.MemoryFill(m, a, i(0), l1)
a:
	return a
b:
	f = Fn52150(m, l0, d)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = f
		goto c
	}
	return 0
}
func Fn19162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, c, h, k, l i
	var n, o j
	Fn19087(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	m.T0[f].(func(*base.Module, i, i, i))(m, b, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+164))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 188, 4)))
	n = m.T0[k].(func(*base.Module, i) j)(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		o = *J(p.Add(a, v(u(l0))+136))
		*J(p.Add(a, v(u(l0))+136)) = n | o
		return
	}
a:
	return
}
func Fn19248(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, k, d, l, c, n, o, e i
	var q j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if f != 1 {
		e = -1
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(l0))+16)) = b(g)
	h = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+12))
	d = Fn25297(m, h, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if d != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = q + 1
a:
	n = *I(p.Add(a, v(u(l0))+8))
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1695, 1))) = b(o)
	e = d
b:
	return e
c:
	return 0
}
func Fn20145(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, j, k i
	_ = j
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if -1 < d {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, e, f<<1)
	a = m.M
a:
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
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
	return
c:
	return
}
func Fn20288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j i
	d = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(d)
	e = *I(p.Add(a, v(u(l0))+44))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	c = f * 10
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			j = 251
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		} else {
			h = 250
			*B(p.Add(a, v(u(l0))+98)) = b(h)
		}
	} else {
		g = 15
		*B(p.Add(a, v(u(l0))+98)) = b(g)
	}
	return 0
}
func Fn20292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, r, s, t, w, h, x, k, c, d, l, y, z, n, e i
	var o, A, q j
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 22 {
		e = f
		goto b
	}
	h = Fn9798(m, 160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		e = f
		goto b
	}
	k = *I(p.Add(a, u(l1)))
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
	y = 8
	*B(p.Add(a, v(u(c))+98)) = b(y)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(l)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(z)
	A = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = A * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto c
	}
	n = base.I32_wrap_i64(q)
d:
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 10195176
	e = c
b:
	return e
a:
	return 0
c:
	n = -1
	goto d
}
func Fn20309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j i
	d = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(d)
	e = *I(p.Add(a, v(u(l0))+44))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	c = f * 10
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			j = 251
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		} else {
			h = 250
			*B(p.Add(a, v(u(l0))+98)) = b(h)
		}
	} else {
		g = 15
		*B(p.Add(a, v(u(l0))+98)) = b(g)
	}
	return 0
}
func Fn20328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g i
	var h j
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = d
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	Fn20209(m, l1, b+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn20441(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_ = f
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+24)) = 0
	j = Fn20439(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
c:
	m.ExcPending = 0
	m.G0 = c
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
func Fn20471(m *base.Module) int32 {
	b := m.M
	var c, a, d, e, f, g, h i
	var k j
	_ = e
	c = m.G0
	a = Fn9013(m, 44, 9685386)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	e = Fn20469(m, a, 0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	h = 0
	*I(p.Add(b, base.MemoryEA(m, 0, 17827376, 4))) = a
	return base.B2i32(a == h)
a:
	return 0
c:
	g = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, a)
	b = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
}
func Fn20668(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	b := m.M
	var d, a, e, f, g, c, h i
	d = m.G0
	a = d - 32
	m.G0 = a
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = l2
	e = Fn9423(m, a+18, 14, 356818, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = 0
	Fn20661(m, g, l1, a+18, e, c, c)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 32
		return l0
	}
a:
	return 0
}
func Fn20671(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, j, c, k, e, d, l i
	_ = g
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(f)
	g = Fn11009(m, l0+100)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if j != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		*I(p.Add(a, v(u(c))+4)) = k + -1
		e = *I(p.Add(a, u(c)))
		if e == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if d == 0 {
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
				*I(p.Add(a, v(u(d))+4)) = l + -1
			}
		}
	}
	return
}
func Fn20719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, g, h, e, j, f, k, l, n, o, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == b {
		c = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1084, 4)))
	if e == 0 {
		c = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j != 3 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, f, d, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = base.B2i32(n == 0)
a:
	return c
b:
	return 0
}
func Fn20959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & -8
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn20961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & -8
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn20964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & -8
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn21421(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, g, d, h, j, e, k i
	_, _ = j, k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4584, 4)))
	if f != 0 {
		goto a
	}
	b = c + 3268
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g&15 != 0 {
		goto b
	}
	d = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if h == d {
		goto c
	}
b:
	j = Fn9547(m, b, 0)
	a = m.M
c:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4308, 4))) = 0
	k = Fn9550(m, e+3268)
	a = m.M
a:
	return l0
}
func Fn21423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g i
	var e j
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(f+-3) < 2 {
	} else {
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = e
		d = 0
		*I(p.Add(a, v(u(c))+588)) = d
		*B(p.Add(a, v(u(c))+76)) = b(d)
		*I(p.Add(a, v(u(c))+72)) = 1
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
		*I(p.Add(a, v(u(c))+624)) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = e
	}
	return 0
}
func Fn21462(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, b, h, j, d, k, l, n, o, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if c == 0 {
		goto b
	}
	f = Fn21463(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if b == 64 {
		e = 0
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+36))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 160, 4)))
	d = j + b*112
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	n = Fn21464(m, l0, b, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
c:
	return e
a:
	return 0
}
func Fn21830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, c, j, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-20)), 0, 4)))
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
	c = l0 + e
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
b:
	return 0
}
func Fn21982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, f, g, c, h, j, k, l, n, o i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = Fn9693(m, 128, e, 9685386)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
		return 1
	}
	c = Fn12990(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = base.I64_extend_i32_s(i(0))
	*I(p.Add(a, u(c))) = 9948728
	h = 8
	*B(p.Add(a, v(u(c))+98)) = b(h)
	*I(p.Add(a, v(u(c))+80)) = 1
	j = i(*B(p.Add(a, v(u(c))+107)))
	if j&1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+80)) = 2
b:
	k = 1
	*B(p.Add(a, v(u(c))+103)) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = c
	n = Fn16659(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
}
func Fn21987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, j, k, l, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = 1
	f = Fn13023(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	j = Fn10068(m, h, l1, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+112))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn22018(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, e, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+-160)), 0, 4))) = 9948048
	c = l0 + -120
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f != 1 {
	} else {
		d = 0
		*B(p.Add(a, u(c))) = b(d)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-124)), 0, 4))) = d
		e = l0 + -136
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	}
	return
}
func Fn22328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, g, h, k, l, n, e, c, o, q i
	var r j
	_ = k
	f = m.G0
	d = Fn9012(m, 80)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	k = Fn22292(m, d+16, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
a:
	return
b:
	n = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = e
	if c == e {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if o != 1 {
		goto d
	}
	Fn9757(m, c+16)
	a = m.M
d:
	Fn9018(m, c, 80)
	a = m.M
c:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn22395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, c, h, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = f + 1
	d = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	c = Fn22387(m, d, 37, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn65685(m, l1, c+1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(e)
	*I(p.Add(a, v(u(d))+4)) = g + e + 1
b:
	return base.B2i32(c == 0)
a:
	return 0
}
func Fn22396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, t, d, w, c, f, x, g, j, y, z, k, A, C, l i
	var n, D, o, q, r, E, F i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = s + 1
	e = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	d = Fn22387(m, e, 37, 1024)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	if d == 0 {
	} else {
		c = d + 1
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		x = base.I32_div_u_s(f, i(100))
		if 9999 < u(f) {
			g = 0
		} else {
			g = x
		}
		j = 1
		y = i(*H(p.Add(a, base.MemoryEA(m, v(u(g<<(uint(j)%32))), 11140344, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(y)
		z = *I(p.Add(a, u(l1)))
		k = 45
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(k)
		A = base.I32_rem_u_s(z, i(100))
		C = i(*H(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(j)%32))), 11140344, 2))))
		*H(p.Add(a, v(u(c))+2)) = h(C)
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(k)
		if 99 < u(l) {
			n = 0
		} else {
			n = l
		}
		D = i(*H(p.Add(a, base.MemoryEA(m, v(u(n<<1)), 11140344, 2))))
		*H(p.Add(a, v(u(c))+5)) = h(D)
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		q = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(q)
		if 99 < u(o) {
			r = q
		} else {
			r = o
		}
		E = i(*H(p.Add(a, base.MemoryEA(m, v(u(r<<1)), 11140344, 2))))
		*H(p.Add(a, v(u(c))+8)) = h(E)
		F = 10
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(F)
		*I(p.Add(a, v(u(e))+4)) = t + 11
	}
	return base.B2i32(d == 0)
}
func Fn22397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, g, Q, d, R, t, j, S, k, T, U, e, f, w, x, l i
	var c, y, z, A, V, n, C, D, o, q, E, F, W, G, J, K i
	var X, L, N, Y, r, O, Z, aa, ab, s i
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = P + 1
	g = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	d = Fn22387(m, g, 37, 1024)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		return 0
	}
	if d == 0 {
	} else {
		t = 1
		j = d + t
		S = m.G0
		k = S - 16
		m.G0 = k
		T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
		if T != t {
			e = j
		} else {
			U = 45
			*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(U)
			e = d + 2
		}
		f = *I(p.Add(a, v(u(l1))+12))
		w = Fn52020(m, k+15, f)
		a = m.M
		x = 2
		if x < w {
			l = w
		} else {
			l = x
		}
		c = e + l
		if l&1 != 0 {
			y = c + -1
			z = 10
			A = base.I32_div_u_s(f, z)
			V = f - A*z | 48
			*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(V)
			n = y
			C = A
		} else {
			n = c
			C = f
		}
		if u(n) <= u(e) {
		} else {
			D = n
			o = C
			for {
				q = D + -2
				E = 100
				F = base.I32_div_u_s(o, E)
				W = i(*H(p.Add(a, base.MemoryEA(m, v(u((o-F*E)<<1)), 11140344, 2))))
				*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(W)
				if u(e) < u(q) {
					D = q
					o = F
					continue
				}
				break
				break
			}
		}
		G = 58
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(G)
		J = *I(p.Add(a, v(u(l1))+16))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(G)
		if 99 < u(J) {
			K = 0
		} else {
			K = J
		}
		X = i(*H(p.Add(a, base.MemoryEA(m, v(u(K<<1)), 11140344, 2))))
		*H(p.Add(a, v(u(c))+1)) = h(X)
		L = *I(p.Add(a, v(u(l1))+20))
		if 99 < u(L) {
			N = 0
		} else {
			N = L
		}
		Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(N<<1)), 11140344, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(Y)
		r = c + 6
		O = r - j
		if l2 == 0 {
			ab = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ab)
			s = O
		} else {
			Z = *I(p.Add(a, v(u(l1))+24))
			aa = Fn65683(m, r, Z, l2)
			a = m.M
			s = aa + O
		}
		m.G0 = k + 16
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(s)
		*I(p.Add(a, v(u(g))+4)) = Q + s + 1
	}
	return base.B2i32(d == 0)
}
func Fn22766(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, b, d, e, f, l, c, g, n, o i
	h = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10271400
	Fn22749(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = l0 + 228
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
		goto c
	}
	e = 0
	*I(p.Add(a, u(b))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	f = 18399584
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, v(u(b))+4)) = f
	l = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = l
	c = d
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	if g != 0 {
		c = g
		goto d
	}
c:
	n = Fn22763(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
b:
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
func Fn22844(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, f, g, n, h, d, j, o, k, b, q, r, s, t, w i
	var e, x i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10271828
	c = l0 + 32
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if l == 0 {
	} else {
		*I(p.Add(a, v(u(c))+8)) = 0
		f = *I(p.Add(a, v(u(c))+4))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = *I(p.Add(a, u(c)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = g
		if f == c {
		} else {
			d = f
			for {
				j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
				Fn22824(m, d+8, o)
				a = m.M
				Fn9018(m, d, 20)
				a = m.M
				if j != c {
					d = j
					continue
				}
				break
				break
			}
		}
	}
	k = l0 + 20
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn22824(m, k, q)
		a = m.M
		r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn22824(m, k, r)
		a = m.M
		s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < s {
		} else {
			t = *I(p.Add(a, v(u(b))+16))
			w = *I(p.Add(a, v(u(b))+24))
			Fn9018(m, t, w&2147483647)
			a = m.M
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = e
		x = *I(p.Add(a, v(u(l0))+12))
		Fn9018(m, e, x-e)
		a = m.M
	}
	return l0
}
func Fn23087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, n, e, o, h, a, j, c, q, r, s, t, f, g, w, x i
	var A, k, y, z, l i
	b = Fn9478(m, l2)
	d = m.M
	if b == 0 {
		return 1
	}
	n = 0
	if l1-b < n {
		l = n
		goto b
	}
	e = l0
c:
	if b != 0 {
		goto d
	}
	k = 0
e:
	y = base.B2i32(k == 0)
	if k == 0 {
		l = y
		goto b
	}
	z = e + 1
	if u(z) <= u(l0+l1-b) {
		e = z
		goto c
	}
	l = y
b:
	return l
d:
	o = i(*B(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 1))))
	if o != 0 {
		goto f
	}
	w = l2
	x = 0
g:
	A = i(*B(p.Add(d, base.MemoryEA(m, v(u(w)), 0, 1))))
	k = x - A
	goto e
f:
	h = e + 1
	a = l2
	j = b + -1
	c = o
h:
	q = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if c&255 != q {
		f = a
		g = c
		goto a
	}
	if q == 0 {
		f = a
		g = c
		goto a
	}
	if j == 0 {
		f = a
		g = c
		goto a
	}
	r = 1
	s = a + r
	t = i(*B(p.Add(d, base.MemoryEA(m, v(u(h)), 0, 1))))
	if t != 0 {
		h = h + r
		a = s
		j = j + -1
		c = t
		goto h
	}
	f = s
	g = 0
a:
	w = f
	x = g & 255
	goto g
}
func Fn23113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, e, c, g, t, d, k, h, l, j, w, n, x, f, y, z i
	var A, o, C, D, E, F, G, q, J, K, L, r, N, O i
	_, _ = C, F
	s = m.G0
	e = s - 432
	m.G0 = e
	c = e + 4
	g = e + 32
	t = m.G0
	d = t - 16
	m.G0 = d
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = k
	h = *I(p.Add(a, u(l1)))
	l = 1
	j = h + l
	*I(p.Add(a, u(c))) = j
	w = *I(p.Add(a, v(u(l1))+4))
	n = i(*H(p.Add(a, v(u(l1))+14)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if u(x) < 3 {
		f = w
	} else {
		f = j + n + l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f
	y = i(*B(p.Add(a, u(h))))
	if 2 < u(y) {
		A = i(*H(p.Add(a, v(u(l1))+12)))
		o = A - n + -3
	} else {
		z = *I(p.Add(a, v(u(l1))+8))
		o = z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = g
	*I(p.Add(a, v(u(c))+12)) = o
	if k == 0 {
		F = Fn9472(m, g, f)
		a = m.M
		G = *I(p.Add(a, v(u(c))+12))
		q = G
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
		*I(p.Add(a, v(u(d))+4)) = f
		*I(p.Add(a, u(d))) = 1409169
		C = Fn52296(m, g, j, d)
		a = m.M
		D = *I(p.Add(a, v(u(c))+4))
		E = *I(p.Add(a, v(u(c))+12))
		q = D + E + 1
	}
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(J)
	*I(p.Add(a, v(u(c))+20)) = q
	m.G0 = d + 16
	K = *I(p.Add(a, u(l1)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if L != 0 {
		r = 2
	} else {
		r = 1
	}
	N = Fn23114(m, l0, r, c, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		return 0
	}
	m.G0 = e + 432
	return N
}
func Fn23211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, j, d, k, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = l2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6384, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, 88, 16044116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	g = *I(p.Add(a, v(u(l1))+1736))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 84, 4)))
	j = base.I32_div_u_s(f, h)
	d = Fn13858(m, l1+4, e*j+1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = d
	*I(p.Add(a, v(u(c))+80)) = d
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = l2
	return
}
func Fn23275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l i
	_, _ = c, g
	c = Fn28764(m, l2, 1527364, 18)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	Fn13384(m, e, l1, l2, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn28764(m, l2, 1020459, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 220, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, b, l1, l2, 64)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn23425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, b i
	if l0 == l1 {
		b = 1
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c != e {
		b = 0
		goto a
	}
	switch c {
	case 0:
		goto b
	case 1:
		goto c
	default:
		b = 1
	}
a:
	return b
c:
	d = 4
	h = Fn9471(m, l0+d, l1+d)
	a = m.M
	b = base.B2i32(h == 0)
	goto a
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	return base.B2i32(f == g)
}
func Fn23659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, k, l, n, c, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = base.B2i32(b == -1)
	if b == -1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = n + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(o) < u(c) {
		goto b
	}
	*I(p.Add(a, u(l2))) = c
b:
	return l
a:
	return 0
}
func Fn23929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, j, k, d i
	if l0 == 0 {
		goto a
	}
	b = l0
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if c == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 332, 4)))
	if f != 0 {
		goto b
	}
d:
	g = *I(p.Add(a, v(u(b))+12))
	h = Fn9471(m, g, l1)
	a = m.M
	if h != 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(b))+16))
	k = Fn9471(m, j, l2)
	a = m.M
	if k != 0 {
		goto b
	}
	return b
a:
	return 0
b:
	d = *I(p.Add(a, v(u(b))+4))
	if d != 0 {
		b = d
		goto c
	}
	goto a
	goto a
}
func Fn23959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, j, k, l, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if e != 0 {
		b = c
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1070, 1))))
		if f&1 != 0 {
			b = c
		} else {
			g = *I(p.Add(a, v(u(l0))+120))
			if g != 0 {
				b = c
			} else {
				h = *I(p.Add(a, v(u(l0))+156))
				if h != 0 {
					b = c
				} else {
					d = *I(p.Add(a, v(u(l0))+100))
					if d == 0 {
						b = c
					} else {
						j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1676, 4)))
						if j == 0 {
							b = c
						} else {
							k = *I(p.Add(a, u(d)))
							l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
							b = base.B2i32(l1&-3 != 1) & base.B2i32(l == 10)
						}
					}
				}
			}
		}
	}
	return b
}
func Fn24156(m *base.Module, l0 int32) {
	a := m.M
	var r, b, g, e, f, c, k, d, l, h, n, o, j, q, s, t i
	var w, x, y i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if r != 1 {
		goto b
	}
	b = l0 + 860
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	e = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+8)) = g
	f = l0 + 868
	if g == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = f
d:
	if e != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if n == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == 0 {
		goto c
	}
	j = o
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = 1
	q = *I(p.Add(a, u(j)))
	if q != 0 {
		j = q
		goto g
	}
c:
	Fn23152(m, l0+5852, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4352, 4)))
	if t == 0 {
		goto h
	}
	Fn25369(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4396, 4)))
	if x == 0 {
		goto b
	}
	Fn12241(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+64)) = 0
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0 + 876
	c = e
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if d == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = k
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = d
	l = c + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = h
	if h == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = l
k:
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, u(f))) = c
	if d != 0 {
		c = d
		goto i
	}
	goto f
a:
	return
}
func Fn24224(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f, g, h i
	_, _ = f, h
	b = l0 + 20
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if d&15 != 0 {
		goto a
	}
	c = 0
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if e == c {
		goto b
	}
a:
	f = Fn9547(m, b, 0)
	a = m.M
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = g + -1
	h = Fn9550(m, b)
	a = m.M
	return
}
func Fn24245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, F, o, g, c, h, G, d, w, x, H, e, y, j, J i
	var q, z, k, K, r, A, s, l, L, n, N, t, O, P, C, D i
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = f + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	d = (c + -1) & g
a:
	w = *I(p.Add(a, u(l0)))
	x = w + d<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = H
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != l1 {
		e = y
		goto h
	}
	if e == l0+8 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == d {
		goto c
	}
i:
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == d {
		goto c
	}
k:
	*I(p.Add(a, u(x))) = 0
c:
	A = 0
	s = *I(p.Add(a, u(l1)))
	if s == A {
		t = A
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == d {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = e
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(e))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, v(u(o))+4)) = l0
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = P + -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(f))+4)) = D
	if C == D {
		goto n
	}
	Fn9018(m, C, 16)
	a = m.M
n:
	m.G0 = f + 16
	return F
g:
	if u(g) < u(c) {
		d = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	d = G
	goto a
j:
	if u(j) < u(c) {
		q = j
		goto b
	}
	J = base.I32_rem_u_s(j, c)
	q = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto d
	}
	K = base.I32_rem_u_s(k, c)
	r = K
	goto d
m:
	if u(l) < u(c) {
		n = l
		goto f
	}
	L = base.I32_rem_u_s(l, c)
	n = L
	goto f
}
func Fn24360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var f, l, g j
	var a, d, h, n, k, o, e i
	f = 0
	a = Fn12992(m, l0, l1)
	c = m.M
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = f
	d = 1
	*I(p.Add(c, v(u(a))+136)) = d
	*B(p.Add(c, v(u(a))+132)) = b(d)
	*I(p.Add(c, v(u(a))+128)) = d
	h = 0
	*I(p.Add(c, v(u(a))+112)) = h
	*I(p.Add(c, v(u(a))+120)) = l2
	n = 8
	*B(p.Add(c, v(u(a))+98)) = b(n)
	*I(p.Add(c, u(a))) = 9918340
	*B(p.Add(c, v(u(a))+104)) = b(h)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = f
	l = j(*U(p.Add(c, base.MemoryEA(m, 88, 15078284, 4))))
	g = l * 21
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		k = -1
	} else {
		k = base.I32_wrap_i64(g)
	}
	*I(p.Add(c, v(u(a))+80)) = k
	o = 8
	*B(p.Add(c, v(u(a))+98)) = b(o)
	e = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 1))) = b(e)
	*B(p.Add(c, v(u(a))+104)) = b(e)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*I(p.Add(c, v(u(a))+80)) = 1
	*B(p.Add(c, v(u(a))+132)) = b(e)
	*I(p.Add(c, u(a))) = 9759764
	return a
}
func Fn24361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var f, n, g j
	var a, d, k, o, l, q, e i
	f = 0
	a = Fn12992(m, l0, l1)
	c = m.M
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = f
	d = 1
	*I(p.Add(c, v(u(a))+136)) = d
	*B(p.Add(c, v(u(a))+132)) = b(d)
	*I(p.Add(c, v(u(a))+128)) = d
	k = 0
	*I(p.Add(c, v(u(a))+112)) = k
	*I(p.Add(c, v(u(a))+120)) = l2
	o = 8
	*B(p.Add(c, v(u(a))+98)) = b(o)
	*I(p.Add(c, u(a))) = 9918340
	*B(p.Add(c, v(u(a))+104)) = b(k)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = f
	n = j(*U(p.Add(c, base.MemoryEA(m, 88, 15078284, 4))))
	g = n * 21
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		l = -1
	} else {
		l = base.I32_wrap_i64(g)
	}
	*I(p.Add(c, v(u(a))+80)) = l
	q = 8
	*B(p.Add(c, v(u(a))+98)) = b(q)
	e = 0
	*H(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 2))) = h(e)
	*B(p.Add(c, v(u(a))+104)) = b(e)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*I(p.Add(c, v(u(a))+80)) = 1
	*I(p.Add(c, u(a))) = 9753244
	*B(p.Add(c, v(u(a))+132)) = b(e)
	return a
}
func Fn24388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	c = (l0 + 7) & 248
	if u(e-b) < u(c) {
		f = Fn52150(m, l1, c)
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
		*I(p.Add(a, v(u(l1))+4)) = b + c
		return b
	}
}
func Fn24683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q i
	c = Fn13023(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	Fn11995(m, l0, e, f, g, 4, 3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+32))
	k = *I(p.Add(a, v(u(l0))+24))
	l = *I(p.Add(a, v(u(l0))+28))
	n = Fn65623(m, j, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 1
	*B(p.Add(a, v(u(l0))+120)) = b(q)
	*I(p.Add(a, v(u(l0))+52)) = n
b:
	return c
a:
	return 0
}
func Fn24842(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = e, g
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 12, 9687840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = d
	e = Fn8158(m, l0+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn8075(m, l0+104)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return l0
	}
a:
	return 0
}
func Fn24847(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = e, g
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687684, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 12, 9687684, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = d
	e = Fn8158(m, l0+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn8075(m, l0+108)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return l0
	}
a:
	return 0
}
func Fn25044(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, j, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+20))
	b = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, v(u(l0))+56))
	c = g << 3
	if u(f-b) < u(c) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = b + c
	d = b
c:
	*I(p.Add(a, v(u(l0))+64)) = d
	*I(p.Add(a, v(u(l0))+60)) = d
a:
	return
b:
	h = Fn52150(m, l0+12, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = h
		goto c
	}
	return
}
func Fn25346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, d, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = Fn9798(m, 128)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	f = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(l1))+4))
	if b != 0 {
		goto b
	}
	d = 16043876
c:
	h = Fn11994(m, c, f, g, d, 4, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn13063(m, h, l0, 16043876, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
b:
	d = b
	goto c
}
func Fn25413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, e, f, k, l, c, b, n, o, g, h i
	d = Fn25103(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if d != 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
		if u(f) < u(e) {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			c = l
			b = e
			for {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				*I(p.Add(a, u(b))) = n | o
				g = 4
				h = b + g
				if u(h) <= u(f) {
					c = c + g
					b = h
					continue
				}
				break
				break
			}
		}
	}
	return d
}
func Fn25437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, j, e, q, f, g, r, s, k, l, t, w, n, x i
	var y, z, o, A, B, C, h, D, E, F, G, H i
	_ = G
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, v(u(l0))+28))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(e) <= u(j) {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = j
	g = q
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r&s == 0 {
		goto d
	}
	o = 1
e:
	if o == 0 {
		h = c
		goto f
	}
	A = Fn25104(m, l0+48, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto g
	}
	C = *I(p.Add(a, v(u(l0))+28))
	h = C
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 364, 4)))
	G = Fn24002(m, l1, D, l2, h, 0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
g:
	return
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, v(u(b))+8))
	n = -1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = *I(p.Add(a, v(u(d))+8))
	o = base.B2i32(t&(w^n)&y&(z^n) != 0)
	goto e
d:
	k = 4
	l = f + k
	if u(l) < u(e) {
		f = l
		g = g + k
		goto c
	}
	goto a
b:
	return
}
func Fn25557(m *base.Module, l0 int32) {
	a := m.M
	var g, c, e, b, h, j, f, k, d i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, v(u(l0))+68))
	if g == c {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4)))
	if e == 0 {
		d = c
		goto c
	}
	b = e
d:
	Fn27414(m, b, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn27415(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f != 0 {
		b = f
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+68))
	d = k
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 528, 4))) = 0
	*I(p.Add(a, v(u(l0))+72)) = d
b:
	return
a:
	return
}
func Fn25630(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222832
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	b = 1
	c = i(u(f) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = c
	g = *I(p.Add(a, v(u(l0))+144))
	d = i(u(g) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+140)) = d
	*I(p.Add(a, v(u(l0))+136)) = d
	h = *I(p.Add(a, v(u(l0))+112))
	e = i(u(h) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+108)) = e
	*I(p.Add(a, v(u(l0))+104)) = e
	return l0
}
func Fn25911(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn25935(m, l0, f)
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
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+c<<2)), 0, 4))) = n
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn25994(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn24417(m, l0, f)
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
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+c<<2)), 0, 4))) = n
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn26007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, d, e, f, h, k, l, c, n i
	var o j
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
	h = Fn26023(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+8))
	c = l
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	n = *I(p.Add(a, v(u(l0))+4))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+c<<3)), 0, 8))) = o
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn26061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+12)) = 0
	*I(p.Add(a, v(u(l0))+8)) = l1
	*J(p.Add(a, u(l0))) = 0
	Fn26065(m, l0, 10)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		d = i(m.ExcTag)
		e = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
		{
			m.ExcTag = u(d)
			m.ExcVals[0] = v(e)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn26074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+12)) = 0
	*I(p.Add(a, v(u(l0))+8)) = l1
	*J(p.Add(a, u(l0))) = 0
	Fn26075(m, l0, 10)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		d = i(m.ExcTag)
		e = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
		{
			m.ExcTag = u(d)
			m.ExcVals[0] = v(e)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn26080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g i
	_ = f
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l2
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	c = Fn26076(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = Fn26081(m, l0+40, a+12, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn26081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, s, j, t, k, w, d, c, l, x, e, y, o, q, f, z i
	var n, A, r, g, B, h, C, D i
	b = Fn26085(m, l0+16, 1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = j
	*I(p.Add(a, u(b))) = 0
	*I(p.Add(a, v(u(b))+4)) = j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = t
	k = Fn26086(m, l0, j, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(b))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = base.I32_popcnt(c)
	if 1 < u(l) {
		goto f
	}
	e = (c + -1) & d
c:
	if k != 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, u(b))) = y
	*I(p.Add(a, v(u(l0))+12)) = b
	o = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+e<<2)), 0, 4))) = l0 + 12
	q = *I(p.Add(a, u(b)))
	if q == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(l) {
		goto h
	}
	n = f & (c + -1)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(o+n<<2)), 0, 4))) = b
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = D + 1
	return b
b:
	return 0
f:
	if u(d) < u(c) {
		e = d
		goto c
	}
	x = base.I32_rem_u_s(d, c)
	e = x
	goto c
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(b))) = A
	*I(p.Add(a, u(k))) = b
	r = *I(p.Add(a, u(b)))
	if r == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if 1 < u(l) {
		goto i
	}
	h = g & (c + -1)
e:
	if h == e {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+h<<2)), 0, 4))) = b
	goto a
h:
	if u(f) < u(c) {
		n = f
		goto d
	}
	z = base.I32_rem_u_s(f, c)
	n = z
	goto d
i:
	if u(g) < u(c) {
		h = g
		goto e
	}
	B = base.I32_rem_u_s(g, c)
	h = B
	goto e
}
func Fn26121(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = 2
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c<<(uint(d)%32))), 17905330, 1))))
	if e&d != 0 {
		b = 1
	} else {
		if c == 9 {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1026, 1))))
			b = h ^ 1
		} else {
			if c != 1 {
				b = 0
			} else {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
				g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 1))))
				b = base.B2i32(g&1 == 0)
			}
		}
	}
	return b & 1
}
func Fn26189(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, h, j, k, l, n, e, o, q, c i
	_ = o
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	g = Fn22121(m, l0, l0+132, f+1724)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = d
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+204))
	k = Fn22121(m, l0, l0+148, j+1724)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	n = 1
	*B(p.Add(a, v(u(l0))+164)) = b(n)
	e = 0
	o = Fn22118(m, l0, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = e
b:
	return c
a:
	return 0
}
func Fn26207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, b, k, l, n, c, o, d, e, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	j = *I(p.Add(a, v(u(l0))+204))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	k = *I(p.Add(a, v(u(l0))+72))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 256, 4)))
	c = m.T0[n].(func(*base.Module, i, i) i)(m, b, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 2))))
	e = c & d
	f = 1
	if u(e) < u(h) {
		g = e
	} else {
		g = c & (i(u(d+f)>>(uint(f)%32)) + -1)
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	return 0
}
func Fn26321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, e, k, l, f, n, o, q, g, r i
	_, _ = l, r
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c = h
b:
	d = 17906692
	j = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if j&15 != 0 {
		goto c
	}
	e = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if k == e {
		goto d
	}
c:
	l = Fn9547(m, d, 0)
	a = m.M
d:
	f = Fn26317(m, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		g = b
		goto e
	}
	o = Fn26318(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = o
e:
	r = Fn9550(m, 17906692)
	a = m.M
	return g
a:
	return 0
}
func Fn26396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 968, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch d&127 + -1 {
	case 0, 5, 6:
		goto a
	case 1, 2, 3:
		goto b
	case 4:
		goto c
	case 7:
		goto d
	default:
		a = 1
	}
e:
	return a
d:
	a = base.B2i32(l1 != 4) & base.B2i32(u(l1+-3) < 4294967294)
	goto e
a:
	return base.B2i32(l1&-3 != 0)
c:
	return base.B2i32(l1 != 0)
b:
	return base.B2i32(l1 != 2)
}
func Fn26593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 4575657221408423936
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+12)) = 0
	*I(p.Add(a, v(u(l0))+8)) = l1
	*J(p.Add(a, u(l0))) = 0
	Fn26603(m, l0, 10)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		d = i(m.ExcTag)
		e = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
		{
			m.ExcTag = u(d)
			m.ExcVals[0] = v(e)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn26659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j, k, l, n i
	_, _, _ = e, j, l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1068, 1))))
	if c != 0 {
		goto b
	}
	e = Fn28764(m, l1, 1534423, 8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+1052))
	h = *I(p.Add(a, v(u(b))+1056))
	j = Fn28764(m, l1, g, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn28764(m, l1, 1378094, 9)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return c ^ 1
a:
	return 0
}
func Fn26713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c j
	var e, f, b, g, h, d i
	_ = g
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	e = Fn25318(m, l0, (l3-l2)>>2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if e != 0 {
		goto b
	}
	b = l2
c:
	g = Fn25317(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = b + 4
	if d != l3 {
		b = d
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn26715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c j
	var e, f, b, g, h, d i
	_ = g
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	e = Fn25756(m, l0, (l3-l2)>>2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if e != 0 {
		goto b
	}
	b = l2
c:
	g = Fn25644(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = b + 4
	if d != l3 {
		b = d
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn27035(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, g, h, j, k, l i
	d = l0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if f == 17 {
		goto c
	}
	if f != 7 {
		d = e
		goto b
	}
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if g&1 == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(c))+24))
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if j != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(c))+40)))
	if k != 0 {
		goto a
	}
	l = 6
	*B(p.Add(a, v(u(c))+40)) = b(l)
a:
	return
}
func Fn27103(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn21308(m, l0, f)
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
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+c<<2)), 0, 4))) = n
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn27267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, e, j, k, f, g, c, l, n, o, q i
	_, _, _ = k, n, q
	d = l0 + 3156
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h&15 != 0 {
		goto a
	}
	e = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if j == e {
		goto b
	}
a:
	k = Fn9547(m, d, 0)
	a = m.M
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	g = l2 + -1
	if u(f) < u(g) {
		goto c
	}
	c = g
d:
	if c != 0 {
		l = *I(p.Add(a, v(u(l0))+1032))
		n = Fn9466(m, l1, l, c)
		a = m.M
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))) = b(o)
	q = Fn9550(m, d)
	a = m.M
	return c
c:
	c = f
	goto d
}
func Fn27423(m *base.Module, l0 int32) {
	a := m.M
	var d, j, e, b, f, c, k, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if d == 0 {
		goto b
	}
	Fn26740(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if e == 0 {
		goto c
	}
	b = e
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if f == 0 {
		goto e
	}
	c = f
f:
	Fn27423(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	if g != 0 {
		c = g
		goto f
	}
e:
	h = *I(p.Add(a, u(b)))
	if h != 0 {
		b = h
		goto d
	}
c:
	return
a:
	return
}
func Fn27614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, c i
	var l j
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn15887(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if l != 0 {
		c = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	Fn52178(m, 3896, 0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn27946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, c, n, e, f, o, q, r, g i
	var h, s, t, d, w j
	_ = n
	k = m.G0
	b = k - 64
	m.G0 = b
	l = m.G0
	c = l - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	h = 1000000000
	n = Fn9115(m, 0, h, c+8)
	a = m.M
	s = *J(p.Add(a, v(u(c))+8))
	t = base.I64_div_u_s(s, h)
	m.G0 = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = t
	e = b + 8
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	if v(d+-67908586878892801) < 18310926899920143615 {
		goto a
	}
	f = 0
	Fn9574(m, d, f, b+40, b+44, f, b+48)
	a = m.M
	w = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))))
	o = Fn9578(m, d+w, e)
	a = m.M
	if -1 < o {
		goto b
	}
a:
	q = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = 61
b:
	r = *I(p.Add(a, v(u(b))+40))
	m.G0 = b + 64
	if r != 0 {
		goto c
	}
	g = 17708416
d:
	return g
c:
	g = 17708384
	goto d
}
func Fn28193(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, d, g, f, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1828, 4)))
	if b == 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(c) <= u(e) {
		goto a
	}
	d = e
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g != 0 {
		goto c
	}
	f = d + 4
	if !(u(c) <= u(f)) {
		d = f
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, v(u(b))+8))
	return base.B2i32(h&(j^-1) != 0)
c:
	return 1
}
func Fn28197(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, d, g, f, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	if b == 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(c) <= u(e) {
		goto a
	}
	d = e
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g != 0 {
		goto c
	}
	f = d + 4
	if !(u(c) <= u(f)) {
		d = f
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, v(u(b))+8))
	return base.B2i32(h&(j^-1) != 0)
c:
	return 1
}
func Fn28236(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, b, e, f, r, c, g, h, l, s, n i
	var d, t, w, x j
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if q == o {
	} else {
		b = l0
		e = 0
		for {
			f = 24
			*I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4))) = 0
			r = m.G0
			c = r - 32
			n = 16
			g = c + n
			d = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = d
			h = c + f
			*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = d
			t = *J(p.Add(a, v(u(c))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = t
			w = *J(p.Add(a, u(g)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = w
			x = *J(p.Add(a, u(h)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = x
			*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = 0
			l = e + 1
			s = *I(p.Add(a, k[34]))
			if u(l) < u(s) {
				b = b + 56
				e = l
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn28256(m *base.Module, l0 int32) {
	a := m.M
	var d, h, j, l, e, c, f, n, o, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9144, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	m.T0[j].(func(*base.Module, i))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, v(u(l0))+v(k[35]))) = b(e)
	c = e
b:
	f = l0 + c
	Fn17271(m, f+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+580)), 0, 1))) = b(o)
	g = c + 568
	if g != 9088 {
		c = g
		goto b
	}
	return
a:
	return
}
func Fn28364(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f i
	_ = d
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18365640, 4))) = 10832012
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18365684, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, k[36])) = c
		*B(p.Add(a, k[37])) = b(c)
		f = *I(p.Add(a, k[38]))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, k[38])) = 0
	}
	return
}
func Fn28428(m *base.Module) {
	a := m.M
	var r, b, c, g, h, j, s, d, l, t, e, n, w, o, f, q i
	var x i
	r = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18365844, 4)))
	if b == r {
	} else {
		c = b + 20
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if g == 0 {
		} else {
			h = 0
			*I(p.Add(a, u(c))) = h
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
			j = 18399584
			*I(p.Add(a, v(u(c))+8)) = j
			*I(p.Add(a, v(u(c))+4)) = j
			s = *I(p.Add(a, v(u(c))+16))
			*I(p.Add(a, v(u(c))+12)) = s
			d = g
			for {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				Fn9058(m, d)
				a = m.M
				if l != 0 {
					d = l
					continue
				}
				break
				break
			}
		}
		t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		if t == 0 {
		} else {
			*I(p.Add(a, v(u(b))+8)) = 0
			e = *I(p.Add(a, v(u(b))+4))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			w = *I(p.Add(a, u(b)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = o
			*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = n
			if e == b {
			} else {
				f = e
				for {
					q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
					Fn9058(m, f)
					a = m.M
					if q != b {
						f = q
						continue
					}
					break
					break
				}
			}
		}
		Fn9018(m, b, 60)
		a = m.M
	}
	x = 0
	*I(p.Add(a, k[39])) = x
	return
}
func Fn28557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	c = 1
	if l1 == 0 {
		b = c
	} else {
		if l2 == 0 {
			b = c
		} else {
			d = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
			*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
			if l0 == d {
				b = c
			} else {
				e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2054, 1))))
				if e == 0 {
					b = c
				} else {
					f = Fn9478(m, l0+4)
					a = m.M
					*I(p.Add(a, u(l1))) = f
					g = Fn9478(m, l0+1029)
					a = m.M
					*I(p.Add(a, u(l2))) = g
					b = 0
				}
			}
		}
	}
	return b
}
func Fn28627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, j, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn28611(m, l0, 0, a+15)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == -1 {
		d = -1
		goto b
	}
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	h = Fn28628(m, l0, c, g, l1, l2, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = h
b:
	m.G0 = a + 16
	return d
a:
	return 0
}
func Fn28727(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, a, d, g, h, j, e, k, l i
	_ = j
	f = m.G0
	a = f - 80
	m.G0 = a
	if l0 != 0 {
		goto b
	}
	d = 1546100
c:
	g = Fn9263(m, d)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn9466(m, a, g, 79)
	c = m.M
	e = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 79, 1))) = b(e)
	k = Fn52209(m, e, a, 8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = a + 80
	return k
b:
	d = l0
	goto c
a:
	return 0
}
func Fn28733(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, d, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != c {
		goto a
	}
	d = 0
b:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 78, 1))))
	if h != 1 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+48)) = j
c:
	return d
a:
	e = Fn28734(m, l0, b, c-b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+12)) = g
		d = e
		goto b
	}
	return 0
}
func Fn28752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, d, h, j, k i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e != 1 {
		c = l1
	} else {
		f = *I(p.Add(a, v(u(l0))+12))
		if u(l1&-8+8) <= u(f) {
			c = l1
		} else {
			g = *I(p.Add(a, v(u(l0))+4))
			c = i(u(g)>>2) + l1
		}
	}
	d = Fn28751(m, l0, c, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if d != 0 {
	} else {
		j = *I(p.Add(a, u(l0)))
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(j+l1)), 0, 1))) = b(k)
	}
	return d
}
func Fn28871(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, g, k, l, h, n, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == f {
		return 1
	}
	b = 0
	c = e
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	h = m.T0[l].(func(*base.Module, i) i)(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if u(h) < u(b) {
		goto c
	}
	d = h
d:
	j = c + 4
	if j != f {
		b = d
		c = j
		goto a
	}
	return d + 1
b:
	return 0
c:
	d = b
	goto d
}
func Fn28890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if c != 1 {
		goto a
	}
	if b != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	m.T0[e].(func(*base.Module, i))(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return 1
a:
	if c == 0 {
		goto c
	}
	g = Fn28785(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
b:
	return 0
c:
	j = Fn28802(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return j
}
func Fn28898(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, j, b, k, c, d, l, e, f, n i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if g != 1 {
		n = *I(p.Add(a, v(u(l0))+12))
		return n
	}
	h = Fn28892(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	if h != 5 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
		if e < 0 {
			f = l
		} else {
			f = e
		}
		return f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if c < 0 {
		d = k
	} else {
		d = c
	}
	return d
}
func Fn28967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j i
	d = l1
	e = m.G0
	c = Fn52206(m, 12, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(d)
	*I(p.Add(a, u(c))) = 9755492
	*I(p.Add(a, v(u(c))+4)) = 0
c:
	h = Fn28964(m, l0, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
b:
	m.ExcPending = 0
	m.G0 = e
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
func Fn29455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(88))
	c = b + 88
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -88
a:
	e = Fn29463(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn29465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29469(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 88
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn29498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29502(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn29517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(160))
	c = b + 160
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -160
a:
	e = Fn29637(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn29536(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h i
	var k j
	b = m.G0
	a = Fn9036(m, 44)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn29564(m, a, l0, l1)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn9040(m, d, 10840800, 16197)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn29614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f j
	var g, d, k, b i
	c = 4294967296
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	g = 109
	*H(p.Add(a, u(l0))) = h(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = c
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+20)) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = f
	d = 1
	k = *I(p.Add(a, v(u(l1))+4))
	if k == d {
		b = d
	} else {
		b = -1
	}
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+12)) = b
	return
}
func Fn29639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29643(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 160
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn29669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	var g, h j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	c = 16
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = h
	return l0
b:
	return 0
}
func Fn29691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn29673(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn29673(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn29673(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn29673(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn29705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29709(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 3
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn29726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn29713(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn29713(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn29713(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn29713(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn29744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29751(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 4
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn29839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b i
	var e, f, g, h d
	c = m.G0
	b = c - 16
	m.G0 = b
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, u(b))) = f
	Fn29843(m, b+8, b, 1)
	a = m.M
	g = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = g
	h = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = h
	m.G0 = b + 16
	return
}
func Fn29855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(88))
	c = b + 88
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -88
a:
	e = Fn29866(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn29868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29872(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 88
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn29877(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b i
	var e, f, g, h d
	c = m.G0
	b = c - 16
	m.G0 = b
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, u(b))) = f
	Fn29843(m, b+8, b, 1)
	a = m.M
	g = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = g
	h = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = h
	m.G0 = b + 16
	return
}
func Fn29915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29919(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 4
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn29955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29943(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 3
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn29981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29985(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn30000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(160))
	c = b + 160
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -160
a:
	e = Fn30101(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn30103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30107(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 160
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn30130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn30116(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn30116(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn30116(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn30116(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn30143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30147(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 3
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn30164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn30151(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn30151(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn30151(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn30151(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn30182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30189(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 4
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn30240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(144))
	c = b + 144
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -144
a:
	e = Fn30272(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn30274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30278(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 144
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn30320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(144))
	if s < 145 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*144
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 144
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*144
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 144
	C = Fn30305(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn30305(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(144))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(144))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*144
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 144
	L = Fn30305(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn30305(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(144))
a:
	m.G0 = c + 144
	g = g + -1
	a = a + -144
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn30351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(144))
	if s < 145 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*144
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 144
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*144
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 144
	C = Fn30338(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn30338(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(144))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(144))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*144
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 144
	L = Fn30338(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn30338(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(144))
a:
	m.G0 = c + 144
	g = g + -1
	a = a + -144
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn30376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var d, a, b, e, f, g, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	b = Fn30380(m, l0, l1, l2, a+15)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != l1 {
		goto b
	}
	c = 0
c:
	m.G0 = a + 16
	return c
b:
	f = Fn30381(m, l2, b)
	g = m.ExcPending
	if g == 0 {
		c = f ^ 1
		goto c
	}
a:
	return 0
}
func Fn30723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn30726(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn30766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn30751(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn30751(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn30751(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn30751(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn30820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30824(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 104
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn30838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	E = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn30849(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn30856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30860(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn30968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30975(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn31028(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn31056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	E = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn31059(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn31089(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(170))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*170)*24
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn31115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	E = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn31118(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn31158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, r, b, s, t, w, c, x, y, z, e, g, h, j i
	var k, l, A, n, B, C, E, F, f d
	if l0 != 0 {
		j = l0
		goto e
	}
	switch l4 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = r
a:
	switch l4 + 1 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = w
b:
	switch l5 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = z
c:
	k = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	n = *D(p.Add(a, v(u(e))+8))
	if base.F64_ne(A, n) != 0 {
		goto l
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if base.F64_eq(B, l) != 0 {
		f = k
		goto d
	}
l:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_ne(C, n) != 0 {
		goto m
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, l) != 0 {
		f = k
		goto d
	}
m:
	F = Fn30740(m, b, c, e)
	a = m.M
	f = F
d:
	if base.F64_gt(f, d(0)) != 0 {
		goto n
	}
	g = -1
o:
	if base.F64_eq(f, d(0)) != 0 {
		goto p
	}
	h = g
q:
	j = h
e:
	return j
g:
	q = Fn30903(m, l1)
	a = m.M
	b = q
	goto a
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = o
	goto a
i:
	t = Fn30903(m, l1)
	a = m.M
	c = t
	goto b
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = s
	goto b
k:
	y = Fn31163(m, l2)
	a = m.M
	e = y
	goto c
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	e = x
	goto c
n:
	g = 1
	goto o
p:
	h = 0
	goto q
}
func Fn31162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, r, b, s, t, w, c, x, y, z, e, g, h, j i
	var k, l, A, n, B, C, E, F, f d
	if l0 != 0 {
		j = l0
		goto e
	}
	switch l4 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = r
a:
	switch l4 + 1 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = w
b:
	switch l5 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = z
c:
	k = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	n = *D(p.Add(a, v(u(e))+8))
	if base.F64_ne(A, n) != 0 {
		goto l
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if base.F64_eq(B, l) != 0 {
		f = k
		goto d
	}
l:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_ne(C, n) != 0 {
		goto m
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, l) != 0 {
		f = k
		goto d
	}
m:
	F = Fn30740(m, b, c, e)
	a = m.M
	f = F
d:
	if base.F64_gt(f, d(0)) != 0 {
		goto n
	}
	g = -1
o:
	if base.F64_eq(f, d(0)) != 0 {
		goto p
	}
	h = g
q:
	j = h
e:
	return j
g:
	q = Fn30903(m, l1)
	a = m.M
	b = q
	goto a
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = o
	goto a
i:
	t = Fn30903(m, l1)
	a = m.M
	c = t
	goto b
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = s
	goto b
k:
	y = Fn30903(m, l2)
	a = m.M
	e = y
	goto c
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	e = x
	goto c
n:
	g = 1
	goto o
p:
	h = 0
	goto q
}
func Fn31176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31183(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, r, b, s, t, w, c, x, y, z, e, g, h, j i
	var k, l, A, n, B, C, E, F, f d
	if l0 != 0 {
		j = l0
		goto e
	}
	switch l4 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = r
a:
	switch l4 + 1 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = w
b:
	switch l5 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = z
c:
	k = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	n = *D(p.Add(a, v(u(e))+8))
	if base.F64_ne(A, n) != 0 {
		goto l
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if base.F64_eq(B, l) != 0 {
		f = k
		goto d
	}
l:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_ne(C, n) != 0 {
		goto m
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, l) != 0 {
		f = k
		goto d
	}
m:
	F = Fn30740(m, b, c, e)
	a = m.M
	f = F
d:
	if base.F64_gt(f, d(0)) != 0 {
		goto n
	}
	g = -1
o:
	if base.F64_eq(f, d(0)) != 0 {
		goto p
	}
	h = g
q:
	j = h
e:
	return j
g:
	q = Fn31163(m, l1)
	a = m.M
	b = q
	goto a
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = o
	goto a
i:
	t = Fn31163(m, l1)
	a = m.M
	c = t
	goto b
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = s
	goto b
k:
	y = Fn31163(m, l2)
	a = m.M
	e = y
	goto c
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	e = x
	goto c
n:
	g = 1
	goto o
p:
	h = 0
	goto q
}
func Fn31331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29781(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31370(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 5
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31401(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 40
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	d = l0 + 4
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
		*J(p.Add(a, v(u(l1))+4)) = 0
		*I(p.Add(a, u(l1))) = l1 + 4
		return l0
	}
	*I(p.Add(a, u(l0))) = d
	return l0
}
func Fn31471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31475(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 20
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31524(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 80
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31541(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, aa, z, b, A, B, C, D, l, f, E, F i
	var G, H, K, n, L, ab, N, O, g, o, d, q, r, s, P, Q i
	var R, S, t, h, T, U, V, W, X, w, Y, ac, Z i
	var ad, ae, af, ag, ah, ai j
	x = l1 - l0
	e = base.I32_div_s(x, i(80))
	if x < 81 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*80
c:
	if k < 0 {
		goto b
	}
	aa = m.G0
	z = 80
	b = aa - z
	m.G0 = b
	A = base.I32_div_s(c-l0, z)
	if e < 2 {
		goto a
	}
	B = i(u(e+-2) >> 1)
	if B < A {
		goto a
	}
	C = 1
	D = A << (uint(C) % 32)
	l = D | C
	f = l0 + l*80
	E = D + 2
	if e <= E {
		n = f
		L = l
		goto d
	}
	F = f + 80
	G = Fn31529(m, l2, f, F)
	a = m.M
	if G != 0 {
		goto e
	}
	H = f
f:
	if G != 0 {
		goto g
	}
	K = l
h:
	n = H
	L = K
d:
	ab = Fn31529(m, l2, n, c)
	a = m.M
	if ab != 0 {
		goto a
	}
	N = 16
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ae
	O = b + 24
	base.MemoryCopy(m, O, c+24, i(52))
	o = c
	q = n
	s = L
	g = o
	d = q
	r = s
i:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = af
	P = 16
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = ag
	Q = d + 24
	base.MemoryCopy(m, g+24, Q, i(52))
	if B < r {
		goto j
	}
	R = 1
	S = r << (uint(R) % 32)
	t = S | R
	h = l0 + t*80
	T = S + 2
	if e <= T {
		w = h
		Y = t
		goto k
	}
	U = h + 80
	V = Fn31529(m, l2, h, U)
	a = m.M
	if V != 0 {
		goto l
	}
	W = h
m:
	if V != 0 {
		goto n
	}
	X = t
o:
	w = W
	Y = X
k:
	ac = Fn31529(m, l2, w, b)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = Y
		g = o
		d = q
		r = s
		goto i
	}
j:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = ah
	Z = 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8))) = ai
	base.MemoryCopy(m, Q, O, i(52))
a:
	m.G0 = b + 80
	k = k + -1
	c = c + -80
	goto c
b:
	return
e:
	H = F
	goto f
g:
	K = E
	goto h
l:
	W = U
	goto m
n:
	X = T
	goto o
}
func Fn31633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30467(m, l3, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 24
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31672(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 4
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31687(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31763(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(170))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*170)*24
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn31862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31866(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn31815(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 12
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30480(m, l3, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 24
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn31951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	E = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn31954(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn32164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn32168(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn32176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn32180(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 3
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn32204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn29808(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 24
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn32247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn32251(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 4
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn32266(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_ = g
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn32198(m, b+8, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		m.G0 = b + 16
		return base.B2i32(d == k)
	}
a:
	return 0
}
func Fn32274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn32282(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 40
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn32290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, e, g i
	var h, k, l, n j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if f != 0 {
		Fn29492(m, l0, l1)
		a = m.M
		Fn29493(m, l0, l1)
		a = m.M
		return
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = h
	c = 24
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = k
	d = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = l
	e = 8
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = n
	g = 1
	*B(p.Add(a, v(u(l0))+32)) = b(g)
	return
}
func Fn32312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn32316(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn32354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn32357(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn32382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn32385(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn32419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	E = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn32422(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn32441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, r, b, s, t, w, c, x, y, z, e, g, h, j i
	var k, l, A, n, B, C, E, F, f d
	if l0 != 0 {
		j = l0
		goto e
	}
	switch l4 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = r
a:
	switch l4 + 1 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = w
b:
	switch l5 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = z
c:
	k = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	n = *D(p.Add(a, v(u(e))+8))
	if base.F64_ne(A, n) != 0 {
		goto l
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if base.F64_eq(B, l) != 0 {
		f = k
		goto d
	}
l:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_ne(C, n) != 0 {
		goto m
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, l) != 0 {
		f = k
		goto d
	}
m:
	F = Fn30740(m, b, c, e)
	a = m.M
	f = F
d:
	if base.F64_gt(f, d(0)) != 0 {
		goto n
	}
	g = -1
o:
	if base.F64_eq(f, d(0)) != 0 {
		goto p
	}
	h = g
q:
	j = h
e:
	return j
g:
	q = Fn31163(m, l1)
	a = m.M
	b = q
	goto a
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = o
	goto a
i:
	t = Fn31163(m, l1)
	a = m.M
	c = t
	goto b
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = s
	goto b
k:
	y = Fn30903(m, l2)
	a = m.M
	e = y
	goto c
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	e = x
	goto c
n:
	g = 1
	goto o
p:
	h = 0
	goto q
}
func Fn32609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	E = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn32612(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn32762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn32765(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn32803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn32788(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn32788(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn32788(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn32788(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn32859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn32863(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 104
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn32869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b i
	var e, f, g, h d
	c = m.G0
	b = c - 16
	m.G0 = b
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, u(b))) = f
	Fn29843(m, b+8, b, 1)
	a = m.M
	g = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = g
	h = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = h
	m.G0 = b + 16
	return
}
func Fn32893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+16))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn32904(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn32907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn32911(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33009(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn33061(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn33089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+16))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn33092(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn33119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g i
	Fn33707(m, l0+4, l1, l2, l3, l4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = d
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != e {
		goto c
	}
	return
a:
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = f + 1
	Fn33707(m, b, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = b + 24
	goto b
}
func Fn33121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(170))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*170)*24
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn33146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+16))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn33149(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn33205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33212(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33355(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 5
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33384(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 40
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33416(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 20
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33464(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 80
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, d, e, a, b, f i
	c = l1 - l0
	d = base.I32_div_s(c, i(80))
	if c < 81 {
		goto a
	}
	e = i(u(d+-2) >> 1)
	a = e
	b = l0 + e*80
b:
	if a < 0 {
		goto a
	}
	Fn33482(m, l0, l2, d, b)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	a = a + -1
	b = b + -80
	goto b
a:
	return
c:
	return
}
func Fn33568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30520(m, l3, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 24
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33607(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 4
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33622(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33689(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, g, h, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = base.I32_div_u_s(c, i(170))
	e = b + d<<2
	g = *I(p.Add(a, v(u(l1))+8))
	if g != b {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = h + (c-d*170)*24
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn33831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn33835(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30533(m, l3, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 24
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn33901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+16))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn33904(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn34117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn34121(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn34133(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 3
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30387(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 24
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn34210(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 4
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34226(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_ = g
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn34157(m, b+8, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		m.G0 = b + 16
		return base.B2i32(d == k)
	}
a:
	return 0
}
func Fn34234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn34242(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 40
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn34270(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 5
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn34304(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn34345(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn34370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn34373(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn34407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+16))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn34410(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn34593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+16))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn34596(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn34774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g i
	c = 0
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10842616
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	*J(p.Add(a, v(u(l0))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	b = 4
	Fn34779(m, l0+b, l1+b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		m.ExcPending = 0
		m.G0 = d
		Fn8954(m)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return l0
	}
}
func Fn34789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g i
	c = 0
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10842696
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	*J(p.Add(a, v(u(l0))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	b = 4
	Fn34779(m, l0+b, l1+b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		m.ExcPending = 0
		m.G0 = d
		Fn8954(m)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return l0
	}
}
func Fn34810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn32335(m, l3, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 20
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn34323(m, l3, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 20
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30448(m, l3, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 44
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn34841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn30501(m, l3, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 44
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn35100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn35104(m, l3, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn35182(m *base.Module, l0 int32, l1 int32) {
	var b, a, c, d, e, f, g, h i
	b = m.G0
	a = b - 32
	m.G0 = a
	Fn35184(m, l0, a)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn35185(m, l0)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	Fn35186(m, l0, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	Fn35187(m, a, l1)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn35188(m, a, l1)
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn35332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35335(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn35373(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn35384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
	} else {
		j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = j
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	}
	g = Fn35386(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g ^ 1
}
func Fn35394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35397(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35497(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
	} else {
		j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = j
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	}
	g = Fn35505(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g ^ 1
}
func Fn35511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35514(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35534(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, r, b, s, t, w, c, x, y, z, e, g, h, j i
	var k, l, A, n, B, C, E, F, f d
	if l0 != 0 {
		j = l0
		goto e
	}
	switch l4 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = r
a:
	switch l4 + 1 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = w
b:
	switch l5 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = z
c:
	k = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	n = *D(p.Add(a, v(u(e))+8))
	if base.F64_ne(A, n) != 0 {
		goto l
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if base.F64_eq(B, l) != 0 {
		f = k
		goto d
	}
l:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_ne(C, n) != 0 {
		goto m
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, l) != 0 {
		f = k
		goto d
	}
m:
	F = Fn30740(m, b, c, e)
	a = m.M
	f = F
d:
	if base.F64_gt(f, d(0)) != 0 {
		goto n
	}
	g = -1
o:
	if base.F64_eq(f, d(0)) != 0 {
		goto p
	}
	h = g
q:
	j = h
e:
	return j
g:
	q = Fn35424(m, l1)
	a = m.M
	b = q
	goto a
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = o
	goto a
i:
	t = Fn35424(m, l1)
	a = m.M
	c = t
	goto b
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = s
	goto b
k:
	y = Fn35424(m, l2)
	a = m.M
	e = y
	goto c
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	e = x
	goto c
n:
	g = 1
	goto o
p:
	h = 0
	goto q
}
func Fn35586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn35593(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn35611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
	} else {
		j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = j
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	}
	g = Fn35386(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g ^ 1
}
func Fn35615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35618(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35636(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35684(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
	} else {
		j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = j
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	}
	g = Fn35505(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g ^ 1
}
func Fn35696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35699(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn35715(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn35732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn35735(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn35765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn35772(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn35783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
	} else {
		j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = j
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	}
	g = Fn35785(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g ^ 1
}
func Fn35789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn35792(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn35869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn35872(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn35878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
	} else {
		j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = j
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	}
	g = Fn35880(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g ^ 1
}
func Fn35884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn35887(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn35903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn35906(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn35926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn35933(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 2
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn35950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
	} else {
		j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = j
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	}
	g = Fn35785(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g ^ 1
}
func Fn35954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn35957(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn35972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn35975(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn36021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn36024(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn36032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == f {
	} else {
		j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = j
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	}
	g = Fn35880(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g ^ 1
}
func Fn36036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn36039(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn36052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn36055(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn36190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	E = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn31204(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn36257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, e, y, k, c, aa, z, b, A, B, C, D, l, f, E, F i
	var G, H, K, n, L, ab, N, O, g, o, d, q, r, s, P, Q i
	var R, S, t, h, T, U, V, W, X, w, Y, ac, Z i
	var ad, ae, af, ag, ah, ai j
	x = l1 - l0
	e = base.I32_div_s(x, i(80))
	if x < 81 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y*80
c:
	if k < 0 {
		goto b
	}
	aa = m.G0
	z = 80
	b = aa - z
	m.G0 = b
	A = base.I32_div_s(c-l0, z)
	if e < 2 {
		goto a
	}
	B = i(u(e+-2) >> 1)
	if B < A {
		goto a
	}
	C = 1
	D = A << (uint(C) % 32)
	l = D | C
	f = l0 + l*80
	E = D + 2
	if e <= E {
		n = f
		L = l
		goto d
	}
	F = f + 80
	G = Fn36246(m, l2, f, F)
	a = m.M
	if G != 0 {
		goto e
	}
	H = f
f:
	if G != 0 {
		goto g
	}
	K = l
h:
	n = H
	L = K
d:
	ab = Fn36246(m, l2, n, c)
	a = m.M
	if ab != 0 {
		goto a
	}
	N = 16
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ae
	O = b + 24
	base.MemoryCopy(m, O, c+24, i(52))
	o = c
	q = n
	s = L
	g = o
	d = q
	r = s
i:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = af
	P = 16
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+P)), 0, 8))) = ag
	Q = d + 24
	base.MemoryCopy(m, g+24, Q, i(52))
	if B < r {
		goto j
	}
	R = 1
	S = r << (uint(R) % 32)
	t = S | R
	h = l0 + t*80
	T = S + 2
	if e <= T {
		w = h
		Y = t
		goto k
	}
	U = h + 80
	V = Fn36246(m, l2, h, U)
	a = m.M
	if V != 0 {
		goto l
	}
	W = h
m:
	if V != 0 {
		goto n
	}
	X = t
o:
	w = W
	Y = X
k:
	ac = Fn36246(m, l2, w, b)
	a = m.M
	if ac == 0 {
		o = d
		q = w
		s = Y
		g = o
		d = q
		r = s
		goto i
	}
j:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = ah
	Z = 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8))) = ai
	base.MemoryCopy(m, Q, O, i(52))
a:
	m.G0 = b + 80
	k = k + -1
	c = c + -80
	goto c
b:
	return
e:
	H = F
	goto f
g:
	K = E
	goto h
l:
	W = U
	goto m
n:
	X = T
	goto o
}
func Fn36268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn36272(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 4
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn36279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	E = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn36282(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn36322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, v(u(e))+8))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	E = *D(p.Add(a, v(u(f))+16))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn32458(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn36364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+16))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn33231(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn36431(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, d, e, a, b, f i
	c = l1 - l0
	d = base.I32_div_s(c, i(80))
	if c < 81 {
		goto a
	}
	e = i(u(d+-2) >> 1)
	a = e
	b = l0 + e*80
b:
	if a < 0 {
		goto a
	}
	Fn36432(m, l0, l2, d, b)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	a = a + -1
	b = b + -80
	goto b
a:
	return
c:
	return
}
func Fn36442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn36446(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 4
	e = b + l2<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1<<(uint(d)%32)
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn36453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+16))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn36456(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn36496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+16))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn34442(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn36657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, C, f, g, q, h, c, j, k, l, D, E, r, s i
	var t, d, e, F, G, H, J, w, x, K, n, o, L, y i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = z
b:
	if b == l0+12 {
		w = 0
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if C < 0 {
		goto d
	}
	f = b + 16
e:
	g = 0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if q == g {
		d = f
		e = g
		goto a
	}
	h = l1 + 1
	c = f
	j = q
f:
	k = j & 255
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l != 0 {
		goto g
	}
	d = c
	e = k
a:
	F = Fn9245(m, e)
	a = m.M
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	H = Fn9245(m, G)
	a = m.M
	if F-H != 0 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	w = J
c:
	return w
h:
	x = *I(p.Add(a, v(u(b))+4))
	if x == 0 {
		goto i
	}
	K = Fn31424(m, x)
	a = m.M
	y = K
j:
	b = y
	goto b
d:
	f = A
	goto e
k:
	d = s
	e = g
	goto a
g:
	if j&255 == l {
		goto l
	}
	D = Fn9245(m, k)
	a = m.M
	E = Fn9245(m, l)
	a = m.M
	if D != E {
		d = c
		e = k
		goto a
	}
l:
	r = 1
	s = c + r
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if t != 0 {
		h = h + r
		c = s
		j = t
		goto f
	}
	goto k
i:
	n = b
m:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != L {
		n = o
		goto m
	}
	y = o
	goto j
}
func Fn36660(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, j, c, d, k, e, l, f, n, o i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4))) = l1
	j = *I(p.Add(a, v(u(l0))+4))
	c = 4
	d = j + c
	*I(p.Add(a, v(u(l0))+4)) = d
	k = *I(p.Add(a, u(l0)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+d)), 0, 1))) = b(e)
	l = *I(p.Add(a, v(u(l0))+4))
	f = l + e
	*I(p.Add(a, v(u(l0))+4)) = f
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+f)), 0, 4))) = l2
	o = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o + c
	return
}
func Fn36840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, j, d, k, l, n, o, q, f, r, g, c i
	e = 1
	h = Fn36686(m, l0, l1, 0, e, 15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = e
		goto b
	}
	d = 1
	k = Fn36686(m, l0, l1, d, 2, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	n = Fn36686(m, l0, l1, 2, 3, 15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	q = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(q)
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = -1
	r = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if r&4096 != 0 {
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
func Fn36843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, j, d, k, l, n, o, q, f, r, g, c i
	e = 1
	h = Fn36686(m, l0, l1, 0, e, 15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = e
		goto b
	}
	d = 1
	k = Fn36686(m, l0, l1, d, 2, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	n = Fn36686(m, l0, l1, 2, 3, 15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	q = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(q)
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = -1
	r = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if r&4096 != 0 {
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
func Fn36946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, j, d, k, l, n, o, q, f, r, g, c i
	e = 1
	h = Fn36686(m, l0, l1, 0, e, 255)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = e
		goto b
	}
	d = 1
	k = Fn36686(m, l0, l1, d, 2, 5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	n = Fn36686(m, l0, l1, 2, -1, 15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	q = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(q)
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = -1
	r = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if r&4096 != 0 {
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
func Fn37056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, k, l, n, o, q, U, r, s, t, w, x, V, y, z, A i
	var B, C, W i
	var E, X, b, Y, c, F, Z, G, aa, H, K, ab, e, ac, f, L d
	var ad, N, ae, O, P, af, g, ag, h, Q, ah, R, ai, S d
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au j
	Fn37058(m, l0, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	E = d(0)
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*J(p.Add(a, v(u(l3))+16)) = aj | 2199023255552
	k = *I(p.Add(a, v(u(l3))+8))
	if k == 0 {
		b = E
		goto c
	}
	X = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	b = X
c:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l2))+16)) = ak | 2199023255552
	l = *I(p.Add(a, v(u(l2))+8))
	if l == 0 {
		c = E
		goto d
	}
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	c = Y
d:
	if base.F64_ne(b, c) != 0 {
		goto e
	}
	al = *J(p.Add(a, v(u(l3))+16))
	*J(p.Add(a, v(u(l3))+16)) = al | 2199023255552
	F = d(0)
	n = *I(p.Add(a, v(u(l3))+8))
	if n == 0 {
		G = F
		goto f
	}
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	G = Z
f:
	am = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = am | 2199023255552
	o = *I(p.Add(a, v(u(l2))+8))
	if o == 0 {
		H = F
		goto g
	}
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	H = aa
g:
	q = base.F64_lt(G, H)
h:
	if q == 0 {
		goto b
	}
	Fn37046(m, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	K = d(0)
	an = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = an | 2199023255552
	r = *I(p.Add(a, v(u(l2))+8))
	if r == 0 {
		e = K
		goto i
	}
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	e = ab
i:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = ao | 2199023255552
	s = *I(p.Add(a, v(u(l1))+8))
	if s == 0 {
		f = K
		goto j
	}
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	f = ac
j:
	if base.F64_ne(e, f) != 0 {
		goto k
	}
	ap = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = ap | 2199023255552
	L = d(0)
	t = *I(p.Add(a, v(u(l2))+8))
	if t == 0 {
		N = L
		goto l
	}
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	N = ad
l:
	aq = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aq | 2199023255552
	w = *I(p.Add(a, v(u(l1))+8))
	if w == 0 {
		O = L
		goto m
	}
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	O = ae
m:
	x = base.F64_lt(N, O)
n:
	if x == 0 {
		goto b
	}
	Fn37046(m, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	P = d(0)
	ar = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = ar | 2199023255552
	y = *I(p.Add(a, v(u(l1))+8))
	if y == 0 {
		g = P
		goto o
	}
	af = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	g = af
o:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = as | 2199023255552
	z = *I(p.Add(a, v(u(l0))+8))
	if z == 0 {
		h = P
		goto p
	}
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	h = ag
p:
	if base.F64_ne(g, h) != 0 {
		goto q
	}
	at = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = at | 2199023255552
	Q = d(0)
	A = *I(p.Add(a, v(u(l1))+8))
	if A == 0 {
		R = Q
		goto r
	}
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	R = ah
r:
	au = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = au | 2199023255552
	B = *I(p.Add(a, v(u(l0))+8))
	if B == 0 {
		S = Q
		goto s
	}
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	S = ai
s:
	C = base.F64_lt(R, S)
t:
	if C == 0 {
		goto b
	}
	Fn37046(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	return
a:
	return
e:
	q = base.F64_lt(b, c)
	goto h
k:
	x = base.F64_lt(e, f)
	goto n
q:
	C = base.F64_lt(g, h)
	goto t
}
func Fn37142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, d, c, e, h, f i
	var k j
	g = m.G0
	a = g - 16
	m.G0 = a
	if l0 == l1 {
		f = l1
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	d = l0 + -24
	*I(p.Add(b, v(u(a))+8)) = d
	k = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = k
	c = d
b:
	if c == l1 {
		goto c
	}
	e = c + -24
	h = Fn37146(m, a, e)
	b = m.M
	if h == 0 {
		c = e
		goto b
	}
c:
	f = c
a:
	m.G0 = a + 16
	return f
}
func Fn37152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t d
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
		h = 0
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
		m.G0 = c + g
		h = o
	}
	m.G0 = b + 16
	return h
}
func Fn37157(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, e, h, j, b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if f == g {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+40))
	e = *I(p.Add(a, v(u(l0))+24))
	if e != 4 {
		goto b
	}
	if d != 1 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+96))
	return base.B2i32(h == 1)
a:
	return b
b:
	if e != 3 {
		b = c
		goto a
	}
	if d != 1 {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+96))
	b = base.B2i32(j == 1)
	goto a
}
func Fn37213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(144))
	c = b + 144
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -144
a:
	e = Fn37217(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn37219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn37223(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 144
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn37244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(144))
	if s < 145 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*144
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 144
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*144
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 144
	C = Fn37229(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn37229(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(144))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(144))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*144
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 144
	L = Fn37229(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn37229(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(144))
a:
	m.G0 = c + 144
	g = g + -1
	a = a + -144
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn37264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(144))
	if s < 145 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*144
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 144
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*144
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 144
	C = Fn37251(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn37251(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(144))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(144))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*144
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 144
	L = Fn37251(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn37251(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(144))
a:
	m.G0 = c + 144
	g = g + -1
	a = a + -144
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn37276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	d = l0 + 4
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
		*J(p.Add(a, v(u(l1))+4)) = 0
		*I(p.Add(a, u(l1))) = l1 + 4
		return l0
	}
	*I(p.Add(a, u(l0))) = d
	return l0
}
func Fn37296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, d, h, j, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = f + g
	d = b + i(u(c)>>8)&16777212
	h = *I(p.Add(a, v(u(l1))+8))
	if h != b {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = j + c&1023<<2
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn37363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, d, c, e, h, f i
	var k j
	g = m.G0
	a = g - 16
	m.G0 = a
	if l0 == l1 {
		f = l1
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	d = l0 + -24
	*I(p.Add(b, v(u(a))+8)) = d
	k = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = k
	c = d
b:
	if c == l1 {
		goto c
	}
	e = c + -24
	h = Fn37367(m, a, e)
	b = m.M
	if h == 0 {
		c = e
		goto b
	}
c:
	f = c
a:
	m.G0 = a + 16
	return f
}
func Fn37380(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, e, h, j, b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if f == g {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+40))
	e = *I(p.Add(a, v(u(l0))+24))
	if e != 4 {
		goto b
	}
	if d != 1 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+96))
	return base.B2i32(h == 1)
a:
	return b
b:
	if e != 3 {
		b = c
		goto a
	}
	if d != 1 {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+96))
	b = base.B2i32(j == 1)
	goto a
}
func Fn37432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	d = l0 + 4
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
		*J(p.Add(a, v(u(l1))+4)) = 0
		*I(p.Add(a, u(l1))) = l1 + 4
		return l0
	}
	*I(p.Add(a, u(l0))) = d
	return l0
}
func Fn37447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, d, h, j, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = f + g
	d = b + i(u(c)>>8)&16777212
	h = *I(p.Add(a, v(u(l1))+8))
	if h != b {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = j + c&1023<<2
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn38022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn38025(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn38053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var a, c, d, e i
	if l2 == l3 {
		goto a
	}
	a = l2
b:
	if a == l3 {
		goto c
	}
	Fn38067(m, l1, l0, a, l4, l5, l6, l7)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto d
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if d == 0 {
		a = a + 168
		goto b
	}
a:
	return
c:
	Fn38068(m, l1, l0, l2, l3, l4, l5, l6)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn38076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn38079(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn38093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(168))
	c = b + 168
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -168
a:
	e = Fn38108(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn38110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn38114(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 168
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn38137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38125(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38125(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38125(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38125(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, k, d, e, f, l, n, o, b, q, r, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if j != k {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		g = base.B2i32(q < r)
	} else {
		d = 36
		e = l1 + d
		f = l2 + d
		l = Fn29683(m, e, f)
		a = m.M
		if l == 0 {
			n = Fn29684(m, e, f)
			a = m.M
			if n != 0 {
				o = Fn38157(m, l1, l2)
				a = m.M
				b = o
			} else {
				b = 0
			}
		} else {
			b = 1
		}
		g = b
	}
	m.G0 = c + 16
	return g
}
func Fn38160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38145(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38145(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38145(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38145(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t d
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
		h = 0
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
		m.G0 = c + g
		h = o
	}
	m.G0 = b + 16
	return h
}
func Fn38192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, g, y, r, b, T, d, z, A, B, C, D, e, E, F, G i
	var U, V, o, H, J, h, W, X, K, s, t, j, c, k, q, l i
	var L, N, O, f, P, Q, R, Y, Z, n, w, S, aa i
	x = l1 - l0
	g = base.I32_div_s(x, i(168))
	if x < 169 {
		goto d
	}
	y = i(u(g+-2) >> 1)
	r = y
	b = l0 + y*168
g:
	if r < 0 {
		goto d
	}
	T = m.G0
	d = T - 160
	m.G0 = d
	z = base.I32_div_s(b-l0, i(168))
	if g < 2 {
		goto a
	}
	A = i(u(g+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	D = C | B
	e = l0 + D*168
	E = C + 2
	if g <= E {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4)))
	if F < G {
		goto h
	}
	if F != G {
		goto b
	}
	U = *I(p.Add(a, v(u(e))+108))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 276, 4)))
	if V <= U {
		goto b
	}
h:
	o = e + 168
	H = E
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if J < h {
		goto a
	}
	if J == h {
		goto j
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	s = W
k:
	base.MemoryCopy(m, d+56, b, i(104))
	base.MemoryCopy(m, d, b+112, i(56))
	j = b
	k = o
	l = H
	t = j
	c = k
	q = l
e:
	base.MemoryCopy(m, t, c, i(164))
	if A < q {
		goto f
	}
	L = 1
	N = q << (uint(L) % 32)
	O = N | L
	f = l0 + O*168
	P = N + 2
	if g <= P {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4)))
	if Q < R {
		goto l
	}
	if Q != R {
		goto c
	}
	Y = *I(p.Add(a, v(u(f))+108))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	if Z <= Y {
		goto c
	}
l:
	n = f + 168
	w = P
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if S < h {
		goto f
	}
	if S != h {
		j = c
		k = n
		l = w
		t = j
		c = k
		q = l
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if s <= aa {
		j = c
		k = n
		l = w
		t = j
		c = k
		q = l
		goto e
	}
f:
	base.MemoryCopy(m, c, d+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = s
	*I(p.Add(a, v(u(c))+104)) = h
	base.MemoryCopy(m, c+112, d, i(52))
a:
	m.G0 = d + 160
	r = r + -1
	b = b + -168
	goto g
d:
	return
b:
	o = e
	H = D
	goto i
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if X < K {
		goto a
	}
	s = K
	goto k
c:
	n = f
	w = O
	goto m
}
func Fn38211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38199(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38199(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38199(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38199(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn38291(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn38343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn38346(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn38362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var a, c, d, e i
	if l2 == l3 {
		goto a
	}
	a = l2
b:
	if a == l3 {
		goto c
	}
	Fn38376(m, l1, l0, a, l4, l5, l6, l7)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto d
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if d == 0 {
		a = a + 168
		goto b
	}
a:
	return
c:
	Fn38377(m, l1, l0, l2, l3, l4, l5, l6)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn38385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn38388(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn38401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(168))
	c = b + 168
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -168
a:
	e = Fn38415(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn38417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn38421(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 168
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn38444(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38432(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38432(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38432(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38432(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, k, d, e, f, l, n, o, b, q, r, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if j != k {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		g = base.B2i32(q < r)
	} else {
		d = 36
		e = l1 + d
		f = l2 + d
		l = Fn29683(m, e, f)
		a = m.M
		if l == 0 {
			n = Fn29684(m, e, f)
			a = m.M
			if n != 0 {
				o = Fn38464(m, l1, l2)
				a = m.M
				b = o
			} else {
				b = 0
			}
		} else {
			b = 1
		}
		g = b
	}
	m.G0 = c + 16
	return g
}
func Fn38467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38452(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38452(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38452(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38452(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, g, y, r, b, T, d, z, A, B, C, D, e, E, F, G i
	var U, V, o, H, J, h, W, X, K, s, t, j, c, k, q, l i
	var L, N, O, f, P, Q, R, Y, Z, n, w, S, aa i
	x = l1 - l0
	g = base.I32_div_s(x, i(168))
	if x < 169 {
		goto d
	}
	y = i(u(g+-2) >> 1)
	r = y
	b = l0 + y*168
g:
	if r < 0 {
		goto d
	}
	T = m.G0
	d = T - 160
	m.G0 = d
	z = base.I32_div_s(b-l0, i(168))
	if g < 2 {
		goto a
	}
	A = i(u(g+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	D = C | B
	e = l0 + D*168
	E = C + 2
	if g <= E {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4)))
	if F < G {
		goto h
	}
	if F != G {
		goto b
	}
	U = *I(p.Add(a, v(u(e))+108))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 276, 4)))
	if V <= U {
		goto b
	}
h:
	o = e + 168
	H = E
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if J < h {
		goto a
	}
	if J == h {
		goto j
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	s = W
k:
	base.MemoryCopy(m, d+56, b, i(104))
	base.MemoryCopy(m, d, b+112, i(56))
	j = b
	k = o
	l = H
	t = j
	c = k
	q = l
e:
	base.MemoryCopy(m, t, c, i(164))
	if A < q {
		goto f
	}
	L = 1
	N = q << (uint(L) % 32)
	O = N | L
	f = l0 + O*168
	P = N + 2
	if g <= P {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4)))
	if Q < R {
		goto l
	}
	if Q != R {
		goto c
	}
	Y = *I(p.Add(a, v(u(f))+108))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	if Z <= Y {
		goto c
	}
l:
	n = f + 168
	w = P
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if S < h {
		goto f
	}
	if S != h {
		j = c
		k = n
		l = w
		t = j
		c = k
		q = l
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if s <= aa {
		j = c
		k = n
		l = w
		t = j
		c = k
		q = l
		goto e
	}
f:
	base.MemoryCopy(m, c, d+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = s
	*I(p.Add(a, v(u(c))+104)) = h
	base.MemoryCopy(m, c+112, d, i(52))
a:
	m.G0 = d + 160
	r = r + -1
	b = b + -168
	goto g
d:
	return
b:
	o = e
	H = D
	goto i
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if X < K {
		goto a
	}
	s = K
	goto k
c:
	n = f
	w = O
	goto m
}
func Fn38513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38501(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38501(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38501(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38501(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn38605(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn38636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn38639(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn38653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, g, j, k, l, e, f, n, o, q, r, s, d, t i
	if l2 == l3 {
		goto b
	}
	c = l2
f:
	if c == l3 {
		goto g
	}
	Fn38664(m, l1, l0, c, l4, l5, l6, l7)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if j == 0 {
		c = c + 168
		goto f
	}
b:
	return
g:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 1))))
	if k != 1 {
		goto c
	}
	Fn38032(m, l0)
	a = m.M
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 45, 1))))
	if l != 1 {
		goto c
	}
	Fn38033(m, l0)
	a = m.M
c:
	e = i(*B(p.Add(a, v(u(l1))+36)))
	f = *I(p.Add(a, v(u(l1))+28))
	if f != 1 {
		goto d
	}
	if e&1 != 0 {
		goto d
	}
	Fn38032(m, l0)
	a = m.M
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if n != 1 {
		goto a
	}
	Fn38033(m, l0)
	a = m.M
a:
	r = *I(p.Add(a, v(u(l1))+28))
	if r != 4 {
		goto e
	}
	Fn38032(m, l0)
	a = m.M
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if s != 1 {
		goto e
	}
	Fn38033(m, l0)
	a = m.M
e:
	d = 0
	*I(p.Add(a, u(l1))) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 2))) = h(d)
	*I(p.Add(a, v(u(l1))+32)) = d
	t = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = t
	goto b
h:
	return
d:
	if f == 2 {
		goto i
	}
	if e&1 == 0 {
		goto a
	}
i:
	Fn37903(m, l0)
	a = m.M
	o = 0
	*B(p.Add(a, v(u(l1))+36)) = b(o)
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if q != 1 {
		goto a
	}
	Fn38042(m, l0)
	a = m.M
	goto a
}
func Fn38673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn38676(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn38688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(168))
	c = b + 168
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -168
a:
	e = Fn38702(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn38704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn38708(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 168
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn38729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38717(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38717(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38717(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38717(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, k, d, e, f, l, n, o, b, q, r, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if j != k {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		g = base.B2i32(q < r)
	} else {
		d = 36
		e = l1 + d
		f = l2 + d
		l = Fn29683(m, e, f)
		a = m.M
		if l == 0 {
			n = Fn29684(m, e, f)
			a = m.M
			if n != 0 {
				o = Fn38749(m, l1, l2)
				a = m.M
				b = o
			} else {
				b = 0
			}
		} else {
			b = 1
		}
		g = b
	}
	m.G0 = c + 16
	return g
}
func Fn38751(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38737(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38737(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38737(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38737(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38772(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, g, y, r, b, T, d, z, A, B, C, D, e, E, F, G i
	var U, V, o, H, J, h, W, X, K, s, t, j, c, k, q, l i
	var L, N, O, f, P, Q, R, Y, Z, n, w, S, aa i
	x = l1 - l0
	g = base.I32_div_s(x, i(168))
	if x < 169 {
		goto d
	}
	y = i(u(g+-2) >> 1)
	r = y
	b = l0 + y*168
g:
	if r < 0 {
		goto d
	}
	T = m.G0
	d = T - 160
	m.G0 = d
	z = base.I32_div_s(b-l0, i(168))
	if g < 2 {
		goto a
	}
	A = i(u(g+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	D = C | B
	e = l0 + D*168
	E = C + 2
	if g <= E {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4)))
	if F < G {
		goto h
	}
	if F != G {
		goto b
	}
	U = *I(p.Add(a, v(u(e))+108))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 276, 4)))
	if V <= U {
		goto b
	}
h:
	o = e + 168
	H = E
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if J < h {
		goto a
	}
	if J == h {
		goto j
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	s = W
k:
	base.MemoryCopy(m, d+56, b, i(104))
	base.MemoryCopy(m, d, b+112, i(56))
	j = b
	k = o
	l = H
	t = j
	c = k
	q = l
e:
	base.MemoryCopy(m, t, c, i(164))
	if A < q {
		goto f
	}
	L = 1
	N = q << (uint(L) % 32)
	O = N | L
	f = l0 + O*168
	P = N + 2
	if g <= P {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4)))
	if Q < R {
		goto l
	}
	if Q != R {
		goto c
	}
	Y = *I(p.Add(a, v(u(f))+108))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	if Z <= Y {
		goto c
	}
l:
	n = f + 168
	w = P
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if S < h {
		goto f
	}
	if S != h {
		j = c
		k = n
		l = w
		t = j
		c = k
		q = l
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if s <= aa {
		j = c
		k = n
		l = w
		t = j
		c = k
		q = l
		goto e
	}
f:
	base.MemoryCopy(m, c, d+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = s
	*I(p.Add(a, v(u(c))+104)) = h
	base.MemoryCopy(m, c+112, d, i(52))
a:
	m.G0 = d + 160
	r = r + -1
	b = b + -168
	goto g
d:
	return
b:
	o = e
	H = D
	goto i
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if X < K {
		goto a
	}
	s = K
	goto k
c:
	n = f
	w = O
	goto m
}
func Fn38791(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38779(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38779(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38779(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38779(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn38815(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn38815(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn38815(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn38815(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn38879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn38882(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn38896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, g, j, k, l, e, f, n, o, q, r, s, d, t i
	if l2 == l3 {
		goto b
	}
	c = l2
f:
	if c == l3 {
		goto g
	}
	Fn38907(m, l1, l0, c, l4, l5, l6, l7)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if j == 0 {
		c = c + 168
		goto f
	}
b:
	return
g:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 1))))
	if k != 1 {
		goto c
	}
	Fn38032(m, l0)
	a = m.M
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 45, 1))))
	if l != 1 {
		goto c
	}
	Fn38033(m, l0)
	a = m.M
c:
	e = i(*B(p.Add(a, v(u(l1))+36)))
	f = *I(p.Add(a, v(u(l1))+28))
	if f != 1 {
		goto d
	}
	if e&1 != 0 {
		goto d
	}
	Fn38032(m, l0)
	a = m.M
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if n != 1 {
		goto a
	}
	Fn38033(m, l0)
	a = m.M
a:
	r = *I(p.Add(a, v(u(l1))+28))
	if r != 4 {
		goto e
	}
	Fn38032(m, l0)
	a = m.M
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if s != 1 {
		goto e
	}
	Fn38033(m, l0)
	a = m.M
e:
	d = 0
	*I(p.Add(a, u(l1))) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 2))) = h(d)
	*I(p.Add(a, v(u(l1))+32)) = d
	t = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = t
	goto b
h:
	return
d:
	if f == 2 {
		goto i
	}
	if e&1 == 0 {
		goto a
	}
i:
	Fn37903(m, l0)
	a = m.M
	o = 0
	*B(p.Add(a, v(u(l1))+36)) = b(o)
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if q != 1 {
		goto a
	}
	Fn38042(m, l0)
	a = m.M
	goto a
}
func Fn38916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, y, b, j, f, z, A, B, C, k, E, F, G, H i
	var J, K, l i
	var n, o, q, g, r, L, s, t, w, x, N, O, P, Q d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	L = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(L, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto c
	}
	x = w
d:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(N, O) != 0 {
		f = j
		goto b
	}
	P = *D(p.Add(a, v(u(c))+8))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_gt(P, Q) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		l = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn38919(m, z, A, l1, B, C, l2, k, k, E, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	l = J
e:
	return l
c:
	x = g
	goto d
f:
	return 0
}
func Fn38931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(168))
	c = b + 168
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -168
a:
	e = Fn38945(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto b
	}
	return 0
}
func Fn38947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto a
	}
	f = Fn38951(m, l3, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	*I(p.Add(a, u(l0))) = b
	d = 168
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
	*I(p.Add(a, v(u(l0))+4)) = e
	return l0
b:
	return 0
}
func Fn38972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38960(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38960(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38960(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38960(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn38980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, k, d, e, f, l, n, o, b, q, r, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if j != k {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		g = base.B2i32(q < r)
	} else {
		d = 36
		e = l1 + d
		f = l2 + d
		l = Fn29683(m, e, f)
		a = m.M
		if l == 0 {
			n = Fn29684(m, e, f)
			a = m.M
			if n != 0 {
				o = Fn38992(m, l1, l2)
				a = m.M
				b = o
			} else {
				b = 0
			}
		} else {
			b = 1
		}
		g = b
	}
	m.G0 = c + 16
	return g
}
func Fn38994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn38980(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn38980(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn38980(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn38980(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn39015(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, g, y, r, b, T, d, z, A, B, C, D, e, E, F, G i
	var U, V, o, H, J, h, W, X, K, s, t, j, c, k, q, l i
	var L, N, O, f, P, Q, R, Y, Z, n, w, S, aa i
	x = l1 - l0
	g = base.I32_div_s(x, i(168))
	if x < 169 {
		goto d
	}
	y = i(u(g+-2) >> 1)
	r = y
	b = l0 + y*168
g:
	if r < 0 {
		goto d
	}
	T = m.G0
	d = T - 160
	m.G0 = d
	z = base.I32_div_s(b-l0, i(168))
	if g < 2 {
		goto a
	}
	A = i(u(g+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	D = C | B
	e = l0 + D*168
	E = C + 2
	if g <= E {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 272, 4)))
	if F < G {
		goto h
	}
	if F != G {
		goto b
	}
	U = *I(p.Add(a, v(u(e))+108))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 276, 4)))
	if V <= U {
		goto b
	}
h:
	o = e + 168
	H = E
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if J < h {
		goto a
	}
	if J == h {
		goto j
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	s = W
k:
	base.MemoryCopy(m, d+56, b, i(104))
	base.MemoryCopy(m, d, b+112, i(56))
	j = b
	k = o
	l = H
	t = j
	c = k
	q = l
e:
	base.MemoryCopy(m, t, c, i(164))
	if A < q {
		goto f
	}
	L = 1
	N = q << (uint(L) % 32)
	O = N | L
	f = l0 + O*168
	P = N + 2
	if g <= P {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4)))
	if Q < R {
		goto l
	}
	if Q != R {
		goto c
	}
	Y = *I(p.Add(a, v(u(f))+108))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	if Z <= Y {
		goto c
	}
l:
	n = f + 168
	w = P
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if S < h {
		goto f
	}
	if S != h {
		j = c
		k = n
		l = w
		t = j
		c = k
		q = l
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if s <= aa {
		j = c
		k = n
		l = w
		t = j
		c = k
		q = l
		goto e
	}
f:
	base.MemoryCopy(m, c, d+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = s
	*I(p.Add(a, v(u(c))+104)) = h
	base.MemoryCopy(m, c+112, d, i(52))
a:
	m.G0 = d + 160
	r = r + -1
	b = b + -168
	goto g
d:
	return
b:
	o = e
	H = D
	goto i
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if X < K {
		goto a
	}
	s = K
	goto k
c:
	n = f
	w = O
	goto m
}
func Fn39034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, O, c, v, w, x, y, h, d, z, A, B i
	var C, D, j, E, P, F, k, e, l, n, o, G, H, q, f, I i
	var J, K, L, M, r, N, Q i
	s = l1 - l0
	b = base.I32_div_s(s, i(168))
	if s < 169 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*168
c:
	if g < 0 {
		goto b
	}
	O = m.G0
	c = O - 176
	m.G0 = c
	v = base.I32_div_s(a-l0, i(168))
	if b < 2 {
		goto a
	}
	w = i(u(b+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	h = y | x
	d = l0 + h*168
	z = y + 2
	if b <= z {
		j = d
		E = h
		goto d
	}
	A = d + 168
	B = Fn39022(m, l2, d, A)
	if B != 0 {
		goto e
	}
	C = d
f:
	if B != 0 {
		goto g
	}
	D = h
h:
	j = C
	E = D
d:
	P = Fn39022(m, l2, j, a)
	if P != 0 {
		goto a
	}
	base.MemoryCopy(m, c+8, a, i(168))
	k = a
	l = j
	o = E
	F = k
	e = l
	n = o
i:
	base.MemoryCopy(m, F, e, i(164))
	if w < n {
		goto j
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	f = l0 + q*168
	I = H + 2
	if b <= I {
		r = f
		N = q
		goto k
	}
	J = f + 168
	K = Fn39022(m, l2, f, J)
	if K != 0 {
		goto l
	}
	L = f
m:
	if K != 0 {
		goto n
	}
	M = q
o:
	r = L
	N = M
k:
	Q = Fn39022(m, l2, r, c+8)
	if Q == 0 {
		k = e
		l = r
		o = N
		F = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c+8, i(164))
a:
	m.G0 = c + 176
	g = g + -1
	a = a + -168
	goto c
b:
	return
e:
	C = A
	goto f
g:
	D = z
	goto h
l:
	L = J
	goto m
n:
	M = I
	goto o
}
func Fn39078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn39065(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn39065(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn39065(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn39065(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn39710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn39698(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn39698(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn39698(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn39698(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn39729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, b, t, g, a, P, v, c, w, x, y, z, h, d, A, B i
	var C, D, E, j, F, Q, G, k, e, l, n, o, H, I, q, f i
	var J, K, L, M, N, r, O, R i
	s = l1 - l0
	b = base.I32_div_s(s, i(160))
	if s < 161 {
		goto b
	}
	t = i(u(b+-2) >> 1)
	g = t
	a = l0 + t*160
c:
	if g < 0 {
		goto b
	}
	P = m.G0
	v = 160
	c = P - v
	m.G0 = c
	w = base.I32_div_s(a-l0, v)
	if b < 2 {
		goto a
	}
	x = i(u(b+-2) >> 1)
	if x < w {
		goto a
	}
	y = 1
	z = w << (uint(y) % 32)
	h = z | y
	d = l0 + h*160
	A = z + 2
	if b <= A {
		j = d
		F = h
		goto d
	}
	B = d + 160
	C = Fn39717(m, l2, d, B)
	if C != 0 {
		goto e
	}
	D = d
f:
	if C != 0 {
		goto g
	}
	E = h
h:
	j = D
	F = E
d:
	Q = Fn39717(m, l2, j, a)
	if Q != 0 {
		goto a
	}
	base.MemoryCopy(m, c, a, i(160))
	k = a
	l = j
	o = F
	G = k
	e = l
	n = o
i:
	base.MemoryCopy(m, G, e, i(160))
	if x < n {
		goto j
	}
	H = 1
	I = n << (uint(H) % 32)
	q = I | H
	f = l0 + q*160
	J = I + 2
	if b <= J {
		r = f
		O = q
		goto k
	}
	K = f + 160
	L = Fn39717(m, l2, f, K)
	if L != 0 {
		goto l
	}
	M = f
m:
	if L != 0 {
		goto n
	}
	N = q
o:
	r = M
	O = N
k:
	R = Fn39717(m, l2, r, c)
	if R == 0 {
		k = e
		l = r
		o = O
		G = k
		e = l
		n = o
		goto i
	}
j:
	base.MemoryCopy(m, e, c, i(160))
a:
	m.G0 = c + 160
	g = g + -1
	a = a + -160
	goto c
b:
	return
e:
	D = B
	goto f
g:
	E = A
	goto h
l:
	M = K
	goto m
n:
	N = J
	goto o
}
func Fn39736(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var c, b, d, e i
	_ = d
	c = m.G0
	b = c - 16
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = l2
	*D(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, u(l0))) = 10889252
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l2
	*D(p.Add(a, u(b))) = l1
	d = Fn33722(m, l0+24, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn39913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, c, e, j, k, f, b, l, n, g, o i
	var q, r d
	_ = j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = h
	for {
		if c == l2 {
			break
		}
		e = c + 24
		if e == l2 {
			break
		}
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		k = m.G0
		f = 32
		b = k - f
		m.G0 = b
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
		q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = q
		r = *D(p.Add(a, v(u(e))+8))
		*D(p.Add(a, v(u(b))+16)) = r
		l = Fn30899(m, l4, b+8, l5, l6)
		a = m.M
		m.G0 = b + f
		if l == 0 {
			break
		}
		n = *I(p.Add(a, u(l1)))
		g = n + 24
		*I(p.Add(a, u(l1))) = g
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		*I(p.Add(a, u(l3))) = o + 1
		c = g
		continue
		break
	}
	return
}
func Fn39972(m *base.Module, l0 int32) {
	a := m.M
	var b, g, h, d, j, c, k, l, e, n, f, o i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn39972(m, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn39972(m, h)
			a = m.M
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
			if d == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
				j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
				Fn9018(m, d, j-d)
				a = m.M
			}
			Fn9018(m, b, 40)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn39972(m, k)
			a = m.M
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn39972(m, l)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
			if e == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
				n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
				Fn9018(m, e, n-e)
				a = m.M
			}
			Fn9018(m, c, 40)
			a = m.M
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if f == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
			Fn9018(m, f, o-f)
			a = m.M
		}
		Fn9018(m, l0, 40)
		a = m.M
	}
	return
}
func Fn40008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, k, l, F, n, e, o, G, H, q, J, r, h, s, t i
	var f, K, d, w, x, L, y, g, z, N, O, A, P, C, j, D i
	E = m.G0
	c = E - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = *I(p.Add(a, v(u(l2))+4))
	F = base.I32_div_s(k-l, i(24))
	if u(F) < 4 {
		h = -1
		goto b
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(n)
	*I(p.Add(a, v(u(c))+8)) = n
	e = k + -48
c:
	o = e + 24
	if o == l {
		goto d
	}
	G = Fn30696(m, l0, o, e, c+8)
	a = m.M
	if G != 0 {
		e = e + -24
		goto c
	}
d:
	H = *I(p.Add(a, v(u(c))+8))
	if H != 0 {
		goto e
	}
	q = -1
f:
	J = i(*B(p.Add(a, v(u(c))+12)))
	if J != 0 {
		goto g
	}
	r = q
h:
	h = r
b:
	m.G0 = c + 16
	if h != 0 {
		D = h
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if s == t {
		goto a
	}
	f = s + 24
j:
	if f == t {
		goto a
	}
	K = m.G0
	d = K - 16
	m.G0 = d
	w = *I(p.Add(a, v(u(l2))+8))
	x = *I(p.Add(a, v(u(l2))+4))
	L = base.I32_div_s(w-x, i(24))
	if u(L) < 4 {
		j = -1
		goto k
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(y)
	*I(p.Add(a, v(u(d))+8)) = y
	g = w + -48
l:
	z = g + 24
	if z == x {
		goto m
	}
	N = Fn30696(m, f, z, g, d+8)
	a = m.M
	if N != 0 {
		g = g + -24
		goto l
	}
m:
	O = *I(p.Add(a, v(u(d))+8))
	if O != 0 {
		goto n
	}
	A = -1
o:
	P = i(*B(p.Add(a, v(u(d))+12)))
	if P != 0 {
		goto p
	}
	C = A
q:
	j = C
k:
	m.G0 = d + 16
	if j == 0 {
		f = f + 24
		goto j
	}
	D = j
i:
	return D
a:
	return 0
e:
	q = 1
	goto f
g:
	r = 0
	goto h
n:
	A = 1
	goto o
p:
	C = 0
	goto q
}
func Fn40020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, k, l, F, n, e, o, G, H, q, J, r, h, s, t i
	var f, K, d, w, x, L, y, g, z, N, O, A, P, C, j, D i
	E = m.G0
	c = E - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = *I(p.Add(a, v(u(l2))+4))
	F = base.I32_div_s(k-l, i(24))
	if u(F) < 4 {
		h = -1
		goto b
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(n)
	*I(p.Add(a, v(u(c))+8)) = n
	e = k + -48
c:
	o = e + 24
	if o == l {
		goto d
	}
	G = Fn30696(m, l0, o, e, c+8)
	a = m.M
	if G != 0 {
		e = e + -24
		goto c
	}
d:
	H = *I(p.Add(a, v(u(c))+8))
	if H != 0 {
		goto e
	}
	q = -1
f:
	J = i(*B(p.Add(a, v(u(c))+12)))
	if J != 0 {
		goto g
	}
	r = q
h:
	h = r
b:
	m.G0 = c + 16
	if h != 0 {
		D = h
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if s == t {
		goto a
	}
	f = s + 24
j:
	if f == t {
		goto a
	}
	K = m.G0
	d = K - 16
	m.G0 = d
	w = *I(p.Add(a, v(u(l2))+8))
	x = *I(p.Add(a, v(u(l2))+4))
	L = base.I32_div_s(w-x, i(24))
	if u(L) < 4 {
		j = -1
		goto k
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(y)
	*I(p.Add(a, v(u(d))+8)) = y
	g = w + -48
l:
	z = g + 24
	if z == x {
		goto m
	}
	N = Fn30696(m, f, z, g, d+8)
	a = m.M
	if N != 0 {
		g = g + -24
		goto l
	}
m:
	O = *I(p.Add(a, v(u(d))+8))
	if O != 0 {
		goto n
	}
	A = -1
o:
	P = i(*B(p.Add(a, v(u(d))+12)))
	if P != 0 {
		goto p
	}
	C = A
q:
	j = C
k:
	m.G0 = d + 16
	if j == 0 {
		f = f + 24
		goto j
	}
	D = j
i:
	return D
a:
	return 0
e:
	q = 1
	goto f
g:
	r = 0
	goto h
n:
	A = 1
	goto o
p:
	C = 0
	goto q
}
func Fn40167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, c, e, j, k, f, b, l, n, g, o i
	var q, r d
	_ = j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = h
	for {
		if c == l2 {
			break
		}
		e = c + 24
		if e == l2 {
			break
		}
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		k = m.G0
		f = 32
		b = k - f
		m.G0 = b
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
		q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = q
		r = *D(p.Add(a, v(u(e))+8))
		*D(p.Add(a, v(u(b))+16)) = r
		l = Fn32948(m, l4, b+8, l5, l6)
		a = m.M
		m.G0 = b + f
		if l == 0 {
			break
		}
		n = *I(p.Add(a, u(l1)))
		g = n + 24
		*I(p.Add(a, u(l1))) = g
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		*I(p.Add(a, u(l3))) = o + 1
		c = g
		continue
		break
	}
	return
}
func Fn40227(m *base.Module, l0 int32) {
	a := m.M
	var b, g, h, d, j, c, k, l, e, n, f, o i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn40227(m, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn40227(m, h)
			a = m.M
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
			if d == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
				j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
				Fn9018(m, d, j-d)
				a = m.M
			}
			Fn9018(m, b, 40)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn40227(m, k)
			a = m.M
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn40227(m, l)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
			if e == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
				n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
				Fn9018(m, e, n-e)
				a = m.M
			}
			Fn9018(m, c, 40)
			a = m.M
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if f == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
			Fn9018(m, f, o-f)
			a = m.M
		}
		Fn9018(m, l0, 40)
		a = m.M
	}
	return
}
func Fn40491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, g, a, h, d, j, e i
	c = Fn40484(m, l0, l1+4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 1 {
		e = c
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = g
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != h {
		goto e
	}
	return 1
b:
	return e
a:
	return 0
c:
	e = 0 - d
	goto b
e:
	d = Fn40484(m, l0, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		a = a + 24
		goto d
	}
	goto c
	goto c
}
func Fn40550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, e, g i
	var h, k, l, n j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if f != 0 {
		Fn29492(m, l0, l1)
		a = m.M
		Fn29493(m, l0, l1)
		a = m.M
		return
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = h
	c = 24
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = k
	d = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = l
	e = 8
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = n
	g = 1
	*B(p.Add(a, v(u(l0))+33)) = b(g)
	return
}
func Fn40577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, I, K, L, N, O, P, Q, R, S, T, g, U, h, k, V d
	var W, q, X, Y, Z, aa, l, n, ab, ac, r, s d
	var o, ad, t, c, w, ae, x, y, af, z, e, A, ag, B, C, f i
	var ah, b, E, F, G i
	var ai, aj j
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_lt(H, I) != 0 {
		goto b
	}
	o = 1
c:
	ad = m.G0
	t = 32
	c = ad - t
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	w = c + 24
	K = Fn35458(m, l0, l1, l2, w)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = K
	*J(p.Add(a, v(u(c))+8)) = 0
	ae = Fn29574(m, c+16, c+8, w)
	a = m.M
	L = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + t
	if base.F64_gt(L, d(0)) != 0 {
		goto d
	}
	x = -1
e:
	if ae != 0 {
		goto f
	}
	y = x
g:
	if o*y < 0 {
		f = l2
		goto h
	}
	af = m.G0
	z = 32
	e = af - z
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	A = e + 24
	N = Fn35458(m, l0, l1, l3, A)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = N
	*J(p.Add(a, v(u(e))+8)) = 0
	ag = Fn29574(m, e+16, e+8, A)
	a = m.M
	O = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + z
	if base.F64_gt(O, d(0)) != 0 {
		goto i
	}
	B = -1
j:
	if ag != 0 {
		goto k
	}
	C = B
l:
	if C*o < 1 {
		goto m
	}
	f = l3
h:
	ah = m.G0
	b = ah - 64
	m.G0 = b
	E = b + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = ai
	P = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = P
	Q = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = Q
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = aj
	R = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+16)) = R
	S = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(b))+24)) = S
	F = b + 16
	Fn37550(m, b+48, F)
	a = m.M
	Fn37550(m, b+32, F)
	a = m.M
	T = *D(p.Add(a, v(u(b))+32))
	g = *D(p.Add(a, v(u(b))+48))
	U = *D(p.Add(a, u(E)))
	h = *D(p.Add(a, v(u(b))+56))
	k = base.F64_add(base.F64_mul(T, g), base.F64_mul(U, h))
	if base.F64_le(k, d(0)) == 0 {
		goto n
	}
	V = *D(p.Add(a, v(u(l0))+16))
	W = *D(p.Add(a, v(u(l0))+8))
	l = V
	n = W
a:
	ab = *D(p.Add(a, u(f)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	m.G0 = b + 64
	r = base.F64_sub(ac, l)
	s = base.F64_sub(ab, n)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_add(base.F64_mul(r, r), base.F64_add(base.F64_mul(s, s), d(0)))
m:
	return
b:
	o = -1
	goto c
d:
	x = 1
	goto e
f:
	y = 0
	goto g
i:
	B = 1
	goto j
k:
	C = 0
	goto l
n:
	q = base.F64_add(base.F64_mul(g, g), base.F64_mul(h, h))
	if base.F64_le(q, k) != 0 {
		X = *D(p.Add(a, v(u(l1))+16))
		Y = *D(p.Add(a, v(u(l1))+8))
		l = X
		n = Y
		goto a
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_div(k, q)
	G = b + 48
	Fn37551(m, G, b+8)
	a = m.M
	Fn37552(m, b+16, G)
	a = m.M
	Z = *D(p.Add(a, v(u(b))+24))
	aa = *D(p.Add(a, v(u(b))+16))
	l = Z
	n = aa
	goto a
}
func Fn40621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, g, a, h, d, j, e i
	c = Fn40622(m, l0, l1+4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 1 {
		e = c
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = g
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != h {
		goto e
	}
	return 1
b:
	return e
a:
	return 0
c:
	e = 0 - d
	goto b
e:
	d = Fn40622(m, l0, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		a = a + 24
		goto d
	}
	goto c
	goto c
}
func Fn40803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, e, g, h i
	var k, l, n, o j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if f != 0 {
		Fn29964(m, l0, l1)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		return
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = k
	c = 24
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = l
	d = 16
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = n
	e = 8
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = o
	g = 1
	*B(p.Add(a, v(u(l0))+48)) = b(g)
	return
}
func Fn41579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, g i
	var h, j d
	c = m.G0
	b = c - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l1, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn41582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, g i
	var h, j d
	c = m.G0
	b = c - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l1, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn41592(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = m.G0
	a = c - 32
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 4708583521799411664
	*J(p.Add(b, v(u(a))+8)) = 4708606483430899712
	d = Fn41099(m, l0, l1, a+31, l2, a+8)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn41601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = m.G0
	a = c - 32
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 4708583521799411664
	*J(p.Add(b, v(u(a))+8)) = 4708606483430899712
	d = Fn41049(m, l0, l1, a+31, l2, a+8)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn41878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, d, g, c, h, k, l, n, o, q, r i
	var s j
	_ = k
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = f
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == d {
		c = d
		goto b
	}
	g = Fn41846(m, b, l2)
	a = m.M
	if g == 0 {
		goto c
	}
	c = b
b:
	h = *I(p.Add(a, v(u(l1))+4))
	if c == h {
		goto d
	}
	k = Fn9696(m, l0, c+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
d:
	return
c:
	b = b + 24
	goto a
e:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < o {
		goto f
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	return
}
func Fn41882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	if 9 <= u(b) {
		goto a
	}
	d = l1
	e = l0
b:
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, e, d, b)
c:
	return l0
a:
	c = Fn9014(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, u(l0))) = c
		g = *I(p.Add(a, u(l1)))
		d = g
		e = c
		goto b
	}
	return 0
}
func Fn42035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10898080
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10900456
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, r, ah, E, F, ai, aj, ak, al, k, am, G, H, an, ao, ap d
	var aq, l, g, h, X, b, Y, o, Z, aa, s, ab, O, ac, ad, I d
	var ar, t, q, as, at, au, av, c, aw, J, K, ax, ay, az, aA, e d
	var aB, aC, aD, w, aE, P, f d
	var aF, x, Q, aG, aH, y, R, aI, z, aJ, A, S, aK, aL, B, T i
	var aM, U, ae, af, L, C, N i
	var V, ag, W j
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aF = m.G0
	x = aF - 16
	m.G0 = x
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto i
	}
	if u(Q) < 1044816030 {
		k = d(1)
		goto b
	}
	ah = Fn11982(m, r, d(0))
	a = m.M
	k = ah
b:
	m.G0 = x + 16
	aH = m.G0
	y = aH - 16
	m.G0 = y
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto j
	}
	if u(R) < 1045430272 {
		l = n
		goto c
	}
	am = Fn11985(m, n, d(0), 0)
	a = m.M
	l = am
c:
	m.G0 = y + 16
	g = base.F64_mul(k, l)
	V = base.I64_reinterpret_f64(g)
	z = base.I32_wrap_i64(j(v(V)>>32)) & 2147483647
	if u(z) < 1072693248 {
		goto k
	}
	if z+-1072693248|base.I32_wrap_i64(V) != 0 {
		goto l
	}
	I = base.F64_add(base.F64_mul(g, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = I
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	t = *D(p.Add(a, u(l2)))
	q = *D(p.Add(a, u(l3)))
	aJ = m.G0
	A = aJ - 16
	m.G0 = A
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto m
	}
	if u(S) < 1044381696 {
		c = q
		goto f
	}
	as = Fn11988(m, q, d(0), 0)
	a = m.M
	c = as
f:
	m.G0 = A + 16
	aL = m.G0
	B = aL - 16
	m.G0 = B
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto n
	}
	if u(T) < 1044816030 {
		e = d(1)
		goto d
	}
	aw = Fn11982(m, t, d(0))
	a = m.M
	e = aw
d:
	m.G0 = B + 16
	if base.F64_eq(e, e)&base.F64_eq(c, c) != 0 {
		goto o
	}
	f = base.F64_add(c, e)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(f, ar)
	return
i:
	if !(u(Q) < 2146435072) {
		k = base.F64_sub(r, r)
		goto b
	}
	aG = Fn11984(m, r, x)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	F = *D(p.Add(a, u(x)))
	switch aG & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	ai = Fn11982(m, F, E)
	a = m.M
	k = ai
	goto b
r:
	al = Fn11985(m, F, E, 1)
	a = m.M
	k = al
	goto b
q:
	ak = Fn11982(m, F, E)
	a = m.M
	k = base.F64_neg(ak)
	goto b
p:
	aj = Fn11985(m, F, E, 1)
	a = m.M
	k = base.F64_neg(aj)
	goto b
j:
	if !(u(R) < 2146435072) {
		l = base.F64_sub(n, n)
		goto c
	}
	aI = Fn11984(m, n, y)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	H = *D(p.Add(a, u(y)))
	switch aI & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	an = Fn11985(m, H, G, 1)
	a = m.M
	l = an
	goto c
u:
	aq = Fn11982(m, H, G)
	a = m.M
	l = base.F64_neg(aq)
	goto c
t:
	ap = Fn11985(m, H, G, 1)
	a = m.M
	l = base.F64_neg(ap)
	goto c
s:
	ao = Fn11982(m, H, G)
	a = m.M
	l = ao
	goto c
k:
	if 1071644671 < u(z) {
		goto v
	}
	if u(z+-1048576) < 1044381696 {
		ad = g
		goto g
	}
	h = base.F64_mul(g, g)
	I = base.F64_add(base.F64_mul(g, base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), g)
	goto e
l:
	I = base.F64_div(d(0), base.F64_sub(g, g))
	goto e
g:
	I = ad
	goto e
v:
	X = d(1)
	b = base.F64_mul(base.F64_sub(X, base.F64_abs(g)), d(0.5))
	Y = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), X))
	o = base.F64_sqrt(b)
	if u(z) < 1072640819 {
		goto w
	}
	Z = base.F64_add(base.F64_mul(o, Y), o)
	O = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(Z, Z), d(-6.123233995736766e-17)))
x:
	if V < 0 {
		goto y
	}
	ac = O
z:
	ad = ac
	goto g
w:
	aa = d(0.7853981633974483)
	s = base.F64_reinterpret_i64(base.I64_reinterpret_f64(o) & -4294967296)
	ab = base.F64_div(base.F64_sub(b, base.F64_mul(s, s)), base.F64_add(o, s))
	O = base.F64_add(base.F64_sub(base.F64_sub(aa, base.F64_add(s, s)), base.F64_sub(base.F64_mul(base.F64_add(o, o), Y), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ab, ab)))), aa)
	goto x
y:
	ac = base.F64_neg(O)
	goto z
m:
	if !(u(S) < 2146435072) {
		c = base.F64_sub(q, q)
		goto f
	}
	aK = Fn11984(m, q, A)
	a = m.M
	at = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	av = Fn11988(m, at, au, aK&1)
	a = m.M
	c = av
	goto f
n:
	if !(u(T) < 2146435072) {
		e = base.F64_sub(t, t)
		goto d
	}
	aM = Fn11984(m, t, B)
	a = m.M
	J = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	K = *D(p.Add(a, u(B)))
	switch aM & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	ax = Fn11982(m, K, J)
	a = m.M
	e = ax
	goto d
C:
	aA = Fn11985(m, K, J, 1)
	a = m.M
	e = aA
	goto d
B:
	az = Fn11982(m, K, J)
	a = m.M
	e = base.F64_neg(az)
	goto d
A:
	ay = Fn11985(m, K, J, 1)
	a = m.M
	e = base.F64_neg(ay)
	goto d
o:
	ag = base.I64_reinterpret_f64(e)
	U = base.I32_wrap_i64(j(v(ag) >> 32))
	ae = base.I32_wrap_i64(ag)
	if U+-1072693248|ae == 0 {
		aB = Fn11980(m, c)
		a = m.M
		f = aB
		goto a
	}
	af = i(u(U)>>30) & 2
	W = base.I64_reinterpret_f64(c)
	L = af | base.I32_wrap_i64(j(v(W)>>63))
	C = base.I32_wrap_i64(j(v(W)>>32)) & 2147483647
	if C|base.I32_wrap_i64(W) != 0 {
		goto D
	}
	switch L {
	default:
		P = c
	case 2:
		goto E
	case 3:
		goto F
	}
h:
	f = P
	goto a
D:
	N = U & 2147483647
	if N|ae != 0 {
		goto G
	}
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto a
F:
	f = d(-3.141592653589793)
	goto a
E:
	f = d(3.141592653589793)
	goto a
G:
	if N != 2146435072 {
		goto H
	}
	if C == 2146435072 {
		aC = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826144, 8)))
		f = aC
		goto a
	}
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826176, 8)))
	P = aE
	goto h
H:
	if C == 2146435072 {
		goto I
	}
	if u(C) <= u(N+67108864) {
		goto J
	}
I:
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto a
J:
	if af == 0 {
		goto K
	}
	if u(C+67108864) < u(N) {
		w = d(0)
		goto L
	}
K:
	aD = Fn11980(m, base.F64_abs(base.F64_div(c, e)))
	a = m.M
	w = aD
L:
	switch L {
	default:
		P = w
		goto h
	case 1:
		goto M
	case 2:
		goto N
	case 3:
	}
	f = base.F64_add(base.F64_add(w, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
N:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(w, d(-1.2246467991473532e-16)))
	goto a
M:
	f = base.F64_neg(w)
	goto a
}
func Fn42092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, ag, ah, e, ai, C, E, aj, ak, al, am, l, an, F, G, ao d
	var ap, aq, ar, n, h, k, W, b, X, o, Y, Z, s, aa, N, ab d
	var ac, H, q, as, I, J, at, au, av, aw, f, ax, ay, az, aA, c d
	var aB, aC, aD, t, aE, O, g d
	var aF, w, P, aG, aH, x, Q, aI, y, aJ, z, R, aK, aL, A, S i
	var aM, T, ad, ae, K, B, L i
	var U, af, V j
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	e = base.F64_add(ag, ah)
	aF = m.G0
	w = aF - 16
	m.G0 = w
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto i
	}
	if u(P) < 1045430272 {
		l = e
		goto b
	}
	ai = Fn11985(m, e, d(0), 0)
	a = m.M
	l = ai
b:
	m.G0 = w + 16
	aH = m.G0
	x = aH - 16
	m.G0 = x
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto j
	}
	if u(Q) < 1044816030 {
		n = d(1)
		goto c
	}
	an = Fn11982(m, r, d(0))
	a = m.M
	n = an
c:
	m.G0 = x + 16
	h = base.F64_mul(l, n)
	U = base.I64_reinterpret_f64(h)
	y = base.I32_wrap_i64(j(v(U)>>32)) & 2147483647
	if u(y) < 1072693248 {
		goto k
	}
	if y+-1072693248|base.I32_wrap_i64(U) != 0 {
		goto l
	}
	H = base.F64_add(base.F64_mul(h, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = H
	q = *D(p.Add(a, u(l2)))
	aJ = m.G0
	z = aJ - 16
	m.G0 = z
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto m
	}
	if u(R) < 1044816030 {
		f = d(1)
		goto d
	}
	as = Fn11982(m, e, d(0))
	a = m.M
	f = as
d:
	m.G0 = z + 16
	aL = m.G0
	A = aL - 16
	m.G0 = A
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto n
	}
	if u(S) < 1044381696 {
		c = q
		goto f
	}
	ax = Fn11988(m, q, d(0), 0)
	a = m.M
	c = ax
f:
	m.G0 = A + 16
	if base.F64_eq(f, f)&base.F64_eq(c, c) != 0 {
		goto o
	}
	g = base.F64_add(c, f)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = g
	return
i:
	if !(u(P) < 2146435072) {
		l = base.F64_sub(e, e)
		goto b
	}
	aG = Fn11984(m, e, w)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	E = *D(p.Add(a, u(w)))
	switch aG & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	aj = Fn11985(m, E, C, 1)
	a = m.M
	l = aj
	goto b
r:
	am = Fn11982(m, E, C)
	a = m.M
	l = base.F64_neg(am)
	goto b
q:
	al = Fn11985(m, E, C, 1)
	a = m.M
	l = base.F64_neg(al)
	goto b
p:
	ak = Fn11982(m, E, C)
	a = m.M
	l = ak
	goto b
j:
	if !(u(Q) < 2146435072) {
		n = base.F64_sub(r, r)
		goto c
	}
	aI = Fn11984(m, r, x)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	G = *D(p.Add(a, u(x)))
	switch aI & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	ao = Fn11982(m, G, F)
	a = m.M
	n = ao
	goto c
u:
	ar = Fn11985(m, G, F, 1)
	a = m.M
	n = ar
	goto c
t:
	aq = Fn11982(m, G, F)
	a = m.M
	n = base.F64_neg(aq)
	goto c
s:
	ap = Fn11985(m, G, F, 1)
	a = m.M
	n = base.F64_neg(ap)
	goto c
k:
	if 1071644671 < u(y) {
		goto v
	}
	if u(y+-1048576) < 1044381696 {
		ac = h
		goto g
	}
	k = base.F64_mul(h, h)
	H = base.F64_add(base.F64_mul(h, base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), h)
	goto e
l:
	H = base.F64_div(d(0), base.F64_sub(h, h))
	goto e
g:
	H = ac
	goto e
v:
	W = d(1)
	b = base.F64_mul(base.F64_sub(W, base.F64_abs(h)), d(0.5))
	X = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), W))
	o = base.F64_sqrt(b)
	if u(y) < 1072640819 {
		goto w
	}
	Y = base.F64_add(base.F64_mul(o, X), o)
	N = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(Y, Y), d(-6.123233995736766e-17)))
x:
	if U < 0 {
		goto y
	}
	ab = N
z:
	ac = ab
	goto g
w:
	Z = d(0.7853981633974483)
	s = base.F64_reinterpret_i64(base.I64_reinterpret_f64(o) & -4294967296)
	aa = base.F64_div(base.F64_sub(b, base.F64_mul(s, s)), base.F64_add(o, s))
	N = base.F64_add(base.F64_sub(base.F64_sub(Z, base.F64_add(s, s)), base.F64_sub(base.F64_mul(base.F64_add(o, o), X), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aa, aa)))), Z)
	goto x
y:
	ab = base.F64_neg(N)
	goto z
m:
	if !(u(R) < 2146435072) {
		f = base.F64_sub(e, e)
		goto d
	}
	aK = Fn11984(m, e, z)
	a = m.M
	I = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	J = *D(p.Add(a, u(z)))
	switch aK & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	at = Fn11982(m, J, I)
	a = m.M
	f = at
	goto d
C:
	aw = Fn11985(m, J, I, 1)
	a = m.M
	f = aw
	goto d
B:
	av = Fn11982(m, J, I)
	a = m.M
	f = base.F64_neg(av)
	goto d
A:
	au = Fn11985(m, J, I, 1)
	a = m.M
	f = base.F64_neg(au)
	goto d
n:
	if !(u(S) < 2146435072) {
		c = base.F64_sub(q, q)
		goto f
	}
	aM = Fn11984(m, q, A)
	a = m.M
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	aA = Fn11988(m, ay, az, aM&1)
	a = m.M
	c = aA
	goto f
o:
	af = base.I64_reinterpret_f64(f)
	T = base.I32_wrap_i64(j(v(af) >> 32))
	ad = base.I32_wrap_i64(af)
	if T+-1072693248|ad == 0 {
		aB = Fn11980(m, c)
		a = m.M
		g = aB
		goto a
	}
	ae = i(u(T)>>30) & 2
	V = base.I64_reinterpret_f64(c)
	K = ae | base.I32_wrap_i64(j(v(V)>>63))
	B = base.I32_wrap_i64(j(v(V)>>32)) & 2147483647
	if B|base.I32_wrap_i64(V) != 0 {
		goto D
	}
	switch K {
	default:
		O = c
	case 2:
		goto E
	case 3:
		goto F
	}
h:
	g = O
	goto a
D:
	L = T & 2147483647
	if L|ad != 0 {
		goto G
	}
	g = base.F64_copysign(d(1.5707963267948966), c)
	goto a
F:
	g = d(-3.141592653589793)
	goto a
E:
	g = d(3.141592653589793)
	goto a
G:
	if L != 2146435072 {
		goto H
	}
	if B == 2146435072 {
		aC = *D(p.Add(a, base.MemoryEA(m, v(u(K<<3)), 9826144, 8)))
		g = aC
		goto a
	}
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(K<<3)), 9826176, 8)))
	O = aE
	goto h
H:
	if B == 2146435072 {
		goto I
	}
	if u(B) <= u(L+67108864) {
		goto J
	}
I:
	g = base.F64_copysign(d(1.5707963267948966), c)
	goto a
J:
	if ae == 0 {
		goto K
	}
	if u(B+67108864) < u(L) {
		t = d(0)
		goto L
	}
K:
	aD = Fn11980(m, base.F64_abs(base.F64_div(c, f)))
	a = m.M
	t = aD
L:
	switch K {
	default:
		O = t
		goto h
	case 1:
		goto M
	case 2:
		goto N
	case 3:
	}
	g = base.F64_add(base.F64_add(t, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
N:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(t, d(-1.2246467991473532e-16)))
	goto a
M:
	g = base.F64_neg(t)
	goto a
}
func Fn42096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10903176
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10906100
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10906704
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10907308
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10907792
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10908396
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10911128
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10911732
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10914760
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10916004
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10918336
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10924008
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10931884
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10932368
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10935980
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10936596
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10937212
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10939464
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10944480
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10945104
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10945712
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10946324
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10954224
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, c, h d
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	b = d(1.01346)
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(base.F64_mul(e, b), base.F64_sub(f, base.F64_mul(g, base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(c, d(1.2158542)), c), d(1))))))
	h = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(h, b)
	return
}
func Fn42738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10959312
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10971568
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10972044
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10976036
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, f, c, g, h, k i
	var l j
	e = m.G0
	d = Fn9012(m, 304)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = Fn41958(m, d, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10976644
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 1))) = b(k)
		return c
	}
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, d, 304)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10977528
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10978016
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn42959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10979248
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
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
func Fn43018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, b, k, d, l, e, n, c, o, f, q, g, r, s, t i
	_, _ = k, o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	k = base.B2i32(b < 0)
	if b < 0 {
		d = j
	} else {
		d = l1
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if b < 0 {
		e = l
	} else {
		e = b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	o = base.B2i32(c < 0)
	if c < 0 {
		f = n
	} else {
		f = l2
	}
	q = *I(p.Add(a, v(u(l2))+4))
	if c < 0 {
		g = q
	} else {
		g = c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i, i) i)(m, h, d, e, f, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	return base.B2i32(s == 0)
}
func Fn43230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, c, g, h, j i
	e = 0
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn29445(m, d+6)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))) = b(e)
	Fn43231(m, l0, l1, c, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = i(*B(p.Add(a, v(u(c))+9)))
	j = i(*B(p.Add(a, u(c))))
	m.G0 = d + 16
	return (h ^ -1) & base.B2i32(j&255 == 48)
}
func Fn43243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, f, c, k, l, n, o, h, q, r, s, t, w, x i
	var j i
	var y, z, A, B, C, E, F, G d
	b = 1
	g = 24
	e = l1 + g
	f = l2 + g
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(y, z) != 0 {
		c = b
		goto a
	}
	A = *D(p.Add(a, u(e)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(A, B) != 0 {
		c = b
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	E = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(C, E) != 0 {
		c = b
		goto a
	}
	F = *D(p.Add(a, v(u(e))+8))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(F, G) != 0 {
		c = b
		goto a
	}
	c = 0
a:
	if c != 0 {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	w = Fn43246(m, k, l, l1, n, o, l2, h, h, q, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = w
b:
	return j
c:
	return 0
}
func Fn43612(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k i
	var l j
	_ = h
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn24205(m, d, 1, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g
	l = *J(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, v(u(b))+20)) = base.I64_rotl(l, j(32))
	h = Fn24110(m, l0+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return l0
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
}
func Fn43846(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, d, f, g, b, h, k i
	var l j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, u(l0))) = 10998056
	c = l0 + 8
	*I(p.Add(a, v(u(l0))+4)) = c
	d = l0 + 4
	Fn43847(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		l = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if b == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn43848(m, d, h)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn43848(m, d, k)
			a = m.M
			Fn9018(m, b, 28)
			a = m.M
		}
		{
			m.ExcTag = u(g)
			m.ExcVals[0] = v(l)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn43930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c i
	_ = h
	b = Fn52214(m, l2, 268439552, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b < 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	f = Fn52077(m, l0+8, b, 4096, 2, 0, 0, l3, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = 0
		goto c
	}
	h = Fn52215(m, b, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 1
c:
	return c
a:
	return 0
}
func Fn44038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, g, h, d, k, l, b, n, o, q, r, s, t, w i
	var x, y, z i
	var A, B, C, D, E, F, G, H, K, L j
	_, _ = t, z
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(156), 4)))))
	if e == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
		c = f + -1
		*I(p.Add(a, v(u(l0))+148)) = c
		g = *I(p.Add(a, v(u(l0))+8))
		h = *I(p.Add(a, v(u(l0))+4))
		if h < 0 {
			d = g
		} else {
			d = l0 + 8
		}
		k = *I(p.Add(a, v(u(l0))+144))
		l = base.I32_rem_u_s(c, k)
		b = d + l*136
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = n
		A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = A
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = o
		B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = B
		C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = C
		D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = D
		E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8))) = E
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4))) = q
		F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = F
		r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4))) = r
		G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8))) = G
		s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = s
		t = 92
		w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(92), 4)))))
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(92), 4))), u(w))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = x
		H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8))) = H
		K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = K
		L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8))) = L
		y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4))) = y
		z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(156), 4))), base.Ui32(i(1))))
	}
	return
}
func Fn44046(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, j, k, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 114 {
		goto b
	}
	if e != 36 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 115, 1))))
	return base.B2i32(g&64 == 0)
a:
	return b
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	if d == 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h != 10820260 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
	b = base.B2i32(k == 0)
	goto a
}
func Fn44487(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+124)) = 0
	}
	*I(p.Add(a, u(l0))) = 11147704
	d = *I(p.Add(a, v(u(l0))+92))
	Fn9058(m, d)
	a = m.M
	return l0
}
func Fn44619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, b i
	c = 1
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn44033(m, d, l1, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		b = c
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		b = c
		goto b
	}
	r = Fn44032(m, d, l1)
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
func Fn44804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c j
	var e, f, b, g, h, d i
	_ = g
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	e = Fn44829(m, l0, (l3-l2)>>2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if e != 0 {
		goto b
	}
	b = l2
c:
	g = Fn44780(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = b + 4
	if d != l3 {
		b = d
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn44942(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn44942(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn44942(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+32))
				h = *I(p.Add(a, v(u(b))+40))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn44942(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn44942(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+32))
				o = *I(p.Add(a, v(u(c))+40))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+32))
			s = *I(p.Add(a, v(u(l1))+40))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn45070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c j
	var e, f, b, g, h, d i
	_ = g
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	e = Fn45082(m, l0, (l3-l2)>>2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l3 == l2 {
		goto b
	}
	if e != 0 {
		goto b
	}
	b = l2
c:
	g = Fn45066(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = b + 4
	if d != l3 {
		b = d
		goto c
	}
b:
	return l0
a:
	return 0
}
func Fn45200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, F, o, g, c, h, G, d, w, x, H, e, y, j, J i
	var q, z, k, K, r, A, s, l, L, n, N, t, O, P, C, D i
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = f + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	d = (c + -1) & g
a:
	w = *I(p.Add(a, u(l0)))
	x = w + d<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = H
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != l1 {
		e = y
		goto h
	}
	if e == l0+12 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == d {
		goto c
	}
i:
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == d {
		goto c
	}
k:
	*I(p.Add(a, u(x))) = 0
c:
	A = 0
	s = *I(p.Add(a, u(l1)))
	if s == A {
		t = A
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == d {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = e
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(e))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(o))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(f))+4)) = D
	if C == D {
		goto n
	}
	Fn9058(m, C)
	a = m.M
n:
	m.G0 = f + 16
	return F
g:
	if u(g) < u(c) {
		d = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	d = G
	goto a
j:
	if u(j) < u(c) {
		q = j
		goto b
	}
	J = base.I32_rem_u_s(j, c)
	q = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto d
	}
	K = base.I32_rem_u_s(k, c)
	r = K
	goto d
m:
	if u(l) < u(c) {
		n = l
		goto f
	}
	L = base.I32_rem_u_s(l, c)
	n = L
	goto f
}
func Fn45210(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11014720
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+24))
		f = *I(p.Add(a, v(u(l0))+32))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	b = *I(p.Add(a, v(u(l0))+4))
	c = 0
	*I(p.Add(a, v(u(l0))+4)) = c
	if b == c {
	} else {
		Fn9018(m, b, 16)
		a = m.M
	}
	return l0
}
func Fn45233(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, g, h, k j
	var l, b, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
	d = 0
	*J(p.Add(a, v(u(l0))+12)) = d
	*J(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = l0 + 4
	l = m.G0
	b = l - 32
	e = b + 16
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c
	f = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	g = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = g
	h = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = h
	k = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = k
	return l0
}
func Fn45237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = m.G0
	Fn24202(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	if l0 == l1 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn45243(m, l0+4, e, l1+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	*I(p.Add(a, u(l1))) = 0
	return l0
a:
	m.ExcPending = 0
	m.G0 = b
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
func Fn45449(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11016712
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if c == 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+32)) = 0
a:
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return l0
c:
	return 0
}
func Fn45574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, h, j, k, f, l, n, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= e {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 60, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	if f != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn45575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, h, j, k, f, l, n, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= e {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	if f != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn45576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, h, j, k, f, l, n, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= e {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	if f != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn45577(m *base.Module, l0 int32, l1 float32) int32 {
	a := m.M
	var d, e, h, j, k, l, g, n, o, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, v(u(l0))+8))
	if h <= e {
		c = d
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if j != 0 {
		c = d
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 4)))
	g = m.T0[l].(func(*base.Module, i, i, f) i)(m, l0, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+16)) = b(g)
	if g != 0 {
		c = d
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = o + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn45578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, h, j, k, f, l, n, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= e {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 68, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	if f != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn45579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, h, j, k, f, l, n, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= e {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 60, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	if f != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn45580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, h, j, k, f, l, n, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= e {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	if f != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn45609(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn45609(m, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn45609(m, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn45609(m, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn45609(m, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l0))+16))
			s = *I(p.Add(a, v(u(l0))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l0, 32)
		a = m.M
	}
	return
}
func Fn45655(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, g, h, j, k, f, l, n, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= e {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 72, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, e, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	if f != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn45749(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, g, h, d, j, e, k, l, n, o, q, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14236, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14904, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8560, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = *I(p.Add(a, v(u(b))+4))
	if h < 0 {
		goto b
	}
	d = b + 8
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	e = *I(p.Add(a, v(u(l0))+1508))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn45715(m, l0, c, d+j*136, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
b:
	d = g
	goto c
a:
	return 0
}
func Fn45816(m *base.Module, l0 int32) int32 {
	var b, c, a i
	b = 1
	if 2001 < l0 {
		goto c
	}
	switch l0 + -1159 {
	case 0, 2:
		a = b
		goto b
	case 1:
		goto a
	default:
	}
	if l0 == 1040 {
		a = b
		goto b
	}
	if l0 != 1053 {
		goto a
	}
	a = b
b:
	return a
a:
	a = 0
	goto b
c:
	c = l0 + -2002
	if 11 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&2067 != 0 {
		a = b
		goto b
	}
	goto a
	goto a
}
func Fn45943(m *base.Module, l0 int32, l1 int32) int32 {
	var q u
	a := m.M
	var r, g, s, t, h, w, x, y, j, d, c, z, l, e, n, f i
	var A, C, o i
	_, _ = s, C
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	s = Fn9563(m, g+4, r)
	a = m.M
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(t)
	h = 0
	w = Fn44906(m, l0+8, l1, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = 0
	j = *I(p.Add(a, k[40]))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(y)
	d = j + 4
c:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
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
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != A {
		goto c
	}
	if f != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	if -1 < c {
		goto a
	}
h:
	C = Fn9368(m, d, e)
	a = m.M
a:
	if w != 0 {
		goto i
	}
	o = 0
j:
	return o
b:
	return 0
d:
	n = l
	goto e
f:
	f = l
	goto g
i:
	o = 1277
	goto j
}
func Fn45998(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	var g j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*J(p.Add(a, u(l0))) = 0
	Fn45999(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, b, f-b)
			a = m.M
		}
		{
			m.ExcTag = u(e)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn46209(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 328, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn49040(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46213(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 28, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn49267(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46217(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 128, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn49486(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46224(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 208, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn49864(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46231(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 168, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn49996(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46235(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 28, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn50095(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46239(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 256, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn50143(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46242(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 256, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn50144(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46248(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 36, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn50287(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46252(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 60, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn51511(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46256(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 48, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn51826(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46260(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 48, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn51856(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46264(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 176, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn51638(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46268(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g i
	var h j
	_ = e
	b = m.G0
	a = Fn52206(m, 96, 16)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	e = Fn48919(m, a, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	return a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn46463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46463(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46463(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+40))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46463(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46463(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+40))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+40))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46464(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46464(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027536
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+28))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46464(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46464(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027536
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+28))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027536
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+28))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46470(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46470(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+24))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46470(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46470(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027416
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+24))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027416
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+24))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46476(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46476(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+24))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46476(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46476(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027416
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+24))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027416
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+24))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46481(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46481(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+40))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46481(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46481(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+40))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+40))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46486(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46486(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+40))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46486(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46486(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+40))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+40))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46491(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46491(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+24))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46491(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46491(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027416
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+24))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027416
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+24))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46496(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46496(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027920
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+52))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46496(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46496(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027920
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+52))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027920
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 63, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+52))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46502(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46502(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+40))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46502(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46502(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+40))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+40))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46507(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46507(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027476
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+40))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46507(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46507(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027476
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+40))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027476
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+40))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46512(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46512(m, l0, e)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 11027416
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+24))
				Fn9058(m, g)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46512(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46512(m, l0, j)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11027416
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+24))
				Fn9058(m, l)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 11027416
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+24))
			Fn9058(m, o)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn46548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, c, d, g, h i
	if 2147483640 <= u(l1) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = i(*S(p.Add(a, v(u(l0))+11)))
	if f < 0 {
		goto c
	}
	b = 10
d:
	if u(l1) <= u(b) {
		goto e
	}
	c = 10
	if u(c) < u(l1) {
		goto f
	}
	d = c
g:
	Fn46549(m, l0, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	return
b:
	Fn11140(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = e&2147483647 + -1
	goto d
f:
	d = l1 | 7
	goto g
a:
	return
}
func Fn46577(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, g, h, k, l, n, e, c, o, q i
	var r j
	_ = k
	f = m.G0
	d = Fn9012(m, 40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	k = Fn46581(m, d+16, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
a:
	return
b:
	n = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = e
	if c == e {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if o != 1 {
		goto d
	}
	Fn46582(m, c+16)
	a = m.M
d:
	Fn9018(m, c, 40)
	a = m.M
c:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn46689(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, d, h, j, c, e, k, l i
	Fn46690(m, l0, 3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	if 7 < g-d {
		c = d
		goto b
	}
	Fn46713(m, l0+4, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+16))
	c = j
b:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(e)
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+16)) = c + 8
	k = Fn46714(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
}
func Fn46704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = Fn46700(m, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+4)) = l1
	*I(p.Add(b, u(a))) = a + 12
	f = Fn46750(m, l1, a)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 16
		return f
	}
a:
	return 0
}
func Fn47121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, F, o, g, c, h, G, d, w, x, H, e, y, j, J i
	var q, z, k, K, r, A, s, l, L, n, N, t, O, P, C, D i
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = f + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	d = (c + -1) & g
a:
	w = *I(p.Add(a, u(l0)))
	x = w + d<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = H
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != l1 {
		e = y
		goto h
	}
	if e == l0+8 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == d {
		goto c
	}
i:
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == d {
		goto c
	}
k:
	*I(p.Add(a, u(x))) = 0
c:
	A = 0
	s = *I(p.Add(a, u(l1)))
	if s == A {
		t = A
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == d {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = e
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(e))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, v(u(o))+4)) = l0
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = P + -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(f))+4)) = D
	if C == D {
		goto n
	}
	Fn9018(m, C, 24)
	a = m.M
n:
	m.G0 = f + 16
	return F
g:
	if u(g) < u(c) {
		d = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	d = G
	goto a
j:
	if u(j) < u(c) {
		q = j
		goto b
	}
	J = base.I32_rem_u_s(j, c)
	q = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto d
	}
	K = base.I32_rem_u_s(k, c)
	r = K
	goto d
m:
	if u(l) < u(c) {
		n = l
		goto f
	}
	L = base.I32_rem_u_s(l, c)
	n = L
	goto f
}
func Fn48418(m *base.Module) int32 {
	a := m.M
	var b, e, c, f, g, h, j, d i
	b = 0
	e = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+492)), 0, 4)))
	if c == b {
		d = b
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
		if f != 0 {
			d = b
		} else {
			g = *I(p.Add(a, u(c)))
			h = m.G1
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
			d = base.B2i32(g == j)
		}
	}
	return d
}
func Fn48437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a, c, d, e, f i
	var g j
	_ = d
	b = m.G0
	a = Fn9013(m, 56, 9685386)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	d = Fn48438(m, a, 3, 8, l0, 9, l1, 10, l2)
	e = m.ExcPending
	if e != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	f = i(m.ExcTag)
	g = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9016(m, a)
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(g)
		m.ExcPending = 1
	}
	goto a
}
func Fn48584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, a, d, b, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9013(m, 56, 9685386)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	b = 1
	e = Fn48438(m, a, b, b, l0, 2, l1, 3, l2)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn48592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, a, d, b, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9013(m, 56, 9685386)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	b = 1
	e = Fn48438(m, a, b, b, l0, 2, l1, 3, l2)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn48769(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, g, h, c, j, k, l i
	Fn46690(m, l0, 4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	if 7 < f-d {
		c = d
		goto b
	}
	Fn46713(m, l0+4, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+16))
	c = h
b:
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(j)
	*I(p.Add(a, u(c))) = 0
	*I(p.Add(a, v(u(l0))+16)) = c + 8
	k = Fn48857(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
}
func Fn49211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c, d, e, f, g, h i
	_, _, _, _ = a, c, e, g
	a = Fn48773(m, l0+16, l2, 406314)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn48773(m, l0+76, l2, 404931)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn48773(m, l0+88, l2, 404565)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn48773(m, l0+100, l2, 404069)
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
}
func Fn49958(m *base.Module) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k i
	var l j
	d = m.G0
	b = Fn9013(m, 312, 9685386)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	c = Fn49952(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+-60)), 0, 4)))
	return c + k
a:
	return 0
b:
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9016(m, b)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	goto a
}
func Fn50429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, o, e, E, f, F, G, J, g, j, c, l, q, r, K, s i
	var t, w, x, L, n, d, y, z, A, N, O, P, C i
	D = m.G0
	o = 128
	e = D - o
	m.G0 = e
	E = 15
	f = Fn46400(m, 16043876, l0, e, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if J < 0 {
		goto b
	}
	g = l0
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))) = b(E)
	j = f + 3
	c = 0
d:
	l = l1 + c
	if c == 192 {
		goto e
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[41]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+7)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		j = j + r
		c = c + r
		goto d
	}
f:
	*H(p.Add(a, v(u(l1))+2)) = h(c)
	s = f + c + 3
	*H(p.Add(a, u(l1))) = h(s)
	if f == 0 {
		goto g
	}
	base.MemoryCopy(m, l+8, e, f)
g:
	t = 0
	w = s & 65535
	x = l1 + 6 + w
	*B(p.Add(a, base.MemoryEA(m, v(u(x+-1)), 0, 1))) = b(t)
	L = Fn9478(m, g)
	a = m.M
	if u(387-w) <= u(L) {
		goto h
	}
	n = g
	d = j & 65535
i:
	y = l1 + d
	if d == 386 {
		goto j
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+6)), 0, 1))) = b(z)
	A = 1
	if z != 0 {
		n = n + A
		d = d + A
		goto i
	}
k:
	O = i(*H(p.Add(a, u(l1))))
	C = d - O
l:
	*H(p.Add(a, v(u(l1))+4)) = h(C)
	m.G0 = e + 128
	return
a:
	return
b:
	g = G
	goto c
e:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+7)), 0, 1))) = b(K)
	goto f
h:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(P)
	C = t
	goto l
j:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y+6)), 0, 1))) = b(N)
	goto k
}
func Fn50980(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, c, b, l, n, o, q, r, s, t i
	var w, x, y, z i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = d, e, f, g, h, j, l, n, o, q, r, s, t, w
	d = Fn7946(m, l0+548)
	a = m.M
	e = Fn7946(m, l0+536)
	a = m.M
	f = Fn7946(m, l0+516)
	a = m.M
	g = Fn7946(m, l0+500)
	a = m.M
	h = Fn50969(m, l0+464)
	a = m.M
	j = Fn7946(m, l0+440)
	a = m.M
	k = m.G0
	c = 16
	b = k - c
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 424
	Fn50971(m, b+12)
	a = m.M
	m.G0 = b + c
	l = Fn50969(m, l0+396)
	a = m.M
	n = Fn7946(m, l0+384)
	a = m.M
	o = Fn50969(m, l0+356)
	a = m.M
	q = Fn50967(m, l0+320)
	a = m.M
	r = Fn50968(m, l0+264)
	a = m.M
	s = Fn50974(m, l0+208)
	a = m.M
	t = Fn50975(m, l0+32)
	a = m.M
	w = Fn7946(m, l0+16)
	a = m.M
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < x {
	} else {
		y = *I(p.Add(a, u(l0)))
		z = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	return l0
}
func Fn51253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var d, a, e, f, g, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l5
	f = Fn51254(m, l0+16, l1, l2, a+4, l4)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		c = 1
		goto c
	}
a:
	c = 0
c:
	m.G0 = a + 16
	return c
b:
	return 0
}
func Fn52026(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f, g i
	d = m.G0
	a = d - 368
	m.G0 = a
	c = a + 16
	e = Fn65639(m, l0, 1, 341, c, 0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c + e
	g = Fn52023(m, a+16, l1, a+12)
	b = m.M
	m.G0 = a + 368
	return g
}
func Fn52048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var f u
	a := m.M
	var g, c, h, d, b, j, e i
	_ = g
	g = 40
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(40), 4)))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1+h, i(0), 4))), u(c))
	d = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l2, i(40), 4))), base.Ui32(c), base.Ui32(l0)))
	if c == d {
	} else {
		b = d
		for {
			f++
			if f&16383 == 0 {
				base.SpinRelax()
			}
			j = *I(p.Add(a, v(u(l2))+28))
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1+j, i(0), 4))), u(b))
			e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l2, i(40), 4))), base.Ui32(b), base.Ui32(l0)))
			if e != b {
				b = e
				continue
			}
			break
			break
		}
	}
	return
}
func Fn52051(m *base.Module, l0 int32, l1 int32) {
	var b, h, a, c, j, d, k, e, f, l, g i
	if l0 == 0 {
	} else {
		if l1 == 0 {
			l = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+-4, i(0), 4)))))
			g = l
		} else {
			b = 0
			for {
				h = 0
				a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+b, i(0), 4)))))
				if a == h {
				} else {
					if l1+-1 == 0 {
						k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a+-4, i(0), 4)))))
						e = k
					} else {
						c = 0
						for {
							j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a+c, i(0), 4)))))
							Fn52051(m, j, l1+-2)
							d = c + 4
							if d != 1024 {
								c = d
								continue
							}
							break
							break
						}
						e = a
					}
					Fn9058(m, e)
				}
				f = b + 4
				if f != 1024 {
					b = f
					continue
				}
				break
				break
			}
			g = l0
		}
		Fn9058(m, g)
	}
	return
}
func Fn52144(m *base.Module, l0 int32) {
	a := m.M
	var f, c, b, d, g, h, e, j, k, l i
	_ = l
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == 0 {
	} else {
		c = 0
		b = c
		d = c
		for {
			g = *I(p.Add(a, u(l0)))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(g+b)), 0, 4)))
			Fn9058(m, h)
			a = m.M
			e = d + 1
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			if u(e) <= u(j) {
				b = b + 4
				d = e
				continue
			}
			break
			break
		}
		k = *I(p.Add(a, u(l0)))
		Fn9058(m, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 4)))
	}
	return
}
func Fn52153(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, h, c, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		d = b + 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		f = 0
		*I(p.Add(a, u(b))) = f
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = h - d
		if e == f {
		} else {
			c = e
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
	}
	return
}
func Fn52157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, c, d, f, g, a i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(b, v(u(l0))+4))
	d = (l2 + 7) & -8
	if u(e-c) < u(d) {
		goto b
	}
	*I(p.Add(b, v(u(l0))+4)) = c + d
	a = c
c:
	if a == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, a, l1, l2)
a:
	return a
b:
	f = Fn52150(m, l0, d)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = f
		goto c
	}
	return 0
}
func Fn52171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, b, f, d, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 49 < u(e) {
		b = Fn52172(m, l0, l1, l2, l3)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		if b == 0 {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
			return base.B2i32(g == 0)
		}
		d = *I(p.Add(a, u(l2)))
		if d == 0 {
		} else {
			base.MemoryCopy(m, l1, b, d)
		}
		Fn9058(m, b)
		a = m.M
		return 0
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	return c
}
func Fn52179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = d
	c = m.G0
	a = c - 528
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 524, 4))) = l3
	d = Fn9444(m, a, 512, l1, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, i(0), i(14844664), 4)))))
	m.T0[f].(func(*base.Module, i, i, i))(m, l0, a, l2)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 528
		return
	}
a:
	return
}
func Fn52307(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n i
	_, _ = f, j
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d&15 != 0 {
		goto a
	}
	c = 0
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if e == c {
		goto b
	}
a:
	f = Fn9547(m, l0, 0)
	a = m.M
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if g == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+76)) = h + 1
d:
	j = Fn9520(m, l0+24, l0, 0)
	a = m.M
	k = *I(p.Add(a, v(u(l0))+72))
	if k != 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+76)) = l + -1
c:
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(n)
	return 0
}
func Fn52335(m *base.Module, l0 int32, l1 int32) int32 {
	var e, b, a, f, g, h, j, c, d i
	e = m.G0
	b = 512
	a = e - b
	m.G0 = a
	f = Fn52194(m, a, b, 0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = 3
		goto b
	}
	h = Fn52070(m, l1, l0, a, 9359917, 196)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	c = 2
d:
	d = c
b:
	m.G0 = a + 512
	return d
a:
	return 0
c:
	c = 0
	goto d
}
func Fn52395(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, d, e, f, j, k, g, l, n, o, q, r i
	_, _ = j, o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, u(c)))
	e = h - d
	if e < 13 {
		goto a
	}
	f = 12
	j = Fn9696(m, l0+f, d+f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if u(e) < 25 {
		goto a
	}
	g = 24
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = Fn9696(m, l0+g, n+g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(r)
	return 0
b:
	return 0
}
func Fn52399(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11143904
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+24))
		d = *I(p.Add(a, v(u(l0))+32))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+12))
		g = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn52430(m *base.Module, l0 int32) {
	a := m.M
	var b, g, h, d, j, c, k, l, e, n, f, o i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn52430(m, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn52430(m, h)
			a = m.M
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
			if d == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = d
				j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
				Fn9018(m, d, j-d)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn52430(m, k)
			a = m.M
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn52430(m, l)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
			if e == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = e
				n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
				Fn9018(m, e, n-e)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		if f == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			Fn9018(m, f, o-f)
			a = m.M
		}
		Fn9018(m, l0, 32)
		a = m.M
	}
	return
}
func Fn52701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	c = m.T0[e].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	switch c + -1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
d:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(l)
b:
	return c
c:
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	m.T0[h].(func(*base.Module, i))(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
		k = 1
		*B(p.Add(a, v(u(l0))+5)) = b(k)
		goto d
	}
a:
	return 0
}
func Fn53181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn53181(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn53181(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn53181(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn53181(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+16))
			s = *I(p.Add(a, v(u(l1))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn53217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, c, q, r, e, f, d, h, g, s, j, t, l, n, w, x i
	o = m.G0
	c = o - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	e = 3996
	f = 0
	d = -40
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[42]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[43]))), 0, 4)))
	if e < g {
		goto a
	}
	if h+g <= e {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	j = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+(e-g)<<(uint(j)%32)+f<<(uint(j)%32))), 0, 4)))
	n = t
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 366932
	Fn25222(m, l0, 1, 3996, n, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(x)
	m.G0 = c + 16
	return
e:
	n = 433701
	goto c
a:
	l = d + 4
	if l != 0 {
		f = h + f
		d = l
		goto b
	}
	goto e
d:
	return
}
func Fn53334(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = h
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = Fn55504(m, b+12, 6, d, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4))) = 1
	g = *I(p.Add(a, v(u(l0))+112))
	*I(p.Add(a, v(u(l0))+112)) = g & -8193
	h = Fn55506(m, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn53351(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, k, b i
	var l, n j
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if e != 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if f != 0 {
		b = c
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if g&1 != 0 {
		b = c
		goto a
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if h < 8 {
		goto b
	}
	d = 1
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18514364, 4)))
	if u(d) < u(k) {
		b = d
		goto a
	}
b:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	b = base.B2i32(l == n)
a:
	return b
}
func Fn53396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, F, o, g, c, h, G, d, w, x, H, e, y, j, J i
	var q, z, k, K, r, A, s, l, L, n, N, t, O, P, C, D i
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = f + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	d = (c + -1) & g
a:
	w = *I(p.Add(a, u(l0)))
	x = w + d<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = H
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != l1 {
		e = y
		goto h
	}
	if e == l0+8 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == d {
		goto c
	}
i:
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == d {
		goto c
	}
k:
	*I(p.Add(a, u(x))) = 0
c:
	A = 0
	s = *I(p.Add(a, u(l1)))
	if s == A {
		t = A
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == d {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = e
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(e))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, v(u(o))+4)) = l0
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = P + -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(f))+4)) = D
	if C == D {
		goto n
	}
	Fn9018(m, C, 16)
	a = m.M
n:
	m.G0 = f + 16
	return F
g:
	if u(g) < u(c) {
		d = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	d = G
	goto a
j:
	if u(j) < u(c) {
		q = j
		goto b
	}
	J = base.I32_rem_u_s(j, c)
	q = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto d
	}
	K = base.I32_rem_u_s(k, c)
	r = K
	goto d
m:
	if u(l) < u(c) {
		n = l
		goto f
	}
	L = base.I32_rem_u_s(l, c)
	n = L
	goto f
}
func Fn53617(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, g, h, k, l i
	j = m.G0
	b = j - 16
	m.G0 = b
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			e = 12
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + e
			f = b + e
			g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			if h == 0 {
			} else {
				Fn53615(m, g, h)
				a = m.M
				k = *I(p.Add(a, u(f)))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				Fn9058(m, l)
				a = m.M
			}
			Fn9018(m, c, 24)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	m.G0 = b + 16
	return
}
func Fn53623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, F, o, g, c, h, G, d, w, x, H, e, y, j, J i
	var q, z, k, K, r, A, s, l, L, n, N, t, O, P, C, D i
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = f + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	d = (c + -1) & g
a:
	w = *I(p.Add(a, u(l0)))
	x = w + d<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = H
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != l1 {
		e = y
		goto h
	}
	if e == l0+8 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == d {
		goto c
	}
i:
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == d {
		goto c
	}
k:
	*I(p.Add(a, u(x))) = 0
c:
	A = 0
	s = *I(p.Add(a, u(l1)))
	if s == A {
		t = A
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == d {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = e
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(e))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, v(u(o))+4)) = l0
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = P + -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(f))+4)) = D
	if C == D {
		goto n
	}
	Fn9018(m, C, 16)
	a = m.M
n:
	m.G0 = f + 16
	return F
g:
	if u(g) < u(c) {
		d = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	d = G
	goto a
j:
	if u(j) < u(c) {
		q = j
		goto b
	}
	J = base.I32_rem_u_s(j, c)
	q = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto d
	}
	K = base.I32_rem_u_s(k, c)
	r = K
	goto d
m:
	if u(l) < u(c) {
		n = l
		goto f
	}
	L = base.I32_rem_u_s(l, c)
	n = L
	goto f
}
func Fn53706(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, h i
	_ = g
	e = m.G0
	b = e - 160
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if c == 0 {
		goto b
	}
	d = Fn52838(m, b+8, 2, 13246)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150336
	g = Fn59015(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return base.B2i32(c == 0)
a:
	return 0
}
func Fn53707(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, h i
	_ = g
	e = m.G0
	b = e - 160
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if c == 0 {
		goto b
	}
	d = Fn52838(m, b+8, 2, 13246)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150336
	g = Fn59015(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return base.B2i32(c == 0)
a:
	return 0
}
func Fn53939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, e, c, f, g, h, j, d i
	if l3 == 0 {
		goto a
	}
	b = 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	c = e + b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 2))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+10)), 0, 1))))
	Fn59038(m, l0, l2, f, g&4095, i(u(h)>>6)&1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	d = b + 12
	if l3*12 != d {
		b = d
		goto b
	}
a:
	return
c:
	return
}
func Fn54052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	var k j
	c = m.G0
	k = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(336), 8)))))
	if k == 0 {
		goto b
	}
	Fn58989(m, 1088291, 512398, 295)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return f
a:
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
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = 0
	f = Fn58115(m, e, l0, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	return 0
}
func Fn54416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, b i
	var g, h, j, k d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if 31 < u(e) {
		b = *I(p.Add(a, u(c)))
		g = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = g
		h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = h
		j = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = j
		k = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = k
		return
	}
	Fn58989(m, 1433642, 518883, 1471)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, d, e i
	var n j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	return d + e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn54720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, d, e i
	var n j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	return d + e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn54774(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, h, j, k, e, l, d, f, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+16))
	if b != 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		j = *I(p.Add(a, u(b)))
		Fn58995(m, h, j)
		a = m.M
		k = *I(p.Add(a, u(b)))
		Fn9058(m, k)
		a = m.M
		Fn9058(m, b)
		a = m.M
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	d = e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto c
	}
b:
	return
a:
	return
}
func Fn54948(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q i
	_ = g
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18408732, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	Fn57679(m, c, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, k[44]))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 1))))
	if f != 1 {
		goto b
	}
c:
	g = Fn54950(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, k[44]))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	Fn57679(m, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, k[44]))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 88, 1))))
	if q != 0 {
		goto c
	}
b:
	return
a:
	return
}
func Fn54988(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		e = -24
		f = b - d + e
		g = base.I32_rem_u_s(f, i(24))
		*I(p.Add(a, v(u(l0))+8)) = b + (g - f) + e
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn55212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, d, e i
	var n j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	return d + e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn55386(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, x, y, z, A, b, h, d, j, k, C, D, c, l, n i
	var o, e, f, q, r, g, E, s, F i
	_ = F
	t = m.G0
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if w != 0 {
		goto a
	}
	Fn53150(m, l0+36)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if z == 0 {
		goto a
	}
	Fn57691(m, l0+68)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	b = l0 + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	h = *I(p.Add(a, v(u(b))+8))
	d = *I(p.Add(a, v(u(b))+4))
	j = (h - d) >> 2
	if u(j) < 3 {
		e = h
		f = d
		q = j
		goto e
	}
	k = d
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, C)
	a = m.M
	D = *I(p.Add(a, v(u(b))+4))
	c = D + 4
	*I(p.Add(a, v(u(b))+4)) = c
	l = *I(p.Add(a, v(u(b))+8))
	n = 2
	o = (l - c) >> (uint(n) % 32)
	if u(n) < u(o) {
		k = c
		goto f
	}
	e = l
	f = c
	q = o
e:
	switch q + -1 {
	case 0:
		r = 256
		goto c
	case 1:
		goto g
	default:
	}
h:
	if f == e {
		goto i
	}
	g = f
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, E)
	a = m.M
	s = g + 4
	if s != e {
		g = s
		goto j
	}
i:
	F = Fn55388(m, b)
	a = m.M
	return l0
d:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	*I(p.Add(a, v(u(b))+16)) = r
	goto h
g:
	r = 512
	goto c
}
func Fn55509(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l, b i
	d = 0
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	f = Fn9471(m, l0, e)
	a = m.M
	if f == d {
		b = c
	} else {
		g = Fn9471(m, l0, 100811)
		a = m.M
		if g == 0 {
			b = c
		} else {
			h = Fn9471(m, l0, 542566)
			a = m.M
			if h == 0 {
				b = c
			} else {
				j = 0
				k = *I(p.Add(a, base.MemoryEA(m, 0, 14840796, 4)))
				l = Fn9471(m, l0, k)
				a = m.M
				b = base.B2i32(l == j)
			}
		}
	}
	return b
}
func Fn55610(m *base.Module, l0 int32) {
	a := m.M
	var e, c, b i
	var f, d, g, h j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch e + -1 {
	case 0:
		b = 2
		goto a
	case 1:
		goto b
	default:
	}
c:
	return
a:
	*I(p.Add(a, v(u(l0))+40)) = b
	goto c
b:
	c = 0
	f = *J(p.Add(a, v(u(l0))+32))
	if f == 0 {
		b = c
		goto a
	}
	d = *J(p.Add(a, v(u(l0))+8))
	g = *J(p.Add(a, u(l0)))
	h = *J(p.Add(a, v(u(l0))+24))
	if v(g+base.I64_extend_i32_u(base.B2i32(h != 0))) <= v(d) {
		b = c
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = d + 1
	b = c
	goto a
}
func Fn55812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, d, e i
	var n j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	return d + e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn55826(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, k, l, c, d, h i
	var n j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(f)+8) <= v(n) {
		c = b
		d = f
		goto a
	}
	g = Fn59052(m, e, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	c = g
	d = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d + 8
	h = c + d
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 4
	*I(p.Add(a, v(u(l1))+12)) = h
	return
b:
	return
}
func Fn55842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 3 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != -1 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = l1
b:
	return
d:
	Fn58989(m, 982990, 504523, 391)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 766214, 504523, 390)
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
}
func Fn55911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g i
	c = l2
	d = l3
	if l1 < 4 {
		goto a
	}
	Fn58989(m, 936358, 512983, 518)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 490, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+489)) = b(d)
	f = 1
	*B(p.Add(a, v(u(l0))+488)) = b(f)
	Fn58918(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*I(p.Add(a, v(u(l0))+264)) = l4
		*I(p.Add(a, v(u(l0))+220)) = l1
		return 10
	}
b:
	return 0
}
func Fn55993(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11169972
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
		*I(p.Add(a, v(u(l0))+32)) = 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
		*I(p.Add(a, v(u(l0))+36)) = 0
	}
	d = Fn22169(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn56269(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, j, k, l i
	_, _, _ = d, f, h
	a = m.G0
	Fn56417(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	d = Fn8004(m, l0+32900)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8004(m, l0+32852)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn8038(m, l0+32828)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn8048(m, l0)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
b:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn56375(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, h, j, f, k, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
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
	h = Fn56369(m, e)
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
	k = *I(p.Add(a, v(u(l0))+32))
	g = k
a:
	*I(p.Add(a, v(u(l0))+36)) = g
	return
d:
	return
}
func Fn56533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, d, e i
	var n j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	return d + e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn56684(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, e, f, g, h, k j
	var l, c, n, o i
	d = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(d)
	e = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+47)) = b(e)
	f = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+46)) = b(f)
	g = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+45)) = b(g)
	h = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+44)) = b(h)
	k = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+43)) = b(k)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57544(m, c+43, 6, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	return
}
func Fn56688(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, e, f, g, h, k j
	var l, c, n, o i
	d = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))) = b(d)
	e = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+48)) = b(e)
	f = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+47)) = b(f)
	g = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+46)) = b(g)
	h = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+45)) = b(h)
	k = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+44)) = b(k)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57544(m, c+44, 6, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	return
}
func Fn56710(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, e, f, g, h, k j
	var l, c, n, o i
	d = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))) = b(d)
	e = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+48)) = b(e)
	f = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+47)) = b(f)
	g = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+46)) = b(g)
	h = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+45)) = b(h)
	k = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+44)) = b(k)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57544(m, c+44, 6, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	return
}
func Fn56714(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, e, f, g, h, k j
	var l, c, n, o i
	d = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))) = b(d)
	e = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+62)) = b(e)
	f = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+61)) = b(f)
	g = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+60)) = b(g)
	h = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+59)) = b(h)
	k = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+58)) = b(k)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57544(m, c+58, 6, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	return
}
func Fn56715(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, e, f, g, h, k j
	var l, c, n, o i
	d = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(d)
	e = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+47)) = b(e)
	f = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+46)) = b(f)
	g = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+45)) = b(g)
	h = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+44)) = b(h)
	k = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+43)) = b(k)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57544(m, c+43, 6, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	return
}
func Fn56826(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, j, k, b, c, l, n, d, g, o, q, r, e i
	_ = l
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if k == 0 {
		e = f
		goto a
	}
	b = f
	c = 0
b:
	if b != 10 {
		e = b
		goto a
	}
	l = Fn56824(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	d = 10
	*I(p.Add(a, v(u(l0))+4)) = d
	g = c + 1
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if u(g) < u(r) {
		b = d
		c = g
		goto b
	}
	e = d
a:
	return e
c:
	return 0
}
func Fn56862(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, d, g, h, j, k i
	e = m.G0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if f != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	Fn56860(m, d, d+g*136)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = 0
	*B(p.Add(a, u(l0))) = b(k)
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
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
func Fn56953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, e, s, f, g, t, h, w, k, l, x, d, n, y i
	var o, z, A j
	_ = r
	q = m.G0
	c = q - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	o = 1000000000
	r = Fn9115(m, 0, o, c+8)
	a = m.M
	z = *J(p.Add(a, v(u(c))+8))
	A = base.I64_div_u_s(z, o)
	m.G0 = c + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8))) = A * 1000000
	s = 0
	*B(p.Add(a, v(u(e))+124)) = b(s)
	*I(p.Add(a, v(u(e))+100)) = 1
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	if t != 2 {
		goto b
	}
	d = 5
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4))) = d
	n = 1
c:
	if n != 0 {
		goto d
	}
	Fn58989(m, 473124, 512797, 1456)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
b:
	h = *I(p.Add(a, v(u(g))+48))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	if w == 1 {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 136, 4))) = f
		d = 4
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 296, 4)))
	if k == 16 {
		goto f
	}
	if k != 10 {
		d = 2
		goto a
	}
f:
	l = 5
	x = *I(p.Add(a, v(u(g))+40))
	if x != l {
		n = 0
		goto c
	}
	d = l
	goto a
e:
	return
}
func Fn57146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, F, o, g, c, h, G, d, w, x, H, e, y, j, J i
	var q, z, k, K, r, A, s, l, L, n, N, t, O, P, C, D i
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = f + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(c)
	if 1 < u(h) {
		goto g
	}
	d = (c + -1) & g
a:
	w = *I(p.Add(a, u(l0)))
	x = w + d<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = H
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != l1 {
		e = y
		goto h
	}
	if e == l0+8 {
		goto i
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 1 < u(h) {
		goto j
	}
	q = j & (c + -1)
b:
	if q == d {
		goto c
	}
i:
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if 1 < u(h) {
		goto l
	}
	r = k & (c + -1)
d:
	if r == d {
		goto c
	}
k:
	*I(p.Add(a, u(x))) = 0
c:
	A = 0
	s = *I(p.Add(a, u(l1)))
	if s == A {
		t = A
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(h) {
		goto m
	}
	n = l & (c + -1)
f:
	if n == d {
		t = s
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w+n<<2)), 0, 4))) = e
	N = *I(p.Add(a, u(l1)))
	t = N
e:
	*I(p.Add(a, u(e))) = t
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(O)
	*I(p.Add(a, v(u(o))+4)) = l0
	*I(p.Add(a, u(o))) = l1
	*I(p.Add(a, u(l1))) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = P + -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(f))+4)) = D
	if C == D {
		goto n
	}
	Fn9058(m, C)
	a = m.M
n:
	m.G0 = f + 16
	return F
g:
	if u(g) < u(c) {
		d = g
		goto a
	}
	G = base.I32_rem_u_s(g, c)
	d = G
	goto a
j:
	if u(j) < u(c) {
		q = j
		goto b
	}
	J = base.I32_rem_u_s(j, c)
	q = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto d
	}
	K = base.I32_rem_u_s(k, c)
	r = K
	goto d
m:
	if u(l) < u(c) {
		n = l
		goto f
	}
	L = base.I32_rem_u_s(l, c)
	n = L
	goto f
}
func Fn57208(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	a := m.M
	var b, c j
	var d, e, f, g, h, k i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if b != 0 {
		goto b
	}
	Fn58989(m, 1082165, 502953, 193)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn57210(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn57211(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = Fn57212(m, l0, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn57207(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn57213(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn57445(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		c = 137
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = d + 1
	*I(p.Add(a, v(u(l0))+4)) = e
	if u(e) <= u(b) {
		c = 0
		goto a
	}
	if d == b {
		c = 137
		goto a
	}
	Fn58989(m, 1077230, 506742, 174)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return c
b:
	return 0
}
func Fn57563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, j, k, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if e == 0 {
		goto c
	}
	c = e
d:
	f = b + -8 + c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if j == 0 {
		goto e
	}
	Fn57568(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
e:
	g = c + -8
	if g != 0 {
		c = g
		goto d
	}
c:
	h = *I(p.Add(a, v(u(b))+512))
	if h != 0 {
		b = h
		goto b
	}
a:
	return 1
f:
	return 0
}
func Fn57569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, b, f, c, k, d, l, n, g, h, o, q i
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*I(p.Add(a, v(u(b))+8)) = l2
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = b + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == e {
		goto a
	}
	c = f
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	d = k
c:
	if d == 0 {
		goto d
	}
	l = *I(p.Add(a, u(b)))
	n = Fn57571(m, l, c+-8+d)
	a = m.M
	if n != 0 {
		d = d + -8
		goto c
	}
	h = 0
e:
	if h != 0 {
		goto f
	}
	o = *I(p.Add(a, v(u(b))+12))
	Fn57568(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
f:
	m.G0 = b + 16
	return
a:
	h = 1
	goto e
d:
	g = *I(p.Add(a, v(u(c))+512))
	if g != 0 {
		c = g
		goto b
	}
	goto a
g:
	return
}
func Fn57811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, j, a, d, e, f, g, h, k i
	c = 0
	if l2 == c {
		g = c
	} else {
		j = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 12, 4)))
		a = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 0, 4)))
		d = 24
		e = 65280
		f = 8
		g = a<<(uint(d)%32) | a&e<<(uint(f)%32) | (i(u(a)>>(uint(f)%32))&e | i(u(a)>>(uint(d)%32)))
	}
	h = 0
	Fn57801(m, l0+12, l1, g, base.B2i32(l3 != h), base.B2i32(l4 != h))
	b = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return l0
}
func Fn57821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, d, e i
	var n j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	return d + e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn57838(m *base.Module, l0 int32) int32 {
	var b, a i
	switch l0 + -60 {
	case 0:
		a = 62
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	switch l0 + -268 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	Fn58989(m, 0, 504821, 73)
	b = m.ExcPending
	if b != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return a
c:
	a = 60
	goto a
d:
	return 269
e:
	return 268
b:
	return 61
f:
	return 0
}
func Fn57901(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, d, f, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = e
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 1044 {
		goto c
	}
	if d != 1049 {
		c = b
		goto a
	}
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, v(u(l0))+56)) = f
	return l0
b:
	Fn58989(m, 427855, 517653, 230)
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
func Fn57925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, c i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	if u(e) < u(f) {
		c = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	h = Fn57923(m, l0, l1, l2, l3, g, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = base.B2i32(h == 0)
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn58004(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11194288
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = b
		Fn9058(m, b)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11194200
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
	} else {
		Fn9058(m, c+-16)
		a = m.M
	}
	return l0
}
func Fn58132(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, f, g, d, e, h, j, a i
	b = 0
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if f != 5 {
		a = b
	} else {
		g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 280, 1))))
		if g&1 != 0 {
			a = b
		} else {
			d = *I(p.Add(c, v(u(l0))+16))
			if d&805306386 != 0 {
				a = b
			} else {
				e = 96
				if d&e == e {
					a = b
				} else {
					h = i(*B(p.Add(c, v(u(l0))+236)))
					if h&1 != 0 {
						a = b
					} else {
						j = i(*B(p.Add(c, v(u(l0))+197)))
						a = j ^ 1
					}
				}
			}
		}
	}
	return a & 1
}
func Fn58236(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(b))+40))
	m.T0[c].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	Fn9058(m, b)
	a = m.M
a:
	return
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
	return
}
func Fn58324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, k, d, e i
	var l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	g = (l1 + 7) & 2147483640
	l = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(f)+base.I64_extend_i32_u(g)) <= v(l) {
		d = b
		e = f
		goto a
	}
	c = Fn59052(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + g
	return d + e
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = k
	goto a
b:
	return 0
}
func Fn58546(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, h, j, f, k, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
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
	h = Fn52847(m, e)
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
	k = *I(p.Add(a, u(l0)))
	g = k
a:
	*I(p.Add(a, v(u(l0))+4)) = g
	return
d:
	return
}
func Fn58622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn58622(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn58622(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+20))
				h = *I(p.Add(a, v(u(b))+28))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn58622(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn58622(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+20))
				o = *I(p.Add(a, v(u(c))+28))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+20))
			s = *I(p.Add(a, v(u(l1))+28))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn58871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, d, e i
	var n j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(n) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	return d + e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
}
func Fn58910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, d, b, e, h, j, k, c, l i
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(192), 4)))))
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(184), 4)))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if e == 0 {
		c = b
	} else {
		h = 0
		j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
		if j == h {
			c = b
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
			c = k + b
		}
	}
	Fn58909(m, l0, l1, l2, f, g, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	return
}
func Fn58999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, e, g, c i
	d = 4
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == f {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e < 0 {
		c = d
		goto a
	}
	if e != 0 {
		c = 8
		goto a
	}
	Fn58989(m, 1088613, 505753, 208)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = b
	return l2
b:
	return 0
}
func Fn59192(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var k j
	_ = f
	b = m.G0
	c = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+20)) = 11515044
	*I(p.Add(a, u(l0))) = 11201656
	Fn59193(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		f = Fn60353(m, l0+20)
		a = m.M
		g = m.ExcPending
		if g != 0 {
		} else {
			{
				m.ExcTag = u(e)
				m.ExcVals[0] = v(k)
				m.ExcPending = 1
			}
		}
		return 0
	}
	return l0
}
func Fn59227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < -1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b < d {
		c = b
		goto b
	}
a:
	e = Fn60648(m, l0, b+1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+4))
	c = g
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+c<<2)), 0, 4))) = l1
	j = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = j + 1
d:
	return
c:
	return
}
func Fn59233(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < -1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b < d {
		c = b
		goto b
	}
a:
	e = Fn60656(m, l0, b+1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+4))
	c = g
b:
	*I(p.Add(a, v(u(l0))+4)) = c + 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+c<<3)), 0, 8))) = l1
d:
	return l1
c:
	return 0
}
func Fn59496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < d {
		c = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	b = m.T0[f].(func(*base.Module, i, i, i, i) i)(m, l1, l0+16, 0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, u(l2)))
	if 0 < h {
		c = b
		goto a
	}
	if b != 0 {
		goto c
	}
	*I(p.Add(a, u(l2))) = 7
	return 0
a:
	return c
b:
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = j & -9
	c = b
	goto a
}
func Fn59917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, c, d, h, e, j, f, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	c = i(*T(p.Add(a, v(u(l2))+4)))
	if c < 0 {
		d = g
	} else {
		d = c >> 5
	}
	if u(d) <= u(b) {
		f = 65535
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
		if c&2 != 0 {
			e = l2 + 6
		} else {
			e = h
		}
		j = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+b<<1)), 0, 2))))
		f = j
	}
	Fn60373(m, l0, l2, b+1, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	return
}
func Fn60405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, l, n, b, o, d, e, f, g i
	if 11 < u(l1) {
		g = 0
		goto b
	}
	if 55295 < u(l0) {
		goto c
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11403440, 2))))
	b = h<<2 + l0&31
a:
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11403440, 2))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u((2+o)<<2+i(k[45]))), 0, 4)))
	e = i(u(d) >> 26)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11516840, 1))))
	if u(l1+-10) < 4294967290 {
		goto d
	}
	return base.B2i32(u(d) < 3221225472) & base.B2i32(e&f != 0)
b:
	return g
c:
	if 65535 < u(l0) {
		goto e
	}
	if u(l0) < 56320 {
		goto f
	}
	c = 0
g:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11403440, 2))))
	b = j<<2 + l0&31
	goto a
e:
	if 1114111 < u(l0) {
		b = 5364
		goto a
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11407600, 2))))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+l<<1)), 11403440, 2))))
	b = n<<2 + l0&31
	goto a
f:
	c = 640
	goto g
d:
	g = base.B2i32(e == f)
	goto b
}
func Fn60436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var a, b, c, d, f, e i
	a = -1568
	if 683 <= u(l1+a) {
		goto a
	}
	c = a
	d = 11486480
b:
	f = i(*B(p.Add(g, base.MemoryEA(m, v(u(d+l1+c)), 0, 1))))
	e = f
c:
	return e
a:
	b = -68288
	if 1028 < u(l1+b) {
		e = 0
		goto c
	}
	c = b
	d = 11487168
	goto b
}
func Fn60446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, d, n, o, q, b, r, j, s, t, w, x, y, z, c i
	var f, A, C, D, E, k, g, h i
	e = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = e
	n = Fn60402(m, d+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n == 0 {
		h = e
		goto b
	}
	q = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18527436, 4)))
	if b == q {
		h = e
		goto b
	}
	if u(l1) < 128 {
		c = l1
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 1))))
	if r != 0 {
		goto e
	}
	j = 65535
f:
	if u(j) < u(l1) {
		goto g
	}
	s = *I(p.Add(a, u(b)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l1)>>5)&134217726)), 0, 2))))
	c = l1&63 + t
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	switch A {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		k = -1
	}
k:
	g = k
c:
	h = g
b:
	m.G0 = d + 16
	return h
d:
	return 0
g:
	if 1114111 < u(l1) {
		goto l
	}
	w = *I(p.Add(a, v(u(b))+16))
	if l1 < w {
		goto m
	}
	x = *I(p.Add(a, v(u(b))+12))
	c = x + -2
	goto a
e:
	j = 4095
	goto f
l:
	z = *I(p.Add(a, v(u(b))+12))
	c = z + -1
	goto a
m:
	y = Fn60021(m, b, l1)
	a = m.M
	c = y
	goto a
j:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 1))))
	k = E
	goto k
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+c<<2)), 0, 4)))
	g = D
	goto c
h:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+c<<1)), 0, 2))))
	g = C
	goto c
}
func Fn60448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, d, n, o, q, b, r, j, s, t, w, x, y, z, c i
	var f, A, C, D, E, k, g, h i
	e = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = e
	n = Fn60402(m, d+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n == 0 {
		h = e
		goto b
	}
	q = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18527440, 4)))
	if b == q {
		h = e
		goto b
	}
	if u(l1) < 128 {
		c = l1
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 1))))
	if r != 0 {
		goto e
	}
	j = 65535
f:
	if u(j) < u(l1) {
		goto g
	}
	s = *I(p.Add(a, u(b)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l1)>>5)&134217726)), 0, 2))))
	c = l1&63 + t
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	switch A {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		k = -1
	}
k:
	g = k
c:
	h = g
b:
	m.G0 = d + 16
	return h
d:
	return 0
g:
	if 1114111 < u(l1) {
		goto l
	}
	w = *I(p.Add(a, v(u(b))+16))
	if l1 < w {
		goto m
	}
	x = *I(p.Add(a, v(u(b))+12))
	c = x + -2
	goto a
e:
	j = 4095
	goto f
l:
	z = *I(p.Add(a, v(u(b))+12))
	c = z + -1
	goto a
m:
	y = Fn60021(m, b, l1)
	a = m.M
	c = y
	goto a
j:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 1))))
	k = E
	goto k
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+c<<2)), 0, 4)))
	g = D
	goto c
h:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+c<<1)), 0, 2))))
	g = C
	goto c
}
func Fn60449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, d, n, o, q, b, r, j, s, t, w, x, y, z, c i
	var f, A, C, D, E, k, g, h i
	e = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = e
	n = Fn60402(m, d+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n == 0 {
		h = e
		goto b
	}
	q = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18527444, 4)))
	if b == q {
		h = e
		goto b
	}
	if u(l1) < 128 {
		c = l1
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 1))))
	if r != 0 {
		goto e
	}
	j = 65535
f:
	if u(j) < u(l1) {
		goto g
	}
	s = *I(p.Add(a, u(b)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l1)>>5)&134217726)), 0, 2))))
	c = l1&63 + t
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	switch A {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		k = -1
	}
k:
	g = k
c:
	h = g
b:
	m.G0 = d + 16
	return h
d:
	return 0
g:
	if 1114111 < u(l1) {
		goto l
	}
	w = *I(p.Add(a, v(u(b))+16))
	if l1 < w {
		goto m
	}
	x = *I(p.Add(a, v(u(b))+12))
	c = x + -2
	goto a
e:
	j = 4095
	goto f
l:
	z = *I(p.Add(a, v(u(b))+12))
	c = z + -1
	goto a
m:
	y = Fn60021(m, b, l1)
	a = m.M
	c = y
	goto a
j:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 1))))
	k = E
	goto k
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+c<<2)), 0, 4)))
	g = D
	goto c
h:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+c<<1)), 0, 2))))
	g = C
	goto c
}
func Fn60455(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, b, g, d, h, j i
	Fn60173(m, 18527472)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(l0))+64)) = f + 1
	c = *I(p.Add(a, v(u(l0))+8))
	if c == 0 {
		goto b
	}
	b = c
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	*I(p.Add(a, v(u(b))+64)) = g + 1
	d = *I(p.Add(a, v(u(b))+8))
	if d != 0 {
		b = d
		goto c
	}
b:
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18527496), 4)))))
	Fn8040(m, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn60456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, w, x, g, f, h, o, y, z, b, d, q, j, A, r, B i
	var C, D, s, E, k, F, c, e, t, l i
	if l2 == 0 {
		goto c
	}
	n = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if n < w {
		l = n
		goto b
	}
	if l0 != 0 {
		goto d
	}
	t = 1
e:
	*I(p.Add(a, u(l2))) = t
c:
	l = 0
b:
	return l
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = x + 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if f&-268435456 != 1610612736 {
		goto f
	}
	h = f & 268435455
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if o <= h {
		goto g
	}
	y = *I(p.Add(a, v(u(g))+24))
	b = y + h<<1
h:
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if d&64512 == 56320 {
		goto i
	}
	if d == 0 {
		r = b
		goto j
	}
	q = b
k:
	j = q + 2
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	if A != 0 {
		q = j
		goto k
	}
	r = j
j:
	c = b
	e = (r - b) >> 1
a:
	if l1 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
l:
	if c != 0 {
		l = c
		goto b
	}
	t = 17
	goto e
f:
	s = 0
	if 268435455 < u(f) {
		c = s
		e = s
		goto a
	}
	if f != 0 {
		goto m
	}
	k = 11533088
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c = k + 4
	e = F
	goto a
g:
	z = *I(p.Add(a, v(u(g))+8))
	b = z + (h-o)<<1
	goto h
i:
	if !(57326 < u(d)) {
		c = b + 2
		e = d & 1023
		goto a
	}
	if !(57342 < u(d)) {
		B = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
		c = b + 4
		e = d<<16 | B + 537985024
		goto a
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	c = b + 6
	e = C<<16 | D
	goto a
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	k = E + f<<2
	goto n
}
func Fn60525(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, t, b, w, d, g, x, h, y, j, k, e, z, l, n, A i
	var o, B, q, r, c, s, C i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if !(1 <= f) {
		return 0
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = f + -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+b<<2)), 0, 4)))
	d = 0
	if b < d {
		c = d
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	if g <= b {
		c = d
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+12))
	h = b << 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+h)), 0, 4)))
	j = g + -1
	if u(j) <= u(b) {
		r = j
		goto c
	}
	k = b
	e = h
d:
	z = *I(p.Add(a, v(u(l0))+12))
	l = z + e
	n = 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	o = k + 1
	B = *I(p.Add(a, v(u(l0))+4))
	q = B + -1
	if o < q {
		k = o
		e = e + n
		goto d
	}
	r = q
c:
	*I(p.Add(a, v(u(l0))+4)) = r
	c = y
a:
	if c == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s == 0 {
		goto b
	}
	m.T0[s].(func(*base.Module, i))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
b:
	return w
e:
	return 0
}
func Fn60686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, l, n, f, o, c i
	var d j
	e = 145
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 676, 1))))
	if h != 0 {
		c = e
		goto a
	}
	l = Fn60685(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = e
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12884, 1))) = b(f)
	d = 0
	*J(p.Add(a, v(u(l0))+96)) = d
	*J(p.Add(a, v(u(l0))+512)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+520)), 0, 8))) = d
	o = *I(p.Add(a, v(u(l0))+v(k[46])))
	*I(p.Add(a, v(u(l0))+v(k[47]))) = o
	c = f
a:
	return c
b:
	return 0
}
func Fn60773(m *base.Module, l0 int32) {
	a := m.M
	var c, b, o, f, q, r, g, h, j, d, k, l, s, t, n, w i
	var e i
	_ = o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if c == 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	if c != 1 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
b:
	if b == 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+64)) = 0
	Fn60774(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = e
	*I(p.Add(a, v(u(l0))+140)) = e
	*J(p.Add(a, v(u(l0))+96)) = 0
	return
c:
	f = c*12 + l0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q == b {
		goto e
	}
	h = b + 512
	j = 128
f:
	d = b
	k = h
	l = j
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = Fn60777(m, l0, c+-1, s, k)
	a = m.M
	n = l + -1
	if n != 0 {
		d = d + 4
		k = t
		l = n
		goto g
	}
	goto b
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 4)))
	g = 128 - r
	if g < 1 {
		goto b
	}
	h = b + 512
	j = g
	goto f
d:
	return
}
func Fn60820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, v(u(l0))+148)) = d | 1
	e = *I(p.Add(a, v(u(l0))+140))
	*I(p.Add(a, v(u(l0))+140)) = e | 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	Fn60821(m, l0, 213874, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn60854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h i
	var k j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
		if c == 0 {
		} else {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2056, 8)))
			*J(p.Add(a, v(u(c))+2056)) = k + 1
		}
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8))) = -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	*I(p.Add(a, v(u(b))+300)) = e | 32
	f = *I(p.Add(a, v(u(l0))+276))
	g = Fn61145(m, b, l1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn60855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h i
	var k j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
		if c == 0 {
		} else {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2064, 8)))
			*J(p.Add(a, v(u(c))+2064)) = k + 1
		}
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8))) = -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	*I(p.Add(a, v(u(b))+300)) = e | 16
	f = *I(p.Add(a, v(u(l0))+276))
	g = Fn61147(m, b, l1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn61101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, g, c, d, j, e, k, l i
	f = m.G0
	a = f - 16
	m.G0 = a
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l1)), 2, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 2))) = h(g)
	c = i(*H(p.Add(b, u(l1))))
	d = 8
	j = c<<(uint(d)%32) | i(u(c)>>(uint(d)%32))
	*H(p.Add(b, v(u(a))+12)) = h(j)
	e = 4
	k = Fn52246(m, l0, a+12, e, e)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = a + 16
	return base.B2i32(k != 0)
}
func Fn61182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var e, f, c, g, h, k, l, n, o, q, r, d i
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(e)
	f = *I(p.Add(a, v(u(l0))+184))
	c = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4)))
	k = m.T0[h].(func(*base.Module, i, i, i, j, i) i)(m, l0, f, g, l3, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = -1
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+184))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	q = Fn61187(m, l1, l2, n, base.B2i32(o != 0))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	return d
a:
	return 0
}
func Fn61227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	b = l4 * l3
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if u(d) < u(c+b) {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
		g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l1, l2, b)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return g
	}
	if b == 0 {
	} else {
		base.MemoryCopy(m, c, l2, b)
	}
	e = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l1))+40)) = e + b
	return 0
}
func Fn61273(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var l, q, n, W, o, X, d, Y, e, r, s, t, f, w, x, y i
	var g, z, A, C, k, D, E, F, G, K, Z, L, N, aa i
	var O, ab, ac, a, P, Q, R, S, T, U, V, ad, ae, af, ag, ah j
	var ai, aj j
	l = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 472, 4)))
	q = *I(p.Add(c, base.MemoryEA(m, v(u(l)), 4, 4)))
	if q != 0 {
		o = q
		goto c
	}
	O = -1
	n = *I(p.Add(c, u(l)))
	if n == 0 {
		a = O
		goto b
	}
	W = *I(p.Add(c, base.MemoryEA(m, v(u(l)), 8, 4)))
	if n == W {
		a = O
		goto b
	}
	o = n
c:
	ab = *J(p.Add(c, base.MemoryEA(m, v(u(o)), 8, 8)))
	X = *I(p.Add(c, u(o)))
	ac = *J(p.Add(c, base.MemoryEA(m, v(u(X)), 224, 8)))
	a = ab + ac
b:
	d = *I(p.Add(c, v(u(l0))+36))
	Y = *I(p.Add(c, v(u(l0))+280))
	switch Y + -1 {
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
a:
	return
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(a)
	goto a
e:
	L = base.I32_wrap_i64(a)
	N = 8
	aa = L<<(uint(N)%32) | i(u(L&65280)>>(uint(N)%32))
	*H(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 2))) = h(aa)
	goto a
f:
	aj = j(v(a) >> 16)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aj)
	G = base.I32_wrap_i64(a)
	K = 8
	Z = G<<(uint(K)%32) | i(u(G&65280)>>(uint(K)%32))
	*H(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 2))) = h(Z)
	goto a
g:
	k = base.I32_wrap_i64(a)
	D = 24
	E = 65280
	F = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = k<<(uint(D)%32) | k&E<<(uint(F)%32) | (i(u(k)>>(uint(F)%32))&E | i(u(k)>>(uint(D)%32)))
	goto a
h:
	ai = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ai)
	g = base.I32_wrap_i64(a)
	z = 24
	A = 65280
	C = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 4))) = g<<(uint(z)%32) | g&A<<(uint(C)%32) | (i(u(g)>>(uint(C)%32))&A | i(u(g)>>(uint(z)%32)))
	goto a
i:
	ag = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 1))) = b(ag)
	ah = j(v(a) >> 40)
	*B(p.Add(c, u(d))) = b(ah)
	f = base.I32_wrap_i64(a)
	w = 24
	x = 65280
	y = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 2, 4))) = f<<(uint(w)%32) | f&x<<(uint(y)%32) | (i(u(f)>>(uint(y)%32))&x | i(u(f)>>(uint(w)%32)))
	goto a
j:
	ad = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 2, 1))) = b(ad)
	ae = j(v(a) >> 40)
	*B(p.Add(c, v(u(d))+1)) = b(ae)
	af = j(v(a) >> 48)
	*B(p.Add(c, u(d))) = b(af)
	e = base.I32_wrap_i64(a)
	r = 24
	s = 65280
	t = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 3, 4))) = e<<(uint(r)%32) | e&s<<(uint(t)%32) | (i(u(e)>>(uint(t)%32))&s | i(u(e)>>(uint(r)%32)))
	goto a
k:
	P = 56
	Q = 65280
	R = 40
	S = 16711680
	T = 24
	U = 4278190080
	V = 8
	*J(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 8))) = a<<(uint(P)%64) | a&Q<<(uint(R)%64) | (a&S<<(uint(T)%64) | a&U<<(uint(V)%64)) | (j(v(a)>>(uint(V)%64))&U | j(v(a)>>(uint(T)%64))&S | (j(v(a)>>(uint(R)%64))&Q | j(v(a)>>(uint(P)%64))))
	goto a
}
func Fn61488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, R, S, T, V, W, w, h, x, q, o, c, y, d, z i
	var X, Y, A, C, l, D, Z, aa, ab, f, ac, e, ad, E, F, ae i
	var af, G, H, ag, K, L, ah, N, ai, aj, ak, al, am, an, O, ao i
	var ap, P, aq, ar i
	var as, at, Q, au, n, av, aw, g, ax, r, ay, az, aA, aB, aC, aD j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 3 < u(s) {
		goto a
	}
	if s == 1 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	S = *I(p.Add(a, v(u(l0))+16))
	T = Fn9478(m, t)
	a = m.M
	V = Fn61837(m, R, S, t, T, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = V
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if 16 < u(q) {
		c = 0
		goto b
	}
	if h != 0 {
		goto i
	}
	o = w + 176
j:
	if i(1)<<(uint(q)%32)&130879 != 0 {
		goto k
	}
	if q != 6 {
		goto l
	}
	c = o + 8
b:
	y = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = x & 1
	if z == 0 {
		goto m
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = as + 1
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(c))+8)) = at - Q
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	n = 0 - Q
	if v(au) <= v(n) {
		goto n
	}
	*J(p.Add(a, v(u(c))+16)) = n
n:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(n) <= v(av) {
		g = n
		goto c
	}
	*J(p.Add(a, v(u(c))+24)) = n
	g = n
c:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(c))+32)) = ax + base.I64_extend_i32_u(y)
	if x&2 == 0 {
		goto d
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if X != 0 {
		goto o
	}
	Y = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if A == Y {
		goto p
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = C
q:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = -1
	D = l + 32
	if u(D) < u(C+A<<5) {
		l = D
		goto q
	}
p:
	Z = 1
	*B(p.Add(a, v(u(d))+1)) = b(Z)
o:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	f = aa + ab<<5
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = ay + 1
	if z == 0 {
		goto e
	}
	az = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(f))+8)) = az + g
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if v(aA) <= v(g) {
		goto r
	}
	*J(p.Add(a, v(u(f))+16)) = g
r:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(g) <= v(aB) {
		goto e
	}
	*J(p.Add(a, v(u(f))+24)) = g
e:
	ac = i(*B(p.Add(a, u(l0))))
	if ac&4 == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4))) = y
	*J(p.Add(a, v(u(e))+64)) = 0
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 8)))
	*J(p.Add(a, v(u(e))+16)) = aC
	if h == 0 {
		goto s
	}
	*I(p.Add(a, v(u(e))+92)) = h
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(e))+112)) = aD
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	F = ad & -4
t:
	*I(p.Add(a, v(u(e))+104)) = F
	ae = i(*B(p.Add(a, v(u(d))+438)))
	if ae != 1 {
		goto f
	}
	af = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
	if G == af {
		goto f
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1364, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1368, 4)))
	K = 136
	base.MemoryCopy(m, ag+H*K, e, K)
	L = H + 1
	if u(L) < u(G) {
		N = L
		goto u
	}
	ah = 1
	*B(p.Add(a, v(u(d))+1360)) = b(ah)
	N = 0
u:
	*I(p.Add(a, v(u(d))+1364)) = N
f:
	ai = i(*B(p.Add(a, v(u(d))+439)))
	if ai != 1 {
		goto g
	}
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
	if ak == aj {
		goto g
	}
	al = 0
	am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, al, i(18691008), 4))), base.Ui32(i(1))))
	an = *I(p.Add(a, k[48]))
	O = base.I32_rem_u_s(am, an)
	if O != 0 {
		goto v
	}
	ao = 1
	*B(p.Add(a, k[49])) = b(ao)
v:
	ap = *I(p.Add(a, k[50]))
	P = 136
	base.MemoryCopy(m, ap+O*P, e, P)
g:
	aq = *I(p.Add(a, v(u(d))+448))
	*I(p.Add(a, v(u(d))+448)) = aq + -136
d:
	ar = *I(p.Add(a, v(u(l0))+8))
	return ar
h:
	return 0
i:
	o = h + 544
	goto j
k:
	c = o + 88
	goto b
l:
	c = o + 48
	goto b
m:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = aw + 1
	g = 0
	goto c
s:
	E = 0
	*I(p.Add(a, v(u(e))+92)) = E
	*J(p.Add(a, v(u(e))+112)) = 0
	F = E
	goto t
}
func Fn61494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, f, c, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = Fn61839(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	c = *I(p.Add(a, u(l0)))
	if c&1 == 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 0
	}
	if c&4 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = 0
		*I(p.Add(a, v(u(b))+76)) = l5
		*I(p.Add(a, v(u(b))+72)) = l4
		*J(p.Add(a, v(u(b))+56)) = 0
	}
	return
}
func Fn61660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, b, k, g, l, n, o, q, h, r, j, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto b
	}
	c = e
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if n == l {
		goto d
	}
	o = Fn9467(m, l1, g)
	a = m.M
	h = o
e:
	if h != 0 {
		goto f
	}
	if l2 != 0 {
		d = b
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 1))))
	if r&1 == 0 {
		d = b
		goto a
	}
f:
	j = c + 4
	if j != f {
		c = j
		goto c
	}
b:
	d = 0
a:
	return d
d:
	q = Fn9471(m, l1, g)
	a = m.M
	h = q
	goto e
}
func Fn61841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, f, e, g, b, h, j i
	_ = h
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if c != 0 {
		b = c
		goto b
	}
	d = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18695388, 1))))
	if f == d {
		b = d
		goto b
	}
	e = Fn52043(m, 18695284)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+468)) = e
	b = e
b:
	h = Fn52061(m, 18695264, b, l1+24, 516)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	return
c:
	return
}
func Fn62173(m *base.Module, l0 int32) {
	a := m.M
	var o, d, e, f, q, c, g, h, j, l, n, b i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003328, 4)))
	if o == 0 {
	} else {
		b = l0 + i(k[51])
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
		h = 0
		*I(p.Add(a, v(u(l0))+v(k[52]))) = h
		j = *I(p.Add(a, v(u(l0))+v(k[53])))
		if j == h {
		} else {
			l = *I(p.Add(a, v(u(l0))+v(k[54])))
			if l == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l
				n = 0
				*I(p.Add(a, v(u(l0))+v(k[53]))) = n
				*I(p.Add(a, v(u(l0))+v(k[54]))) = n
			}
		}
	}
	return
}
func Fn62186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	_ = g
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l1 != d {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211242, 1))))
	if e&1 != 0 {
		goto c
	}
b:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if f&3 != 2 {
		b = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296080, 4))) = 25797
	g = Fn62188(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	b = 0
a:
	return b
d:
	return 0
}
func Fn62187(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, c, e i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(b, v(u(a))+8)) = 11545348
	base.MemoryFill(m, l1, i(0), i(1056))
	c = 1
	Fn62235(m, l0, c, 0, c, a+8)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn62190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	_ = g
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l1 != d {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211242, 1))))
	if e&1 != 0 {
		goto c
	}
b:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if f&3 != 2 {
		b = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296080, 4))) = 25798
	g = Fn62188(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	b = 0
a:
	return b
d:
	return 0
}
func Fn62191(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, c, e i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(b, v(u(a))+8)) = 11545348
	base.MemoryFill(m, l1, i(0), i(1056))
	c = 1
	Fn62234(m, l0, c, 0, c, a+8)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn62192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	_ = g
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l1 != d {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211242, 1))))
	if e&1 != 0 {
		goto c
	}
b:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if f&3 != 2 {
		b = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296080, 4))) = 25799
	g = Fn62188(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	b = 0
a:
	return b
d:
	return 0
}
func Fn62460(m *base.Module, l0 int32) {
	a := m.M
	var c j
	var d, b, e, f, g, h, l i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, u(l0))) = 0
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18733508, 4)))
	*J(p.Add(a, k[55])) = c
	if b == d {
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
		goto b
	}
	Fn7929(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn62532(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	_ = d
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11549372
	d = Fn62530(m, l0+24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 8
	Fn62531(m, b+12)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		Fn9018(m, l0, 56)
		a = m.M
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn62550(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	_ = d
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11549424
	d = Fn62530(m, l0+24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 8
	Fn62549(m, b+12)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		Fn9018(m, l0, 56)
		a = m.M
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn62677(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, d, f i
	a = Fn9012(m, 8312)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(c, v(u(a))+4)) = 15042612
	d = a + 24
	*I(p.Add(c, v(u(a))+8)) = d
	base.MemoryFill(m, d, i(0), i(36))
	f = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 1))) = b(f)
	*I(p.Add(c, u(a))) = 11551392
	return a
}
func Fn63002(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 200)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15045220
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 192, 4))) = c
	*J(p.Add(b, v(u(a))+184)) = 0
	*I(p.Add(b, u(a))) = 11556144
	*I(p.Add(b, v(u(a))+8)) = a + 184
	return a
}
func Fn63392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, b, e, r, f, l, s, t, w, n, g, x, y, o, h i
	var j, z, A, C, D, E, c i
	q = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18701332, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if u(b) < u(d) {
		c = q
	} else {
		e = 0
		r = *I(p.Add(a, k[56]))
		if u(d+r<<8) <= u(b) {
			c = e
		} else {
			if b == 0 {
				c = e
			} else {
				if (b-d)&255 != 0 {
					c = e
				} else {
					f = b + 24
					l = 128
					s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
					if s != 0 {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
						w = Fn27273(m)
						a = m.M
						n = *I(p.Add(a, v(u(b))+156))
						if u(w+-1) < u(t) {
							g = n
						} else {
							g = f
						}
						if n == 0 {
							h = l
							j = g
						} else {
							x = *I(p.Add(a, v(u(b))+164))
							y = Fn27273(m)
							a = m.M
							if u(y+-1) < u(x) {
								o = 136
							} else {
								o = 128
							}
							h = o
							j = g
						}
					} else {
						h = l
						j = f
					}
					z = *I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4)))
					A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
					C = i(*B(p.Add(a, v(u(l0))+12)))
					D = *I(p.Add(a, v(u(l0))+8))
					E = Fn63386(m, 0, j, z, l0+13, A, C, D)
					a = m.M
					c = E
				}
			}
		}
	}
	return c
}
func Fn63414(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, A, o, q, h, c, j, k, e, l, C, D, r, s, t i
	var w, f, g, E, F, G, x, y, z i
	n = 1
	d = 11561772
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	if A != l1 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4)))
	if l1 != 0 {
		goto d
	}
	x = 0
e:
	if x == 0 {
		z = n
		goto f
	}
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if y != 0 {
		n = y
		d = d + 12
		goto b
	}
	z = 0
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(z)
	return
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if q == 0 {
		w = l0
		goto g
	}
	h = o + 1
	c = l0
	j = l1 + -1
	k = q
h:
	e = k & 255
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l == 0 {
		f = c
		g = e
		goto a
	}
	if j == 0 {
		f = c
		g = e
		goto a
	}
	if k&255 == l {
		goto i
	}
	C = Fn9245(m, e)
	a = m.M
	D = Fn9245(m, l)
	a = m.M
	if C != D {
		f = c
		g = e
		goto a
	}
i:
	r = 1
	s = c + r
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if t != 0 {
		h = h + r
		c = s
		j = j + -1
		k = t
		goto h
	}
	w = s
g:
	f = w
	g = 0
a:
	E = Fn9245(m, g)
	a = m.M
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	G = Fn9245(m, F)
	a = m.M
	x = E - G
	goto e
}
func Fn63454(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+36)) = b
	f = *I(p.Add(a, v(u(l0))+24))
	c = *I(p.Add(a, v(u(l0))+20))
	g = base.I32_div_s(f-c, i(24))
	if u(b) < u(g) {
		*I(p.Add(a, v(u(l0))+40)) = b + 1
		d = 0
		e = c + b*24
	} else {
		d = 137
		e = 0
	}
	*I(p.Add(a, v(u(l0))+32)) = e
	return d
}
func Fn63466(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+36)) = b
	f = *I(p.Add(a, v(u(l0))+24))
	c = *I(p.Add(a, v(u(l0))+20))
	g = base.I32_div_s(f-c, i(36))
	if u(b) < u(g) {
		*I(p.Add(a, v(u(l0))+40)) = b + 1
		d = 0
		e = c + b*36
	} else {
		d = 137
		e = 0
	}
	*I(p.Add(a, v(u(l0))+32)) = e
	return d
}
func Fn63916(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 48)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(b, v(u(a))+4)) = 15052480
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	c = 4294967297
	*J(p.Add(b, v(u(a))+36)) = c
	*J(p.Add(b, v(u(a))+28)) = c
	*I(p.Add(b, u(a))) = 11569712
	*I(p.Add(b, v(u(a))+8)) = a + 28
	return a
}
func Fn64034(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 248)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15053504
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 240, 4))) = c
	*J(p.Add(b, v(u(a))+232)) = 0
	*I(p.Add(b, u(a))) = 11571684
	*I(p.Add(b, v(u(a))+12)) = 18715096
	*I(p.Add(b, v(u(a))+8)) = a + 232
	return a
}
func Fn64266(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+36)) = b
	f = *I(p.Add(a, v(u(l0))+24))
	c = *I(p.Add(a, v(u(l0))+20))
	g = base.I32_div_s(f-c, i(36))
	if u(b) < u(g) {
		*I(p.Add(a, v(u(l0))+40)) = b + 1
		d = 0
		e = c + b*36
	} else {
		d = 137
		e = 0
	}
	*I(p.Add(a, v(u(l0))+32)) = e
	return d
}
func Fn64473(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = b + (d-b+15)&-16
a:
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, v(u(l0))+12))
	Fn64487(m, e, c, (f-c)>>4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	return l0
c:
	return 0
}
func Fn64477(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = b + (d-b+7)&-8
a:
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, v(u(l0))+12))
	Fn64489(m, e, c, (f-c)>>3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	return l0
c:
	return 0
}
func Fn64558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var o, a, q, e, c, d, f, g, h, j, k, l, n i
	o = m.G0
	a = o - 48
	m.G0 = a
	if l3|l1 != 0 {
		goto a
	}
	n = 0
b:
	m.G0 = a + 48
	return n
a:
	Fn29274(m, a, l2, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	e = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4))) = e
	c = l0
	d = a
	f = 41
d:
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 1))))
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g != h {
		goto e
	}
	j = 1
	k = f + -1
	if k != 0 {
		c = c + j
		d = d + j
		f = k
		goto d
	}
	l = e
f:
	n = l
	goto b
c:
	return 0
e:
	l = g - h
	goto f
}
func Fn64820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, d, h, e, c i
	if l0 != 0 {
		b = l0
	} else {
		f = m.G1
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
		b = g
	}
	d = 1
	if l1 == 0 {
		c = d
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 3096, 4)))
		e = *I(p.Add(a, v(u(b))+3092))
		if h == e {
			c = d
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
			c = 0
		}
	}
	return c
}
func Fn64874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, j, k, l, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e+l2<<2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d == 0 {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
		if h != 1 {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))))
			c = l
		} else {
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
			c = j
		}
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		c = base.B2i32(f&g != 0)
	}
	return c & 1
}
func Fn64989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, j, c i
	d = m.G0
	a = d - 48
	m.G0 = a
	if l0 != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = a + 48
	return c
a:
	e = Fn65685(m, l1, a, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = Fn64982(m, l0, a, e)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(b, v(u(l0))+20)) = j + 1
		c = g
		goto b
	}
c:
	return 0
}
func Fn65111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a, c, d, e, f, g, h i
	_ = d
	b = m.G0
	a = Fn9798(m, 128)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	d = Fn11994(m, a, l2, l3, 15060140, 4, 3)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = Fn65102(m, l0, a, l1)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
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
func Fn65144(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, h, j, k, l, n, o, d, e i
	f = m.G0
	c = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		e = c
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto c
	}
	l = Fn22757(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
c:
	e = d
b:
	return e
a:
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
func Fn65320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var c, f, b, d, a i
	c = 0
	if l2-l1 < 2 {
		a = c
	} else {
		f = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 1))))
		if 125 < u((f+127)&255) {
			a = c
		} else {
			b = i(*S(p.Add(e, base.MemoryEA(m, v(u(l1)), 1, 1))))
			if u((b+-64)&255) < 63 {
				a = 2
			} else {
				if -1 < b {
					a = 0
				} else {
					if b == -1 {
						d = 0
					} else {
						d = 2
					}
					a = d
				}
			}
		}
	}
	return a
}
func Fn65432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(b, v(u(a))+8)) = e
	h = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = h
	f = Fn65433(m, l0, a, l1, l2, l3, l4, l5)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return f
}
func Fn65436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	var h j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(b, v(u(a))+8)) = e
	h = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = h
	f = Fn65437(m, l0, a, l1, l2, l3, l4, l5, l6)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return f
}
func Fn65618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, k, d, e, l, h, b, j, c, n, o, q, r, f, g, s i
	var t, z, w, A, x i
	y = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 16045348, 4)))
	if k == y {
		goto b
	}
	d = k
	e = 16045344
d:
	if l1 != 0 {
		goto e
	}
	w = 0
f:
	if w != 0 {
		goto c
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+l1)), 0, 1))))
	if A != 0 {
		goto c
	}
	return e
b:
	return 0
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	if x != 0 {
		d = x
		e = e + 8
		goto d
	}
	goto b
e:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if l != 0 {
		goto g
	}
	s = d
	t = 0
h:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	w = t - z
	goto f
g:
	h = l0 + 1
	b = d
	j = l1 + -1
	c = l
i:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c&255 != n {
		f = b
		g = c
		goto a
	}
	if n == 0 {
		f = b
		g = c
		goto a
	}
	if j == 0 {
		f = b
		g = c
		goto a
	}
	o = 1
	q = b + o
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r != 0 {
		h = h + o
		b = q
		j = j + -1
		c = r
		goto i
	}
	f = q
	g = 0
a:
	s = f
	t = g & 255
	goto h
}
func Fn66215(m *base.Module, l0 int32) {
	a := m.M
	var w, e, x, c, k, y, l, d, n, f, o, z, A, g, q, h i
	var r, s, C, t, D i
	var E, F j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = w + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = x + -8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == 0 {
		Fn9018(m, c, e)
		a = m.M
		return
	}
	y = m.G1
	l = y + 576
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if E != F {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if u(e) < 16 {
		goto b
	}
	n = 27 - base.I32_clz(e)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	if u(n) < u(f) {
		goto d
	}
	if f != 0 {
		goto e
	}
	g = 0
f:
	q = i(u(e) >> 2)
	h = e&-4 - g
	if h < 1 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, c+g, i(0), h)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = c
	r = 64
	if u(q) < u(r) {
		goto g
	}
	s = r
h:
	*B(p.Add(a, v(u(d))+32)) = b(s)
a:
	return
b:
	goto a
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	t = C + n<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(c))) = D
	*I(p.Add(a, u(t))) = c
	goto b
e:
	o = f << 2
	if o == 0 {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	base.MemoryCopy(m, c, z, o)
i:
	A = i(*B(p.Add(a, v(u(d))+32)))
	g = A << 2
	goto f
g:
	s = q
	goto h
}
func Fn66249(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, d, o, F, G, H, J, q, e, K, L, N, j, k, l i
	var r, s, c, t, O, P, w, f, n, x, Q, R, g, h, y, S i
	var T, z, A, C, D i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	d = l0 + 4
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 7, 1))))
	if o == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if F != 0 {
		goto a
	}
	C = (o*24 + 15) & 16376
c:
	Fn9018(m, b, C)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+12)) = 0
	D = 14734920
	*I(p.Add(a, u(l0))) = D
	*I(p.Add(a, v(u(l0))+8)) = D
	return l0
b:
	G = i(*B(p.Add(a, v(u(b))+6)))
	if G != 0 {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if H != 0 {
		goto a
	}
	C = 296
	goto c
d:
	J = *I(p.Add(a, u(b)))
	q = b
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q+248)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))))
	if K == 0 {
		q = e
		goto e
	}
	L = *I(p.Add(a, u(e)))
	N = i(*B(p.Add(a, v(u(e))+4)))
	j = L
	k = N
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2+248)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))))
	if r != 0 {
		w = l
		f = j
		n = k
		x = r
		goto g
	}
	s = l
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s+248)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if t == 0 {
		s = c
		goto h
	}
	O = *I(p.Add(a, u(c)))
	P = i(*B(p.Add(a, v(u(c))+4)))
	w = c
	f = O
	n = P
	x = t
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if Q != 0 {
		goto i
	}
	Fn9018(m, w, (x*24+15)&16376)
	a = m.M
i:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))))
	if u(n) < u(R) {
		z = f
		A = n
		goto j
	}
	g = f
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	S = *I(p.Add(a, u(d)))
	if S != 0 {
		goto l
	}
	Fn9018(m, g, 296)
	a = m.M
l:
	if h == J {
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if u(T) <= u(y) {
		g = h
		goto k
	}
	z = h
	A = y
j:
	j = z
	k = A + 1
	goto f
}
func Fn66494(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var e, f, g, b, h, c i
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992956), 4)))))
	if e == 221 {
		goto a
	}
	Fn66495(m, 23992956)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 23992960, 4)))
	b = g
c:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	h = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if c&1 == h {
		goto d
	}
	if 1 < b {
		b = b + -1
		goto c
	}
d:
	return c
b:
	return 0
}
