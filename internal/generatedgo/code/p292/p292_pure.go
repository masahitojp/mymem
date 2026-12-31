package p292

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p291"
	"sync/atomic"
	p "unsafe"
)

func Fn136(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j, k i
	_ = j
	b = Fn1259(m, 9376944)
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
	Fn2573(m, 530822, 225, 519930)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 524320, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	Fn137(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = b
	j = Fn1277(m, b, 9, 1, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 1
	}
a:
	return 0
}
func Fn150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, e, h, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3734(m, f, 531707, 4964)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = 0
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	if l2 == 0 {
		b = c
		goto a
	}
	d = 0
	if 255 < u(l2) {
		b = d
		goto a
	}
	e = Fn3750(m, l1, l2, 531707, 4971)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+28)) = e
	if e == 0 {
		b = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = l2
	b = 1
a:
	return b
b:
	return 0
}
func Fn154(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, d, g, e, h, j, k, c i
	f = m.G0
	a = f - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	d = Fn366(m, a, 14747200, 7)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	e = Fn366(m, a, 14747648, 160)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	j = Fn366(m, a, 14757888, 2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	m.G0 = a + 64
	return c
a:
	return 0
}
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, g, d, e, f, b i
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		b = a
		goto a
	}
	d = 0
	if l1 == 1 {
		e = d
		goto c
	}
	if 16384 < u(l1) {
		goto b
	}
	e = l1
c:
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 2392, 4))) = e
	if l2 == 1 {
		f = d
		goto d
	}
	if 16384 < u(l2) {
		goto b
	}
	f = l2
d:
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 2396, 4))) = f
	b = 1
a:
	return b
b:
	return 0
}
func Fn380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l, n, o i
	c = Fn3221(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn219(m, l0, 262151, c, 0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 531362, 7631, 26845)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 20, 394, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn3229(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *I(p.Add(a, v(u(l0))+216))
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = l1
		return 1
	}
a:
	return 0
}
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, j, d, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 4)))
	c = Fn570(m, e, f, l1, l2, l3, l4, l5, l6, l7, l8, base.B2i32(l9 == 0))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l9 == 0 {
		goto b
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
	Fn2573(m, 530835, 113, 447073)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, 786691, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return c
a:
	return 0
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, j, b, d, k, l, n, e, o, f, q, r i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = Fn167(m, l0)
	a = m.M
	c = h & 255
	if 13 < u(c) {
		b = 0
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g+c<<2)), 716, 4)))
	b = j
b:
	d = Fn2821(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < d {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 530835, 255, 93051)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 786691, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = d
	f = 0
	q = Fn575(m, l0, b, l2, f, f, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
}
func Fn701(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, j, k, l, n, o, q, b i
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e != c {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	if u(f) < u(g) {
		b = c
		goto a
	}
	d = 0
	h = Fn657(m, l0, 1, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h == 0 {
		b = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = 0
	return 1
a:
	return b
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2432, 4)))
	l = *I(p.Add(a, v(u(l0))+2428))
	if u(k) < u(l) {
		b = c
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+1008))
	if n != 0 {
		b = c
		goto a
	}
	o = Fn659(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto a
	}
c:
	return 0
}
func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, c, e, j, k, f, l, n, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if d|l2 != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 752, 4)))
	if h == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2208, 4))) = 0
b:
	c = 1
	if d == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+12))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 1))))
	if k&8 != 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, u(e)))
	if f < 772 {
		b = c
		goto a
	}
	if f == 65536 {
		b = c
		goto a
	}
	l = Fn1009(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	b = l
a:
	return b
c:
	return 0
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b, k i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1986, 1))))
	if c&8 != 0 {
		return 2
	}
	d = Fn3788(m, l1, 22, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn3788(m, l1, 0, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		return 1
	}
b:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 522350, 525, 298899)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b, k i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 1))))
	if c&1 != 0 {
		return 2
	}
	d = Fn3788(m, l1, 23, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn3788(m, l1, 0, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		return 1
	}
b:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 522350, 563, 132069)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, c, h, d, j, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3734(m, f, 338166, 454)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	*I(p.Add(a, u(l1))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == b {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	d = Fn3750(m, h, c, 338166, 463)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = d
	if d == 0 {
		e = b
		goto c
	}
	*I(p.Add(a, u(l2))) = c
b:
	e = 1
c:
	return e
a:
	return 0
}
func Fn907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, c, h, d, j, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3734(m, f, 338166, 454)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	*I(p.Add(a, u(l1))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == b {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	d = Fn3750(m, h, c, 338166, 463)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = d
	if d == 0 {
		e = b
		goto c
	}
	*I(p.Add(a, u(l2))) = c
b:
	e = 1
c:
	return e
a:
	return 0
}
func Fn972(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, d, j, k, b, l, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2304, 4)))
	if c != 0 {
		goto b
	}
	d = 2876
c:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531317, d, 543525)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = b
d:
	return e
b:
	f = *I(p.Add(a, v(u(l0))+292))
	g = Fn2621(m, f, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		e = 1
		goto d
	}
	d = 2881
	goto c
a:
	return 0
}
func Fn1024(m *base.Module, l0 int32) int32 {
	e := m.M
	var f, a, g, h, c, b i
	var d j
	f = m.G0
	a = f - 16
	m.G0 = a
	if l0 != 0 {
		goto b
	}
	b = 0
a:
	m.G0 = a + 16
	return b
b:
	g = Fn1017(m, a+8, l0)
	e = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		b = -1
		goto a
	}
	d = *J(p.Add(e, base.MemoryEA(m, v(u(a)), 8, 8)))
	if v(d+-2147483648) < 18446744069414584320 {
		goto d
	}
	c = base.I32_wrap_i64(d)
e:
	b = c
	goto a
c:
	return 0
d:
	c = -1
	goto e
}
func Fn1045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, d, e, f, n, b, o, q, g, r, h i
	var k, s, t j
	_ = o
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 != 0 {
		r = Fn1040(m, l1, l0)
		a = m.M
		h = r
	} else {
		d = 8
		e = c + d
		f = 0
		n = m.G0
		b = n - 16
		m.G0 = b
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
		k = 1000000000
		o = Fn9115(m, f, k, b+d)
		a = m.M
		s = *J(p.Add(a, v(u(b))+8))
		t = base.I64_div_u_s(s, k)
		if e == f {
		} else {
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = t
		}
		m.G0 = b + 16
		base.MemoryFill(m, l1, i(0), i(48))
		q = Fn9579(m, c+8, l1)
		a = m.M
		if q != 0 {
			g = l1
		} else {
			g = 0
		}
		h = base.B2i32(g != 0)
	}
	m.G0 = c + 16
	return h
}
func Fn1050(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, k, a, l, b, n, o, q, f, g, h, j, d i
	e = 0
	k = m.G0
	a = k - 16
	m.G0 = a
	l = m.G0
	b = l - 96
	m.G0 = b
	n = Fn1045(m, l1, b+48)
	c = m.M
	if n == e {
		f = e
	} else {
		o = Fn1045(m, l0, b)
		c = m.M
		if o == 0 {
			f = e
		} else {
			q = Fn3769(m, a+12, a+8, b+48, b)
			c = m.M
			f = q
		}
	}
	m.G0 = b + 96
	if f != 0 {
		g = 1
		h = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4)))
		if 0 < h {
			d = g
		} else {
			j = *I(p.Add(c, v(u(a))+8))
			if 0 < j {
				d = g
			} else {
				d = (h | j) >> 31
			}
		}
	} else {
		d = -2
	}
	m.G0 = a + 16
	return d
}
func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	if l5 != 0 {
		if l0 == 0 {
		} else {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
		}
		if l1 == 0 {
		} else {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		}
		if l2 == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
		}
		if l3 == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
		}
		if l4 == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
		}
		return 1
	}
	return 0
}
func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var d, h, a, e, f, j, k, l, g i
	d = 0
	h = m.G0
	a = h - 32
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 1))) = b(d)
	*I(p.Add(c, v(u(a))+4)) = d
	if l0 != 0 {
		e = l0
	} else {
		e = a + 4
	}
	f = 0
	j = Fn1113(m, e, l1, l2, l3, -1, f, f, a+8, l4, l5)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if j < 1 {
		g = d
	} else {
		l = *I(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = l
	}
	m.G0 = a + 32
	return g
}
func Fn1361(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g, h, j i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if c&8 == 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, v(u(l0))+8))
	Fn3742(m, d, e<<2, 531298, 205)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
b:
	b = *I(p.Add(a, u(l0)))
	if l1 == 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+8))
	Fn3736(m, b, g<<2, 531298, 207)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
c:
	Fn3734(m, b, 531298, 209)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
}
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, d, b, r, s, t, w, x, y, z, c, h, A, j, B, e i
	var k, l, n, f, g, C, D, o i
	Fn1421(m, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	b = Fn1423(m, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	if l1 != l2 {
		goto f
	}
	s = Fn1479(m, b, l1, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	c = d
b:
	if l4 == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if h == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l4))+36)) = h + -1
h:
	return c
a:
	return 0
c:
	y = Fn1440(m, l0, b, l3, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = base.B2i32(y != 0)
	goto b
f:
	w = Fn1471(m, b, l1, l2, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = d
		goto b
	}
	goto c
d:
	goto h
g:
	A = *I(p.Add(a, v(u(l4))+24))
	j = A + -1
	*I(p.Add(a, v(u(l4))+24)) = j
	B = *I(p.Add(a, v(u(l4))+20))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(B+j<<2)), 0, 4)))
	k = *I(p.Add(a, v(u(l4))+32))
	if u(k) <= u(e) {
		goto e
	}
	l = *I(p.Add(a, v(u(l4))+12))
	n = e - k
	*I(p.Add(a, v(u(l4))+12)) = l + n
	f = n
	g = (l + -1) & 15
i:
	if f == 0 {
		goto e
	}
	if g != 0 {
		goto j
	}
	C = *I(p.Add(a, v(u(l4))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = D
	o = 15
k:
	f = f + 1
	g = o
	goto i
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = e
	goto d
j:
	o = g + -1
	goto k
}
func Fn1506(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f, g, h, j, k i
	if l0 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3734(m, d, 526937, 146)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	c = *I(p.Add(a, v(u(l0))+8))
	Fn3461(m, c, 426, 427, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	Fn3459(m, g, 428)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+8))
	Fn3453(m, j)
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
func Fn1590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, c, b, h, j, e i
	if l0 == 0 {
		return 0
	}
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17636748, 4)))
	g = *I(p.Add(a, k[0]))
	c = g
	b = d
a:
	if f == b {
		e = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = Fn9471(m, h, l0)
	a = m.M
	if j != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	e = 1
b:
	return e
c:
	c = c + 12
	b = b + 1
	goto a
}
func Fn1951(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, c, k, l, n, o, q, r, d i
	e = Fn1365(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = e
	g = Fn1365(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = g
	b = Fn1365(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = b
	c = *I(p.Add(a, v(u(l0))+40))
	if c == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+68))
	if k == 0 {
		goto b
	}
	if b != 0 {
		d = 1
		goto c
	}
b:
	Fn1363(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+68))
	Fn1363(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+72))
	Fn1363(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
c:
	return d
a:
	return 0
}
func Fn1959(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, c, k, l, n, o, q, r, d i
	e = Fn1365(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	g = Fn1365(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = g
	b = Fn1365(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	c = *I(p.Add(a, v(u(l0))+8))
	if c == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+12))
	if k == 0 {
		goto b
	}
	if b != 0 {
		d = 1
		goto c
	}
b:
	Fn1363(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	Fn1363(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+16))
	Fn1363(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
c:
	return d
a:
	return 0
}
func Fn2255(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, e, 520617, 77)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn3742(m, g, h, 520617, 81)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn3734(m, l0, 520617, 83)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn2267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, s, b, q, c, d, e, f, g, t, w, r i
	var h i
	j = -2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k == 0 {
		h = j
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		if l == 0 {
			h = j
		} else {
			n = 9
			o = 32
			s = *I(p.Add(a, v(u(l0))+8))
			b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			if b == 1034 {
				c = o
			} else {
				if b == 1087 {
					c = o
				} else {
					if b == 1035 {
						q = 56
					} else {
						q = 57
					}
					c = q
				}
			}
			d = k + n
			e = l + n
			f = c
			g = 0
			for {
				if f == 0 {
					break
				}
				t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
				w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
				r = 1
				d = d + r
				e = e + r
				f = f + -1
				g = t ^ w | g
				continue
				break
			}
			h = base.B2i32(g&255 == 0)
		}
	}
	return h
}
func Fn2364(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, e, 527519, 70)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn4415(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	Fn3930(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, l0, 527519, 74)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn2868(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, e, 527483, 70)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn4415(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	Fn3930(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, l0, 527483, 74)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, j, k, l, e i
	f = m.G0
	a = f - 64
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l7)), 64, 4)))
	if c != 0 {
		goto b
	}
	d = 0
c:
	h = Fn4148(m, a, 50, l4, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h < 1 {
		e = 0
		goto d
	}
	k = Fn3299(m, l0, l1, l2, l3, a, l5, l6, l7, d, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
d:
	m.G0 = a + 64
	return e
b:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = g
	goto c
a:
	return 0
}
func Fn3313(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, c, j, d i
	if l0 == 0 {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e&6 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 526252, 20, 320809)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 147, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return -2
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if c == 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j != 116 {
		d = -1
		goto e
	}
d:
	d = 1
e:
	return d
a:
	return 0
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, N, w, l, b, O, c, x, y, d, z, A, P, B, Q i
	var C, e, n, D, o, f, R, g, E, F, h, G, H, S, J, T i
	var K, j, q, L, U, r i
	_ = N
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = s
	t = 64
	if l0 == s {
		r = t
		goto d
	}
	if l1 == 0 {
		r = t
		goto d
	}
	N = 9391864
	if l1 == 0 {
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l != 0 {
		goto i
	}
	b = 1
j:
	O = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if l != O {
		e = b
		goto a
	}
	c = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, k[1]))
	if x < c {
		e = b
		goto a
	}
	if l != 0 {
		goto k
	}
	y = -1
l:
	if c < x {
		goto e
	}
	d = c<<2 + -4
	z = c + 1
m:
	A = z + -1
	if 1 <= A {
		goto n
	}
	n = 0
f:
	if 0 <= n {
		goto o
	}
	L = 16
p:
	U = *I(p.Add(a, u(l2)))
	r = U | L
d:
	*I(p.Add(a, u(l2))) = r
	return 0
o:
	if l1 == 0 {
		goto q
	}
	if l0 != 0 {
		goto r
	}
q:
	if l1 != 0 {
		goto s
	}
	D = base.B2i32(l0 != 0)
t:
	q = D
g:
	if 0 <= q {
		goto u
	}
	return 1
h:
	if l1 != 0 {
		goto v
	}
	w = 1
w:
	n = w
	goto f
v:
	w = -1
	goto w
i:
	b = -1
	goto j
a:
	n = e
	goto f
k:
	y = 1
	goto l
e:
	e = y
	goto a
n:
	P = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(P+d)), 0, 4)))
	Q = *I(p.Add(a, k[2]))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Q+d)), 0, 4)))
	if u(C) < u(B) {
		e = b
		goto a
	}
	if u(C) <= u(B) {
		d = d + -4
		z = A
		goto m
	}
	goto e
u:
	L = 32
	goto p
r:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if o != 0 {
		goto x
	}
	f = 1
y:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if o != R {
		j = f
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+4))
	E = *I(p.Add(a, v(u(l0))+4))
	if E < g {
		j = f
		goto b
	}
	if o != 0 {
		goto z
	}
	F = -1
A:
	if g < E {
		goto c
	}
	h = g<<2 + -4
	G = g + 1
B:
	H = G + -1
	if 1 <= H {
		goto C
	}
	q = 0
	goto g
s:
	D = -1
	goto t
x:
	f = -1
	goto y
b:
	q = j
	goto g
z:
	F = 1
	goto A
c:
	j = F
	goto b
C:
	S = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(S+h)), 0, 4)))
	T = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(T+h)), 0, 4)))
	if u(K) < u(J) {
		j = f
		goto b
	}
	if u(K) <= u(J) {
		h = h + -4
		G = H
		goto B
	}
	goto c
	goto c
}
func Fn3513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, j, k, d i
	if l4 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 528050, 92, 266520)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 15, 786690, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	c = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = c
	if l2 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if h == 0 {
		d = c
		goto d
	}
c:
	j = Fn3965(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = base.B2i32(j != 0)
d:
	return d
a:
	return 0
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, n, o, q, d, j, r, s, e, k, t, w, f, l, x i
	var y, g i
	if l1 != 6 {
		g = -1
		goto a
	}
	h = 0
	c = Fn2814(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if c < 0 {
		g = h
		goto a
	}
	o = Fn4482(m, l3, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o < 1 {
		g = h
		goto a
	}
	d = 0
d:
	if d == 8 {
		goto e
	}
	j = l3 + d
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 9506672, 1))))
	*B(p.Add(a, u(j))) = b(s)
	d = d + 1
	goto d
a:
	return g
c:
	return 0
e:
	if u(c) < 16 {
		goto b
	}
	e = 0
f:
	if e == 8 {
		goto g
	}
	k = l3 + 8 + e
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 9506672, 1))))
	*B(p.Add(a, u(k))) = b(w)
	e = e + 1
	goto f
b:
	g = 1
	goto a
g:
	if u(c) < 24 {
		goto b
	}
	f = 0
h:
	if f == 8 {
		goto b
	}
	l = l3 + 16 + f
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 9506672, 1))))
	*B(p.Add(a, u(l))) = b(y)
	f = f + 1
	goto h
	goto b
}
func Fn3882(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	if l0 == 0 {
		goto b
	}
	b = l0 + -16
c:
	c = b + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if d != 0 {
		b = c
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e != 127 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	Fn3742(m, f, g, 524472, 233)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	Fn3734(m, l0, 524472, 234)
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
func Fn3893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, c i
	d = m.G0
	a = d - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	base.MemoryCopy(m, a, i(9514464), i(40))
	*I(p.Add(b, v(u(a))+8)) = l4
	e = Fn3891(m, l0, l1, a+44, a, l2, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *I(p.Add(b, v(u(a))+44))
	m.G0 = a + 48
	if e != 0 {
		c = g
	} else {
		c = -1
	}
	return c
}
func Fn3946(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, n, d, k, l, b, e, f, g, o, q, r, c, s, t i
	var w, x i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if j != 0 {
		goto b
	}
	d = -1
c:
	k = 0
	if k < d {
		goto d
	}
	l = k
e:
	b = 0
	e = 1
f:
	if l == b {
		goto g
	}
	f = *I(p.Add(a, v(u(h))+8))
	g = 0
	if f == g {
		c = g
		goto a
	}
	if b < 0 {
		c = g
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if o <= b {
		c = 0
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+b<<2)), 0, 4)))
	c = r
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	t = *I(p.Add(a, v(u(c))+4))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	b = b + 1
	e = w & e
	goto f
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	d = n
	goto c
d:
	l = d
	goto e
g:
	return e
h:
	return 0
}
func Fn4116(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, f, C, s, c, g, h, D, E, F, d, G, H, J, K, l i
	var n, t, b, o, e, q, w, x, y, L, r, z, N i
	A = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17638408, 4)))
	if f == A {
		goto c
	}
	if f != 0 {
		goto d
	}
	s = -1
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if s <= c {
		goto c
	}
	g = 0
	h = *I(p.Add(a, k[3]))
	if h == g {
		d = g
		goto a
	}
	if c < 0 {
		d = g
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if D <= c {
		d = 0
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+c<<2)), 0, 4)))
	d = F
a:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	z = J
g:
	N = *I(p.Add(a, u(l0)))
	return N ^ z
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = 0
	if l == n {
		r = n
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if t == 0 {
		r = n
		goto b
	}
	b = 0
	o = l + 1
	e = t
	q = 256
h:
	if e&255 == 0 {
		goto i
	}
	w = e & 223
	x = (i(u(w)>>2) ^ e) & 15
	y = q | base.I32_extend8_s(w)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	b = i(j(b<<(uint(x)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(b))>>(uint(base.I64_extend_i32_u(32-x))%64))))) ^ y*y
	o = o + 1
	e = L
	q = q + 256
	goto h
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = C
	goto e
f:
	return 0
j:
	z = r
	goto g
b:
	goto j
i:
	r = i(u(b)>>16) ^ b
	goto b
}
func Fn4182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, f, h, e, j, c, k, l, n, o, q i
	b = Fn2898(m, l1, 134, 865851, 257349, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	if b == d {
		e = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if f == 0 {
		e = d
		goto b
	}
	h = Fn4797(m, f)
	a = m.M
	e = h
b:
	if e != 0 {
		goto c
	}
	Fn2885(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	k = Fn4205(m, 1222, 757425, l0, l1, c, c, c, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
c:
	n = Fn2849(m, b, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2885(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return n
	}
a:
	return 0
}
func Fn4299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j, k, l, n i
	switch l0 + -10 {
	case 0:
		goto e
	case 1, 3:
		goto f
	case 2:
		goto c
	default:
	}
d:
	return 1
a:
	return 0
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	l = Fn4325(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l < 1 {
		goto a
	}
	goto d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = Fn4322(m, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = b
	if b == 0 {
		goto a
	}
	goto d
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = Fn4341(m, l3+8, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d < 1 {
		goto a
	}
	goto c
b:
	return 0
}
func Fn4370(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, d, h, e, j, k i
	b = Fn3731(m, 24, 520256, 247)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	c = Fn4354(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	if c == 0 {
		goto c
	}
	d = Fn4025(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	if d == 0 {
		goto c
	}
	e = Fn4025(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	if e == 0 {
		goto c
	}
	return b
b:
	return 0
a:
	return 0
c:
	Fn4371(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, k, l, d i
	_ = l
	e = m.G0
	b = e - 16
	m.G0 = b
	if l0 != 0 {
		goto a
	}
	c = 0
b:
	if c != 0 {
		goto c
	}
	d = 0
d:
	m.G0 = b + 16
	return d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn4360(m, h, 1288, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = Fn4028(m, k)
	a = m.M
f:
	d = 1
	goto d
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = Fn4027(m, f)
	a = m.M
	c = g
	goto b
e:
	return 0
}
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, c i
	d = 0
	b = Fn4476(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	if l1 != 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn3734(m, f, 531579, 1108)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+12)) = 0
c:
	c = 1
b:
	return c
a:
	return 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h == l1 {
		goto c
	}
	j = Fn3957(m, l1)
	a = m.M
	k = Fn4496(m, b, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = l1
	goto c
}
func Fn4505(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	if l0 == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, v(u(l0))+12))
	if e == 0 {
		goto d
	}
	Fn3742(m, c, b, 526336, 100)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn3734(m, l0, 526336, 105)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	return
d:
	Fn3736(m, c, b, 526336, 102)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
}
func Fn4726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var b, c, d, e, f, g, h, j, k, l, n, a i
	b = 0
	c = Fn1439(m, l5, l1, 9391864)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn1439(m, l6, l2, 9391864)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		a = b
		goto b
	}
	g = Fn1471(m, l7, l5, l6, l0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		a = b
		goto b
	}
	j = Fn1454(m, l4, l5, l6, l0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		a = b
		goto b
	}
	l = Fn1434(m, l3, 0, l7, l4, l0)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	a = base.B2i32(l != 0)
b:
	return a
a:
	return 0
}
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var q, a, k, l, r, e, h, n, f, g, c, s, o, d, j, t i
	var w, x i
	_ = t
	q = m.G0
	a = q - 96
	m.G0 = a
	base.MemoryFill(m, a+20, i(0), i(76))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = -1009589776
	*J(p.Add(b, v(u(a))+8)) = 1167088121787636990
	*J(p.Add(b, u(a))) = -1167088121787636991
	if l1 == 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
	l = k + l1<<3
	*I(p.Add(b, v(u(a))+20)) = l
	r = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	*I(p.Add(b, v(u(a))+24)) = r + base.B2i32(u(l) < u(k)) + i(u(l1)>>29)
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4)))
	if e == 0 {
		g = l0
		c = l1
		goto c
	}
	h = a + 28
	n = h + e
	if u(e+l1|l1) < 64 {
		goto d
	}
	f = 64 - e
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, n, l0, f)
e:
	Fn4741(m, a, h, 1)
	b = m.M
	base.MemoryFill(m, h, i(0), i(68))
	g = l0 + f
	c = l1 - f
c:
	if 64 <= u(c) {
		goto f
	}
	o = g
	d = c
g:
	if d == 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+92)) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, a+28, o, d)
a:
	if l2 != 0 {
		goto h
	}
	j = 17638512
i:
	t = Fn4743(m, j, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn3737(m, a, 96)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.G0 = a + 96
	return j
f:
	Fn4741(m, a, g, i(u(c)>>6))
	b = m.M
	o = g + c&-64
	d = c & 63
	goto g
d:
	if l1 == 0 {
		goto j
	}
	base.MemoryCopy(m, n, l0, l1)
j:
	s = *I(p.Add(b, v(u(a))+92))
	*I(p.Add(b, v(u(a))+92)) = s + l1
	goto a
h:
	j = l2
	goto i
b:
	return 0
}
func Fn4786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, b, d, q, r, s, e, t, j, k, l, w, n i
	var o i
	if l0 == 0 {
		return 0
	}
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c < f {
		goto a
	}
	g = c
b:
	h = 0
	b = h
	d = h
c:
	if g == b {
		o = c
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 4)))
	if r != l1 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	e = s + b<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, u(l0)))
	k = j + -1
	if b == k {
		n = k
		goto f
	}
	l = (j + (b ^ -1)) << 2
	if l == 0 {
		goto g
	}
	base.MemoryCopy(m, e, e+4, l)
g:
	w = *I(p.Add(a, u(l0)))
	n = w + -1
f:
	*I(p.Add(a, u(l0))) = n
	o = t
d:
	return o
a:
	g = f
	goto b
e:
	b = b + 1
	d = d + 4
	goto c
}
func Fn5220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if b&4 == 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 1))))
	if f&2 == 0 {
		goto a
	}
c:
	if l2 == 0 {
		goto d
	}
	c = Fn5215(m, l1)
	a = m.M
	if c == 0 {
		d = c
		goto b
	}
	if c != 5 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	e = i(u(g)>>2) & 1
f:
	return e
a:
	return 0
d:
	if b&2 == 0 {
		goto g
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 1))))
	if h&136 == 0 {
		goto a
	}
g:
	if b&8 == 0 {
		goto h
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 1))))
	if j&128 == 0 {
		goto a
	}
h:
	return 1
b:
	e = d
	goto f
e:
	d = 1
	goto b
}
func Fn5222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if b&4 == 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 1))))
	if f&17 == 0 {
		goto a
	}
c:
	if l2 == 0 {
		goto d
	}
	c = Fn5215(m, l1)
	a = m.M
	if c == 0 {
		d = c
		goto b
	}
	if c != 5 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	e = i(u(g)>>2) & 1
f:
	return e
a:
	return 0
d:
	if b&8 == 0 {
		goto g
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 1))))
	if h&64 == 0 {
		goto a
	}
g:
	if b&2 == 0 {
		goto h
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 1))))
	if j&168 == 0 {
		goto a
	}
h:
	return 1
b:
	e = d
	goto f
e:
	d = 1
	goto b
}
func Fn5709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, k, d, l, n i
	var o j
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if e != 0 {
		goto a
	}
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4))), base.Ui32(i(1))))
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c != 0 {
		goto c
	}
	d = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	o = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = o
	return 1
e:
	return 0
f:
	l = *I(p.Add(a, v(u(l1))+4))
	Fn2711(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto e
c:
	g = Fn2429(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto f
	}
	k = *I(p.Add(a, v(u(l1))+8))
	d = k
	goto d
b:
	return 0
}
func Fn5715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, k, d, l, n i
	var o j
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if e != 0 {
		goto a
	}
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4))), base.Ui32(i(1))))
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c != 0 {
		goto c
	}
	d = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	o = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = o
	return 1
e:
	return 0
f:
	l = *I(p.Add(a, v(u(l1))+4))
	Fn2603(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto e
c:
	g = Fn2429(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto f
	}
	k = *I(p.Add(a, v(u(l1))+8))
	d = k
	goto d
b:
	return 0
}
func Fn6090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c i
	if u(l5) <= u(l3) {
		goto c
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 525803, 395, 232580)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 106, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	g = Fn6088(m, l0, l1, l2, l4, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l5
	c = 1
	goto b
a:
	return 0
}
func Fn6197(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	var h j
	_ = f
	b = Fn3731(m, 400, 521562, 696)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b == 0 {
		c = 0
	} else {
		e = Fn4761(m, b, 31, 128)
		a = m.M
		if e == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = -1
		f = 0
		h = *J(p.Add(a, base.MemoryEA(m, 0, 9640340, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 8))) = h
		g = *I(p.Add(a, base.MemoryEA(m, 0, 9640348, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+392)), 0, 4))) = g
		c = b
	}
	return c
}
func Fn6205(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	var h j
	_ = f
	b = Fn3731(m, 400, 521562, 698)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b == 0 {
		c = 0
	} else {
		e = Fn4761(m, b, 31, 256)
		a = m.M
		if e == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = -1
		f = 0
		h = *J(p.Add(a, base.MemoryEA(m, 0, 9640340, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 8))) = h
		g = *I(p.Add(a, base.MemoryEA(m, 0, 9640348, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+392)), 0, 4))) = g
		c = b
	}
	return c
}
func Fn6596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, j i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 790, 236589)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 786690, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = Fn3750(m, l0+9, g, 520283, 794)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	j = *I(p.Add(a, v(u(l0))+72))
	return j
}
func Fn6898(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	c = *I(p.Add(a, u(l0)))
	Fn3067(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn5714(m, l0+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	Fn3736(m, f, g, 528950, 64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+156))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	Fn3736(m, j, k, 528950, 65)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3737(m, l0, 172)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*I(p.Add(a, v(u(l0))+148)) = b
		return
	}
a:
	return
}
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var f, a, c, d, g, h i
	f = m.G0
	a = f - 16
	m.G0 = a
	*I(p.Add(e, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	c = l2
	d = a + 12 | 3
	for {
		if c == 0 {
			break
		}
		*B(p.Add(e, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
		c = i(u(c) >> 8)
		d = d + -1
		continue
		break
	}
	g = Fn6989(m, l0, l1, a+12, 4)
	e = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 16
	return g
}
func Fn7352(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn2714(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn2714(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn2714(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn2711(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn2711(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3742(m, b, 144, 524063, 669)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	Fn7345(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn7353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, f, n, d, o, q, e, g, h, r, j, k, s, t, l i
	if l1 == 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	f = c + 28
	base.MemoryFill(m, f, i(0), i(48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = 0
	o = Fn2723(m, n, d, d, f, d, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		l = 0
		goto b
	}
	e = 0
	g = 1
c:
	h = c + 75 + e
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	j = g + r
	*B(p.Add(a, u(h))) = b(j)
	k = e + -1
	if k != -16 {
		e = k
		g = i(u(j) >> 8)
		goto c
	}
	s = Fn7369(m, l0, l1, l2, l5, l6, l3, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = s
b:
	return l
a:
	return 0
}
func Fn7377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, g, h, e, j, c, f, k, l, n, o, q, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn2608(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = Fn2607(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = e
	c = 0
	if e == c {
		d = c
		goto b
	}
	f = b + 20
	k = Fn7391(m, l0, f, 255, l1, l2, l3, l4, l5, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = c
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+132))
	o = Fn7392(m, l0, b+131, f, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
b:
	return d
a:
	return 0
}
func Fn8231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, l, c, e, f, g, d, b, n, o, q, r, s, h i
	_ = s
	j = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if l1 == j {
	} else {
		if l1 == -1 {
			f = 17643464
		} else {
			f = l1
		}
		*I(p.Add(a, k[4])) = f
	}
	g = -1
	if e != 0 {
		d = e
	} else {
		d = g
	}
	if d == 17643464 {
		b = g
	} else {
		b = d
	}
	n = *I(p.Add(a, v(u(c))+12))
	o = Fn9447(m, l0, l2, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if b == 0 {
	} else {
		r = 0
		s = *I(p.Add(a, k[4]))
		if b == r {
		} else {
			if b == -1 {
				h = 17643464
			} else {
				h = b
			}
			*I(p.Add(a, k[4])) = h
		}
	}
	m.G0 = c + 16
	return o
}
func Fn8261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, l, c, e, f, g, d, b, n, o, q, r, s, h i
	_ = s
	j = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16))) = l4
	e = *I(p.Add(a, base.MemoryEA32(m, 0, 17643488, 17643492)))
	if l2 == j {
	} else {
		if l2 == -1 {
			f = 17643464
		} else {
			f = l2
		}
		*I(p.Add(a, k[4])) = f
	}
	g = -1
	if e != 0 {
		d = e
	} else {
		d = g
	}
	if d == 17643464 {
		b = g
	} else {
		b = d
	}
	n = *I(p.Add(a, v(u(c))+12))
	o = Fn9444(m, l0, l1, l3, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if b == 0 {
	} else {
		r = 0
		s = *I(p.Add(a, k[4]))
		if b == r {
		} else {
			if b == -1 {
				h = 17643464
			} else {
				h = b
			}
			*I(p.Add(a, k[4])) = h
		}
	}
	m.G0 = c + 16
	return o
}
func Fn8869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, j, c, d, e, b, k, f, l, n, o i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if g == -1 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, v(u(l1))+12))
	e = h
	b = j
b:
	if u(e) <= u(b) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k+b<<2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
c:
	return
a:
	c = 0
	*I(p.Add(a, v(u(l1))+12)) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l1))+16)) = d
	e = d
	b = c
	goto b
d:
	return
}
func Fn8870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, j, c, d, e, b, k, f, l, n, o i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if g == -1 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, v(u(l1))+12))
	e = h
	b = j
b:
	if u(e) <= u(b) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k+b<<2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
c:
	return
a:
	c = 0
	*I(p.Add(a, v(u(l1))+12)) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l1))+16)) = d
	e = d
	b = c
	goto b
d:
	return
}
func Fn9030(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, d, j, k, l, n i
	_, _ = j, l
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = f + 2
	g = Fn9025(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = l0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	j = Fn9386(m, d, 1558090, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9376(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn9301(m *base.Module, l0 int32) {
	var l u
	a := m.M
	var c, g, f, j, n, d, b, k, o, q, e, r, s i
	_ = s
	c = l0
	g = 0
	for {
		f = g + 1
		j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		if j != 0 {
			c = j
			g = f
			continue
		}
		break
		break
	}
	n = i(*T(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 2))))
	d = c + (0-n)*80
	b = d + 64
	Fn9501(m, b)
	a = m.M
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 70, 2))))
	o = k - f
	*H(p.Add(a, v(u(d))+70)) = h(o)
	if k != f&65535 {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if -1 < q {
		} else {
			for {
				l++
				if l&16383 == 0 {
					base.SpinRelax()
				}
				e = *I(p.Add(a, u(b)))
				r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(e), base.Ui32(e+2147483647)))
				if e != r {
					continue
				}
				break
				break
			}
			if e == -2147483647 {
			} else {
				s = Fn9368(m, b, 1)
				a = m.M
			}
		}
		return
	}
	Fn9058(m, d)
	a = m.M
	return
}
func Fn9447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 144
	m.G0 = a
	base.MemoryFill(m, a+8, i(0), i(136))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 80, 4))) = -1
	*I(p.Add(b, v(u(a))+48)) = l0
	*I(p.Add(b, v(u(a))+36)) = 4189
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = l0
	d = Fn9443(m, a+8, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 144
	return d
}
func Fn9483(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var y, Q, g, z, A, h, R, j, C, D, k, S, l, E, F, G i
	var n, T, H, c, a, b, U, o, s, V, J, K, L, t, w, q i
	var e, f, r, N, W, O, x, P i
	y = 0
	if l0&3 == y {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	Q = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if Q != 0 {
		goto f
	}
	e = l0
	f = l1
b:
	r = e
	N = f
g:
	W = i(*B(p.Add(d, base.MemoryEA(m, v(u(r)), 0, 1))))
	if W != 0 {
		goto h
	}
	x = r
i:
	if x != 0 {
		goto j
	}
	P = l1
k:
	return P
c:
	x = 0
	goto i
a:
	if c == 0 {
		goto c
	}
	U = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if U == 0 {
		w = a
		q = b
		goto e
	}
	if u(b) < 4 {
		w = a
		q = b
		goto e
	}
	o = a
	s = b
l:
	V = *I(p.Add(d, base.MemoryEA(m, v(u(o)), 0, 4)))
	J = V ^ 0
	K = -2139062144
	if (16843008-J|J)&K != K {
		e = o
		f = s
		goto b
	}
	L = o + 4
	t = s + -4
	if 3 < u(t) {
		o = L
		s = t
		goto l
	}
	w = L
	q = t
e:
	if q == 0 {
		goto c
	}
	e = w
	f = q
	goto b
d:
	c = base.B2i32(l1 != y)
	a = l0
	b = l1
	goto a
f:
	g = l1 + -1
	z = 0
	A = base.B2i32(g != z)
	h = l0 + 1
	if h&3 == z {
		c = A
		a = h
		b = g
		goto a
	}
	if g == 0 {
		c = A
		a = h
		b = g
		goto a
	}
	R = i(*B(p.Add(d, base.MemoryEA(m, v(u(h)), 0, 1))))
	if R == 0 {
		e = h
		f = g
		goto b
	}
	j = l1 + -2
	C = 0
	D = base.B2i32(j != C)
	k = l0 + 2
	if k&3 == C {
		c = D
		a = k
		b = j
		goto a
	}
	if j == 0 {
		c = D
		a = k
		b = j
		goto a
	}
	S = i(*B(p.Add(d, base.MemoryEA(m, v(u(k)), 0, 1))))
	if S == 0 {
		e = k
		f = j
		goto b
	}
	l = l1 + -3
	E = 0
	F = base.B2i32(l != E)
	G = 3
	n = l0 + G
	if n&G == E {
		c = F
		a = n
		b = l
		goto a
	}
	if l == 0 {
		c = F
		a = n
		b = l
		goto a
	}
	T = i(*B(p.Add(d, base.MemoryEA(m, v(u(n)), 0, 1))))
	if T == 0 {
		e = n
		f = l
		goto b
	}
	H = l1 + -4
	c = base.B2i32(H != 0)
	a = l0 + 4
	b = H
	goto a
h:
	O = N + -1
	if O != 0 {
		r = r + 1
		N = O
		goto g
	}
	goto c
j:
	P = x - l0
	goto k
}
func Fn9545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, h, f i
	var c, k, l, n j
	g = m.G0
	b = g - 32
	f = 16
	d = b + f
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = c
	e = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	k = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = k
	l = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = l
	n = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = n
	if l1 == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		*I(p.Add(a, u(l0))) = h
	}
	return 0
}
func Fn9562(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var c, n, g, d, h, f, o, q, r, e, s, j, t, k i
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = 0
	d = c & 2147483647
	if d == 1 {
		goto e
	}
	h = c + -1
f:
	if d == 2147483647 {
		goto g
	}
	f = h
h:
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != o {
		goto d
	}
	if f != 0 {
		goto b
	}
	if n != 0 {
		goto i
	}
	if -1 < c {
		goto b
	}
i:
	q = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(q)
	if d == 2147483647 {
		goto j
	}
	if d < 1 {
		goto c
	}
	j = d
k:
	t = Fn9158(m, l0, e+15)
	a = m.M
	if t != 0 {
		goto a
	}
	k = j + -1
	if k == 0 {
		goto c
	}
	j = k
	goto k
e:
	h = g
	goto f
g:
	f = g
	goto h
b:
	return 0
a:
	m.G0 = e + 16
	goto b
c:
	goto a
j:
	s = Fn9159(m, l0, e+15)
	a = m.M
	if s == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn9647(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, f, a, g, d, h, j, b i
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	if l0&15 != 0 {
		b = c
		goto a
	}
	g = m.G1
	d = *I(p.Add(e, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	if d == 0 {
		b = c
		goto a
	}
	h = Fn16390(m, d, 80000, a+15)
	e = m.M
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
func Fn9723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g i
	var h j
	_, _ = f, g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 4
	b = 17707080
	d = i(*B(p.Add(a, base.MemoryEA(m, 17707080, 0, 1))))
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
	h = *J(p.Add(a, base.MemoryEA(m, 0, 17704328, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = h
	g = Fn9550(m, 17707080)
	a = m.M
	return 0
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k i
	var l j
	_ = h
	d = m.G0
	b = d - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 5
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1764, 4)))
	l = j(*U(p.Add(a, base.MemoryEA(m, 0, 17823756, 4))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i, i, j))(m, c, b+8, l)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn65685(m, b+8, l2, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 48
		return 0
	}
a:
	return 0
}
func Fn9813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, h, j, e, k, l, f, n, g i
	d = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(h) <= u(c) {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 1
	j = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(j+c)), 0, 1))) = b(d)
b:
	g = 0
c:
	return g
a:
	e = 1
	k = Fn28752(m, l0, c+e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k != 0 {
		g = e
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = f + 1
	n = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 1))) = b(d)
	goto b
d:
	return 0
}
func Fn9897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, d, b, k, l, e, n, o, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		d = c
		goto a
	}
	g = Fn9899(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		f = 1
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+4))
	d = j
a:
	b = d + -1
	*I(p.Add(a, v(u(l0))+4)) = b
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(e)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<(uint(e)%32))), 0, 4))) = o
	f = 0
c:
	return f
b:
	return 0
}
func Fn10037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, b, d, j, e, k, l, n, o, f, q, g, r i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 0 {
		goto a
	}
	c = 0
	b = c
	d = c
b:
	j = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	f = m.T0[o].(func(*base.Module, i, i) i)(m, e, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if f != 0 {
		goto d
	}
	g = d + 1
	r = *I(p.Add(a, v(u(l0))+8))
	if !(u(r) <= u(g)) {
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
func Fn10084(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var e, g, r, h, b f
	var s j
	var k, l, c, n, t, w, x, o, q i
	e = f(1)
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	if s&l2 == 0 {
		b = e
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l == 0 {
		b = e
		goto a
	}
	c = l
	g = f(1)
	n = k
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 164, 4)))
	r = m.T0[w].(func(*base.Module, i, i, j, j, i, d) f)(m, c, l1, l2, l3, l4, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	h = base.F32_mul(g, r)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q != 0 {
		c = q
		g = h
		n = o
		goto b
	}
	b = h
a:
	return b
c:
	return f(0)
}
func Fn10682(m *base.Module, l0 int32) float64 {
	c := m.M
	var e, f, a, g, h, j, k i
	var l d
	_ = j
	e = 0
	f = m.G0
	a = f - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4))) = e
	*I(p.Add(c, v(u(a))+16)) = a + 20
	*I(p.Add(c, v(u(a))+8)) = 9
	*B(p.Add(c, v(u(a))+12)) = b(e)
	*J(p.Add(c, u(a))) = 1
	g = Fn10683(m, l0, a)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn52025(m, g, a+56)
	c = m.M
	k = m.ExcPending
	if k == 0 {
		l = *D(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 8)))
		m.G0 = a + 64
		return l
	}
a:
	return d(0)
}
func Fn10748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, f, j, c, d, k, g, l, n i
	if l2 == 0 {
	} else {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
		e = 8
		if u(l2) < u(e) {
			f = l2
		} else {
			f = e
		}
		j = *I(p.Add(a, v(u(l0))+4))
		c = 0
		d = j + 7
		for {
			k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))) = b(k)
			g = c + 1
			if f != g {
				c = g
				d = d + -1
				continue
			}
			break
			break
		}
		if h&1 != 0 {
		} else {
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
			n = l ^ 128
			*B(p.Add(a, u(l1))) = b(n)
		}
	}
	return 8
}
func Fn10792(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o i
	var b j
	_ = n
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 408, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn65678(m, l1, l2, g, l3)
	a = m.M
	if b != -1 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 136, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn10814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, k, l, n, b i
	var o j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if e&f == 0 {
		goto a
	}
	b = 1
b:
	return b
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = 0
	n = *I(p.Add(a, v(u(l0))+4))
	o = j(*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	*J(p.Add(a, u(l1))) = o
	b = 0
	goto b
c:
	c = 1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != c {
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto a
	}
	b = c
	goto b
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))))
	if l != 0 {
		b = c
		goto b
	}
	goto a
	goto a
}
func Fn10844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, e, d, j, k, l, f, n, c, o, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		e = 0
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		e = h * 24
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	l = *I(p.Add(a, v(u(l1))+12))
	f = j*100 + k + (l+e)*10000
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	if n != 0 {
		c = 0 - f
	} else {
		c = f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	o = i(u(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(o)
	q = i(u(c) >> 8)
	*B(p.Add(a, v(u(d))+1)) = b(q)
	return 0
}
func Fn10849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, j, e, b, f, k, l, g, c i
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	h = i(*B(p.Add(a, u(l1))))
	j = i(*B(p.Add(a, v(u(l1))+1)))
	e = d&255<<16 | h | j<<8
	if d < 0 {
		b = e | -16777216
	} else {
		b = e
	}
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	k = i(*B(p.Add(a, u(l2))))
	l = i(*B(p.Add(a, v(u(l2))+1)))
	g = f&255<<16 | k | l<<8
	if f < 0 {
		c = g | -16777216
	} else {
		c = g
	}
	return base.B2i32(c < b) - base.B2i32(b < c)
}
func Fn10855(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, f, l, n, E, g, o, q, r, s, t, h, w, x i
	var F, G, J, y, K, L, z, N, O, P, Q, R, T, U, V, c j
	var k, A, e j
	var C, D d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if 6 < u(f) {
		goto b
	}
	l = i(1) << (uint(f) % 32)
	if l&6 != 0 {
		goto c
	}
	if l&24 != 0 {
		goto d
	}
	if i(1)<<(uint(f)%32)&96 != 0 {
		goto e
	}
b:
	F = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	G = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	J = j(*B(p.Add(a, u(b))))
	c = F<<32 | G<<24 | J<<40 + -140737488355328
a:
	k = 63
	A = c >> (uint(k) % 64)
	e = c ^ A - A
	C = base.F64_add(base.F64_div(base.F64_convert_i32_u(base.I32_wrap_i64(e)&16777215), d(1e+06)), base.F64_convert_i64_u(j(v(e)>>36)&1023*10000+j(v(e)>>24)&k+j(v(e)>>30)&k*100))
	if c < 0 {
		goto f
	}
	D = C
g:
	return D
e:
	P = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	Q = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	R = j(*B(p.Add(a, v(u(b))+3)))
	T = j(*B(p.Add(a, v(u(b))+2)))
	U = j(*B(p.Add(a, v(u(b))+1)))
	V = j(*B(p.Add(a, u(b))))
	c = P<<8 | Q | R<<16 | T<<24 | U<<32 | V<<40 + -140737488355328
	goto a
d:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 2))))
	t = 8
	h = (s<<(uint(t)%32) | i(u(s)>>(uint(t)%32))) & 65535
	w = base.B2i32(-1 < r) & base.B2i32(h != 0)
	if w != 0 {
		goto h
	}
	z = -8388608
i:
	N = j(*B(p.Add(a, v(u(b))+1)))
	O = j(*B(p.Add(a, v(u(b))+2)))
	if w != 0 {
		goto j
	}
	x = h
k:
	c = (z+(N<<8|O|base.I64_extend_i32_u(r)&255<<16))<<24 + base.I64_extend_i32_s(x*100)
	goto a
c:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	g = E & 255
	o = base.B2i32(-1 < n) & base.B2i32(g != 0)
	if o != 0 {
		goto l
	}
	y = -8388608
m:
	K = j(*B(p.Add(a, v(u(b))+1)))
	L = j(*B(p.Add(a, v(u(b))+2)))
	if o != 0 {
		goto n
	}
	q = g
o:
	c = (y+(K<<8|L|base.I64_extend_i32_u(n)&255<<16))<<24 + base.I64_extend_i32_s(q*10000)
	goto a
l:
	y = -8388607
	goto m
n:
	q = g | 268435200
	goto o
h:
	z = -8388607
	goto i
j:
	x = h | 1073676288
	goto k
f:
	D = base.F64_neg(C)
	goto g
}
func Fn10912(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d, k, l, n, o, q, r i
	e = m.G0
	b = e - 64
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 308, 4)))
	c = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
	d = -10
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 68, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i, j) i)(m, c, b, 64, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn10906(m, l0, b, n, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 64
		return q
	}
a:
	return 0
b:
	d = 10
	goto c
}
func Fn10954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, w, x, y, d, e, b, k, f, g, h, l, n, o, q i
	var r, j, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if c != 1 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	d = t
	e = w
c:
	if u(l3) < u(e) {
		goto d
	}
	b = e
e:
	if u(l3) < u(d) {
		goto f
	}
	k = d
g:
	if b != k {
		s = 1
		goto h
	}
	f = 0
	if b == f {
		j = f
		goto a
	}
	g = l1 + c
	h = l2 + c
	l = b
i:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if n != o {
		goto j
	}
	q = 1
	r = l + -1
	if r != 0 {
		g = g + q
		h = h + q
		l = r
		goto i
	}
	j = f
a:
	s = j
h:
	return s
b:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	d = x
	e = y
	goto c
d:
	b = l3
	goto e
f:
	k = l3
	goto g
j:
	j = n - o
	goto a
}
func Fn11057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, d, l, e, n, o, q, r, s, t, w i
	var b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != j {
		b = c
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if u(n) < u(l) {
		b = c
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	q = Fn11056(m, o, d, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
	s = Fn16375(m, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+156))
	b = base.B2i32(s == w)
b:
	return b
a:
	return 0
}
func Fn11080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, k, l, n, d, o, g, e, h, c, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if f == 0 {
		g = l1
		e = l2
	} else {
		k = *I(p.Add(a, v(u(l0))+144))
		l = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
		n = i(*B(p.Add(a, v(u(l0))+148)))
		d = -1
		o = i(u(l)>>(uint(n)%32)) & i(j(d<<(uint(f)%32))^j(d))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(o)
		g = l1 + 1
		e = l2 + d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if u(h) < u(e) {
		c = h
	} else {
		c = e
	}
	if c == 0 {
	} else {
		q = *I(p.Add(a, v(u(l0))+4))
		base.MemoryCopy(m, g, q, c)
	}
	return c + 1
}
func Fn11557(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, d, k, l, e, n, o, q i
	var f j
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
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		f = 0
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		q = base.I32_div_u_s(o+2, i(3))
		f = base.I64_extend_i32_u(q)
	}
	m.G0 = c + 48
	return f
}
func Fn11574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, j, k, l, e, f i
	c = 1
	d = Fn12006(m, l0, l1, 0, c, c, 12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if d != 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 4294967301
		*I(p.Add(a, v(u(l0))+44)) = 15078284
		j = 13
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(j)
		k = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(k)
		l = 256
		*H(p.Add(a, v(u(l0))+104)) = h(l)
		e = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
		if 1073741823 < u(e) {
			f = -1
		} else {
			f = e << 2
		}
		*I(p.Add(a, v(u(l0))+80)) = f
	}
	return d
}
func Fn12193(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, d, h, j, c, k, l, n, e, f, o, q, r, s, t i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4)))
	c = m.T0[j].(func(*base.Module, i, i) i)(m, d, l0+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		l = 1
		*B(p.Add(a, v(u(l0))+106)) = b(l)
		return 0
	}
	n = 0
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, v(u(c))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, e, f, f+o)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return base.I64_extend_i32_u(s)
	}
a:
	return 0
}
func Fn12310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, e, k, f, l, c, n, g, o, q, d, r, s, t i
	_, _ = q, s
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 932, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	if e != 0 {
		f = e
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1748, 4)))
	f = k
a:
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))) = b(l)
	c = l1 + 3128
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if n&15 != 0 {
		goto b
	}
	g = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if o == g {
		goto c
	}
b:
	q = Fn9547(m, c, 0)
	a = m.M
c:
	d = Fn12268(m, l1, l0+112, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = d
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
e:
	s = Fn9550(m, c)
	a = m.M
	t = *I(p.Add(a, v(u(l0))+120))
	return base.B2i32(t == 0)
d:
	return 0
}
func Fn12311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, j, f, k, l, b, d, n, e, o, q i
	_, _ = l, q
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	c = h + 3128
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j&15 != 0 {
		goto b
	}
	f = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if k == f {
		goto c
	}
b:
	l = Fn9547(m, c, 0)
	a = m.M
c:
	b = *I(p.Add(a, v(u(l0))+120))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
		e = b
		goto a
	}
	if d == b+48 {
		e = b
		goto a
	}
	Fn9058(m, d)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+120))
	e = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	q = Fn9550(m, o+3128)
	a = m.M
	return
}
func Fn12312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, d, j, e, k, l, c, n, o, q, r, f, s, t, w i
	_, _ = l, w
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	d = h + 3128
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if j&15 != 0 {
		goto a
	}
	e = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if k == e {
		goto b
	}
a:
	l = Fn9547(m, d, 0)
	a = m.M
b:
	c = *I(p.Add(a, v(u(l0))+120))
	n = Fn12277(m, c, l1, l2, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 2
	*I(p.Add(a, v(u(c))+32)) = l3
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if r&4096 != 0 {
		goto e
	}
	f = 3
f:
	*I(p.Add(a, v(u(c))+40)) = f
d:
	s = *I(p.Add(a, v(u(l0))+120))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	w = Fn9550(m, t+3128)
	a = m.M
	return
c:
	return
e:
	f = 1
	goto f
}
func Fn12417(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, d, h, e, k, l, n, o i
	var f, c j
	g = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = l0 + 106
	Fn12415(m, d, h, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = i(*B(p.Add(a, v(u(l0))+106)))
	if l != 0 {
		c = -1
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 4)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 1376, 8)))
		if f != -1 {
			c = f
		} else {
			o = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
			c = -1
		}
	}
	return c
}
func Fn12422(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, d, h, e, k, l, n, o i
	var f, c j
	g = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = l0 + 106
	Fn12415(m, d, h, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = i(*B(p.Add(a, v(u(l0))+106)))
	if l != 0 {
		c = -1
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 4)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 1416, 8)))
		if f != -1 {
			c = f
		} else {
			o = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
			c = -1
		}
	}
	return c
}
func Fn12424(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, d, h, e, k, l, n, o i
	var f, c j
	g = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = l0 + 106
	Fn12415(m, d, h, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = i(*B(p.Add(a, v(u(l0))+106)))
	if l != 0 {
		c = -1
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 4)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 1432, 8)))
		if f != -1 {
			c = f
		} else {
			o = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
			c = -1
		}
	}
	return c
}
func Fn12622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, k, l, n i
	var o j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if c != 2 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	o = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 1 {
		goto c
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
b:
	l = Fn13068(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
c:
	h = Fn27284(m, o, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return h
}
func Fn13110(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, j, d, k, e, l, n, f, o, q, r, s, t, b i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))))
	if g != 1 {
		b = 9
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+112))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	d = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 2 {
		b = d
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+112))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 704, 4)))
	f = m.T0[n].(func(*base.Module, i) i)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = s
b:
	return b
a:
	return 0
}
func Fn13128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, b, n, o, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	c = 1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if e != c {
		goto a
	}
	f = Fn13023(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		d = c
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 448, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 4)))
	if u(n+-15) < 2 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 400, 4)))
	*I(p.Add(a, v(u(b))+400)) = o + 1
a:
	d = 0
c:
	return d
b:
	return 0
}
func Fn13130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, k, e, l, f, n, o, q, r, s, t, w, x, y, z i
	var A, C, D, E, F, G i
	var g, K, L, N, O, P, Q, R, S j
	c = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*I(p.Add(a, u(l0))) = 9948048
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(c)
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, v(u(l0))+24)) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(l0))+32)) = L
	d = 52
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = k
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = N
	e = 64
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = l
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = O
	f = 76
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = n
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
	*I(p.Add(a, v(u(l0))+80)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	*I(p.Add(a, v(u(l0))+88)) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 2))) = h(c)
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 4))) = c
	*B(p.Add(a, v(u(l0))+98)) = b(r)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 103, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))) = b(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(t)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(x)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 107, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 109, 2))) = h(c)
	*B(p.Add(a, v(u(l0))+108)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))) = b(A)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = l0
	*I(p.Add(a, v(u(l0))+20)) = C
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 140, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 8))) = Q
	*I(p.Add(a, u(l0))) = 9927408
	D = *I(p.Add(a, v(u(l2))+112))
	*I(p.Add(a, v(u(l0))+112)) = D
	R = *J(p.Add(a, v(u(l2))+116))
	*J(p.Add(a, v(u(l0))+116)) = R
	E = i(*B(p.Add(a, v(u(l2))+124)))
	*B(p.Add(a, v(u(l0))+124)) = b(E)
	F = *I(p.Add(a, v(u(l2))+128))
	*I(p.Add(a, v(u(l0))+128)) = F
	S = *J(p.Add(a, v(u(l2))+132))
	*J(p.Add(a, v(u(l0))+132)) = S
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 148, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = G
	return l0
}
func Fn13279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k, l, n, o, q, r i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if d != 1 {
		goto b
	}
	e = Fn13797(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	return e
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c == 0 {
		goto d
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	j = g & (h ^ -1)
	*B(p.Add(a, u(c))) = b(j)
a:
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l1, l0+120)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
c:
	return 0
d:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if k != 1 {
		goto a
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(l)
	goto a
}
func Fn13804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if b == 0 {
		goto d
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c&d != 0 {
		goto a
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[k].(func(*base.Module, i, i, i))(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	return
a:
	Fn11614(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return
d:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if e != 1 {
		goto e
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))))
	if f == 0 {
		goto b
	}
	goto a
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1690, 1))))
	if h != 1 {
		goto b
	}
	goto a
c:
	return
}
func Fn13857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, j, k, l, b, n, o, e, c, f, q, g i
	d = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if h != 1 {
		b = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 304, 4)))
	b = l
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if n != 0 {
		g = d
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 304, 4)))
	if u(e) < u(b) {
		goto c
	}
	c = e
d:
	*I(p.Add(a, v(u(l0))+208)) = c
	f = Fn13858(m, l1+4, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+200)) = f
	g = base.B2i32(f == 0)
b:
	return g
c:
	c = b
	goto d
e:
	return 0
}
func Fn13949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 107374183 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 40
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn14454(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h j
	var k, c, l, d, n, o, q, r, s, t i
	e = Fn7923(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+80)) = c
	l = *I(p.Add(a, v(u(l0))+68))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = Fn7923(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 1
		*B(p.Add(a, v(u(l0))+32)) = b(t)
		g = *J(p.Add(a, v(u(l0))+40))
		*J(p.Add(a, v(u(l0))+40)) = f - e + g
		h = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = h + 1
		return q
	}
a:
	return 0
}
func Fn14592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn14607(m *base.Module, l0 int32) {
	a := m.M
	var k, e, l, n, f, g, o, h, c, d, q, r, s, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 284, 4)))
	if e == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 168, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if g == h {
		goto a
	}
	c = g
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(d))+188))
	if r != e {
		goto b
	}
	s = 0
	*B(p.Add(a, v(u(d))+172)) = b(s)
	return
a:
	return
b:
	j = *I(p.Add(a, u(c)))
	if j != h {
		c = j
		goto c
	}
	goto a
	goto a
}
func Fn14688(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, e, f, b, c, g, h, j, o, q, d i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	n = *I(p.Add(a, v(u(l0))+v(k[5])))
	if n != 0 {
		goto b
	}
	e = 16
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+e+16)), 0, 4)))
	if f == 0 {
		goto d
	}
	b = f
e:
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if h == c {
		d = c
		goto a
	}
	j = *I(p.Add(a, u(b)))
	o = m.T0[h].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o == 0 {
		d = c
		goto a
	}
	if j != 0 {
		b = j
		goto e
	}
d:
	d = 1
a:
	return d
b:
	e = 0
	goto c
f:
	return 0
}
func Fn14738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j, k, l, n, d i
	_ = h
	b = -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4))) = b
	switch l1 + -158 {
	case 0, 4:
		goto a
	case 1, 2, 3:
		d = b
		goto b
	default:
	}
	if l1 == 141 {
		goto a
	}
	if l1 != 121 {
		d = b
		goto b
	}
a:
	f = *I(p.Add(a, u(c)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 252, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, 34)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 268, 4)))
	d = n
b:
	return d
c:
	return 0
}
func Fn14768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	_ = d
	c = m.G0
	a = c - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = 155
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*I(p.Add(b, v(u(a))+24)) = 8481
	d = Fn26360(m, l0, a+24, 1, 8, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(b, v(u(a))+20))
	m.G0 = a + 32
	return f
}
func Fn14808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, g, h, d, j, k, l, n, o, q, r, s, t, b, e, f i
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 468, 4)))
	d = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, l2, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		b = d
		e = c
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 176, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l3, l4, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 472, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = n
	e = s
b:
	if b != 0 {
		goto c
	}
	f = e
d:
	return f
a:
	return 0
c:
	f = b
	goto d
}
func Fn14966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, j, k, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == e {
	} else {
		b = e
		for {
			c = b + -12
			*I(p.Add(a, v(u(l0))+8)) = c
			f = -1
			g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 1))))
			if g <= f {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				j = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				Fn9018(m, h, j&2147483647)
				a = m.M
				k = *I(p.Add(a, v(u(l0))+8))
				d = k
			} else {
				d = c
			}
			if l1 != d {
				b = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn15071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, d, e, t, b, n, o, w, q, f, g, x, h i
	var r, s, y, z, A i
	_ = t
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		k = l0 + 4
		l = k
		d = j
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			t = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = l
			} else {
				b = d
			}
			if u(e) < u(c) {
				n = 4
			} else {
				n = 0
			}
			o = *I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4)))
			if o != 0 {
				l = b
				d = o
				continue
			}
			break
			break
		}
		if b == k {
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(w) {
			} else {
				q = *I(p.Add(a, v(u(b))+4))
				if q != 0 {
					h = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if r != 0 {
							h = r
							continue
						}
						break
						break
					}
					s = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != x {
							f = g
							continue
						}
						break
						break
					}
					s = g
				}
				y = *I(p.Add(a, u(l0)))
				if y != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				*I(p.Add(a, v(u(l0))+8)) = z + -1
				A = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, A, b)
				a = m.M
				Fn9018(m, b, 24)
				a = m.M
			}
		}
	}
	return
}
func Fn15095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, d, g, h, c, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K i
	var L j
	e = l2
	f = m.G0
	d = f - 48
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	c = Fn15512(m, d+8, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(e)
	Fn15253(m, h, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	A = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < A {
		goto c
	}
	C = *I(p.Add(a, v(u(c))+24))
	D = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, C, D&2147483647)
	a = m.M
c:
	E = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < E {
		goto d
	}
	F = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, F, G&2147483647)
	a = m.M
d:
	H = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < H {
		goto e
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
e:
	m.G0 = d + 48
	return
a:
	return
b:
	n = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < o {
		goto f
	}
	q = *I(p.Add(a, v(u(c))+24))
	r = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, q, r&2147483647)
	a = m.M
f:
	s = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < s {
		goto g
	}
	t = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, t, w&2147483647)
	a = m.M
g:
	x = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < x {
		goto h
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn15107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, n, x, y, z, A, o, q, j, B, d, b, k, C, e i
	var D, r, s, f, E, l, F, t, g, G, h, H, J i
	w = m.G0
	c = w - 16
	m.G0 = c
	n = l1 + 8
	x = Fn12247(m, c+15, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn12247(m, c+14, l1+20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = 1
	q = i(u(x^z<<(uint(o)%32)) >> (uint(o) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = q
	j = Fn15495(m, l0, q, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = base.I32_popcnt(b)
	if 1 < u(k) {
		goto f
	}
	e = (b + -1) & d
c:
	if j != 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, u(l1))) = D
	*I(p.Add(a, v(u(l0))+8)) = l1
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+e<<2)), 0, 4))) = l0 + 8
	s = *I(p.Add(a, u(l1)))
	if s == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(k) {
		goto h
	}
	l = f & (b + -1)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r+l<<2)), 0, 4))) = l1
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = J + 1
	m.G0 = c + 16
	return l1
b:
	return 0
f:
	if u(d) < u(b) {
		e = d
		goto c
	}
	C = base.I32_rem_u_s(d, b)
	e = C
	goto c
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, u(l1))) = F
	*I(p.Add(a, u(j))) = l1
	t = *I(p.Add(a, u(l1)))
	if t == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(k) {
		goto i
	}
	h = g & (b + -1)
e:
	if h == e {
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+h<<2)), 0, 4))) = l1
	goto a
h:
	if u(f) < u(b) {
		l = f
		goto d
	}
	E = base.I32_rem_u_s(f, b)
	l = E
	goto d
i:
	if u(g) < u(b) {
		h = g
		goto e
	}
	G = base.I32_rem_u_s(g, b)
	h = G
	goto e
}
func Fn15360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 107374183 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 40
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn15428(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
a:
	j = Fn8959(m, l0+4)
	a = m.M
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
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
func Fn15434(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
a:
	j = Fn8959(m, l0)
	a = m.M
	return l0 + -4
b:
	m.ExcPending = 0
	m.G0 = c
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
func Fn15437(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
a:
	j = Fn8959(m, l0+-4)
	a = m.M
	return l0 + -8
b:
	m.ExcPending = 0
	m.G0 = c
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
func Fn15467(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
a:
	j = Fn8959(m, l0+4)
	a = m.M
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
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
func Fn15472(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
a:
	j = Fn8959(m, l0)
	a = m.M
	return l0 + -4
b:
	m.ExcPending = 0
	m.G0 = c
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
func Fn15475(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_ = j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
a:
	j = Fn8959(m, l0+-12)
	a = m.M
	return l0 + -16
b:
	m.ExcPending = 0
	m.G0 = c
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
func Fn15670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, d, f, g, h, k i
	var l j
	b = 0
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	*I(p.Add(a, u(l0))) = 9968728
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == b {
		goto b
	}
	d = Fn9012(m, 20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn15671(m, d, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g
b:
	return l0
c:
	k = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, d, 20)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn15793(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j i
	d = m.G0
	c = d - 16
	m.G0 = c
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if e != 1 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9969724
	f = *I(p.Add(a, u(l0)))
	Fn15035(m, f+776, c+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	j = 0
	*B(p.Add(a, v(u(l0))+8)) = b(j)
a:
	m.G0 = c + 16
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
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
func Fn15942(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, f, g, h, j, l, e, n i
	b = -24
a:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[6]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, c, d, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	e = b + 8
	if e != 0 {
		b = e
		goto a
	}
d:
	return
c:
	*I(p.Add(a, u(l0))) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[7]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = n
	goto d
b:
	return
}
func Fn15945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn16006(m *base.Module) {
	a := m.M
	var c, h, d, j, k, l, b, n, o, e, f, g, q, r, s, t i
	_, _ = k, t
	c = 17822468
	h = i(*B(p.Add(a, base.MemoryEA(m, 17822468, 0, 1))))
	if h&15 != 0 {
		goto b
	}
	d = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if j == d {
		goto c
	}
b:
	k = Fn9547(m, c, 0)
	a = m.M
c:
	l = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17822496, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if n == l {
		goto d
	}
	o = *I(p.Add(a, v(u(b))+12))
	Fn16013(m, b, o)
	a = m.M
	e = 0
	*I(p.Add(a, v(u(b))+12)) = e
	f = *I(p.Add(a, v(u(b))+4))
	if f == e {
		goto a
	}
	g = f << 2
	if g == 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	base.MemoryFill(m, q, i(0), g)
a:
	*I(p.Add(a, v(u(b))+20)) = 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17822500, 4)))
	Fn16008(m, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = Fn9550(m, 17822468)
		a = m.M
		return
	}
	return
}
func Fn16354(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, g, d, h, j, b, e i
	f = 0
	a = l1 * 112
	if u(a) < u(l1) {
		e = f
		goto a
	}
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	if u(g-d) < u(a) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + a
	b = d
d:
	if b == 0 {
		e = f
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	e = b
a:
	return e
c:
	h = Fn52150(m, l0, a)
	c = m.M
	j = m.ExcPending
	if j == 0 {
		b = h
		goto d
	}
	return 0
}
func Fn16355(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, g, d, h, j, b, e i
	f = 0
	a = l1 * 24
	if u(a) < u(l1) {
		e = f
		goto a
	}
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	if u(g-d) < u(a) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + a
	b = d
d:
	if b == 0 {
		e = f
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	e = b
a:
	return e
c:
	h = Fn52150(m, l0, a)
	c = m.M
	j = m.ExcPending
	if j == 0 {
		b = h
		goto d
	}
	return 0
}
func Fn16586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn16745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, g, j, k, l, n, c, o, q, r, s, e i
	d = Fn16663(m, l0, l3, l3, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	if 2 < u(l) {
		e = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))) = b(e)
		*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 2))) = h(e)
		return d
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1385, 1))))
	c = n ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))) = b(c)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 1))))
	q = o & c
	*B(p.Add(a, v(u(l3))+32)) = b(q)
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 33, 1))))
	s = r & c
	*B(p.Add(a, v(u(l3))+33)) = b(s)
	return d
}
func Fn16777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, k, l, n i
	var o j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if c != 2 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	o = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 1 {
		goto c
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
b:
	l = Fn13068(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
c:
	h = Fn27284(m, o, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return h
}
func Fn17201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, b, d, j, e, k, l, n, o, f, q, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if 1 <= h {
		goto a
	}
	g = 0
b:
	return g
a:
	c = 0
	b = c
	d = c
c:
	j = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 684, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, e, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = d + 1
	q = *I(p.Add(a, v(u(l0))+212))
	if f < q {
		b = b + 4
		d = f
		goto c
	}
	g = n
	goto b
d:
	return 0
}
func Fn17297(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, g, h, e, j i
	_ = f
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	*I(p.Add(a, v(u(l0))+164)) = c
	if d == c {
		goto a
	}
	f = Fn17294(m, d+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, v(u(l0))+40)))
	if h != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+36)) = e
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	j = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, j)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	return l0
b:
	return 0
}
func Fn17337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, u(l0)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 4))) = 9359917
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	*I(p.Add(b, v(u(a))+4)) = e
	*I(p.Add(b, u(a))) = d + 1
	Fn52178(m, 3141, 0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn17396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q i
	_, _, _ = c, j, o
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
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	Fn17397(m, l, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn28764(m, l2, 1411433, 7)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn17412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, j, k, c, l, n, o, q, r i
	_, _ = h, q
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	m.T0[f].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn28764(m, l2, 1476645, 12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 220, 4)))
	m.T0[n].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9813(m, l2, 41)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn17426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, g, h i
	d = m.G0
	c = d - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 9359917
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, u(c))) = 1
	Fn52178(m, 3141, 0, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(h)
	m.G0 = c + 32
	return
}
func Fn17728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, k, l, n i
	var c, o j
	_, _ = h, l
	d = m.G0
	a = Fn17736(m, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*I(p.Add(b, v(u(a))+12)) = l3
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = c
	Fn17737(m, a, l1, l1+l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return a
a:
	return 0
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	h = Fn17566(m, a+28)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn8423(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn17747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	b = Fn9012(m, 16)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
		*I(p.Add(a, u(b))) = 10037560
		*J(p.Add(a, v(u(b))+4)) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		return l0
	}
	e = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	m.T0[g].(func(*base.Module, i))(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn17811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 82595525 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*52)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 52
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn18181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, b, l, n, o, q, r, s, t, c i
	if l1 != 15060140 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
		return h
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if k == 5 {
		goto c
	}
	b = j
d:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = b
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+44))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
	t = base.I32_div_u_s(b, s)
	c = t
e:
	return c
a:
	return 0
c:
	b = 22
	goto d
}
func Fn18194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, c, h, d, j, k, e, f i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+12)) = c
		*B(p.Add(a, v(u(l0))+16)) = b(c)
		h = *I(p.Add(a, u(l0)))
		Fn9058(m, h)
		a = m.M
		*I(p.Add(a, u(l0))) = c
	}
	d = 0
	*B(p.Add(a, v(u(l0))+16)) = b(d)
	*I(p.Add(a, v(u(l0))+4)) = l3
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = j
	k = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = k + l2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if e != 0 {
		f = e - l2
	} else {
		f = d
	}
	*I(p.Add(a, v(u(l0))+12)) = f
	return
}
func Fn18237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, c, d i
	_ = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) < u(l3) {
		goto c
	}
	c = l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l3
	d = c
e:
	return d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(l3) <= u(f) {
		b = l1
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if u(g) <= u(l3) {
		goto f
	}
	b = l2
a:
	k = Fn28758(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = b
	goto d
f:
	h = Fn28750(m, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		d = 0
		goto e
	}
	b = l2
	goto a
b:
	return 0
}
func Fn18442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, j, k, l, e i
	c = 1
	d = Fn12006(m, l0, l1, 0, c, c, 15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if d != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
		*I(p.Add(a, v(u(l0))+44)) = 15060140
		g = 251
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(g)
		j = 287
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 2))) = h(j)
		k = *I(p.Add(a, base.MemoryEA(m, 88, 15060140, 4)))
		*I(p.Add(a, v(u(l0))+80)) = k << 24
		l = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
		if l&4096 != 0 {
			e = 1
		} else {
			e = 3
		}
		*I(p.Add(a, v(u(l0))+52)) = e
	}
	return d
}
func Fn18612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, j, k, b, l, n, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(6288), 4)))))
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	return 1
c:
	if l1 == 137 {
		goto d
	}
	if l1 != 120 {
		goto e
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1689, 2))) = h(j)
	return -1
a:
	return 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	m.T0[n].(func(*base.Module, i, i, i))(m, b, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18614(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, j, k, l, n, o i
	_ = l
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1697, 1))))
	if f != 1 {
		goto a
	}
	g = 0
	*B(p.Add(a, v(u(c))+1697)) = b(g)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if h != 1 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 260, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, d, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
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
func Fn18617(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, j, k, l, n, o i
	_ = l
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1697, 1))))
	if f != 1 {
		goto a
	}
	g = 0
	*B(p.Add(a, v(u(c))+1697)) = b(g)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if h != 1 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 260, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, d, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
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
func Fn18646(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, k, l, c, n, o, d, q, r, e, s, f i
	var t j
	b = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, v(u(l0))+360))
	l = *I(p.Add(a, v(u(l0))+388))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4))) = h + k - l
	c = l0 + 360
	n = Fn52085(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	t = j(*U(p.Add(a, v(u(l0))+548)))
	d = 0
	q = Fn52084(m, c, 2, t, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = b
		goto c
	}
b:
	e = 0
	Fn52178(m, 1878, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 1
c:
	return f
a:
	return 0
}
func Fn18647(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, k, l, c, n, o, d, q, r, e, s, f i
	var t j
	b = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, v(u(l0))+360))
	l = *I(p.Add(a, v(u(l0))+388))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4))) = h + k - l
	c = l0 + 360
	n = Fn52085(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	t = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4))))
	d = 0
	q = Fn52084(m, c, 1, t, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = b
		goto c
	}
b:
	e = 0
	Fn52178(m, 1878, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 1
c:
	return f
a:
	return 0
}
func Fn18679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn18795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, g, h, k, l, n, o, q i
	var r j
	d = m.G0
	c = Fn18799(m, l1, 1, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	Fn18800(m, l1, c+16, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
b:
	return
c:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if k != 1 {
		goto d
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < l {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+16))
	o = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, n, o&2147483647)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
e:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto b
d:
	if c == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn18805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, d, e, f, l, n, o, c, q, g, h i
	var r, s j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != k {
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
	l = Fn18804(m, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	g = q + c<<4
	h = 8
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = s
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn18835(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, d, e, f, l, n, o, c, q, g, h i
	var r, s j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != k {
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
	l = Fn18834(m, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	g = q + c<<4
	h = 8
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = s
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn18849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, d, e, f, l, n, o, c, q, g, h i
	var r, s j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != k {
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
	l = Fn18848(m, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	g = q + c<<4
	h = 8
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = s
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn18993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, e, f, g, l, n, o, c, q, h, j i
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
	l = Fn18992(m, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		j = d
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	h = 96
	base.MemoryCopy(m, q+c*h, l1, h)
	j = 0
e:
	return j
b:
	g = e
	goto c
d:
	return 0
}
func Fn19113(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o i
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 684, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if j&1 != 0 {
		k = 0
		*B(p.Add(a, v(u(l0))+106)) = b(k)
		return
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 680, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
}
func Fn19369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h i
	var c j
	d = m.G0
	a = d - 32
	m.G0 = a
	c = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4)))
	*J(p.Add(b, v(u(a))+8)) = c
	*J(p.Add(b, v(u(a))+16)) = 0
	g = m.T0[f].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, a+16, a+8, 0, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 32
	return g
}
func Fn20143(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, b i
	c = 0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if d != 15 {
		b = c
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 19 {
		b = c
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 9 {
		b = c
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 296, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = base.B2i32(r == 15060140)
a:
	return b
b:
	return 0
}
func Fn20274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, n, o, q, r, h, s, t, k, c, d, w, x, y, e i
	var l j
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 22 {
		e = f
		goto b
	}
	h = Fn9798(m, 168)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		e = f
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	k = *I(p.Add(a, u(l1)))
	c = Fn12990(m, h)
	a = m.M
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = l
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = k
	w = 31
	*B(p.Add(a, v(u(c))+104)) = b(w)
	x = 5
	*B(p.Add(a, v(u(c))+98)) = b(x)
	*I(p.Add(a, u(c))) = 9831892
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(y)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = t
	*I(p.Add(a, u(c))) = 10193624
	e = c
b:
	return e
a:
	return 0
}
func Fn20384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, k, l, n, e, o, b i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f != 16 {
		b = c
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if g != 15060140 {
			b = c
		} else {
			d = *I(p.Add(a, u(l1)))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if h != 0 {
				b = c
			} else {
				j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
				if j != 0 {
					b = c
				} else {
					k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
					if k&255 != 0 {
						b = c
					} else {
						l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))))
						if l&255 != 0 {
							b = c
						} else {
							n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 1))))
							e = 255
							if n&e != e {
								b = c
							} else {
								o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
								b = base.B2i32(o == 255)
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn20486(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, h, j, k, l, d, e, f, n, o, q i
	_ = o
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10212420
	b = l0 + 4
	c = 0
	Fn15023(m, b, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15023(m, b, 1, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14987(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = l0 + 124
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = e
	if f == e {
		goto c
	}
	n = Fn15014(m, f)
	a = m.M
	Fn9018(m, n, 20)
	a = m.M
c:
	o = Fn14986(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return l0
a:
	m.ExcPending = 0
	m.G0 = g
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
func Fn20626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, d, g, h, k, l, n, e i
	var o j
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if d == 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(g)
	h = *I(p.Add(a, v(u(l1))+36))
	k = Fn20625(m, h, d, l2, c+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = i(*B(p.Add(a, v(u(c))+15)))
	e = n
c:
	m.G0 = c + 16
	return e & 1
a:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1392, 8)))
	e = base.B2i32(o&base.I64_extend_i32_u(l3) != 0)
	goto c
b:
	return 0
}
func Fn20688(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var k, b, l, c, n, e, d, f, g, o, q, h i
	var r j
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	l = base.B2i32(b < 0)
	if b < 0 {
		goto a
	}
	c = b
b:
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto d
	}
	e = l0 + 8
e:
	d = e
	f = c * 80
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 220, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	if r&l1 == 0 {
		goto g
	}
	Fn28157(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
g:
	h = f + -80
	if h != 0 {
		d = d + 80
		f = h
		goto f
	}
c:
	return
a:
	c = k
	goto b
d:
	e = n
	goto e
h:
	return
}
func Fn20725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, j, k, c i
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
	if g == 0 {
		goto c
	}
	c = 1
b:
	m.G0 = b + 16
	return c
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d != 0 {
		goto d
	}
	c = 0
	goto b
a:
	return 0
d:
	j = Fn10068(m, d, l1, l0+20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn20796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, k, c, l, n, o i
	if l1 == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = Fn20697(m, l1, l0+4, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		return 1
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j == b {
		c = 0
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	c = k
b:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
}
func Fn20851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, k, c, l, n, o i
	if l1 == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = Fn20697(m, l1, l0+4, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		return 1
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j == b {
		c = 0
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	c = k
b:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
}
func Fn20865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, k, l, b, n, o, q, d i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, c+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 1
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	o = Fn26118(m, j, k, l, b, b, 2, 3, n, b, b, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = base.B2i32(o == 0)
b:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn20866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, g, h, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	*J(p.Add(a, v(u(b))+136)) = f | 65536
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = d
		g = *I(p.Add(a, u(c)))
		*I(p.Add(a, v(u(b))+148)) = g
		h = *I(p.Add(a, v(u(c))+4))
		if d != 0 {
			e = h
		} else {
			e = b + 148
		}
		*I(p.Add(a, v(u(b))+152)) = e
	} else {
		*J(p.Add(a, v(u(b))+136)) = f | 589824
	}
	return 0
}
func Fn21032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, h, j, k, c, f, d, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j != 0 {
		b = 0
		goto a
	}
	c = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f|d == 0 {
		b = c
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if l1 != 0 {
		goto c
	}
	if d != 0 {
		b = c
		goto a
	}
c:
	if f == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	if l1 != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
b:
	b = 0
a:
	return b
d:
	return 0
}
func Fn21292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 268435456 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 4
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
func Fn21323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, k, c, l, n, o i
	if l1 == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = Fn20697(m, l1, l0+4, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		return 1
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j == b {
		c = 0
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	c = k
b:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
}
func Fn21345(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, k, c, d, e, f, l, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = Fn22698(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
	if u(d) <= u(c) {
		f = c
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(d) {
		g = 0
		goto c
	}
	f = e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	Fn52178(m, 3652, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 1
c:
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn21956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, d, w i
	var b i
	c = 1
	e = Fn13023(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = c
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	h = Fn10068(m, g, l1, l0+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		b = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	l = Fn10178(m, k, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+112))
	q = *I(p.Add(a, v(u(l0))+116))
	r = i(*B(p.Add(a, v(u(l0))+120)))
	s = *I(p.Add(a, v(u(l0))+124))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	d = Fn26153(m, o, q, r, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	b = base.B2i32(d == 0)
b:
	return b
a:
	return 0
}
func Fn21964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, t, w, x, y, z, A, d, C, D, E, c, g, F, G, f i
	var k, o, K, L, q, r, s, N, O, l i
	var e j
	n = 1
	t = Fn13023(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		l = n
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	y = Fn10178(m, x, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		l = n
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = Fn9693(m, 192, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+112))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	base.MemoryFill(m, d, i(0), i(116))
	c = Fn12990(m, d)
	a = m.M
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = e
	*J(p.Add(a, v(u(c))+124)) = e
	*J(p.Add(a, v(u(c))+112)) = -8589934592
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = g
	*J(p.Add(a, v(u(c))+180)) = 25769803776
	*J(p.Add(a, v(u(c))+172)) = 4294967296
	*J(p.Add(a, v(u(c))+164)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 2))) = h(g)
	*I(p.Add(a, u(c))) = 10112556
	F = i(*B(p.Add(a, v(u(c))+111)))
	G = F | 1
	*B(p.Add(a, v(u(c))+111)) = b(G)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 524, 4)))
	*I(p.Add(a, v(u(c))+120)) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	if o == g {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 384, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4)))
	r = L
	s = K
e:
	*I(p.Add(a, v(u(f))+112)) = c
	*I(p.Add(a, v(u(c))+156)) = r
	if s != 15 {
		goto f
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 497, 1))) = b(N)
f:
	*I(p.Add(a, v(u(c))+152)) = -1
	O = 0
	*H(p.Add(a, v(u(c))+105)) = h(O)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	l = base.B2i32(d == 0)
b:
	return l
a:
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 384, 4)))
	r = q
	s = q
	goto e
}
func Fn21983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, g, h, j, k, e, l, n, o, f, q, c i
	b = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 388, 4)))
	*I(p.Add(a, v(u(d))+388)) = g + b
	h = Fn13023(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	e = l0 + 112
	l = Fn10068(m, k, l1, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = b
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	f = *I(p.Add(a, v(u(l1))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 388, 4)))
	*I(p.Add(a, v(u(f))+388)) = q + -1
	c = 0
b:
	return c
a:
	return 0
}
func Fn22092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, k, d, e, l, n, o, f i
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = Fn16390(m, h, 20000, c+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		f = 1
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 1))) = b(e)
	*I(p.Add(a, v(u(d))+244)) = e
	*B(p.Add(a, v(u(d))+302)) = b(e)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = Fn22087(m, l1, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
b:
	m.G0 = c + 16
	return f
a:
	return 0
}
func Fn22094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, k, d, e, l, n, o, f i
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = Fn16390(m, h, 20000, c+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		f = 1
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 1))) = b(e)
	*I(p.Add(a, v(u(d))+244)) = 3
	*B(p.Add(a, v(u(d))+302)) = b(e)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = Fn22087(m, l1, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
b:
	m.G0 = c + 16
	return f
a:
	return 0
}
func Fn22156(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, b, o, q, j, k, d, r, s, l, n, e i
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == c {
		e = c
		goto b
	}
	h = f
	b = g
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if q != 0 {
		goto a
	}
	j = b
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if d == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if s == 0 {
		j = k
		goto e
	}
a:
	e = 1
b:
	return e
c:
	e = c
	goto b
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n != 0 {
		h = l
		b = n
		goto d
	}
	goto c
	goto c
}
func Fn22422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, k, l, e, b, n, o, q, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c == d {
		j = 0
	} else {
		k = *I(p.Add(a, u(l1)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		e = 0
		b = c
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<2+i(u(b)>>6)&67108860)), 0, 4)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<2)), 0, 4)))
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 109, 1))))
			f = 1
			g = e + (q ^ f)
			h = b + f
			if d != h {
				e = g
				b = h
				continue
			}
			break
			break
		}
		j = g
	}
	return j
}
func Fn22663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, f, g, e, j i
	a = l2
	if 4 < u(a) {
		g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))))
		e = g & 127
		Fn22675(m, l0, 4, a+-4, e, e, a, l1)
		c = m.M
		j = m.ExcPending
		if j != 0 {
			return 0
		}
		return l0
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
	} else {
		d = a << 1
		if d == 0 {
		} else {
			base.MemoryCopy(m, l0, l1, d)
		}
	}
	f = 0
	*H(p.Add(c, base.MemoryEA(m, v(u(l0+a<<1)), 0, 2))) = h(f)
	return l0
}
func Fn22680(m *base.Module) {
	a := m.M
	var g, c, b, d, e, f, h i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17901992, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 16)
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
	f = *I(p.Add(a, k[8]))
	*I(p.Add(a, k[8])) = e
	if f == e {
	} else {
		h = *I(p.Add(a, k[9]))
		Fn9018(m, f, h<<2)
		a = m.M
	}
	return
}
func Fn22698(m *base.Module) int32 {
	b := m.M
	var c, a, f, g, d i
	var e j
	c = *I(p.Add(b, base.MemoryEA(m, 0, 17902008, 4)))
	if c != 0 {
		d = c
		goto a
	}
	a = Fn9013(m, 92, 9685386)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	g = 0
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 2))) = h(g)
	base.MemoryFill(m, a, i(0), i(36))
	e = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+84)), 0, 8))) = e
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 8))) = e
c:
	*I(p.Add(b, k[10])) = a
	d = a
a:
	return d
b:
	return 0
}
func Fn22722(m *base.Module) {
	a := m.M
	var d, c, e, f, b, g, h, j, l i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17902008, 4)))
	if c == d {
		goto a
	}
	Fn22712(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = 0
	b = *I(p.Add(a, k[10]))
	if b == f {
		goto c
	}
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 87, 1))))
	if -1 < g {
		goto d
	}
	h = *I(p.Add(a, v(u(b))+76))
	j = *I(p.Add(a, v(u(b))+84))
	Fn9018(m, h, j&2147483647)
	a = m.M
d:
	Fn9018(m, b, 92)
	a = m.M
c:
	l = 0
	*I(p.Add(a, k[10])) = l
a:
	return
b:
	return
}
func Fn22736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn23000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, h, j, k, l, e, c, n, o, f, q i
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	switch h {
	case 0:
		goto b
	case 1:
		goto c
	case 2, 3, 4:
		goto d
	default:
		e = 0
	}
e:
	c = e
a:
	if c != 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(d))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = o
	if u(n+-2) < 3 {
		goto g
	}
	f = 1229
h:
	Fn52178(m, f, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto i
	}
f:
	m.G0 = b + 16
	return c ^ 1
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))))
	e = base.B2i32(l&6 != 0)
	goto e
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))))
	c = base.B2i32(k&6 != 0)
	goto a
d:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))))
	c = base.B2i32(j&3 != 0)
	goto a
g:
	f = 1228
	goto h
i:
	return 0
}
func Fn23320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, c, o, q, g, r, s, f, t, w i
	var l, n j
	e = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = l
	*B(p.Add(a, v(u(d))+76)) = b(e)
	*H(p.Add(a, v(u(d))+68)) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+600)) = e
	*I(p.Add(a, v(u(d))+588)) = e
	*I(p.Add(a, v(u(d))+72)) = e
	c = *I(p.Add(a, v(u(l1))+v(k[11])))
	o = *I(p.Add(a, v(u(l1))+1024))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1096, 4)))
	if q != 2 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = g
		r = *I(p.Add(a, v(u(c))+632))
		s = *I(p.Add(a, v(u(c))+636))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = g + r + s
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = f
	*I(p.Add(a, v(u(c))+44)) = f
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	t = Fn23263(m, l0, l1, l2, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	return t
}
func Fn23459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, j, d, k, l, n, e, f, o, g, q i
	b = l1 + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	j = *I(p.Add(a, v(u(c))+8))
	d = h + j
	k = Fn13858(m, b, d<<2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4))) = d
	*I(p.Add(a, v(u(l0))+180)) = k
	n = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	f = Fn13441(m, b, e<<2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = e
		*I(p.Add(a, v(u(l0))+192)) = f
		g = 0
		q = *I(p.Add(a, v(u(l0))+180))
		return base.B2i32(f == g) | base.B2i32(q == g)
	}
a:
	return 0
}
func Fn23472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, h, b, j, k, f, c, l, n, o, d i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if g == 0 {
		goto c
	}
	e = 0
	Fn52178(m, 1325, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 1
c:
	b = l0 + 40
	j = Fn25085(m, l1, l0+8, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = 0
		goto b
	}
	f = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		d = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	m.T0[n].(func(*base.Module, i))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 0
	d = f
b:
	return d
a:
	return 0
}
func Fn23537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, c, h i
	var k j
	d = 0
	e = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, v(u(l0))+16)) = d
	Fn23722(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, c, h-c)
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
func Fn23618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, c, h i
	var k j
	d = 0
	e = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, v(u(l0))+16)) = d
	Fn23730(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, c, h-c)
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
func Fn23631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, c, h i
	var k j
	d = 0
	e = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, v(u(l0))+16)) = d
	Fn23725(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, c, h-c)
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
func Fn23638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, c, h i
	var k j
	d = 0
	e = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, v(u(l0))+16)) = d
	Fn23733(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, c, h-c)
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
func Fn23641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn23645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn23727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn23735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn23771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, c i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = Fn15153(m, l1, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 828215
	Fn52178(m, 1227, 0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 1
c:
	m.G0 = b + 16
	return c
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	l = Fn15166(m, l1, j, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
a:
	return 0
}
func Fn23839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 536870912 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 3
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
func Fn23988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, d, b, e, k, f, l, n, o, q, r, g, h i
	j = Fn9478(m, l0)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto a
	}
	b = d
	e = c
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if j != k {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, f, l0, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if q != 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h != 0 {
		b = h
		e = g
		goto c
	}
	goto a
d:
	return 0
}
func Fn24194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	var l, n j
	c = l1
	d = l2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4436), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4440), 4))), u(c))
	if l4 == 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = l
b:
	if l3 == 0 {
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8))) = n
	b = *I(p.Add(a, v(u(l0))+v(k[12])))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(g))
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = 0
	return
c:
	return
}
func Fn24484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, e, j, d, k, f, l i
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16390(m, h, 20000, c+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if e != 0 {
	} else {
		d = *I(p.Add(a, v(u(l1))+4))
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1768, 1))))
		if k != 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 1
		}
		f = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6276, 1))) = b(f)
		l = *I(p.Add(a, v(u(d))+1024))
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1176, 1))) = b(f)
	}
	m.G0 = c + 16
	return e
}
func Fn24637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, c, j, k, l, e, a, f, g, n, o, d i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn16390(m, j, 20000, c+15)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = 1
		goto b
	}
	e = l0 + 24
c:
	a = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 0
	g = base.B2i32(a != f)
	if a == f {
		d = g
		goto b
	}
	n = Fn10178(m, a+-24, l1)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		e = a
		goto c
	}
	d = g
b:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn25254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 536870912 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 3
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
func Fn25285(m *base.Module, l0 int32) int32 {
	b := m.M
	var j, c, g, k, h, d, e, f, a i
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if j != 0 {
		a = 1
		goto a
	}
	c = 0
	g = *I(p.Add(b, v(u(l0))+160))
	if g == c {
		a = c
		goto a
	}
	k = *I(p.Add(b, u(l0)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 372, 4)))
	if h == 0 {
		a = c
		goto a
	}
	d = g + 4
	e = h + -1
b:
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	if f&1 != 0 {
		a = f
		goto a
	}
	if e != 0 {
		d = d + 112
		e = e + -1
		goto b
	}
	a = f
a:
	return a & 1
}
func Fn25312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, e, f, g, l, n, o, c, q, h, j i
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
	l = Fn25311(m, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		j = d
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	h = 36
	base.MemoryCopy(m, q+c*h, l1, h)
	j = 0
e:
	return j
b:
	g = e
	goto c
d:
	return 0
}
func Fn25683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, e, f, g, l, n, o, c, q, h, j i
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
	l = Fn25757(m, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		j = d
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	h = 72
	base.MemoryCopy(m, q+c*h, l1, h)
	j = 0
e:
	return j
b:
	g = e
	goto c
d:
	return 0
}
func Fn25745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn25997(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, g, d, h, j, b, e i
	f = 0
	a = l1 << 3
	if u(a) < u(l1) {
		e = f
		goto a
	}
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(c, v(u(l0))+4))
	if u(g-d) < u(a) {
		goto c
	}
	*I(p.Add(c, v(u(l0))+4)) = d + a
	b = d
d:
	if b == 0 {
		e = f
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), a)
b:
	e = b
a:
	return e
c:
	h = Fn52150(m, l0, a)
	c = m.M
	j = m.ExcPending
	if j == 0 {
		b = h
		goto d
	}
	return 0
}
func Fn26051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, n, o, q, b, F, G, H, r, s, c, t, w, j, k i
	var x, J, K, y, f, z, L, N, A, e, B, l, C, E, O, P i
	var Q, R, S, T, U, V d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	n = (g-h)>>2 + -1
	if l1 == n {
		*I(p.Add(a, v(u(l0))+4)) = g + -4
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = g + -4
	o = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h+n<<(uint(o)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(h+l1<<(uint(o)%32))), 0, 4))) = q
	b = *I(p.Add(a, u(l0)))
	if l1 == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+l1<<2)), 0, 4)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b+(l1<<1+-2)&-4)), 0, 4)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	if base.F64_lt(Q, R) == 0 {
		goto c
	}
b:
	H = *I(p.Add(a, v(u(l0))+4))
	r = (H - b) >> 2
	s = l1
	c = l1
d:
	t = 1
	w = c << (uint(t) % 32)
	j = w + 2
	k = w | t
	if u(r) <= u(k) {
		f = s
		goto e
	}
	x = 2
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<(uint(x)%32))), 0, 4)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 8)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+k<<(uint(x)%32))), 0, 4)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	if base.F64_lt(S, T) != 0 {
		goto f
	}
	y = c
g:
	f = y
e:
	if u(r) <= u(j) {
		e = f
		goto h
	}
	z = 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+f<<(uint(z)%32))), 0, 4)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b+j<<(uint(z)%32))), 0, 4)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	if base.F64_lt(U, V) != 0 {
		goto i
	}
	A = f
j:
	e = A
h:
	if e == c {
		goto a
	}
	B = 2
	l = b + c<<(uint(B)%32)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = b + e<<(uint(B)%32)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(l))) = O
	*I(p.Add(a, u(E))) = C
	P = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4))) = e
	s = e
	c = e
	goto d
k:
	return
a:
	goto k
c:
	Fn26050(m, l0, l1)
	a = m.M
	goto a
f:
	y = k
	goto g
i:
	A = j
	goto j
}
func Fn26055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, e, f, g, l, n, o, c, q, h, j i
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
	l = Fn26072(m, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		j = d
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, v(u(l0))+4))
	h = 40
	base.MemoryCopy(m, q+c*h, l1, h)
	j = 0
e:
	return j
b:
	g = e
	goto c
d:
	return 0
}
func Fn26137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, d, b, k, l, e, n, o, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		d = c
		goto a
	}
	g = Fn26138(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		f = 1
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+4))
	d = j
a:
	b = d + -1
	*I(p.Add(a, v(u(l0))+4)) = b
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(e)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<(uint(e)%32))), 0, 4))) = o
	f = 0
c:
	return f
b:
	return 0
}
func Fn26160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, f, g, h, j, d, k, l, n, o, q i
	_, _ = g, q
	b = l1 + 3128
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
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
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if h != 1 {
		d = 0
		goto d
	}
	j = base.AtomicLoad32_8u(m, l1, i(9081))
	d = j
d:
	k = base.AtomicLoad32_8u(m, l1, i(9082))
	if k != 0 {
		goto a
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if l == 1053 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if (d|n)&1 != 0 {
		goto a
	}
	Fn24131(m, l1, 1053)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
a:
	q = Fn9550(m, b)
	a = m.M
	return
e:
	return
}
func Fn26313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn26403(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, g, h, c j
	var b, k, f i
	var l, n d
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = k & 383
	switch f + -2 {
	case 0, 1:
		goto a
	case 2:
		goto b
	case 3, 4, 5:
		c = e
		goto c
	case 6:
		goto d
	default:
	}
	switch f + -258 {
	case 0, 1:
		goto a
	case 2:
		goto b
	default:
		c = e
	case 6:
		goto e
	}
c:
	return c
e:
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	c = base.I64_trunc_sat_f64_s(n)
	goto c
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	return h
a:
	g = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))))
	return g
d:
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	return base.I64_trunc_sat_f64_s(l)
}
func Fn26404(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, g, h, c j
	var b, k, f i
	var l, n d
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = k & 383
	switch f + -2 {
	case 0, 1:
		goto a
	case 2:
		goto b
	case 3, 4, 5:
		c = e
		goto c
	case 6:
		goto d
	default:
	}
	switch f + -258 {
	case 0, 1:
		goto a
	case 2:
		goto b
	default:
		c = e
	case 6:
		goto e
	}
c:
	return c
e:
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	c = base.I64_trunc_sat_f64_u(n)
	goto c
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	return h
a:
	g = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))))
	return g
d:
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	return base.I64_trunc_sat_f64_u(l)
}
func Fn26518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, j, k, l, n, o i
	_ = j
	e = m.G0
	c = e - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	g = *I(p.Add(a, v(u(l0))+40))
	h = *I(p.Add(a, v(u(l0))+36))
	d = (g - h) << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(f+d)), 0, 4))) = l1
	j = Fn9897(m, l0+32, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, v(u(c))+12))
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 109, 1))) = b(n)
	o = *I(p.Add(a, v(u(l0))+364))
	m.G0 = c + 16
	return o + d
}
func Fn26545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, b, l, n, o, q, r, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l0 != f {
		c = l0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	b = Fn9693(m, 164, k, 9685386)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return c
c:
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = Fn13330(m, b, g+256, o, 1016849)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto a
	}
b:
	return 0
}
func Fn26570(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, k, l, e, b, n, o, q, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == d {
		j = 0
	} else {
		k = *I(p.Add(a, v(u(l0))+32))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
		e = 0
		b = c
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<2+i(u(b)>>6)&67108860)), 0, 4)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<2)), 0, 4)))
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 109, 1))))
			f = 1
			g = e + (q ^ f)
			h = b + f
			if d != h {
				e = g
				b = h
				continue
			}
			break
			break
		}
		j = g
	}
	return j
}
func Fn27134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, r, s, b i
	var t j
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	if f == c {
		b = c
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 115, 1))))
	if g&32 == 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(l2))+52))
	if h != 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1808, 4)))
	t = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	l = Fn15027(m, l0+776, k, 10, t)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		b = 1
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+12))
	q = *I(p.Add(a, v(u(l1))+16))
	r = Fn27021(m, l0, o, q, l3, 0)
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
func Fn27164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn27198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, c, e, j, k, l, d i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn27197(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if e == c {
		d = c
		goto b
	}
	j = m.T0[e].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = c
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn52178(m, 3119, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn27257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, f, g, h, j, l, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if d == 256 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	c = Fn20551(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+3124)) = l0 + 4444
	*I(p.Add(a, v(u(l0))+3120)) = c
	*I(p.Add(a, v(u(l0))+1712)) = c
	*I(p.Add(a, v(u(l0))+v(k[15]))) = c
	g = *I(p.Add(a, k[16]))
	Fn20544(m, g, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+3380)) = l1
	j = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4))) = l0
	l = 1
	*B(p.Add(a, v(u(l0))+v(k[13]))) = b(l)
	n = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4))) = l0 + 12
	o = Fn9565(m)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[14]))) = o
	return
a:
	return
}
func Fn27413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, k, l, n, o, q, d i
	var r j
	e = m.G0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))))
	if f != 1 {
		goto a
	}
	b = 0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if g&255 == b {
		d = b
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	k = Fn27410(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4))) = c
	d = k
b:
	return d
c:
	n = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 76, 4))) = c
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn27431(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, d, j, k, l, n, o, q, e, r, s, t, b i
	c = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if f != 12 {
		b = c
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		if g != 1 {
			b = c
		} else {
			h = *I(p.Add(a, v(u(l0))+100))
			d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))))
			if j&96 != 32 {
				b = c
			} else {
				k = *I(p.Add(a, v(u(l0))+96))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 4)))
				q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
				e = o + q*112
				r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
				if r&1 == 0 {
					b = c
				} else {
					s = *I(p.Add(a, u(e)))
					t = i(*H(p.Add(a, v(u(d))+8)))
					b = base.B2i32(s == t)
				}
			}
		}
	}
	return b
}
func Fn27566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var H, g, e, ab, l, J, K, n, ac, o, L, N, q, ad, r, O i
	var P, Q, s, ae, R, f, a, c, af, t, z, ag, T, U, V, A i
	var C, w, h, j, x, W, ah, X, D, k, Y, E, y, Z, ai, F i
	var aa, G i
	H = 0
	g = i(*S(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 1))))
	e = l1 - l0
	if l0&3 == H {
		goto d
	}
	if e == 0 {
		goto d
	}
	ab = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if ab != g&255 {
		goto g
	}
	h = l0
	j = e
b:
	x = h
	W = j
h:
	ah = i(*B(p.Add(d, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ah != g&255 {
		goto i
	}
	D = x
j:
	if D != 0 {
		goto k
	}
	k = l1
l:
	if k == l1 {
		G = k
		goto e
	}
	Y = k + 1
	if Y == l1 {
		G = k
		goto e
	}
	E = Y
	y = k
m:
	Z = i(*B(p.Add(d, base.MemoryEA(m, v(u(E)), 0, 1))))
	ai = i(*B(p.Add(d, u(l2))))
	if Z == ai {
		F = y
		goto n
	}
	*B(p.Add(d, base.MemoryEA(m, v(u(y)), 0, 1))) = b(Z)
	F = y + 1
n:
	aa = E + 1
	if aa != l1 {
		E = aa
		y = F
		goto m
	}
	G = F
e:
	return G
c:
	D = 0
	goto j
a:
	if f == 0 {
		goto c
	}
	af = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if af == g&255 {
		C = a
		w = c
		goto f
	}
	if u(c) < 4 {
		C = a
		w = c
		goto f
	}
	t = a
	z = c
o:
	ag = *I(p.Add(d, base.MemoryEA(m, v(u(t)), 0, 4)))
	T = ag ^ g&255*16843009
	U = -2139062144
	if (16843008-T|T)&U != U {
		h = t
		j = z
		goto b
	}
	V = t + 4
	A = z + -4
	if 3 < u(A) {
		t = V
		z = A
		goto o
	}
	C = V
	w = A
f:
	if w == 0 {
		goto c
	}
	h = C
	j = w
	goto b
d:
	f = base.B2i32(e != H)
	a = l0
	c = e
	goto a
g:
	l = e + -1
	J = 0
	K = base.B2i32(l != J)
	n = l0 + 1
	if n&3 == J {
		f = K
		a = n
		c = l
		goto a
	}
	if l == 0 {
		f = K
		a = n
		c = l
		goto a
	}
	ac = i(*B(p.Add(d, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ac == g&255 {
		h = n
		j = l
		goto b
	}
	o = e + -2
	L = 0
	N = base.B2i32(o != L)
	q = l0 + 2
	if q&3 == L {
		f = N
		a = q
		c = o
		goto a
	}
	if o == 0 {
		f = N
		a = q
		c = o
		goto a
	}
	ad = i(*B(p.Add(d, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ad == g&255 {
		h = q
		j = o
		goto b
	}
	r = e + -3
	O = 0
	P = base.B2i32(r != O)
	Q = 3
	s = l0 + Q
	if s&Q == O {
		f = P
		a = s
		c = r
		goto a
	}
	if r == 0 {
		f = P
		a = s
		c = r
		goto a
	}
	ae = i(*B(p.Add(d, base.MemoryEA(m, v(u(s)), 0, 1))))
	if ae == g&255 {
		h = s
		j = r
		goto b
	}
	R = e + -4
	f = base.B2i32(R != 0)
	a = l0 + 4
	c = R
	goto a
i:
	X = W + -1
	if X != 0 {
		x = x + 1
		W = X
		goto h
	}
	goto c
k:
	k = D
	goto l
}
func Fn27633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n, o, q, b i
	c = 1
	e = Fn27620(m, l2, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		b = c
		goto a
	}
	g = Fn27632(m, l2, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if d == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 244, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, v(u(l2))+4))
	if o != 0 {
		b = 0
		goto a
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6092, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = q
	b = 0
a:
	return b
b:
	return 0
}
func Fn27670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, c, f, g i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 4)))
	c = e + -5
	if 4294967292 < u(c) {
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 883437
	*I(p.Add(b, v(u(a))+4)) = f
	*I(p.Add(b, u(a))) = 854480
	Fn52178(m, 1621, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return base.B2i32(u(c) < 4294967293)
b:
	return 0
}
func Fn27750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, r, d, e, c, g, f, s, h, t, j, l, w i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17708172, 4)))
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	d = 1287
	e = 0
	c = -40
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[17]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 4)))
	if d < f {
		goto a
	}
	if g+f <= d {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	h = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+(d-f)<<(uint(h)%32)+e<<(uint(h)%32))), 0, 4)))
	l = t
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1077466
	*I(p.Add(a, u(b))) = 1089314
	Fn25222(m, l1, 1, 1287, l, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
b:
	m.G0 = b + 16
	return 0
f:
	l = 433701
	goto d
a:
	j = c + 4
	if j != 0 {
		e = g + e
		c = j
		goto c
	}
	goto f
e:
	return 0
}
func Fn28139(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var d, b, k, l, e, c, n, o, q, r, f, g, s, h i
	var t, w j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if d == 0 {
		goto c
	}
	b = d
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if k == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 432, 4)))
	if l != 2 {
		goto d
	}
	e = *I(p.Add(a, v(u(b))+184))
	if e == 0 {
		goto e
	}
	c = e
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if n == 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 432, 4)))
	if o != 2 {
		goto f
	}
	q = Fn28139(m, c, l1, l2)
	a = m.M
	if q == 0 {
		goto a
	}
i:
	g = 1
j:
	if g == 0 {
		goto b
	}
k:
	return 1
c:
	return 0
b:
	h = *I(p.Add(a, u(b)))
	if h != 0 {
		b = h
		goto g
	}
	goto c
d:
	w = *J(p.Add(a, v(u(b))+48))
	if w&l2 == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if s != 0 {
		goto k
	}
	*I(p.Add(a, u(l1))) = b
	goto b
e:
	g = 0
	goto j
a:
	f = *I(p.Add(a, u(c)))
	if f != 0 {
		c = f
		goto h
	}
	goto e
f:
	t = *J(p.Add(a, v(u(c))+48))
	if t&l2 == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r != 0 {
		goto i
	}
	*I(p.Add(a, u(l1))) = c
	goto a
}
func Fn28185(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, j, k, l, e, f, n, g i
	var c d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 128, 4)))
	c = m.T0[k].(func(*base.Module, i) d)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = c
	if base.F64_lt(c, d(0)) != 0 {
		goto a
	}
	e = 0
	if base.F64_gt(c, d(100)) == e {
		g = e
		goto c
	}
a:
	f = 0
	Fn52178(m, 6107, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = 1
c:
	return g
b:
	return 0
}
func Fn28377(m *base.Module) {
	a := m.M
	var x, y, e, z, A, C, D, f, c, g, h, j, l, E, F, G i
	var H, n, o, q, J, K, r, s, t, L, d, w i
	_, _, _ = A, C, K
	x = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18365832, 1))))
	if y == x {
	} else {
		e = 0
		z = *I(p.Add(a, k[19]))
		*I(p.Add(a, k[20])) = z
		*I(p.Add(a, k[21])) = e
		*B(p.Add(a, k[22])) = b(e)
		A = *I(p.Add(a, base.MemoryEA(m, 18365804, 0, 4)))
		C = 18365776
		D = *I(p.Add(a, base.MemoryEA(m, 18365776, 20, 4)))
		if D == 0 {
		} else {
			f = *I(p.Add(a, k[23]))
			if f == 0 {
			} else {
				c = f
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
			*I(p.Add(a, k[23])) = h
			j = *I(p.Add(a, k[24]))
			if j == h {
			} else {
				l = j << 2
				if l == 0 {
				} else {
					E = *I(p.Add(a, k[25]))
					base.MemoryFill(m, E, i(0), l)
				}
			}
			*I(p.Add(a, k[26])) = 0
		}
		F = 18365732
		G = *I(p.Add(a, base.MemoryEA(m, 18365732, 20, 4)))
		if G == 0 {
		} else {
			H = *I(p.Add(a, k[27]))
			Fn28368(m, F, H)
			a = m.M
			n = 0
			*I(p.Add(a, k[27])) = n
			o = *I(p.Add(a, k[28]))
			if o == n {
			} else {
				q = o << 2
				if q == 0 {
				} else {
					J = *I(p.Add(a, k[29]))
					base.MemoryFill(m, J, i(0), q)
				}
			}
			*I(p.Add(a, k[30])) = 0
		}
		K = 18365692
		r = *I(p.Add(a, base.MemoryEA(m, 18365692, 0, 4)))
		if r == 0 {
		} else {
			s = 0
			*I(p.Add(a, k[31])) = s
			*I(p.Add(a, base.MemoryEA(m, 18365692, 24, 4))) = s
			t = 18399584
			*I(p.Add(a, k[32])) = t
			*I(p.Add(a, k[33])) = t
			L = *I(p.Add(a, k[34]))
			*I(p.Add(a, k[35])) = L
			d = r
			for {
				w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				Fn9058(m, d)
				a = m.M
				if w != 0 {
					d = w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn28474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 268435456 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 4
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
func Fn28578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, c i
	var o j
	_ = h
	d = m.G0
	b = Fn15069(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn12960(m, 444521)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return c
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	c = 0
	goto b
a:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	if g == 0 {
		goto e
	}
	m.ExcPending = 1
c:
	return 0
e:
	m.G0 = d
	h = Fn9042(m, i(o))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	c = 1
	goto b
}
func Fn28753(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, b, g, h, k, l, d, n, o, q, r, e i
	c = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 4)))
	b = f*20 | c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(b) < u(g) {
		goto b
	}
	h = Fn28750(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		e = c
		goto c
	}
b:
	l = *I(p.Add(a, u(l0)))
	if l2 != 0 {
		goto d
	}
	d = -10
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i, i, j) i)(m, l3, l, b, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, v(u(l0))+4)) = q
	e = 0
c:
	return e
a:
	return 0
d:
	d = 10
	goto e
}
func Fn28769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, d, f, b, g, h, j, k, l i
	_ = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(l3) < u(l2) {
		goto b
	}
	c = l3
c:
	d = Fn28751(m, l0, e+c, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	if u(l3) <= u(l2) {
		goto e
	}
	b = l3 - l2
	if b == 0 {
		goto f
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	base.MemoryFill(m, g+h, l4, b)
f:
	j = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = j + b
e:
	k = Fn28764(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	return d
b:
	c = l2
	goto c
a:
	return 0
}
func Fn28789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, b, d, e, f, g, n, o, q, j, r, s, k i
	l = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u(b+2) <= u(c) {
		j = b
		goto a
	}
	d = 1
	e = i(u(b) >> (uint(d) % 32))
	f = 2
	if u(f) < u(e) {
		goto b
	}
	g = f
c:
	n = Fn28751(m, l0, c+g+-1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n != 0 {
		k = d
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+4))
	j = q
a:
	r = *I(p.Add(a, u(l0)))
	*H(p.Add(a, base.MemoryEA(m, v(u(r+j)), 0, 2))) = h(l)
	s = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = s + 2
	k = 0
e:
	return k
b:
	g = e
	goto c
d:
	return 0
}
func Fn28790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, k, l, n, h, o, q, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u(b+4) <= u(c) {
		h = b
		goto a
	}
	d = 1
	e = i(u(b) >> (uint(d) % 32))
	f = 4
	if u(f) < u(e) {
		goto b
	}
	g = f
c:
	k = Fn28751(m, l0, c+g+-1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k != 0 {
		j = d
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+4))
	h = n
a:
	o = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4))) = l1
	q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = q + 4
	j = 0
e:
	return j
b:
	g = e
	goto c
d:
	return 0
}
func Fn28791(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, b, d, e, f, g, k, l, n, h, o, q, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u(b+8) <= u(c) {
		h = b
		goto a
	}
	d = 1
	e = i(u(b) >> (uint(d) % 32))
	f = 8
	if u(f) < u(e) {
		goto b
	}
	g = f
c:
	k = Fn28751(m, l0, c+g+-1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k != 0 {
		j = d
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+4))
	h = n
a:
	o = *I(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 8))) = l1
	q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = q + 8
	j = 0
e:
	return j
b:
	g = e
	goto c
d:
	return 0
}
func Fn28844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, s, c, t, d, E, e, F, f, G, g, H, o, J, w, K i
	var x, L, q, b, y, z, h, N, j, O, k, P, l, Q, r, R i
	var A, T, B, U, C, D i
	_, _, _, _ = F, H, O, Q
	n = l0 + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto a
	}
	c = s
	t = n
b:
	d = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	F = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	f = e
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	H = base.B2i32(g < 0)
	if g < 0 {
		goto e
	}
	o = g
f:
	if f == o {
		goto g
	}
	q = base.B2i32(u(f) < u(o))
h:
	if q != 0 {
		goto i
	}
	b = c
j:
	if q != 0 {
		goto k
	}
	y = 0
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4)))
	if z != 0 {
		c = z
		t = b
		goto b
	}
	if b == n {
		goto a
	}
	h = b + 16
	N = *I(p.Add(a, v(u(l1))+4))
	j = i(*S(p.Add(a, v(u(l1))+11)))
	O = base.B2i32(j < 0)
	if j < 0 {
		goto m
	}
	k = j
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	Q = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	r = l
p:
	if k == r {
		goto q
	}
	C = base.B2i32(u(k) < u(r))
r:
	if C == 0 {
		D = b
		goto s
	}
a:
	D = n
s:
	return D
g:
	J = *I(p.Add(a, u(d)))
	if e < 0 {
		goto t
	}
	w = d
u:
	K = *I(p.Add(a, u(l1)))
	if g < 0 {
		goto v
	}
	x = l1
w:
	L = Fn9463(m, w, x, f)
	a = m.M
	q = i(u(L) >> 31)
	goto h
c:
	f = E
	goto d
e:
	o = G
	goto f
t:
	w = J
	goto u
v:
	x = K
	goto w
i:
	b = t
	goto j
k:
	y = 4
	goto l
q:
	R = *I(p.Add(a, u(l1)))
	if j < 0 {
		goto x
	}
	A = l1
y:
	T = *I(p.Add(a, u(h)))
	if l < 0 {
		goto z
	}
	B = h
A:
	U = Fn9463(m, A, B, k)
	a = m.M
	C = i(u(U) >> 31)
	goto r
m:
	k = N
	goto n
o:
	r = P
	goto p
x:
	A = R
	goto y
z:
	B = T
	goto A
}
func Fn28857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, s, c, t, d, E, e, F, f, G, g, H, o, J, w, K i
	var x, L, q, b, y, z, h, N, j, O, k, P, l, Q, r, R i
	var A, T, B, U, C, D i
	_, _, _, _ = F, H, O, Q
	n = l0 + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto a
	}
	c = s
	t = n
b:
	d = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	F = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	f = e
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	H = base.B2i32(g < 0)
	if g < 0 {
		goto e
	}
	o = g
f:
	if f == o {
		goto g
	}
	q = base.B2i32(u(f) < u(o))
h:
	if q != 0 {
		goto i
	}
	b = c
j:
	if q != 0 {
		goto k
	}
	y = 0
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4)))
	if z != 0 {
		c = z
		t = b
		goto b
	}
	if b == n {
		goto a
	}
	h = b + 16
	N = *I(p.Add(a, v(u(l1))+4))
	j = i(*S(p.Add(a, v(u(l1))+11)))
	O = base.B2i32(j < 0)
	if j < 0 {
		goto m
	}
	k = j
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	Q = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	r = l
p:
	if k == r {
		goto q
	}
	C = base.B2i32(u(k) < u(r))
r:
	if C == 0 {
		D = b
		goto s
	}
a:
	D = n
s:
	return D
g:
	J = *I(p.Add(a, u(d)))
	if e < 0 {
		goto t
	}
	w = d
u:
	K = *I(p.Add(a, u(l1)))
	if g < 0 {
		goto v
	}
	x = l1
w:
	L = Fn9463(m, w, x, f)
	a = m.M
	q = i(u(L) >> 31)
	goto h
c:
	f = E
	goto d
e:
	o = G
	goto f
t:
	w = J
	goto u
v:
	x = K
	goto w
i:
	b = t
	goto j
k:
	y = 4
	goto l
q:
	R = *I(p.Add(a, u(l1)))
	if j < 0 {
		goto x
	}
	A = l1
y:
	T = *I(p.Add(a, u(h)))
	if l < 0 {
		goto z
	}
	B = h
A:
	U = Fn9463(m, A, B, k)
	a = m.M
	C = i(u(U) >> 31)
	goto r
m:
	k = N
	goto n
o:
	r = P
	goto p
x:
	A = R
	goto y
z:
	B = T
	goto A
}
func Fn28902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, o, c, q, d, A, e, B, f, r, C, s, D, E, k, b i
	var t, w, g, l, F, h, G, n, H, J, x, K, y, z i
	_, _ = B, G
	j = l0 + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o == 0 {
		goto a
	}
	c = o
	q = j
b:
	d = c + 16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	B = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	f = e
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == r {
		goto e
	}
	k = base.B2i32(u(f) < u(r))
f:
	if k != 0 {
		goto g
	}
	b = c
h:
	if k != 0 {
		goto i
	}
	t = 0
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4)))
	if w != 0 {
		c = w
		q = b
		goto b
	}
	if b == j {
		goto a
	}
	g = b + 16
	l = *I(p.Add(a, v(u(l1))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	G = base.B2i32(h < 0)
	if h < 0 {
		goto k
	}
	n = h
l:
	if l == n {
		goto m
	}
	y = base.B2i32(u(l) < u(n))
n:
	if y == 0 {
		z = b
		goto o
	}
a:
	z = j
o:
	return z
e:
	C = *I(p.Add(a, u(d)))
	if e < 0 {
		goto p
	}
	s = d
q:
	D = *I(p.Add(a, u(l1)))
	E = Fn9463(m, s, D, f)
	a = m.M
	k = i(u(E) >> 31)
	goto f
c:
	f = A
	goto d
p:
	s = C
	goto q
g:
	b = q
	goto h
i:
	t = 4
	goto j
m:
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, u(g)))
	if h < 0 {
		goto r
	}
	x = g
s:
	K = Fn9463(m, H, x, l)
	a = m.M
	y = i(u(K) >> 31)
	goto n
k:
	n = F
	goto l
r:
	x = J
	goto s
}
func Fn28969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, d, f, g, h, k, l i
	var n j
	e = m.G0
	c = l1 + 8
	d = Fn28971(m, c, 1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = d
	Fn28972(m, c, d+16, l2, l3)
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
func Fn28992(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, c, n, d, o, h, e, f, q, j, k, g i
	_ = n
	b = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	n = base.B2i32(c < b)
	if c < b {
		goto b
	}
	d = c
c:
	if d == 0 {
		g = b
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+8))
	if c < b {
		goto d
	}
	h = l0 + 8
e:
	e = h
	f = d<<2 + -4
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	k = base.B2i32(u(j+-2) < 4)
	if u(j+-2) < 4 {
		g = k
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -4
		goto f
	}
	g = k
a:
	return g
b:
	d = l
	goto c
d:
	h = o
	goto e
}
func Fn29023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 214748365 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 20
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn29027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 536870912 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 3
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
func Fn29029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 536870912 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 3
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
func Fn29287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn29449(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29450(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn29299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn29849(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29850(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn29307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn30367(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29850(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn29329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn30173(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29850(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn29352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn30226(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29850(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn29376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn29735(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29450(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn29449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	g = base.I32_div_s(c-d, i(24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn29452(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn29535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l i
	var n j
	_ = d
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = 10840972
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 4))) = 0
	b = l0 + 4
	d = Fn29566(m, b, 1540664)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn7959(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return l0
	}
a:
	g = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < h {
		goto b
	}
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, k, l&2147483647)
	a = m.M
b:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	return 0
}
func Fn29576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, c, e, f, g, h, j, k, l, n d
	var o, q, r i
	if l7 == 0 {
		goto b
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	Fn29587(m, l0, l1, b, c, e, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	if l8 == 0 {
		goto c
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	Fn29587(m, l0, l2, f, g, h, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
c:
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	Fn29588(m, l0, l1, l2, j, k, l, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
}
func Fn29577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, c, e, f, g, h, j, k, l, n d
	var o, q, r i
	if l7 == 0 {
		goto b
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 8)))
	Fn29587(m, l0, l1, b, c, e, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	if l8 == 0 {
		goto c
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	Fn29587(m, l0, l2, f, g, h, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
c:
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 8)))
	Fn29588(m, l0, l1, l2, j, k, l, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
}
func Fn29607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, b, g, e, h i
	var j, k, l, n, o, q d
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_div(j, k)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_div(l, n)
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, b+8, b, e+15)
	a = m.M
	m.G0 = e + c
	o = *D(p.Add(a, u(b)))
	q = *D(p.Add(a, v(u(b))+8))
	m.G0 = b + 16
	return (h ^ -1) & base.F64_lt(q, o)
}
func Fn29610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, k, e, c, d, l, f, g i
	var n, o j
	_ = l
	h = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l4
	*I(p.Add(a, v(u(l0))+4)) = l3
	k = 0
	*B(p.Add(a, v(u(l0))+1)) = b(k)
	*B(p.Add(a, u(l0))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l4
	*I(p.Add(a, v(u(l0))+36)) = l3
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+20)) = n
	e = l1 + 8
	o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = o
	c = 1
	d = *I(p.Add(a, u(e)))
	l = base.B2i32(d == c)
	if d == c {
		f = c
	} else {
		f = -1
	}
	*I(p.Add(a, v(u(l0))+16)) = f
	if d == c {
		g = -1
	} else {
		g = 1
	}
	*I(p.Add(a, v(u(l0))+12)) = g
	return
}
func Fn29849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	g = base.I32_div_s(c-d, i(24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn29852(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn29884(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var ay, ad, A, az, aA, aB, aC, J, B, ae, o, q, e, T, f, af d
	var ag, aD, aE, ah, ai, U, t, aF, K, L, aG, aH, aI, aJ, w, aK d
	var N, O, aL, aM, aN, aO, x, n, aj, g, ak, c, al, am, an, b d
	var V, P, ao, ap, h, aP, aQ, aR, aS, Q, r, s, k, W, l, aq d
	var ar, aT, aU, as, at, X, Y d
	var aV, C, Z, aW, y, E, au, aX, F, aa, aY, aZ, G, ab, a0, R i
	var a1, H, ac, a2, z, I, av i
	var aw, S, ax j
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	ad = *D(p.Add(a, u(l2)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = m.G0
	C = aV - 16
	m.G0 = C
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(A))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto m
	}
	if u(Z) < 1044381696 {
		J = A
		goto f
	}
	az = Fn11988(m, A, d(0), 0)
	a = m.M
	J = az
f:
	m.G0 = C + 16
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ae = base.F64_sub(d(1), base.F64_div(base.F64_sub(ad, ay), ad))
	o = base.F64_mul(J, ae)
	aw = base.I64_reinterpret_f64(o)
	y = base.I32_wrap_i64(j(v(aw)>>32)) & 2147483647
	if u(y) < 1141899264 {
		goto n
	}
	if base.F64_ne(o, o) != 0 {
		U = o
		goto g
	}
	t = base.F64_copysign(d(1.5707963267948966), o)
j:
	aX = m.G0
	F = aX - 16
	m.G0 = F
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto o
	}
	if u(aa) < 1044816030 {
		w = d(1)
		goto a
	}
	aF = Fn11982(m, t, d(0))
	a = m.M
	w = aF
a:
	m.G0 = F + 16
	aZ = m.G0
	G = aZ - 16
	m.G0 = G
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(B))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto p
	}
	if u(ab) < 1045430272 {
		x = B
		goto b
	}
	aK = Fn11985(m, B, d(0), 0)
	a = m.M
	x = aK
b:
	m.G0 = G + 16
	n = base.F64_abs(base.F64_mul(w, x))
	S = base.I64_reinterpret_f64(n)
	R = base.I32_wrap_i64(j(v(S)>>32)) & 2147483647
	if u(R) < 1072693248 {
		goto q
	}
	if R+-1072693248|base.I32_wrap_i64(S) != 0 {
		goto r
	}
	if -1 < S {
		goto s
	}
	aj = d(3.141592653589793)
t:
	h = aj
e:
	a1 = m.G0
	H = a1 - 16
	m.G0 = H
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto u
	}
	if u(ac) < 1044381696 {
		Q = h
		goto h
	}
	aP = Fn11988(m, h, d(0), 0)
	a = m.M
	Q = aP
h:
	m.G0 = H + 16
	r = base.F64_div(Q, ae)
	ax = base.I64_reinterpret_f64(r)
	z = base.I32_wrap_i64(j(v(ax)>>32)) & 2147483647
	if u(z) < 1141899264 {
		goto v
	}
	if base.F64_ne(r, r) != 0 {
		X = r
		goto i
	}
	Y = base.F64_copysign(d(1.5707963267948966), r)
k:
	return Y
m:
	if !(u(Z) < 2146435072) {
		J = base.F64_sub(A, A)
		goto f
	}
	aW = Fn11984(m, A, C)
	a = m.M
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	aC = Fn11988(m, aA, aB, aW&1)
	a = m.M
	J = aC
	goto f
g:
	t = U
	goto j
n:
	if 1071382527 < u(y) {
		goto w
	}
	if 1044381696 <= u(y) {
		e = o
		E = -1
		goto c
	}
	U = o
	goto g
c:
	T = base.F64_mul(e, e)
	f = base.F64_mul(T, T)
	af = base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	ag = base.F64_mul(T, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(y) {
		goto x
	}
	t = base.F64_sub(e, base.F64_mul(e, base.F64_add(af, ag)))
	goto j
w:
	q = base.F64_abs(o)
	if 1072889855 < u(y) {
		goto y
	}
	if 1072037887 < u(y) {
		goto z
	}
	e = base.F64_div(base.F64_add(base.F64_add(q, q), d(-1)), base.F64_add(q, d(2)))
	E = 0
	goto c
y:
	if 1073971199 < u(y) {
		goto A
	}
	e = base.F64_div(base.F64_add(q, d(-1.5)), base.F64_add(base.F64_mul(q, d(1.5)), d(1)))
	E = 2
	goto c
z:
	e = base.F64_div(base.F64_add(q, d(-1)), base.F64_add(q, d(1)))
	E = 1
	goto c
A:
	e = base.F64_div(d(-1), q)
	E = 3
	goto c
x:
	au = E << 3
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 9826080, 8)))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 9826112, 8)))
	ah = base.F64_sub(aD, base.F64_sub(base.F64_sub(base.F64_mul(e, base.F64_add(af, ag)), aE), e))
	if aw < 0 {
		goto B
	}
	ai = ah
C:
	U = ai
	goto g
B:
	ai = base.F64_neg(ah)
	goto C
o:
	if !(u(aa) < 2146435072) {
		w = base.F64_sub(t, t)
		goto a
	}
	aY = Fn11984(m, t, F)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	L = *D(p.Add(a, u(F)))
	switch aY & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	aG = Fn11982(m, L, K)
	a = m.M
	w = aG
	goto a
F:
	aJ = Fn11985(m, L, K, 1)
	a = m.M
	w = aJ
	goto a
E:
	aI = Fn11982(m, L, K)
	a = m.M
	w = base.F64_neg(aI)
	goto a
D:
	aH = Fn11985(m, L, K, 1)
	a = m.M
	w = base.F64_neg(aH)
	goto a
p:
	if !(u(ab) < 2146435072) {
		x = base.F64_sub(B, B)
		goto b
	}
	a0 = Fn11984(m, B, G)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	O = *D(p.Add(a, u(G)))
	switch a0 & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	aL = Fn11985(m, O, N, 1)
	a = m.M
	x = aL
	goto b
I:
	aO = Fn11982(m, O, N)
	a = m.M
	x = base.F64_neg(aO)
	goto b
H:
	aN = Fn11985(m, O, N, 1)
	a = m.M
	x = base.F64_neg(aN)
	goto b
G:
	aM = Fn11982(m, O, N)
	a = m.M
	x = aM
	goto b
q:
	if 1071644671 < u(R) {
		goto J
	}
	if u(R) < 1012924417 {
		ap = d(1.5707963267948966)
		goto l
	}
	g = base.F64_mul(n, n)
	h = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(n, base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), n), d(1.5707963267948966))
	goto e
r:
	h = base.F64_div(d(0), base.F64_sub(n, n))
	goto e
s:
	aj = d(0)
	goto t
l:
	h = ap
	goto e
J:
	if !(-1 < S) {
		ak = d(1)
		c = base.F64_mul(base.F64_add(n, ak), d(0.5))
		al = base.F64_sqrt(c)
		am = base.F64_sub(d(1.5707963267948966), base.F64_add(al, base.F64_add(base.F64_mul(al, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ak))), d(-6.123233995736766e-17))))
		h = base.F64_add(am, am)
		goto e
	}
	an = d(1)
	b = base.F64_mul(base.F64_sub(an, n), d(0.5))
	V = base.F64_sqrt(b)
	P = base.F64_reinterpret_i64(base.I64_reinterpret_f64(V) & -4294967296)
	ao = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), an)), V), base.F64_div(base.F64_sub(b, base.F64_mul(P, P)), base.F64_add(V, P))), P)
	ap = base.F64_add(ao, ao)
	goto l
u:
	if !(u(ac) < 2146435072) {
		Q = base.F64_sub(h, h)
		goto h
	}
	a2 = Fn11984(m, h, H)
	a = m.M
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	aS = Fn11988(m, aQ, aR, a2&1)
	a = m.M
	Q = aS
	goto h
i:
	Y = X
	goto k
v:
	if 1071382527 < u(z) {
		goto K
	}
	if 1044381696 <= u(z) {
		k = r
		I = -1
		goto d
	}
	X = r
	goto i
d:
	W = base.F64_mul(k, k)
	l = base.F64_mul(W, W)
	aq = base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	ar = base.F64_mul(W, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(z) {
		goto L
	}
	Y = base.F64_sub(k, base.F64_mul(k, base.F64_add(aq, ar)))
	goto k
K:
	s = base.F64_abs(r)
	if 1072889855 < u(z) {
		goto M
	}
	if 1072037887 < u(z) {
		goto N
	}
	k = base.F64_div(base.F64_add(base.F64_add(s, s), d(-1)), base.F64_add(s, d(2)))
	I = 0
	goto d
M:
	if 1073971199 < u(z) {
		goto O
	}
	k = base.F64_div(base.F64_add(s, d(-1.5)), base.F64_add(base.F64_mul(s, d(1.5)), d(1)))
	I = 2
	goto d
N:
	k = base.F64_div(base.F64_add(s, d(-1)), base.F64_add(s, d(1)))
	I = 1
	goto d
O:
	k = base.F64_div(d(-1), s)
	I = 3
	goto d
L:
	av = I << 3
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 9826080, 8)))
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 9826112, 8)))
	as = base.F64_sub(aT, base.F64_sub(base.F64_sub(base.F64_mul(k, base.F64_add(aq, ar)), aU), k))
	if ax < 0 {
		goto P
	}
	at = as
Q:
	X = at
	goto i
P:
	at = base.F64_neg(as)
	goto Q
}
func Fn30227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = base.I32_div_s(c-d, i(-24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn30228(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn30327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, g, d, h, e, j i
	switch l1 + -1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	return
c:
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	e = Fn30330(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10841208
	Fn9040(m, e, 10841112, 3576)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	c = Fn30330(m, b)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841168
	Fn9040(m, c, 10841016, 3576)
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
func Fn30785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn30800(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn30801(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn30786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn30802(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn30801(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn30800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	g = base.I32_div_s(c-d, i(24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn30805(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn30833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = base.I32_div_s(c-d, i(-24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn30834(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn30895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d, j, c, k, l, f, g, n, h, o, q, r, s, b, t i
	var w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l3 != 0 {
		goto e
	}
	if u(e+-1) < 2 {
		goto b
	}
c:
	return 0
b:
	d = 0
	j = Fn30917(m, l1)
	a = m.M
	if j != 0 {
		b = d
		goto a
	}
	c = l1 + 8
	k = Fn30916(m, c)
	a = m.M
	if k != 0 {
		b = d
		goto a
	}
	l = Fn30918(m, l1)
	a = m.M
	if l == 0 {
		b = d
		goto a
	}
	f = 0
	g = Fn30888(m, c)
	a = m.M
	n = Fn30919(m, c)
	a = m.M
	if g != f-n {
		b = f
		goto a
	}
	if g != 0 {
		b = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	r = Fn30920(m, c)
	a = m.M
	s = Fn29555(m, o, q, r)
	a = m.M
	b = base.B2i32(s == -1)
a:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 1
	*I(p.Add(a, v(u(l0))+40)) = 3
	*I(p.Add(a, v(u(l0))+24)) = l2
	Fn30884(m, l4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+40)) = 4
	Fn30884(m, l4, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	return 1
e:
	if e != 4 {
		goto c
	}
	goto b
d:
	return 0
}
func Fn30931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, c, e, f, g, h, j, k, l, n d
	var o, q, r i
	if l7 == 0 {
		goto b
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	Fn30941(m, l0, l1, b, c, e, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	if l8 == 0 {
		goto c
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	Fn30941(m, l0, l2, f, g, h, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
c:
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	Fn30942(m, l0, l1, l2, j, k, l, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
}
func Fn30932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, c, e, f, g, h, j, k, l, n d
	var o, q, r i
	if l7 == 0 {
		goto b
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 8)))
	Fn30941(m, l0, l1, b, c, e, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	if l8 == 0 {
		goto c
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	Fn30941(m, l0, l2, f, g, h, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
c:
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 8)))
	Fn30942(m, l0, l1, l2, j, k, l, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
}
func Fn31048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn31053(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn30801(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn31109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn31111(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn30801(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn31113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	g = base.I32_div_s(c-d, i(24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn30805(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn31419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn31426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn31574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, q, r, g, h, j, k, s, d, e, t, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = n
	c = 0
	f = 1
b:
	o = base.B2i32(b == l1+24)
	if b == l1+24 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if f&1 == 0 {
		goto c
	}
	h = g
d:
	j = 0
	k = *I(p.Add(a, v(u(b))+4))
	if k == j {
		goto e
	}
	s = Fn31424(m, k)
	a = m.M
	l = s
f:
	b = l
	c = h
	f = j
	goto b
a:
	return o
c:
	if c != g {
		goto a
	}
	h = c
	goto d
e:
	d = b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != t {
		d = e
		goto g
	}
	l = e
	goto f
}
func Fn31593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn31602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn31632(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	var f j
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = l1 * 24
	c = e
	a = d
	for {
		if c != 0 {
			*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = 0
			f = 9221120237041090560
			*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = f
			*J(p.Add(b, v(u(a))+8)) = f
			*I(p.Add(b, u(a))) = 10841320
			c = c + -24
			a = a + 24
			continue
		}
		break
		break
	}
	*I(p.Add(b, v(u(l0))+4)) = d + e
	return
}
func Fn31634(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	var f j
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = l1 * 24
	c = e
	a = d
	for {
		if c == 0 {
			break
		}
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = 0
		f = 9221120237041090560
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = f
		*J(p.Add(b, v(u(a))+8)) = f
		*I(p.Add(b, u(a))) = 10841320
		c = c + -24
		a = a + 24
		continue
		break
	}
	*I(p.Add(b, v(u(l0))+8)) = d + e
	return
}
func Fn31946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn31948(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn30801(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn32027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, q, r, g, h, j, k, s, d, e, t, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = n
	c = 0
	f = 1
b:
	o = base.B2i32(b == l1+24)
	if b == l1+24 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if f&1 == 0 {
		goto c
	}
	h = g
d:
	j = 0
	k = *I(p.Add(a, v(u(b))+4))
	if k == j {
		goto e
	}
	s = Fn31424(m, k)
	a = m.M
	l = s
f:
	b = l
	c = h
	f = j
	goto b
a:
	return o
c:
	if c != g {
		goto a
	}
	h = c
	goto d
e:
	d = b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != t {
		d = e
		goto g
	}
	l = e
	goto f
}
func Fn32045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn32054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn32149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x, y i
	var o, z, A, q, B, C, r, E, F, s, G, H d
	_ = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ge(o, z) == f {
		c = f
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_le(o, A) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	B = *D(p.Add(a, v(u(l0))+16))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	c = base.F64_ge(q, B) & base.F64_le(q, C)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ge(r, E) == g {
		e = g
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_le(r, F) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	G = *D(p.Add(a, v(u(l1))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	e = base.F64_ge(s, G) & base.F64_le(s, H)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	x = Fn32146(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn32171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, k, f, b, g, h i
	var l, n, o, q d
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	k = m.G0
	f = 48
	b = k - f
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	*I(p.Add(a, u(b))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = o
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = q
	Fn32173(m, b, b+24, l0)
	a = m.M
	m.G0 = b + f
	return
}
func Fn32233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x, y i
	var o, z, A, q, B, C, r, E, F, s, G, H d
	_ = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ge(o, z) == f {
		c = f
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_le(o, A) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	B = *D(p.Add(a, v(u(l0))+16))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	c = base.F64_ge(q, B) & base.F64_le(q, C)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ge(r, E) == g {
		e = g
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_le(r, F) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	G = *D(p.Add(a, v(u(l1))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	e = base.F64_ge(s, G) & base.F64_le(s, H)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	x = Fn32146(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn32300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x, y i
	var o, z, A, q, B, C, r, E, F, s, G, H d
	_ = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_ge(o, z) == f {
		c = f
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_le(o, A) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	B = *D(p.Add(a, v(u(l0))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = base.F64_ge(q, B) & base.F64_le(q, C)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_ge(r, E) == g {
		e = g
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_le(r, F) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	G = *D(p.Add(a, v(u(l1))+8))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	e = base.F64_ge(s, G) & base.F64_le(s, H)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	x = Fn32146(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn32301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, c, q, f, g, b, h, j, e, k, l, n, r, s i
	var t, w, x, y, z, A, B, C, E, F, G, H, J, K, L, N d
	_ = r
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == q {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = 1
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(t, w) != 0 {
		b = g
		goto a
	}
	x = *D(p.Add(a, u(l0)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(x, y) != 0 {
		b = g
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	A = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(z, A) != 0 {
		b = g
		goto a
	}
	B = *D(p.Add(a, v(u(l0))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(B, C) != 0 {
		b = g
		goto a
	}
	b = 0
a:
	h = *I(p.Add(a, u(c)))
	j = 1
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if base.F64_lt(E, F) != 0 {
		e = j
		goto b
	}
	G = *D(p.Add(a, u(l1)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_gt(G, H) != 0 {
		e = j
		goto b
	}
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	K = *D(p.Add(a, v(u(h))+8))
	if base.F64_lt(J, K) != 0 {
		e = j
		goto b
	}
	L = *D(p.Add(a, v(u(l1))+8))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(L, N) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	if b == 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l5
h:
	if b != 0 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	n = l
l:
	r = Fn32299(m, n, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto m
	}
f:
	c = c + 4
	goto c
d:
	return
g:
	k = l3
	goto h
i:
	l = l3
	goto j
k:
	n = l4
	goto l
m:
	return
}
func Fn32518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, q, r, g, h, j, k, s, d, e, t, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = n
	c = 0
	f = 1
b:
	o = base.B2i32(b == l1+24)
	if b == l1+24 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if f&1 == 0 {
		goto c
	}
	h = g
d:
	j = 0
	k = *I(p.Add(a, v(u(b))+4))
	if k == j {
		goto e
	}
	s = Fn31424(m, k)
	a = m.M
	l = s
f:
	b = l
	c = h
	f = j
	goto b
a:
	return o
c:
	if c != g {
		goto a
	}
	h = c
	goto d
e:
	d = b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != t {
		d = e
		goto g
	}
	l = e
	goto f
}
func Fn32536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn32545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn32664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, q, r, g, h, j, k, s, d, e, t, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = n
	c = 0
	f = 1
b:
	o = base.B2i32(b == l1+24)
	if b == l1+24 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if f&1 == 0 {
		goto c
	}
	h = g
d:
	j = 0
	k = *I(p.Add(a, v(u(b))+4))
	if k == j {
		goto e
	}
	s = Fn31424(m, k)
	a = m.M
	l = s
f:
	b = l
	c = h
	f = j
	goto b
a:
	return o
c:
	if c != g {
		goto a
	}
	h = c
	goto d
e:
	d = b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != t {
		d = e
		goto g
	}
	l = e
	goto f
}
func Fn32682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn32691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn32822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn32837(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32838(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn32823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn32839(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32838(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn32837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	g = base.I32_div_s(c-d, i(24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn32842(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn32888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = base.I32_div_s(c-d, i(-24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn32889(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn32944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l3 != 0 {
		goto d
	}
	if u(b+-1) < 2 {
		goto b
	}
c:
	return 0
b:
	c = Fn32936(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 1
	*I(p.Add(a, v(u(l0))+40)) = 3
	*I(p.Add(a, v(u(l0))+24)) = l2
	Fn32933(m, l4, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = 4
	Fn32933(m, l4, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 1
d:
	if b != 4 {
		goto c
	}
	goto b
a:
	return 0
}
func Fn33081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn33086(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32838(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn33140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn33142(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32838(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn33144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	g = base.I32_div_s(c-d, i(24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn32842(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn33510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, q, r, g, h, j, k, s, d, e, t, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = n
	c = 0
	f = 1
b:
	o = base.B2i32(b == l1+24)
	if b == l1+24 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if f&1 == 0 {
		goto c
	}
	h = g
d:
	j = 0
	k = *I(p.Add(a, v(u(b))+4))
	if k == j {
		goto e
	}
	s = Fn31424(m, k)
	a = m.M
	l = s
f:
	b = l
	c = h
	f = j
	goto b
a:
	return o
c:
	if c != g {
		goto a
	}
	h = c
	goto d
e:
	d = b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != t {
		d = e
		goto g
	}
	l = e
	goto f
}
func Fn33528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn33537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn33567(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	var f j
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = l1 * 24
	c = e
	a = d
	for {
		if c != 0 {
			*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = 0
			f = 9221120237041090560
			*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = f
			*J(p.Add(b, v(u(a))+8)) = f
			*I(p.Add(b, u(a))) = 10841392
			c = c + -24
			a = a + 24
			continue
		}
		break
		break
	}
	*I(p.Add(b, v(u(l0))+4)) = d + e
	return
}
func Fn33569(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	var f j
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = l1 * 24
	c = e
	a = d
	for {
		if c == 0 {
			break
		}
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = 0
		f = 9221120237041090560
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = f
		*J(p.Add(b, v(u(a))+8)) = f
		*I(p.Add(b, u(a))) = 10841392
		c = c + -24
		a = a + 24
		continue
		break
	}
	*I(p.Add(b, v(u(l0))+8)) = d + e
	return
}
func Fn33896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn33898(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32838(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn33977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, q, r, g, h, j, k, s, d, e, t, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = n
	c = 0
	f = 1
b:
	o = base.B2i32(b == l1+24)
	if b == l1+24 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if f&1 == 0 {
		goto c
	}
	h = g
d:
	j = 0
	k = *I(p.Add(a, v(u(b))+4))
	if k == j {
		goto e
	}
	s = Fn31424(m, k)
	a = m.M
	l = s
f:
	b = l
	c = h
	f = j
	goto b
a:
	return o
c:
	if c != g {
		goto a
	}
	h = c
	goto d
e:
	d = b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != t {
		d = e
		goto g
	}
	l = e
	goto f
}
func Fn33995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn34004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn34100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B, C i
	var E, F, G, r, H, J, K, L, N, s, O, P d
	_ = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = *D(p.Add(a, v(u(l0))+16))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = base.F64_ge(r, H) & base.F64_le(r, J)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*D(p.Add(a, v(u(c))+8)) = N
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	g = base.F64_ge(s, O) & base.F64_le(s, P)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	B = Fn34097(m, q, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn34124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b j
	var c, d i
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	*J(p.Add(a, v(u(l0))+8)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = b
	*J(p.Add(a, v(u(l0))+32)) = b
	c = 10841392
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, v(u(l0))+24)) = c
	Fn34125(m, l1, l0, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn34144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var d, a, e, f i
	var c j
	d = m.G0
	a = d - 32
	m.G0 = a
	c = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = c
	*J(p.Add(b, v(u(a))+16)) = c
	*I(p.Add(b, v(u(a))+8)) = 10841392
	e = Fn34145(m, l0, l1, a+8, l2, l3, l4, l5)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 32
	return base.B2i32(e != 0)
}
func Fn34192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B, C i
	var E, F, G, r, H, J, K, L, N, s, O, P d
	_ = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = *D(p.Add(a, v(u(l0))+16))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = base.F64_ge(r, H) & base.F64_le(r, J)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*D(p.Add(a, v(u(c))+8)) = N
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	g = base.F64_ge(s, O) & base.F64_le(s, P)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	B = Fn34097(m, q, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn34288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B, C i
	var E, F, G, r, H, J, K, L, N, s, O, P d
	_ = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = *D(p.Add(a, v(u(l0))+8))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	f = base.F64_ge(r, H) & base.F64_le(r, J)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(c))+16)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(c))+8)) = N
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+8))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	g = base.F64_ge(s, O) & base.F64_le(s, P)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	B = Fn34097(m, q, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn34289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var O, e, P, h, Q, b, n, f, j, R, c, o, g, q, r, s i
	var S, T i
	var t, w, x, k, y, U, z, A, B, C, V, W, X, Y, E, F d
	var G, l, H, Z, J, K, L, N, aa, ab, ac, ad d
	_ = S
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = m.G0
	b = Q - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	U = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(U, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(V, W) != 0 {
		f = n
		goto b
	}
	X = *D(p.Add(a, v(u(l0))+8))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(X, Y) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	j = *I(p.Add(a, u(e)))
	R = m.G0
	c = R - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	Z = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(Z, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	if base.F64_lt(aa, ab) != 0 {
		g = o
		goto d
	}
	ac = *D(p.Add(a, v(u(l1))+8))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 8)))
	if base.F64_gt(ac, ad) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	S = Fn34287(m, s, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn34502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, q, r, g, h, j, k, s, d, e, t, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = n
	c = 0
	f = 1
b:
	o = base.B2i32(b == l1+24)
	if b == l1+24 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if f&1 == 0 {
		goto c
	}
	h = g
d:
	j = 0
	k = *I(p.Add(a, v(u(b))+4))
	if k == j {
		goto e
	}
	s = Fn31424(m, k)
	a = m.M
	l = s
f:
	b = l
	c = h
	f = j
	goto b
a:
	return o
c:
	if c != g {
		goto a
	}
	h = c
	goto d
e:
	d = b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != t {
		d = e
		goto g
	}
	l = e
	goto f
}
func Fn34520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn34529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn34648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, q, r, g, h, j, k, s, d, e, t, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = n
	c = 0
	f = 1
b:
	o = base.B2i32(b == l1+24)
	if b == l1+24 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if f&1 == 0 {
		goto c
	}
	h = g
d:
	j = 0
	k = *I(p.Add(a, v(u(b))+4))
	if k == j {
		goto e
	}
	s = Fn31424(m, k)
	a = m.M
	l = s
f:
	b = l
	c = h
	f = j
	goto b
a:
	return o
c:
	if c != g {
		goto a
	}
	h = c
	goto d
e:
	d = b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != t {
		d = e
		goto g
	}
	l = e
	goto f
}
func Fn34666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn34675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn35195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, j, k, l, n, o, q, r, s, e, f, t, c, w, g i
	var x, y, z, A d
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*D(p.Add(a, u(b))) = y
	e = b + 8
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	z = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	A = *D(p.Add(a, u(b)))
	if base.F64_lt(z, A) == f {
		g = f
		goto b
	}
	w = Fn29441(m, b, e, c+15)
	a = m.M
	g = w ^ 1
b:
	m.G0 = c + 16
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn35196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, j, k, l, n, o, q, r, s, e, f, t, c, w, g i
	var x, y, z, A d
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*D(p.Add(a, u(b))) = y
	e = b + 8
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	z = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	A = *D(p.Add(a, u(b)))
	if base.F64_lt(z, A) == f {
		g = f
		goto b
	}
	w = Fn29441(m, b, e, c+15)
	a = m.M
	g = w ^ 1
b:
	m.G0 = c + 16
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn35387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn35389(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29450(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn35391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = base.I32_div_s(c-d, i(-24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn35392(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn35419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d, j, c, k, l, f, g, n, h, o, q, r, s, b, t i
	var w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l3 != 0 {
		goto e
	}
	if u(e+-1) < 2 {
		goto b
	}
c:
	return 0
b:
	d = 0
	j = Fn35437(m, l1)
	a = m.M
	if j != 0 {
		b = d
		goto a
	}
	c = l1 + 8
	k = Fn35436(m, c)
	a = m.M
	if k != 0 {
		b = d
		goto a
	}
	l = Fn35438(m, l1)
	a = m.M
	if l == 0 {
		b = d
		goto a
	}
	f = 0
	g = Fn35411(m, c)
	a = m.M
	n = Fn35439(m, c)
	a = m.M
	if g != f-n {
		b = f
		goto a
	}
	if g != 0 {
		b = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	r = Fn35440(m, c)
	a = m.M
	s = Fn29555(m, o, q, r)
	a = m.M
	b = base.B2i32(s == -1)
a:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	Fn35345(m, l4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn35345(m, l4, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	return 1
e:
	if e != 4 {
		goto c
	}
	goto b
d:
	return 0
}
func Fn35475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x, y i
	var o, z, A, q, B, C, r, E, F, s, G, H d
	_ = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ge(o, z) == f {
		c = f
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_le(o, A) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	B = *D(p.Add(a, v(u(l0))+16))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	c = base.F64_ge(q, B) & base.F64_le(q, C)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ge(r, E) == g {
		e = g
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_le(r, F) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	G = *D(p.Add(a, v(u(l1))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	e = base.F64_ge(s, G) & base.F64_le(s, H)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	x = Fn32146(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn35506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn35508(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29450(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn35662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x, y i
	var o, z, A, q, B, C, r, E, F, s, G, H d
	_ = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ge(o, z) == f {
		c = f
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_le(o, A) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	B = *D(p.Add(a, v(u(l0))+16))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	c = base.F64_ge(q, B) & base.F64_le(q, C)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ge(r, E) == g {
		e = g
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_le(r, F) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	G = *D(p.Add(a, v(u(l1))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	e = base.F64_ge(s, G) & base.F64_le(s, H)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	x = Fn32146(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn35813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l3 != 0 {
		goto d
	}
	if u(b+-1) < 2 {
		goto b
	}
c:
	return 0
b:
	c = Fn35804(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	Fn35744(m, l4, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn35744(m, l4, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 1
d:
	if b != 4 {
		goto c
	}
	goto b
a:
	return 0
}
func Fn35849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B, C i
	var E, F, G, r, H, J, K, L, N, s, O, P d
	_ = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = *D(p.Add(a, v(u(l0))+16))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = base.F64_ge(r, H) & base.F64_le(r, J)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*D(p.Add(a, v(u(c))+8)) = N
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	g = base.F64_ge(s, O) & base.F64_le(s, P)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	B = Fn34097(m, q, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn36001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B, C i
	var E, F, G, r, H, J, K, L, N, s, O, P d
	_ = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = *D(p.Add(a, v(u(l0))+16))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = base.F64_ge(r, H) & base.F64_le(r, J)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*D(p.Add(a, v(u(c))+8)) = N
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	g = base.F64_ge(s, O) & base.F64_le(s, P)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	B = Fn34097(m, q, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn36688(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, b i
	c = 1
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if d == 6 {
		b = c
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 9 {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+44))
	if j != 15060140 {
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 2 {
		goto c
	}
	q = i(*B(p.Add(a, v(u(l0))+98)))
	if q == 250 {
		b = c
		goto a
	}
c:
	b = 0
a:
	return b
b:
	return 0
}
func Fn36702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, f, j, k, l, n, o, q, r, s, c, t, w, x i
	var y, d i
	e = 1
	g = Fn36686(m, l0, l1, 0, e, 255)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = e
		goto b
	}
	f = 1
	j = Fn36686(m, l0, l1, f, 2, 15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = f
		goto b
	}
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1752, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 4294967300
	*I(p.Add(a, v(u(l0))+44)) = o
	q = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(q)
	r = *I(p.Add(a, v(u(l0))+44))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
	c = s * 16777216
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		goto d
	}
	t = 15
	*B(p.Add(a, v(u(l0))+98)) = b(t)
c:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(y)
	d = 0
b:
	return d
a:
	return 0
d:
	if !(16777215 < u(c)) {
		w = 250
		*B(p.Add(a, v(u(l0))+98)) = b(w)
		goto c
	}
	x = 251
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	goto c
}
func Fn36723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c, e i
	var f j
	d = m.G0
	b = d - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_extend_i32_u(l2)<<9&549755813376 | 91
	c = Fn23650(m, l0, l1, l2, b+8, l3, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10278852
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = f&-497 | 80
	m.G0 = b + 16
	return c
}
func Fn36998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, l, f, b, c, g, n, d, h, k i
	var o j
	e = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l3 != 0 {
		f = e - l2
	} else {
		f = l2
	}
	b = l + f
	if 0 <= b {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*J(p.Add(a, v(u(c))+16)) = o | 2199023255552
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		if g == 0 {
			d = e
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
			d = n
		}
		if b < d {
			h = b
		} else {
			h = d
		}
		k = h
	} else {
		k = -1
	}
	*I(p.Add(a, u(l1))) = k
	return
}
func Fn37173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g j
	var h, c, k, e i
	var l, n d
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	*J(p.Add(a, v(u(l0))+8)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = b
	*J(p.Add(a, v(u(l0))+32)) = b
	h = 10841320
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l0))+24)) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c != k {
		l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, v(u(l0))+8)) = l
		n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, v(u(l0))+16)) = n
		*D(p.Add(a, v(u(l0))+40)) = n
		*D(p.Add(a, v(u(l0))+32)) = l
		e = c + 24
		for {
			if e == k {
				break
			}
			Fn30812(m, l0, e)
			a = m.M
			e = e + 24
			continue
			break
		}
	} else {
		f = -4503599627370497
		*J(p.Add(a, v(u(l0))+32)) = f
		g = 9218868437227405311
		*J(p.Add(a, v(u(l0))+8)) = g
		*J(p.Add(a, v(u(l0))+40)) = f
		*J(p.Add(a, v(u(l0))+16)) = g
	}
	return
}
func Fn37188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn35391(m, l0, l1, l2, l3, b+8, 10)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29450(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn37204(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, b, d, e, f, a i
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if g != 0 {
		a = 0
	} else {
		b = 1
		d = i(*B(p.Add(c, u(l0))))
		if d == 84 {
			a = b
		} else {
			if u((d+-48)&255) < 10 {
				a = b
			} else {
				e = i(*B(p.Add(c, v(u(l0))+1)))
				if e == 84 {
					a = b
				} else {
					if u((e+-48)&255) < 10 {
						a = b
					} else {
						f = i(*B(p.Add(c, v(u(l0))+3)))
						a = base.B2i32(f == 84) | base.B2i32(u((f+-48)&255) < 10)
					}
				}
			}
		}
	}
	return a
}
func Fn37292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn37396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b j
	var c, d i
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	*J(p.Add(a, v(u(l0))+8)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = b
	*J(p.Add(a, v(u(l0))+32)) = b
	c = 10841392
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, v(u(l0))+24)) = c
	Fn33795(m, l1, l0, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn37411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn30227(m, l0, l1, l2, l3, b+8, 10)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn29850(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn37443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn37541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var s, h, c, t, b, k, l, n i
	var w, x, y, z, A, B, C, e, E, f, g, F, G, o, H, I d
	var K, L, N, O, q, r d
	var P, Q j
	s = m.G0
	h = 16
	c = s - h
	m.G0 = c
	t = m.G0
	b = t - 64
	m.G0 = b
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = w
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = x
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = B
	k = b + h
	Fn37550(m, b+48, k)
	a = m.M
	Fn37550(m, b+32, k)
	a = m.M
	C = *D(p.Add(a, v(u(b))+32))
	e = *D(p.Add(a, v(u(b))+48))
	E = *D(p.Add(a, v(u(b))+40))
	f = *D(p.Add(a, v(u(b))+56))
	g = base.F64_add(base.F64_mul(C, e), base.F64_mul(E, f))
	if base.F64_le(g, d(0)) == 0 {
		o = base.F64_add(base.F64_mul(e, e), base.F64_mul(f, f))
		if base.F64_le(o, g) == 0 {
			*D(p.Add(a, v(u(b))+8)) = base.F64_div(g, o)
			l = b + 48
			n = 8
			Fn37551(m, l, b+n)
			a = m.M
			Fn37552(m, b+16, l)
			a = m.M
			P = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = P
			Q = *J(p.Add(a, v(u(b))+16))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Q
		} else {
			H = *D(p.Add(a, v(u(l3))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = H
			I = *D(p.Add(a, v(u(l3))+16))
			*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = I
		}
	} else {
		F = *D(p.Add(a, v(u(l2))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = F
		G = *D(p.Add(a, v(u(l2))+16))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = G
	}
	m.G0 = b + 64
	K = *D(p.Add(a, v(u(l1))+8))
	L = *D(p.Add(a, u(c)))
	N = *D(p.Add(a, v(u(l1))+16))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	m.G0 = c + 16
	q = base.F64_sub(N, O)
	r = base.F64_sub(K, L)
	return base.F64_add(base.F64_mul(q, q), base.F64_add(base.F64_mul(r, r), d(0)))
}
func Fn37646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn37650(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn30801(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn37720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn37724(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32838(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn37914(m *base.Module, l0 int32) {
	a := m.M
	var o, e, q, r, f, s, g, h, t, j, k, w, c, x, y, l i
	var n, z i
	var A, C d
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	f = m.T0[r].(func(*base.Module, i) i)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))) = b(base.B2i32(f != 0))
	if u(f) < 2 {
		n = 0
		goto c
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = t + -24
	k = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	A = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = A
	C = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(c))) = C
	x = Fn29370(m, c+8, c)
	a = m.M
	if x == k {
		l = k
		goto d
	}
	y = Fn29440(m, h, j)
	a = m.M
	l = y
d:
	m.G0 = c + 16
	n = l ^ 1
c:
	z = 1
	*B(p.Add(a, v(u(l0))+8)) = b(z)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(n)
a:
	return
b:
	return
}
func Fn37989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, h, l, c, n, o, j, k, q i
	var r, s d
	if l1 == l2 {
		goto a
	}
	e = l1
	f = 1
b:
	g = e + 24
	if g == l2 {
		goto c
	}
	h = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	r = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = r
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(c))) = s
	n = Fn29370(m, c+8, c)
	a = m.M
	if n == h {
		j = h
		goto d
	}
	o = Fn29440(m, g, e)
	a = m.M
	j = o
d:
	m.G0 = c + 16
	if j != 0 {
		goto e
	}
	k = 1
	if f&k == 0 {
		e = g
		f = k
		goto b
	}
f:
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(q)
a:
	return
c:
	if f&1 == 0 {
		goto a
	}
	goto f
e:
	e = g
	f = f + 1
	goto b
}
func Fn38225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d, j, c, k, l, f, g, n, h, o, q, r, s, b, t i
	var w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l3 != 0 {
		goto e
	}
	if u(e+-1) < 2 {
		goto b
	}
c:
	return 0
b:
	d = 0
	j = Fn35437(m, l1)
	a = m.M
	if j != 0 {
		b = d
		goto a
	}
	c = l1 + 8
	k = Fn35436(m, c)
	a = m.M
	if k != 0 {
		b = d
		goto a
	}
	l = Fn35438(m, l1)
	a = m.M
	if l == 0 {
		b = d
		goto a
	}
	f = 0
	g = Fn35411(m, c)
	a = m.M
	n = Fn35439(m, c)
	a = m.M
	if g != f-n {
		b = f
		goto a
	}
	if g != 0 {
		b = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	r = Fn35440(m, c)
	a = m.M
	s = Fn29555(m, o, q, r)
	a = m.M
	b = base.B2i32(s == -1)
a:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	Fn38222(m, l4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn38222(m, l4, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	return 1
e:
	if e != 4 {
		goto c
	}
	goto b
d:
	return 0
}
func Fn38317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	f := m.M
	var d, a, e, k, g, c, h, l, j, n i
	if l1 == l2 {
		goto a
	}
	d = l1
	a = 1
b:
	e = d + 24
	if e == l2 {
		goto c
	}
	k = m.G0
	g = 32
	c = k - g
	m.G0 = c
	h = c + 16
	Fn29839(m, e, h)
	f = m.M
	Fn29839(m, d, c)
	f = m.M
	l = Fn29840(m, h, c)
	f = m.M
	m.G0 = c + g
	if l != 0 {
		goto d
	}
	j = 1
	if a&j == 0 {
		d = e
		a = j
		goto b
	}
e:
	n = 1
	*B(p.Add(f, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(n)
a:
	return
c:
	if a&1 == 0 {
		goto a
	}
	goto e
d:
	d = e
	a = a + 1
	goto b
}
func Fn38541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l3 != 0 {
		goto d
	}
	if u(b+-1) < 2 {
		goto b
	}
c:
	return 0
b:
	c = Fn35804(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	Fn38538(m, l4, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn38538(m, l4, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 1
d:
	if b != 4 {
		goto c
	}
	goto b
a:
	return 0
}
func Fn38629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, f, g, c, h, k, l, n, o, q, r, s, t, w, x, y i
	var d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e == 1 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if c == 70 {
		goto c
	}
	if c != 48 {
		goto d
	}
c:
	h = 1
	*B(p.Add(a, v(u(l1))+9)) = b(h)
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	o = *I(p.Add(a, v(u(l0))+24))
	if n|o == 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5, 1))))
	if s != 70 {
		goto f
	}
	t = 1
	*B(p.Add(a, v(u(l1))+9)) = b(t)
a:
	*I(p.Add(a, u(l0))) = 0
	d = 0
	*J(p.Add(a, v(u(l0))+24)) = d
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = d
	return
d:
	k = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((k+-58)&255) {
		goto g
	}
	l = 49
	*B(p.Add(a, v(u(l1))+2)) = b(l)
g:
	goto e
f:
	w = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((w+-58)&255) {
		goto h
	}
	x = 48
	*B(p.Add(a, v(u(l1))+5)) = b(x)
h:
	goto a
}
func Fn38861(m *base.Module, l0 int32) {
	a := m.M
	var k, d, l, n, e, o, f, q, r, s, g, c, h, t, j, w i
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	e = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))) = b(base.B2i32(e != 0))
	if u(e) < 2 {
		j = 0
		goto c
	}
	f = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	s = m.G0
	g = 32
	c = s - g
	m.G0 = c
	h = c + 16
	Fn29839(m, q, h)
	a = m.M
	Fn29839(m, r+-24, c)
	a = m.M
	t = Fn29840(m, h, c)
	a = m.M
	m.G0 = c + g
	j = t ^ 1
c:
	w = 1
	*B(p.Add(a, v(u(l0))+8)) = b(w)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(j)
a:
	return
b:
	return
}
func Fn38872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, f, g, c, h, k, l, n, o, q, r, s, t, w, x, y i
	var d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e == 1 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if c == 70 {
		goto c
	}
	if c != 48 {
		goto d
	}
c:
	h = 1
	*B(p.Add(a, v(u(l1))+9)) = b(h)
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	o = *I(p.Add(a, v(u(l0))+24))
	if n|o == 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5, 1))))
	if s != 70 {
		goto f
	}
	t = 1
	*B(p.Add(a, v(u(l1))+9)) = b(t)
a:
	*I(p.Add(a, u(l0))) = 0
	d = 0
	*J(p.Add(a, v(u(l0))+24)) = d
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+29)), 0, 8))) = d
	return
d:
	k = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((k+-58)&255) {
		goto g
	}
	l = 49
	*B(p.Add(a, v(u(l1))+2)) = b(l)
g:
	goto e
f:
	w = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((w+-58)&255) {
		goto h
	}
	x = 48
	*B(p.Add(a, v(u(l1))+5)) = b(x)
h:
	goto a
}
func Fn39353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	*I(p.Add(a, v(u(b))+20)) = l4
	g = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = g
	Fn39636(m, l0, l1, l2, l3, b+8, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn39637(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn39636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	g = base.I32_div_s(c-d, i(24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn39638(m, l2, d, c, l1, l3, b, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn39889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch b {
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
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn31892(m, l0, j+k*24, l6, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn40022(m, l0, f+g*28, l6, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn40022(m, l0, c+d*28, l6, l5)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn39948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x i
	var o, y, z, q, A, B, r, C, E, s, F, G d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ge(o, y) == f {
		c = f
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_le(o, z) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	A = *D(p.Add(a, v(u(l0))+16))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	c = base.F64_ge(q, A) & base.F64_le(q, B)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ge(r, C) == g {
		e = g
		goto b
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_le(r, E) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	F = *D(p.Add(a, v(u(l1))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	e = base.F64_ge(s, F) & base.F64_le(s, G)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	Fn39857(m, n, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn39949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, e, g, q, r, s, c, f, h, t, w, x, d, j i
	var k, l, y i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = n
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == o {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch q + -3 {
	case 0, 2:
		c = g
		goto a
	default:
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 1))))
	if r != 1 {
		c = g
		goto a
	}
	s = Fn30848(m, l0, e+120)
	a = m.M
	c = s ^ 1
a:
	f = *I(p.Add(a, u(b)))
	h = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch t + -3 {
	case 0, 2:
		d = h
		goto b
	default:
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 1))))
	if w != 1 {
		d = h
		goto b
	}
	x = Fn30848(m, l1, f+120)
	a = m.M
	d = x ^ 1
b:
	if c != 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
e:
	if d != 0 {
		goto g
	}
	j = l3
h:
	if c != 0 {
		goto i
	}
	k = l3
j:
	if c != 0 {
		goto k
	}
	l = l4
l:
	Fn39859(m, l, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	j = l5
	goto h
i:
	k = j
	goto j
k:
	l = k
	goto l
m:
	return
}
func Fn39993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 178956971 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 24
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn40033(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	var f j
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = l1 * 24
	c = e
	a = d
	for {
		if c != 0 {
			*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = 0
			f = 9221120237041090560
			*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = f
			*J(p.Add(b, v(u(a))+8)) = f
			*I(p.Add(b, u(a))) = 10841320
			c = c + -24
			a = a + 24
			continue
		}
		break
		break
	}
	*I(p.Add(b, v(u(l0))+4)) = d + e
	return
}
func Fn40067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, e, g, q, r, s, c, f, h, t, w, x, d, j i
	var k, l, y i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = n
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == o {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 268, 1))))
	if q != 1 {
		c = g
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 270, 1))))
	if r&1 != 0 {
		c = g
		goto a
	}
	s = Fn31858(m, e, l0)
	a = m.M
	c = s
a:
	f = *I(p.Add(a, u(b)))
	h = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 268, 1))))
	if t != 1 {
		d = h
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 270, 1))))
	if w&1 != 0 {
		d = h
		goto b
	}
	x = Fn31858(m, f, l1)
	a = m.M
	d = x
b:
	if c != 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
e:
	if d != 0 {
		goto g
	}
	j = l3
h:
	if c != 0 {
		goto i
	}
	k = l3
j:
	if c != 0 {
		goto k
	}
	l = l4
l:
	Fn39857(m, l, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	j = l5
	goto h
i:
	k = j
	goto j
k:
	l = k
	goto l
m:
	return
}
func Fn40128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch b {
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
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn33855(m, l0, j+k*24, l6, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn40279(m, l0, f+g*28, l6, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn40279(m, l0, c+d*28, l6, l5)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn40199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B i
	var C, E, F, r, G, H, J, K, L, s, N, O d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	C = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = F
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	G = *D(p.Add(a, v(u(l0))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = base.F64_ge(r, G) & base.F64_le(r, H)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	J = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = J
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*D(p.Add(a, v(u(c))+8)) = L
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	N = *D(p.Add(a, v(u(l1))+16))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	g = base.F64_ge(s, N) & base.F64_le(s, O)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	Fn40099(m, q, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn40200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, e, g, q, r, s, c, f, h, t, w, x, d, j i
	var k, l, y i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = n
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == o {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch q + -3 {
	case 0, 2:
		c = g
		goto a
	default:
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 1))))
	if r != 1 {
		c = g
		goto a
	}
	s = Fn32903(m, l0, e+120)
	a = m.M
	c = s ^ 1
a:
	f = *I(p.Add(a, u(b)))
	h = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch t + -3 {
	case 0, 2:
		d = h
		goto b
	default:
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 1))))
	if w != 1 {
		d = h
		goto b
	}
	x = Fn32903(m, l1, f+120)
	a = m.M
	d = x ^ 1
b:
	if c != 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
e:
	if d != 0 {
		goto g
	}
	j = l3
h:
	if c != 0 {
		goto i
	}
	k = l3
j:
	if c != 0 {
		goto k
	}
	l = l4
l:
	Fn40101(m, l, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	j = l5
	goto h
i:
	k = j
	goto j
k:
	l = k
	goto l
m:
	return
}
func Fn40249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 178956971 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 24
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn40385(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var c, f, g, h, j, a, k, l, e, n i
	var o d
	c = l1 + 4
	f = Fn40733(m, l0, c, l2)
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
	o = Fn40734(m, l0, e, l2)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		return o
	}
a:
	return d(0)
d:
	k = Fn40733(m, l0, a, l2)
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
func Fn40515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, c, e, f, g, h, j, k, l, n d
	var o, q, r i
	if l7 == 0 {
		goto b
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	Fn40517(m, l0, l1, b, c, e, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	if l8 == 0 {
		goto c
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	Fn40517(m, l0, l2, f, g, h, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
c:
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	Fn40518(m, l0, l1, l2, j, k, l, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
}
func Fn40516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, c, e, f, g, h, j, k, l, n d
	var o, q, r i
	if l7 == 0 {
		goto b
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 8)))
	Fn40517(m, l0, l1, b, c, e, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	if l8 == 0 {
		goto c
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	Fn40517(m, l0, l2, f, g, h, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
c:
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 8)))
	Fn40518(m, l0, l1, l2, j, k, l, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
}
func Fn40520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 268435456 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 4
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
func Fn40612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, j, o, q, r, c, d, s, e, t, w, x, k, l, y i
	var n, z, A, C, D, b, f, E, F i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l3 != 0 {
		goto h
	}
	if u(g+-1) < 2 {
		goto c
	}
d:
	return 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 81, 1))))
	if o != 1 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	r = *I(p.Add(a, v(u(j))+60))
	if q+1 < r {
		goto e
	}
	f = 0
f:
	if f == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	Fn35345(m, l4, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn35345(m, l4, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	return 1
h:
	if g != 4 {
		goto d
	}
	goto c
e:
	c = 0
	d = l1 + 8
	s = Fn40609(m, d)
	a = m.M
	if s != 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	t = *I(p.Add(a, v(u(l1))+196))
	w = *I(p.Add(a, v(u(l1))+200))
	if t|w != 0 {
		goto i
	}
	x = *I(p.Add(a, v(u(l1))+32))
	if x != 2 {
		goto j
	}
	if e != -1 {
		goto b
	}
	b = c
a:
	f = b
	goto f
b:
	k = 0
	l = Fn40603(m, d)
	a = m.M
	y = Fn40616(m, d)
	a = m.M
	if l != k-y {
		b = k
		goto a
	}
	if l == 0 {
		goto k
	}
	f = 1
	goto f
i:
	if e != 1 {
		b = c
		goto a
	}
	goto b
j:
	if e == 0 {
		goto b
	}
	b = c
	goto a
k:
	n = *I(p.Add(a, v(u(l1))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	C = Fn40617(m, d)
	a = m.M
	D = Fn29555(m, z, A, C)
	a = m.M
	b = base.B2i32(D == -1)
	goto a
g:
	return 0
}
func Fn40657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 268435456 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 4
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
func Fn40774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 268435456 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 4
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
func Fn40862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l3 != 0 {
		goto d
	}
	if u(b+-1) < 2 {
		goto b
	}
c:
	return 0
b:
	c = Fn40863(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	Fn35744(m, l4, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn35744(m, l4, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 1
d:
	if b != 4 {
		goto c
	}
	goto b
a:
	return 0
}
func Fn40911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 268435456 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 4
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
func Fn41083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, h, e, j, f, g, c, d, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l2 <= b {
		goto a
	}
	if b < -1 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	j = base.I32_div_s(h-e, i(24))
	if j <= l2 {
		goto a
	}
	f = 1
	g = b + f
	c = e + g*24
	d = l2 - g + f
b:
	if d == 0 {
		goto a
	}
	Fn32813(m, l4, c, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = c + 24
	d = d + -1
	goto b
a:
	return
c:
	return
}
func Fn41168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, h, e, j, f, g, c, d, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l2 <= b {
		goto a
	}
	if b < -1 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	j = base.I32_div_s(h-e, i(24))
	if j <= l2 {
		goto a
	}
	f = 1
	g = b + f
	c = e + g*24
	d = l2 - g + f
b:
	if d == 0 {
		goto a
	}
	Fn30776(m, l4, c, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = c + 24
	d = d + -1
	goto b
a:
	return
c:
	return
}
func Fn41208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, c, k, l, d, n, e, o, q, r, g, h, s, j, t, w i
	var x, y, b, z, A i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l3 != 0 {
		goto f
	}
	if u(f+-1) < 2 {
		goto c
	}
d:
	return 0
c:
	c = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = Fn30901(m, k)
	a = m.M
	if l != 0 {
		b = c
		goto a
	}
	d = l1 + 8
	n = Fn41206(m, d)
	a = m.M
	if n != 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
	o = *I(p.Add(a, v(u(l1))+212))
	q = *I(p.Add(a, v(u(l1))+216))
	if o|q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l1))+32))
	if r != 2 {
		goto h
	}
	if e != -1 {
		goto b
	}
	b = c
a:
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 1
	*I(p.Add(a, v(u(l0))+40)) = 3
	*I(p.Add(a, v(u(l0))+24)) = l2
	Fn41203(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+40)) = 4
	Fn41203(m, l4, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	return 1
f:
	if f != 4 {
		goto d
	}
	goto c
b:
	g = 0
	h = Fn41200(m, d)
	a = m.M
	s = Fn41210(m, d)
	a = m.M
	if h != g-s {
		b = g
		goto a
	}
	if h != 0 {
		b = 1
		goto a
	}
	j = *I(p.Add(a, v(u(l1))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	x = Fn41211(m, d)
	a = m.M
	y = Fn29555(m, t, w, x)
	a = m.M
	b = base.B2i32(y == -1)
	goto a
g:
	if e != 1 {
		b = c
		goto a
	}
	goto b
h:
	if e == 0 {
		goto b
	}
	b = c
	goto a
e:
	return 0
}
func Fn41214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x, y i
	var o, z, A, q, B, C, r, E, F, s, G, H d
	_ = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ge(o, z) == f {
		c = f
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_le(o, A) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	B = *D(p.Add(a, v(u(l0))+16))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	c = base.F64_ge(q, B) & base.F64_le(q, C)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ge(r, E) == g {
		e = g
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_le(r, F) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	G = *D(p.Add(a, v(u(l1))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	e = base.F64_ge(s, G) & base.F64_le(s, H)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	x = Fn32146(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn41253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	g = base.I32_div_s(c-d, i(24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn29452(m, l2, d, c, l1, l3, b, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn41278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x, y i
	var o, z, A, q, B, C, r, E, F, s, G, H d
	_ = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ge(o, z) == f {
		c = f
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_le(o, A) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	B = *D(p.Add(a, v(u(l0))+16))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	c = base.F64_ge(q, B) & base.F64_le(q, C)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ge(r, E) == g {
		e = g
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_le(r, F) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	G = *D(p.Add(a, v(u(l1))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	e = base.F64_ge(s, G) & base.F64_le(s, H)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	x = Fn32146(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn41288(m *base.Module, l0 int32) {
	a := m.M
	var j, k, c, d, e, f, g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	c = k
b:
	if c == j {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	f = base.I32_div_s(e-d, i(24))
	if u(f) < 2 {
		goto c
	}
	g = -24
d:
	if d != e+g {
		goto e
	}
	h = c + 8
	*I(p.Add(a, u(l0))) = h
	c = h
	goto b
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(base.B2i32(u(f) < 2))
	goto a
c:
	g = 0
	goto d
}
func Fn41308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x, y i
	var o, z, A, q, B, C, r, E, F, s, G, H d
	_ = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_ge(o, z) == f {
		c = f
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_le(o, A) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	B = *D(p.Add(a, v(u(l0))+16))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	c = base.F64_ge(q, B) & base.F64_le(q, C)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ge(r, E) == g {
		e = g
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_le(r, F) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	G = *D(p.Add(a, v(u(l1))+16))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	e = base.F64_ge(s, G) & base.F64_le(s, H)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	x = Fn32146(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn41317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, w, h, f, c, j, g, e, k, l, n, x, y i
	var o, z, A, q, B, C, r, E, F, s, G, H d
	_ = x
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == w {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_ge(o, z) == f {
		c = f
		goto a
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_le(o, A) == 0 {
		c = f
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	B = *D(p.Add(a, v(u(l0))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = base.F64_ge(q, B) & base.F64_le(q, C)
a:
	j = *I(p.Add(a, u(b)))
	g = 0
	r = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_ge(r, E) == g {
		e = g
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_le(r, F) == 0 {
		e = g
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	G = *D(p.Add(a, v(u(l1))+8))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	e = base.F64_ge(s, G) & base.F64_le(s, H)
b:
	if c != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l3
h:
	if c != 0 {
		goto i
	}
	l = l3
j:
	if c != 0 {
		goto k
	}
	n = l4
l:
	x = Fn32146(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto m
	}
f:
	b = b + 4
	goto c
d:
	return
g:
	k = l5
	goto h
i:
	l = k
	goto j
k:
	n = l
	goto l
m:
	return
}
func Fn41318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, c, q, f, g, b, h, j, e, k, l, n, r, s i
	var t, w, x, y, z, A, B, C, E, F, G, H, J, K, L, N d
	_ = r
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == q {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = 1
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(t, w) != 0 {
		b = g
		goto a
	}
	x = *D(p.Add(a, u(l0)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(x, y) != 0 {
		b = g
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	A = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(z, A) != 0 {
		b = g
		goto a
	}
	B = *D(p.Add(a, v(u(l0))+8))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(B, C) != 0 {
		b = g
		goto a
	}
	b = 0
a:
	h = *I(p.Add(a, u(c)))
	j = 1
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if base.F64_lt(E, F) != 0 {
		e = j
		goto b
	}
	G = *D(p.Add(a, u(l1)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_gt(G, H) != 0 {
		e = j
		goto b
	}
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	K = *D(p.Add(a, v(u(h))+8))
	if base.F64_lt(J, K) != 0 {
		e = j
		goto b
	}
	L = *D(p.Add(a, v(u(l1))+8))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(L, N) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	if b == 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
e:
	if e != 0 {
		goto g
	}
	k = l5
h:
	if b != 0 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	n = l
l:
	r = Fn32299(m, n, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto m
	}
f:
	c = c + 4
	goto c
d:
	return
g:
	k = l3
	goto h
i:
	l = l3
	goto j
k:
	n = l4
	goto l
m:
	return
}
func Fn41379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l3 != 0 {
		goto d
	}
	if u(b+-1) < 2 {
		goto b
	}
c:
	return 0
b:
	c = Fn41380(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 1
	*I(p.Add(a, v(u(l0))+40)) = 3
	*I(p.Add(a, v(u(l0))+24)) = l2
	Fn32933(m, l4, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = 4
	Fn32933(m, l4, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 1
d:
	if b != 4 {
		goto c
	}
	goto b
a:
	return 0
}
func Fn41415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l3 != 0 {
		goto d
	}
	if u(b+-1) < 2 {
		goto b
	}
c:
	return 0
b:
	c = Fn41416(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 1
	*I(p.Add(a, v(u(l0))+40)) = 3
	*I(p.Add(a, v(u(l0))+24)) = l2
	Fn41410(m, l4, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = 4
	Fn41410(m, l4, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 1
d:
	if b != 4 {
		goto c
	}
	goto b
a:
	return 0
}
func Fn41421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B, C i
	var E, F, G, r, H, J, K, L, N, s, O, P d
	_ = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = *D(p.Add(a, v(u(l0))+16))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = base.F64_ge(r, H) & base.F64_le(r, J)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*D(p.Add(a, v(u(c))+8)) = N
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	g = base.F64_ge(s, O) & base.F64_le(s, P)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	B = Fn34097(m, q, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn41460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, c, d, g, e, h, k i
	var l j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	g = base.I32_div_s(c-d, i(24))
	if u(g) < 2 {
		goto a
	}
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn29852(m, l2, d, c, l1, l3, b, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn41486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B, C i
	var E, F, G, r, H, J, K, L, N, s, O, P d
	_ = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = *D(p.Add(a, v(u(l0))+16))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = base.F64_ge(r, H) & base.F64_le(r, J)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*D(p.Add(a, v(u(c))+8)) = N
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	g = base.F64_ge(s, O) & base.F64_le(s, P)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	B = Fn34097(m, q, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn41497(m *base.Module, l0 int32) {
	a := m.M
	var j, k, c, d, e, f, g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	c = k
b:
	if c == j {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	f = base.I32_div_s(e-d, i(24))
	if u(f) < 2 {
		goto c
	}
	g = -24
d:
	if d != e+g {
		goto e
	}
	h = c + 8
	*I(p.Add(a, u(l0))) = h
	c = h
	goto b
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(base.B2i32(u(f) < 2))
	goto a
c:
	g = 0
	goto d
}
func Fn41522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B, C i
	var E, F, G, r, H, J, K, L, N, s, O, P d
	_ = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = *D(p.Add(a, v(u(l0))+16))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	f = base.F64_ge(r, H) & base.F64_le(r, J)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*D(p.Add(a, v(u(c))+8)) = N
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+16))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	g = base.F64_ge(s, O) & base.F64_le(s, P)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	B = Fn34097(m, q, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn41532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, e, w, h, j, x, b, y, f, k, l, z, c, A, g, n i
	var o, q, B, C i
	var E, F, G, r, H, J, K, L, N, s, O, P d
	_ = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = t
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == w {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	y = Fn32949(m, b+24, b+16, b+8)
	a = m.M
	if y == j {
		f = j
		goto c
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	H = *D(p.Add(a, v(u(l0))+8))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	f = base.F64_ge(r, H) & base.F64_le(r, J)
c:
	m.G0 = b + 32
	k = *I(p.Add(a, u(e)))
	l = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(c))+16)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(c))+8)) = N
	A = Fn32949(m, c+24, c+16, c+8)
	a = m.M
	if A == l {
		g = l
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+8))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	g = base.F64_ge(s, O) & base.F64_le(s, P)
d:
	m.G0 = c + 32
	if f != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
e:
	if g != 0 {
		goto g
	}
	n = l3
h:
	if f != 0 {
		goto i
	}
	o = l3
j:
	if f != 0 {
		goto k
	}
	q = l4
l:
	B = Fn34097(m, q, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
f:
	e = e + 4
	goto a
b:
	return
g:
	n = l5
	goto h
i:
	o = n
	goto j
k:
	q = o
	goto l
m:
	return
}
func Fn41533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, e, P, h, Q, b, n, f, j, R, c, o, g, q, r, s i
	var S, T i
	var t, w, x, k, y, U, z, A, B, C, V, W, X, Y, E, F d
	var G, l, H, Z, J, K, L, N, aa, ab, ac, ad d
	_ = S
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = O
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == P {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = m.G0
	b = Q - 16
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(b))) = x
	if base.F64_lt(base.F64_sub(w, t), d(6.283185307179586)) == 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	y = base.F64_sub(k, x)
	if base.F64_lt(y, d(6.283185307179586)) == 0 {
		goto a
	}
	U = Fn29993(m, b+8, b)
	a = m.M
	z = *D(p.Add(a, v(u(b))+8))
	A = base.F64_add(U, z)
	if base.F64_gt(A, w) == 0 {
		goto a
	}
	B = base.F64_add(y, base.F64_add(A, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(B, k)), d(3.141592653589793)) != 0 {
		goto g
	}
	C = B
h:
	if base.F64_lt(C, z) != 0 {
		f = 1
		goto b
	}
a:
	n = 1
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(V, W) != 0 {
		f = n
		goto b
	}
	X = *D(p.Add(a, v(u(l0))+8))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(X, Y) != 0 {
		f = n
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	j = *I(p.Add(a, u(e)))
	R = m.G0
	c = R - 16
	m.G0 = c
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	*D(p.Add(a, u(c))) = G
	if base.F64_lt(base.F64_sub(F, E), d(6.283185307179586)) == 0 {
		goto c
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	H = base.F64_sub(l, G)
	if base.F64_lt(H, d(6.283185307179586)) == 0 {
		goto c
	}
	Z = Fn29993(m, c+8, c)
	a = m.M
	J = *D(p.Add(a, v(u(c))+8))
	K = base.F64_add(Z, J)
	if base.F64_gt(K, F) == 0 {
		goto c
	}
	L = base.F64_add(H, base.F64_add(K, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, l)), d(3.141592653589793)) != 0 {
		goto i
	}
	N = L
j:
	if base.F64_lt(N, J) != 0 {
		g = 1
		goto d
	}
c:
	o = 1
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	if base.F64_lt(aa, ab) != 0 {
		g = o
		goto d
	}
	ac = *D(p.Add(a, v(u(l1))+8))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 8)))
	if base.F64_gt(ac, ad) != 0 {
		g = o
		goto d
	}
	g = 0
d:
	m.G0 = c + 16
	if f == 0 {
		goto k
	}
	if g != 0 {
		goto l
	}
k:
	if g != 0 {
		goto m
	}
	q = l5
n:
	if f != 0 {
		goto o
	}
	r = q
p:
	if f != 0 {
		goto q
	}
	s = r
r:
	S = Fn34287(m, s, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto s
	}
l:
	e = e + 4
	goto e
f:
	return
g:
	C = k
	goto h
i:
	N = l
	goto j
m:
	q = l3
	goto n
o:
	r = l3
	goto p
q:
	s = l4
	goto r
s:
	return
}
func Fn41873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	b = Fn9012(m, 16)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
		*I(p.Add(a, u(b))) = 10981212
		*J(p.Add(a, v(u(b))+4)) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		return l0
	}
	e = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	m.T0[g].(func(*base.Module, i))(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn42104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, r, f, w, e, n, x i
	var y, z, c, A, g, h, B, C, E, F, b, k, o, q, l, G d
	var H, s, I d
	t = m.G0
	r = 16
	f = t - r
	m.G0 = f
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(y, z)
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	w = m.G0
	e = w - r
	m.G0 = e
	n = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(n) {
		if u(n) < 2146435072 {
			x = Fn11984(m, c, e)
			a = m.M
			g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			h = *D(p.Add(a, u(e)))
			switch x & 3 {
			default:
				B = Fn11985(m, h, g, 1)
				a = m.M
				b = B
			case 1:
				C = Fn11982(m, h, g)
				a = m.M
				b = C
			case 2:
				E = Fn11985(m, h, g, 1)
				a = m.M
				b = base.F64_neg(E)
			case 3:
				F = Fn11982(m, h, g)
				a = m.M
				b = base.F64_neg(F)
			}
		} else {
			b = base.F64_sub(c, c)
		}
	} else {
		if u(n) < 1045430272 {
			b = c
		} else {
			A = Fn11985(m, c, d(0), 0)
			a = m.M
			b = A
		}
	}
	m.G0 = e + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = b
	k = *D(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	if base.F64_ge(o, d(1e-07)) == 0 {
		s = base.F64_add(k, k)
	} else {
		q = d(1)
		l = base.F64_mul(o, k)
		G = Fn9283(m, base.F64_div(base.F64_sub(q, l), base.F64_add(l, q)))
		a = m.M
		H = *D(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8)))
		s = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), o), G), base.F64_div(k, base.F64_sub(q, base.F64_mul(l, l)))), H)
	}
	I = *D(p.Add(a, v(u(l1))+96))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_div(base.F64_mul(s, d(0.5)), I)
	m.G0 = f + 16
	return
}
func Fn42105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, k, g, o i
	var t, G, H, c, e, w, b, x, f, y, z, h, A, q, B, C d
	var l, I, r, n, J, K, E, L, N, O, P, Q d
	var s j
	F = m.G0
	k = F - 16
	m.G0 = k
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	c = base.F64_div(base.F64_mul(base.F64_add(t, t), G), H)
	s = base.I64_reinterpret_f64(c)
	g = base.I32_wrap_i64(j(v(s)>>32)) & 2147483647
	if u(g) < 1072693248 {
		goto c
	}
	if g+-1072693248|base.I32_wrap_i64(s) != 0 {
		goto d
	}
	l = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = l
	o = l0 + 304
	I = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	n = base.F64_add(r, r)
	J = Fn11987(m, n)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	E = base.F64_add(n, n)
	L = Fn11987(m, E)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	O = Fn11987(m, base.F64_add(n, E))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_mul(N, O), base.F64_add(base.F64_mul(K, L), base.F64_add(r, base.F64_mul(I, J))))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Q = *D(p.Add(a, v(u(l1))+96))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(P, Q)
	m.G0 = k + 16
	return
c:
	if 1071644671 < u(g) {
		goto e
	}
	if u(g+-1048576) < 1044381696 {
		C = c
		goto b
	}
	e = base.F64_mul(c, c)
	l = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto a
d:
	l = base.F64_div(d(0), base.F64_sub(c, c))
	goto a
b:
	l = C
	goto a
e:
	w = d(1)
	b = base.F64_mul(base.F64_sub(w, base.F64_abs(c)), d(0.5))
	x = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), w))
	f = base.F64_sqrt(b)
	if u(g) < 1072640819 {
		goto f
	}
	y = base.F64_add(base.F64_mul(f, x), f)
	q = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(y, y), d(-6.123233995736766e-17)))
g:
	if s < 0 {
		goto h
	}
	B = q
i:
	C = B
	goto b
f:
	z = d(0.7853981633974483)
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(f) & -4294967296)
	A = base.F64_div(base.F64_sub(b, base.F64_mul(h, h)), base.F64_add(f, h))
	q = base.F64_add(base.F64_sub(base.F64_sub(z, base.F64_add(h, h)), base.F64_sub(base.F64_mul(base.F64_add(f, f), x), base.F64_sub(d(6.123233995736766e-17), base.F64_add(A, A)))), z)
	goto g
h:
	B = base.F64_neg(q)
	goto i
}
func Fn42239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, c, h, k, l i
	var n, e j
	f = m.G0
	d = Fn9012(m, 296)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = Fn41958(m, d, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = e
		l = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))) = b(l)
		*I(p.Add(a, u(c))) = 10916612
		*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = e
		return c
	}
	k = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, d, 296)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, x, k, l, y, z, A, B, e, f, w, C, n, o, E d
	var F, G, H, b, q d
	var I, g, r, K, L, h, s, N i
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	c = base.F64_add(t, t)
	I = m.G0
	g = I - 16
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			K = Fn11984(m, c, g)
			a = m.M
			k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			l = *D(p.Add(a, u(g)))
			switch K & 3 {
			default:
				y = Fn11985(m, l, k, 1)
				a = m.M
				e = y
			case 1:
				z = Fn11982(m, l, k)
				a = m.M
				e = z
			case 2:
				A = Fn11985(m, l, k, 1)
				a = m.M
				e = base.F64_neg(A)
			case 3:
				B = Fn11982(m, l, k)
				a = m.M
				e = base.F64_neg(B)
			}
		} else {
			e = base.F64_sub(c, c)
		}
	} else {
		if u(r) < 1045430272 {
			e = c
		} else {
			x = Fn11985(m, c, d(0), 0)
			a = m.M
			e = x
		}
	}
	m.G0 = g + 16
	f = *D(p.Add(a, u(l2)))
	w = base.F64_add(c, e)
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = w
	L = m.G0
	h = L - 16
	m.G0 = h
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(s) {
		if u(s) < 2146435072 {
			N = Fn11984(m, f, h)
			a = m.M
			n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			o = *D(p.Add(a, u(h)))
			switch N & 3 {
			default:
				E = Fn11985(m, o, n, 1)
				a = m.M
				b = E
			case 1:
				F = Fn11982(m, o, n)
				a = m.M
				b = F
			case 2:
				G = Fn11985(m, o, n, 1)
				a = m.M
				b = base.F64_neg(G)
			case 3:
				H = Fn11982(m, o, n)
				a = m.M
				b = base.F64_neg(H)
			}
		} else {
			b = base.F64_sub(f, f)
		}
	} else {
		if u(s) < 1045430272 {
			b = f
		} else {
			C = Fn11985(m, f, d(0), 0)
			a = m.M
			b = C
		}
	}
	m.G0 = h + 16
	q = base.F64_sqrt(base.F64_div(base.F64_mul(b, d(6.283185307179586)), w))
	*D(p.Add(a, v(u(l1))+8)) = base.F64_div(q, b)
	*D(p.Add(a, u(l1))) = base.F64_div(base.F64_add(q, q), d(3.141592653589793))
	return
}
func Fn42359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, f, b, g, q, c, r, s, t, w i
	var x, h, y, z, j, A, B, C, e, k, l, n, E d
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = x
	g = 8
	h = d(0)
	q = m.G0
	c = q - f
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
	z = Fn11987(m, y)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
	j = d(1)
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, u(c))) = base.F64_sub(j, A)
	B = Fn41973(m, c+g, l1+f, c)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0+296)), 0, 8)))
	e = base.F64_div(B, C)
	if base.F64_lt(e, h) != 0 {
		goto b
	}
	k = h
c:
	if base.F64_gt(e, d(0)) != 0 {
		goto d
	}
	l = k
e:
	if base.F64_gt(base.F64_abs(e), d(1)) != 0 {
		goto f
	}
	n = e
g:
	E = Fn11979(m, n)
	a = m.M
	m.G0 = c + 16
	*D(p.Add(a, v(u(b))+8)) = E
	Fn42343(m, l2, b+8, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	Fn42360(m, l4, l5, s, t, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	k = d(-1)
	goto c
d:
	l = j
	goto e
f:
	n = l
	goto g
a:
	return
}
func Fn42452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, c, h, k, l i
	var n, e j
	f = m.G0
	d = Fn9012(m, 296)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = Fn41958(m, d, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = e
		l = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 243, 1))) = b(l)
		*I(p.Add(a, u(c))) = 10932856
		*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = e
		return c
	}
	k = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, d, 296)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn43207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, h, j, k, l, e i
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	d = Fn29445(m, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	*B(p.Add(a, v(u(d))+9)) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4708583521799411664
	*J(p.Add(a, v(u(c))+16)) = 4708606483430899712
	Fn38311(m, l0, l1, d, c+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = i(*B(p.Add(a, v(u(d))+9)))
	if j != 0 {
		e = 0
	} else {
		k = *I(p.Add(a, v(u(d))+12))
		l = Fn37966(m, k, d)
		a = m.M
		e = l
	}
	m.G0 = c + 32
	return e
}
func Fn43339(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, g, d, e, f, a i
	c = 0
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if g != 0 {
		a = c
		goto a
	}
	d = i(*B(p.Add(b, u(l0))))
	if d == 84 {
		goto b
	}
	if 9 < u((d+-48)&255) {
		a = c
		goto a
	}
b:
	e = i(*B(p.Add(b, v(u(l0))+2)))
	if e == 84 {
		goto c
	}
	if 9 < u((e+-48)&255) {
		a = c
		goto a
	}
c:
	f = i(*B(p.Add(b, v(u(l0))+6)))
	a = base.B2i32(f == 84) | base.B2i32(u((f+-48)&255) < 10)
a:
	return a
}
func Fn43625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, g, q, r, s, h, t, w, x, b, e, y, z, A, C i
	var D, E, F, G, H, K, L, N, c, d i
	var O, l, P, n j
	f = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if o&4 == f {
		d = f
	} else {
		g = 0
		q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(18379848), 4)))))
		if q == 1 {
			d = g
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4604, 4)))
			s = *I(p.Add(a, v(u(l1))+v(k[36])))
			if s < 0 {
				h = r
			} else {
				h = l1 + 4604
			}
			t = 0
			w = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
			b = *I(p.Add(a, base.MemoryEA(m, v(u(h+x*36)), 0, 4)))
			if b == t {
				d = 1
			} else {
				e = 0
				y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
				if y != 0 {
					c = e
				} else {
					z = *I(p.Add(a, v(u(b))+168))
					if z != 2 {
						O = *J(p.Add(a, v(u(b))+80))
						l = O
					} else {
						A = *I(p.Add(a, v(u(b))+120))
						C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
						D = *I(p.Add(a, v(u(b))+72))
						E = *I(p.Add(a, v(u(b))+100))
						l = base.I64_extend_i32_s(C + D - E)
					}
					if l != 0 {
						c = e
					} else {
						F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 4)))
						if F != 0 {
							c = e
						} else {
							G = *I(p.Add(a, v(u(b))+432))
							if G != 2 {
								P = *J(p.Add(a, v(u(b))+344))
								n = P
							} else {
								H = *I(p.Add(a, v(u(b))+384))
								K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
								L = *I(p.Add(a, v(u(b))+336))
								N = *I(p.Add(a, v(u(b))+364))
								n = base.I64_extend_i32_s(K + L - N)
							}
							c = base.B2i32(n == 0)
						}
					}
				}
				d = c
			}
		}
	}
	return d
}
func Fn43721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, k, l, d, n, o i
	var q, r, s j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	if f != 0 {
		b = l0 + 3244
	} else {
		b = 17711176
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = g
	h = *I(p.Add(a, v(u(l1))+40))
	c = *I(p.Add(a, v(u(l0))+744))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8))) = q
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	d = m.T0[l].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if d != 0 {
	} else {
		r = *J(p.Add(a, v(u(l0))+1072))
		o = *I(p.Add(a, v(u(l1))+40))
		s = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4))))
		*J(p.Add(a, v(u(l0))+1072)) = r + s
	}
	return d
}
func Fn43857(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, l, n, j, c, k, d, e, o, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = l0 + 8
	if g == h {
		goto a
	}
	b = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn43845(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(b))+4))
	if j == 0 {
		goto d
	}
	c = j
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k != 0 {
		c = k
		goto e
	}
	f = c
f:
	if f != h {
		b = f
		goto b
	}
a:
	return
c:
	return
d:
	d = b
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != o {
		d = e
		goto g
	}
	f = e
	goto f
}
func Fn43861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn43883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 357913942 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 12
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn44060(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, e, c, h, j, l i
	f = m.G0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
	c = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6908, 4)))
	*I(p.Add(a, v(u(c))+v(k[37]))) = h + -1
	Fn24228(m, c+6900, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = f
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
func Fn44211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, b, e, j, c, k, l, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = g + 16
	e = d
c:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	c = j + -1
	if u(h) <= u(c) {
		goto a
	}
	k = *I(p.Add(a, u(l1)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+i(u(c)>>3))), 0, 1))))
	if i(u(l)>>(uint(c&7)%32))&1 == 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		b = b + 24
		e = f
		goto c
	}
b:
	return 1
a:
	return 0
}
func Fn44220(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, c, j, k, l, n i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	if 63 < u(f) {
		goto b
	}
	if d == 0 {
		goto a
	}
	g = Fn14703(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
a:
	return 0
b:
	if d == 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, v(u(b))+260)) = c
	*I(p.Add(a, v(u(b))+288)) = c
	*I(p.Add(a, v(u(b))+220)) = c
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 480, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
c:
	return 0
}
func Fn44232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, h, f, b, c, j, k, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = e
	b = d + 4
c:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 2))))
	if u(h) <= u(c) {
		goto a
	}
	j = *I(p.Add(a, u(l1)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+i(u(c)>>3))), 0, 1))))
	if i(u(k)>>(uint(c&7)%32))&1 != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g != 0 {
		f = g
		b = b + 4
		goto c
	}
a:
	return 0
b:
	return 1
	goto b
}
func Fn44522(m *base.Module, l0 int32) {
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
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44712(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var h, e, c, a, f, g, k i
	h = m.G0
	e = h - 16
	c = *I(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = i(u((32-base.I32_clz(c))*575) >> 12)
	f = a + 1
	g = -1
	k = i(j(c<<(uint(f)%32)) | j(i(j(g<<(uint(a)%32))^j(g))))
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(k)
	if u(c) < 128 {
	} else {
		*J(p.Add(d, base.MemoryEA(m, v(u(e)), 8, 8))) = j(v(base.I64_extend_i32_u(c)) >> (uint(base.I64_extend_i32_u(7-a)) % 64))
		if a == 0 {
		} else {
			base.MemoryCopy(m, l0+1, e+8, a)
		}
	}
	return f
}
func Fn44975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, d, b, h, j, k, e, l i
	Fn28456(m, l1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6896, 1))))
	if g != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6904, 4)))
	d = l1 + 6900
	if c == d {
		goto c
	}
	b = c
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, b+8, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(b))+4))
	if e != d {
		b = e
		goto d
	}
c:
	Fn44974(m, l0, l1, 0)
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
func Fn45272(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, c, h, d, j, e, k, f i
	g = m.G0
	a = g - 16
	m.G0 = a
	c = l0 + -2
	if 6 < u(c) {
		goto a
	}
	if i(base.Ui32(i(109))>>(uint(c&255)%32))&1 != 0 {
		goto b
	}
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a+12)), 0, 4)))
	d = h + -1
	if 16 < u(d) {
		e = 0
		goto c
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(d<<2)), 11000264, 4)))
	e = j
c:
	f = e
d:
	m.G0 = a + 16
	return f
b:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c<<2)), 11015580, 4)))
	f = k
	goto d
}
func Fn45367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, k, l, n, c, d i
	var o j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(f) <= u(b) {
		goto a
	}
	g = Fn45310(m, b, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = g + 72
	*I(p.Add(a, v(u(l0))+4)) = c
	d = c
c:
	*I(p.Add(a, v(u(l0))+4)) = d
	return
a:
	l = Fn45368(m, l0, l1)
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
func Fn45376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 76695845 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*56)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 56
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn45413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, k, c, l, d i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	c = Fn45464(m, g, h, k, l2+24, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if c != 0 {
	} else {
		e = *J(p.Add(a, v(u(b))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = e
		if e == 0 {
			d = 3
		} else {
			d = 1
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	}
	m.G0 = b + 16
	return c
}
func Fn45470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, c, k, l, n, o, q, r, s i
	if l2 != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, l0, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return f
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	c = j + i(u(l1)>>3)
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	l = k & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(c))) = b(l)
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = Fn9478(m, l2)
	a = m.M
	r = Fn28756(m, o+l1*20, l2, q, 15060140)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
b:
	return 0
}
func Fn45567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 80, 4)))
	c = m.T0[k].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, l1, l2, l3)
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
func Fn45570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, e, j, k, l, c, n, g, o, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, v(u(l0))+8))
	if h <= d {
		b = 2
		goto a
	}
	e = 2
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j == e {
		b = e
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	c = m.T0[l].(func(*base.Module, i, i, i, f) i)(m, l0, d, l1, f(0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	g = 2
	if c == g {
		b = g
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = o + 1
	b = c
a:
	return b
b:
	return 0
}
func Fn45606(m *base.Module, l0 int32) {
	a := m.M
	var f, d, e, g, b, h, j, l, n, o, q, c, r, s, t i
	f = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	if d == f {
	} else {
		Fn9018(m, d, 40)
		a = m.M
	}
	e = 18382892
	g = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18382896, 4)))
	if b == g {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn45590(m, e, h)
		a = m.M
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn45590(m, e, j)
		a = m.M
		l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < l {
		} else {
			n = *I(p.Add(a, v(u(b))+16))
			o = *I(p.Add(a, v(u(b))+24))
			Fn9018(m, n, o&2147483647)
			a = m.M
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	q = 0
	c = *I(p.Add(a, k[38]))
	if c == q {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn45607(m, r)
		a = m.M
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn45607(m, s)
		a = m.M
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
		Fn45590(m, c+20, t)
		a = m.M
		Fn9018(m, c, 32)
		a = m.M
	}
	return
}
func Fn45617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 357913942 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 12
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn45693(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f, g, h, j, k i
	b = 0
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	if c == b {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	m.T0[e].(func(*base.Module, i))(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	h = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < h {
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, j, k&2147483647)
	a = m.M
c:
	return
b:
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
func Fn45711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 84, 4)))
	c = m.T0[k].(func(*base.Module, i, i, i, i, i) i)(m, l0, d, l1, l2, 0)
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
func Fn45823(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, j, f, l, n, c, o, g, q, r, s, h, t, w, x i
	var y, z i
	_, _, _, _, _, _ = n, r, t, w, y, z
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	e = d + 1860
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if j&15 != 0 {
		goto a
	}
	f = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if l == f {
		goto b
	}
a:
	n = Fn9547(m, e, 0)
	a = m.M
b:
	c = d + 2812
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if o&15 != 0 {
		goto c
	}
	g = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if q == g {
		goto d
	}
c:
	r = Fn9547(m, c, 0)
	a = m.M
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7092, 1))))
	if s == 0 {
		goto e
	}
	h = 0
	*B(p.Add(a, v(u(d))+v(k[39]))) = b(h)
	t = Fn9550(m, c)
	a = m.M
	w = Fn45841(m, l0, l1, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
g:
	z = Fn9550(m, e)
	a = m.M
	return
e:
	y = Fn9550(m, c)
	a = m.M
	goto g
f:
	return
}
func Fn46059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn46727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, g, h, c, j, k, d, l, n, e i
	f = m.G0
	a = f - 1200
	m.G0 = a
	Fn46724(m, a, l1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	c = 0
	j = Fn15060(m, l0, 16, h, a+452, a+456, c, c)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		e = 1
		goto b
	}
	d = 0
	l = Fn15134(m, l0, 16, a, d, 1, d)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	m.G0 = a + 1200
	return e
a:
	return 0
}
func Fn46775(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, f, b, g, c, e, n, d, h, j, o, k i
	_ = n
	l = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18385940, 4)))
	if f == l {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = 18385940
	c = f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = base.B2i32(u(e) < u(b))
	if u(e) < u(b) {
		goto c
	}
	d = c
d:
	if u(e) < u(b) {
		goto e
	}
	h = 0
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 4)))
	if j != 0 {
		g = d
		c = j
		goto b
	}
	if d == 18385940 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(o) <= u(b) {
		k = 1
		goto g
	}
a:
	k = 0
g:
	return k
c:
	d = g
	goto d
e:
	h = 4
	goto f
}
func Fn47503(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47485(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47494(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47490(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47490(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47538(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47524(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47533(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47529(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47529(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47565(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47551(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47560(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47556(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47556(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47589(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47575(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47584(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47580(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47580(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47616(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47602(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47611(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47607(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47607(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47626(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47643(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47629(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47638(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47634(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47634(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47673(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47659(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47668(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47664(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47664(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47679(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47683(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47700(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47686(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47695(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47691(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47691(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47726(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47710(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47719(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47715(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47715(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47754(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	_, _, _ = d, h, l
	c = m.G0
	a = c - 48
	m.G0 = a
	d = Fn47740(m, a+12, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 236, 4))) = l1
	Fn47749(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn47745(m, a+12)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn47745(m, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 20
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, d, h, o, a, k, l, n i
	var e, f, q j
	_ = o
	c = l0 + 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = g
	h = c
b:
	f = *J(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 8)))
	o = base.B2i32(v(f) < v(e))
	if v(f) < v(e) {
		goto c
	}
	a = d
d:
	if v(f) < v(e) {
		goto e
	}
	k = 0
f:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(d+k)), 0, 4)))
	if l != 0 {
		d = l
		h = a
		goto b
	}
	if a == c {
		goto a
	}
	q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(q) <= v(e) {
		n = a
		goto g
	}
a:
	n = c
g:
	return base.B2i32(n != c)
c:
	a = h
	goto d
e:
	k = 4
	goto f
}
func Fn47818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 240
	g = Fn47542(m, c, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		e = 0
		goto b
	}
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	j = Fn47867(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47545(m, c, l2, l, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j
b:
	m.G0 = a + 16
	return e
a:
	return 0
}
func Fn47819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 480
	g = Fn47569(m, c, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		e = 0
		goto b
	}
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	j = Fn47872(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47572(m, c, l2, l, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j
b:
	m.G0 = a + 16
	return e
a:
	return 0
}
func Fn47820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 960
	g = Fn47620(m, c, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		e = 0
		goto b
	}
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	j = Fn47883(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47625(m, c, l2, l, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j
b:
	m.G0 = a + 16
	return e
a:
	return 0
}
func Fn47821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 960
	g = Fn47623(m, c, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		e = 0
		goto b
	}
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	j = Fn47884(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47627(m, c, l2, l, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j
b:
	m.G0 = a + 16
	return e
a:
	return 0
}
func Fn47822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 1440
	g = Fn47647(m, c, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		e = 0
		goto b
	}
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	j = Fn47895(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47654(m, c, l2, l, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j
b:
	m.G0 = a + 16
	return e
a:
	return 0
}
func Fn47826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 1920
	g = Fn47704(m, c, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		e = 0
		goto b
	}
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	j = Fn47909(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47707(m, c, l2, l, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j
b:
	m.G0 = a + 16
	return e
a:
	return 0
}
func Fn47827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 720
	g = Fn47593(m, c, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		e = 0
		goto b
	}
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	j = Fn47877(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47598(m, c, l2, l, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j
b:
	m.G0 = a + 16
	return e
a:
	return 0
}
func Fn47830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, h, d, j, k, l, n, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = l0 + 2160
	g = Fn47733(m, c, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		e = 0
		goto b
	}
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	j = Fn47846(m, l1, l2, 1, d, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+12))
	Fn47738(m, c, l2, l, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j
b:
	m.G0 = a + 16
	return e
a:
	return 0
}
func Fn48525(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, b, c, f, g, h, k, l, n, o, q, r i
	var s j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&g == 0 {
		goto a
	}
b:
	return -1
a:
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	s = m.T0[q].(func(*base.Module, i) j)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return s
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if h != 1 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if k != 0 {
		goto b
	}
	goto a
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn48554(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, b, c, f, g, h, k, l, n, o, q, r i
	var s j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&g == 0 {
		goto a
	}
b:
	return -1
a:
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	s = m.T0[q].(func(*base.Module, i) j)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return s
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if h != 1 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if k != 0 {
		goto b
	}
	goto a
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn48573(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, b, c, f, g, h, k, l, n, o, q, r i
	var s j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&g == 0 {
		goto a
	}
b:
	return -1
a:
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	s = m.T0[q].(func(*base.Module, i) j)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return s
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if h != 1 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if k != 0 {
		goto b
	}
	goto a
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn49283(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k, l j
	c = m.G0
	b = Fn9013(m, 16, 9685386)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	k = m.T0[f].(func(*base.Module, i) j)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	*I(p.Add(a, u(b))) = 11027292
b:
	return b
a:
	return 0
c:
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, b)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	goto a
}
func Fn49284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, c, f, g, h i
	var k j
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn47992(m, b+4, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	c = l0 + 16
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if -1 < f {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn9058(m, g)
		a = m.M
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = k
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = h
	m.G0 = b + 16
	return
}
func Fn50222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn50377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, k, l, n, d, o, q, r, s, t, w i
	var x, y i
	var z j
	c = l0 + -216
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-28)), 0, 4)))
	b = c + f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	z = m.T0[h].(func(*base.Module, i) j)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+-48)), 0, 4)))
	d = b + n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i, i, j, i) i)(m, b, l1, z, r)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
a:
	return 0
}
func Fn50520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, k, l, n, c i
	_ = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-48)), 0, 4)))
	b = l0 + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = 1
	*J(p.Add(a, v(u(l1))+4)) = 8589934593
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	l = Fn12400(m, l1+24, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	c = 16044116
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = c
	return 0
a:
	return 0
b:
	c = 16043996
	goto c
}
func Fn50961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, n, o, q, e, f i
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
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if l <= k {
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
	if k <= l {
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
func Fn51294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn51326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o i
	var b j
	_ = n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 208, 4)))
	b = m.T0[h].(func(*base.Module, i) j)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = base.B2i32(b == -1)
	if b == -1 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8))) = 17179869186
	n = Fn12400(m, l1+12, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = b
	*I(p.Add(a, v(u(l1))+24)) = 12
b:
	return l
a:
	return 0
}
func Fn51571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 89478486 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 48
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn51829(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11110460
	*I(p.Add(a, u(l0))) = 11110344
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, g)
		a = m.M
	}
	return l0
}
func Fn51859(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11110744
	*I(p.Add(a, u(l0))) = 11110628
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, g)
		a = m.M
	}
	return l0
}
func Fn51971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, r, e, s, k, f, t, w, g, x, l, y, z i
	var A, C, d, n, D, E j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	c = Fn9693(m, 132, q, 9685386)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		return 1
	}
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = A
	s = 12
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(c))+44)) = k
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = k
	*I(p.Add(a, v(u(c))+28)) = f
	d = 0
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(c))+96)) = h(w)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = d
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		goto b
	}
	l = 3
c:
	*I(p.Add(a, v(u(c))+52)) = l
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = l1
	*I(p.Add(a, u(c))) = 10261836
	D = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = E
	y = Fn51968(m, l0, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return y
	}
a:
	return 0
b:
	l = g
	goto c
}
func Fn51989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g i
	var h j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn12401(m, b+4, l0, l1, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		Fn9058(m, f)
		a = m.M
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(l0))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = g
	m.G0 = b + 16
	return
}
func Fn52054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, f, a, g, c, h, d i
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	a = 0
c:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0+a)), 0, 4)))
	c = Fn52054(m, g, l1+-1, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if c != 0 {
		goto e
	}
	d = a + 4
	if d != 1024 {
		a = d
		goto c
	}
a:
	return 0
b:
	e = m.T0[l2].(func(*base.Module, i, i) i)(m, l0, l3)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
d:
	return 0
e:
	return c
}
func Fn52092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if c != 3 {
		goto b
	}
	d = Fn52091(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return d
b:
	b = *I(p.Add(a, v(u(l0))+40))
	f = *I(p.Add(a, v(u(l0))+44))
	if u(f) < u(b+l2) {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, b, l1, l2)
d:
	g = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = g + l2
	return 0
a:
	return 0
c:
	h = *I(p.Add(a, v(u(l0))+92))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn52231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, k, d, l, n, o, c i
	e = m.G0
	b = e - 512
	m.G0 = b
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400693, 1))))
	if f != 0 {
		goto c
	}
	g = Fn52175(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 512
	return c
c:
	j = Fn52233(m, b, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn52175(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j|d != 0 {
		c = d
		goto b
	}
	n = Fn52175(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto b
	}
a:
	return 0
}
func Fn52243(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, j, k i
	_, _, _, _, _, _, _ = c, d, e, f, g, h, j
	c = *I(p.Add(a, base.MemoryEA(m, 18400788, 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 18400816, 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, 18400844, 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 18400732, 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 18400704, 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 18400760, 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, 18400872, 0, 4)))
	k = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18400900, 1))) = b(k)
	return
}
func Fn52337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, n, g, o, c, h, d, j, k, q, r, l i
	e = Fn9486(m, l2, 47)
	a = m.M
	if e != 0 {
		goto a
	}
	b = l2
b:
	f = Fn9486(m, b, 46)
	a = m.M
	if f != 0 {
		g = f
		goto c
	}
	n = Fn9478(m, b)
	a = m.M
	g = b + n
c:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if o != 0 {
		goto d
	}
	c = 11143716
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h == 0 {
		goto f
	}
	d = c + 4
	j = h
g:
	k = 0
	q = Fn52338(m, l0, l1, j, l2, k, l3, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	if q <= -1 {
		goto i
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l != 0 {
		d = d + 4
		j = l
		goto g
	}
f:
	return 0
a:
	b = e
	goto b
d:
	c = 11143724
	goto e
i:
	return -1
h:
	return 0
}
func Fn52459(m *base.Module, l0 int32) int32 {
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
	return l0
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
	return 0
}
func Fn52479(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, e, f, h i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18402864, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 12)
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
	f = *I(p.Add(a, k[40]))
	*I(p.Add(a, k[40])) = e
	if f == e {
	} else {
		h = *I(p.Add(a, k[41]))
		Fn9018(m, f, h<<2)
		a = m.M
	}
	return
}
func Fn52536(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, g, c, h, e, n, a, j, k, l, o, q, d i
	_ = n
	f = 0
	g = *I(p.Add(b, base.MemoryEA(m, 0, 18402932, 4)))
	if g == f {
		d = f
	} else {
		c = g
		h = 18402932
		for {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 4)))
			n = base.B2i32(u(e) < u(l0))
			if u(e) < u(l0) {
				a = h
			} else {
				a = c
			}
			if u(e) < u(l0) {
				j = 4
			} else {
				j = 0
			}
			k = *I(p.Add(b, base.MemoryEA(m, v(u(c+j)), 0, 4)))
			if k != 0 {
				c = k
				h = a
				continue
			}
			break
			break
		}
		l = 0
		if a == 18402932 {
			d = l
		} else {
			o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
			if u(l0) < u(o) {
				d = l
			} else {
				q = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
				d = q
			}
		}
	}
	return d
}
func Fn52537(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, g, c, h, e, o, b, k, l, q, r i
	var f, s, d j
	_ = o
	n = 0
	f = -1
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18402932, 4)))
	if g == n {
		d = f
	} else {
		c = g
		h = 18402932
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
			o = base.B2i32(u(e) < u(l0))
			if u(e) < u(l0) {
				b = h
			} else {
				b = c
			}
			if u(e) < u(l0) {
				k = 4
			} else {
				k = 0
			}
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4)))
			if l != 0 {
				c = l
				h = b
				continue
			}
			break
			break
		}
		if b == 18402932 {
			d = f
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(l0) < u(q) {
				d = f
			} else {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
				s = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(8), 8)))))
				d = s
			}
		}
	}
	return d
}
func Fn52680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, s, f, g, h, k, l, n, o, q, j, b, t, w i
	var r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 != c {
		goto c
	}
	b = 1
a:
	t = *I(p.Add(a, u(l0)))
	if l2 != t {
		r = 0
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+4))
	r = base.B2i32(l3 == w) & b
d:
	return r
c:
	d = 0
	if l1 == d {
		b = d
		goto a
	}
	if c == 0 {
		b = d
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e != s {
		b = d
		goto a
	}
	f = 0
	if e == f {
		j = f
		goto b
	}
	g = l1
	h = c
	k = e
e:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if l != n {
		goto f
	}
	o = 1
	q = k + -1
	if q != 0 {
		g = g + o
		h = h + o
		k = q
		goto e
	}
	j = f
b:
	b = base.B2i32(j == 0)
	goto a
f:
	j = l - n
	goto b
}
func Fn52809(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, l, c i
	d = m.G0
	e = Fn52808(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		return 10
	}
	if l0 != 0 {
		goto b
	}
	return 48
a:
	return 0
b:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, b, l0, 33620)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		goto d
	}
	c = 10
e:
	return c
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 48
	goto e
}
func Fn52828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, k, d, g, l, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		goto b
	}
	e = l1 + -1
	if u((c-b)>>2) <= u(e) {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+e<<2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if k == l1 {
		j = f
		goto a
	}
c:
	d = b
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == l1 {
		j = g
		goto a
	}
	h = d + 4
	if h != c {
		d = h
		goto d
	}
b:
	return 0
a:
	return j
}
func Fn52888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o i
	_ = g
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 81, 1))))
	if c != 1 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, l3, l1, l2)
b:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+l2)), 0, 1))) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	j = Fn9478(m, l3)
	a = m.M
	return j
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
c:
	return 0
}
func Fn53026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, j, e, k, l, n, o i
	_ = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if c != 0 {
		d = c
		goto b
	}
a:
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	d = g
b:
	h = Fn52812(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 492, 4)))
	k = Fn9478(m, e)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = Fn28756(m, l2, e, k, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
c:
	return 0
}
func Fn53074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, k, c, l, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if e != 1 {
		goto b
	}
	b = 0
	Fn52178(m, 1874, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 1
b:
	if l1 == 0 {
		goto c
	}
	g = Fn57573(m, 18416520, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
d:
	if c != 0 {
		d = 1
		goto e
	}
	Fn58525(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
e:
	return d
a:
	return 0
c:
	j = Fn57576(m, 18416520, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto d
}
func Fn53076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var D, a, r, s, E, F, t, e, w, c, f, x, g, j, y, z i
	var A, l, k, G, n, o, C, J, d, q i
	D = m.G0
	a = D - 48
	m.G0 = a
	r = 65535
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 2))) = h(r)
	s = -1
	*I(p.Add(b, v(u(a))+40)) = s
	*H(p.Add(b, v(u(a))+20)) = h(r)
	*I(p.Add(b, v(u(a))+16)) = s
	Fn53177(m, a+24, l0)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	Fn53177(m, a, l1)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	t = a + 24
	e = *I(p.Add(b, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = *I(p.Add(b, base.MemoryEA(m, v(u(t)), 8, 4)))
	c = w & 255
	if u(c) < 6 {
		goto e
	}
	if u(c+-12) < 2 {
		goto e
	}
	j = c + -3
b:
	if u(j) < 2 {
		goto c
	}
	y = i(u(e&1024) >> 10)
i:
	if c != 5 {
		goto j
	}
	if y != 0 {
		goto c
	}
j:
	z = *I(p.Add(b, v(u(a))+8))
	n = z & 255
	o = z
f:
	C = 0
	if c != n {
		d = C
		goto a
	}
	if c != 6 {
		goto g
	}
	J = *I(p.Add(b, v(u(a))+4))
	if (J^e)&512 != 0 {
		d = C
		goto a
	}
	d = base.B2i32((o^w)&16776960 == 0)
a:
	q = d
h:
	m.G0 = a + 48
	return q
d:
	return 0
g:
	q = 1
	goto h
c:
	A = 1
	l = *I(p.Add(b, v(u(a))+8))
	k = l & 255
	if u(k+-3) < 2 {
		d = A
		goto a
	}
	if k != 5 {
		n = k
		o = l
		goto f
	}
	G = *I(p.Add(b, v(u(a))+4))
	if G&1024 != 0 {
		d = A
		goto a
	}
	n = k
	o = l
	goto f
e:
	f = c + -3
	if u(f) < 2 {
		goto c
	}
	if c != 5 {
		goto k
	}
	if e&1024 != 0 {
		y = 1
		goto i
	}
k:
	x = *I(p.Add(b, v(u(a))+4))
	g = i(*B(p.Add(b, v(u(a))+8)))
	if u(g) < 6 {
		goto l
	}
	if 1 < u(g+-12) {
		j = f
		goto b
	}
l:
	if u(g+-3) < 2 {
		j = f
		goto b
	}
	if g != 5 {
		goto m
	}
	if x&1024 != 0 {
		j = f
		goto b
	}
m:
	if l2 == 0 {
		goto g
	}
	q = base.B2i32((x^e)&2147418112 == 0)
	goto h
}
func Fn53083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, l, b, n, d, e, f, c i
	g = Fn9478(m, l1)
	a = m.M
	if u(g) < 10 {
		c = 0
		goto a
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	b = h
b:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 1))))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[42]))), 0, 1))))
	f = base.B2i32(d == e)
	if d != e {
		c = f
		goto a
	}
	if b != 9 {
		b = b + 1
		goto b
	}
	c = f
a:
	return c
}
func Fn53128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn53255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 357913942 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 12
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn53267(m *base.Module) {
	a := m.M
	var f, g, c, d, h, e, j, k, l i
	f = m.G1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+504)), 0, 1))))
	if g != 0 {
	} else {
		c = m.G1
		d = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 1))) = b(d)
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 1))))
		if h&d != 0 {
		} else {
			e = m.G1
			j = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(e+512)), 0, 1))) = b(j)
			k = m.G1
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k+376)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(e+508)), 0, 4))) = l
		}
	}
	return
}
func Fn53566(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, c, e, d, f, g, h, x, b, j, y i
	var k, z, l, A, n, B i
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(l0))+72))
		r = *I(p.Add(a, v(u(l0))+80))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(l0))+71)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(l0))+60))
		w = *I(p.Add(a, v(u(l0))+68))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	c = l0 + 40
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if e == 0 {
	} else {
		d = e
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9018(m, d, 16)
			a = m.M
			if f != 0 {
				d = f
				continue
			}
			break
			break
		}
	}
	g = *I(p.Add(a, u(c)))
	h = 0
	*I(p.Add(a, u(c))) = h
	if g == h {
	} else {
		x = *I(p.Add(a, v(u(c))+4))
		Fn9018(m, g, x<<2)
		a = m.M
	}
	b = l0 + 20
	j = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn53617(m, b, y)
	a = m.M
	k = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = j
	if k == j {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9018(m, k, z<<2)
		a = m.M
	}
	l = 0
	A = *I(p.Add(a, v(u(l0))+8))
	Fn53617(m, l0, A)
	a = m.M
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	if n == l {
	} else {
		B = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, n, B<<2)
		a = m.M
	}
	return l0
}
func Fn53567(m *base.Module, l0 int32) {
	a := m.M
	var o, q, r, s, t, w, c, e, d, f, g, h, x, b, j, y i
	var k, z, l, A, n, B i
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(l0))+72))
		r = *I(p.Add(a, v(u(l0))+80))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(l0))+71)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(l0))+60))
		w = *I(p.Add(a, v(u(l0))+68))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	c = l0 + 40
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if e == 0 {
	} else {
		d = e
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9018(m, d, 16)
			a = m.M
			if f != 0 {
				d = f
				continue
			}
			break
			break
		}
	}
	g = *I(p.Add(a, u(c)))
	h = 0
	*I(p.Add(a, u(c))) = h
	if g == h {
	} else {
		x = *I(p.Add(a, v(u(c))+4))
		Fn9018(m, g, x<<2)
		a = m.M
	}
	b = l0 + 20
	j = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn53617(m, b, y)
	a = m.M
	k = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = j
	if k == j {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9018(m, k, z<<2)
		a = m.M
	}
	l = 0
	A = *I(p.Add(a, v(u(l0))+8))
	Fn53617(m, l0, A)
	a = m.M
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	if n == l {
	} else {
		B = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, n, B<<2)
		a = m.M
	}
	return
}
func Fn53609(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, b, g, h, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c == d {
	} else {
		b = c + -28
		for {
			g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
			if -1 < g {
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				j = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
				Fn9018(m, h, j&2147483647)
				a = m.M
			}
			if b != d {
				b = b + -28
				continue
			}
			break
			break
		}
	}
	return
}
func Fn53639(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, l, n, c, o, q, r, s, t, d i
	_ = l
	b = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9036), 4)))))
	if e == b {
		d = b
		goto a
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9036), 4)))))
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9016), 4)))))
	h = base.I32_div_u_s(g, i(10))
	if u(f) <= u(h) {
		d = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8916, 4)))
	if j != 0 {
		goto b
	}
	return 1
a:
	return d
b:
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18406444, 4)))
	c = 50
	o = base.I32_div_u_s(n, c)
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18406452, 4)))
	r = *I(p.Add(a, k[43]))
	s = base.I32_div_u_s(r, c)
	t = *I(p.Add(a, k[44]))
	d = base.B2i32(u(o+q) <= u((s+t)*c))
	goto a
}
func Fn53694(m *base.Module) {
	a := m.M
	var g, c, b, d, e, f, h i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18406512, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 20)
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
	f = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = e
	if f == e {
	} else {
		h = *I(p.Add(a, k[46]))
		Fn9018(m, f, h<<2)
		a = m.M
	}
	return
}
func Fn53826(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, d, g, c, e, h, j i
	f = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	c = d
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto d
	}
c:
	*I(p.Add(a, u(l0))) = 0
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn54084(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, c, e, f, g i
	d = m.G0
	a = d - 32
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn53413(m, a+20, c, a+31)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l1 == -1 {
		goto b
	}
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if f&1 == 0 {
		goto b
	}
	*I(p.Add(b, v(u(a))+16)) = l1
	*I(p.Add(b, v(u(a))+12)) = c
	Fn54460(m, a+12, a+20)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = a + 32
	return
a:
	return
}
func Fn54559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn54564(m *base.Module, l0 int32, l1 int32) {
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
			if a+-4 != l1 {
				a = a + -20
				continue
			}
			break
			break
		}
	}
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
}
func Fn54613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn54737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, e, f, g, h, b, j, q, r, s, k, l, t, n, c i
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	if o == e {
		c = d
		goto a
	}
	f = 0
	g = 1
	h = e
	b = f
	j = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	r = Fn54221(m, q, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	k = r & g
	l = j + 1
	t = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, u(l0)))
	if u(l) < u((t-n)>>2) {
		g = k
		h = n
		b = b + 4
		j = l
		goto b
	}
	c = k
a:
	return c
c:
	return 0
}
func Fn54822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, d, h, k, f, l, n, o i
	var q j
	_, _ = k, n
	g = m.G0
	c = g - 16
	m.G0 = c
	e = Fn9478(m, l0)
	a = m.M
	d = Fn9055(m, e+50)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn9465(m, d, l0)
	a = m.M
	f = e + d
	l = 95
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(l)
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = q
	n = Fn9424(m, f+1, 34435, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 16
		return d
	}
a:
	return 0
}
func Fn54863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, g, b, h, j, k, e, f i
	_ = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
		d = 0
		*I(p.Add(a, v(u(l0))+4)) = d
		*I(p.Add(a, v(u(l0))+56)) = d
	}
	g = Fn9478(m, l1)
	a = m.M
	b = Fn9055(m, g+1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+56)) = b
	j = Fn9465(m, b, l1)
	a = m.M
	k = Fn9478(m, b)
	a = m.M
	e = Fn9485(m, b, 47, k+1)
	a = m.M
	if e != 0 {
		f = e + 1
	} else {
		f = b
	}
	*I(p.Add(a, v(u(l0))+4)) = f
	return
}
func Fn54934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, h, j, e, l, n, o i
	if l0 != 0 {
		goto b
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if g == f {
		goto a
	}
	c = 0
	b = c
	d = c
c:
	h = *I(p.Add(a, k[47]))
	Fn54934(m, h+b, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	e = d + 1
	l = *I(p.Add(a, k[48]))
	if u(e) < u(l) {
		b = b + 9120
		d = e
		goto c
	}
a:
	return
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<2)), 8900, 4)))
	Fn57679(m, n, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
d:
	return
}
func Fn54987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 178956971 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1*24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 24
	e = b + l2*d
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+12)) = b + l1*d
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
func Fn55046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn55203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, b, f, g, h i
	c = m.G0
	if l1 != 10 {
		b = 10
		f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(l1)))
		if f != b {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(g+l2<<2)), 0, 4)))
			*I(p.Add(a, v(u(l0))+4)) = h
		}
		return
	}
	Fn58989(m, 795399, 339645, 444)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		m.ExcPending = 0
		m.G0 = c
		Fn8954(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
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
func Fn55216(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, d, g, h, j, k, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == e {
		f = b
		goto b
	}
	d = e + -24
c:
	g = Fn55238(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if b != g {
		d = d + -24
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	f = k
b:
	*I(p.Add(a, v(u(c))+4)) = b
	Fn9058(m, f)
	a = m.M
a:
	return
d:
	return
}
func Fn55228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn55641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn55933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, h, e, d, k, l, n, o, q, f i
	var g j
	c = 0
	b = Fn59055(m, c, 64, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		f = c
		goto b
	}
	e = b + 16
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	d = b + 24
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
	*I(p.Add(a, u(e))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	n = l + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(n))
	o = Fn55957(m, l0, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
b:
	return f
a:
	return 0
}
func Fn55959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, h, e, d, k, l, n, o, q, f i
	var g j
	c = 0
	b = Fn59055(m, c, 64, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		f = c
		goto b
	}
	e = b + 16
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	d = b + 24
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
	*I(p.Add(a, u(e))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	n = l + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(n))
	o = Fn55956(m, l0, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
b:
	return f
a:
	return 0
}
func Fn55976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 268435456 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 4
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
func Fn56074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn56564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, k, d, l i
	var c j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	h = Fn56566(m, g, l1, 0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	d = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = h + l
	m.G0 = b + 32
	return
}
func Fn56920(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, e, f, h i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411384, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 16)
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
	f = *I(p.Add(a, k[49]))
	*I(p.Add(a, k[49])) = e
	if f == e {
	} else {
		h = *I(p.Add(a, k[50]))
		Fn9018(m, f, h<<2)
		a = m.M
	}
	return
}
func Fn57167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn57338(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18469324, 4)))
	if u(b) <= 511 {
		goto b
	}
	if 16385 <= u(b) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1088, 4))) = b
	Fn57339(m, l0+1092, 0, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	return
c:
	Fn58989(m, 763778, 513418, 1377)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 858748, 513418, 1376)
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
func Fn57486(m *base.Module) {
	a := m.M
	var b, g i
	var h, k, d, e, c, f j
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	if h == 0 {
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	d = 9
	e = j(v(k) >> (uint(d) % 64))
	c = *J(p.Add(a, v(u(b))+128))
	f = j(v(c) >> (uint(d) % 64))
	if e == f {
		goto b
	}
	if v(f) <= v(e) {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = c
b:
	*J(p.Add(a, v(u(b))+136)) = c
a:
	return
c:
	Fn58989(m, 317577, 503985, 2954)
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
func Fn57588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, k, c i
	_ = h
	d = Fn9219(m, l0, 504)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	f = m.G4
	if l1 != 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 20 {
		c = 1
		goto b
	}
d:
	b = 0
	h = Fn57589(m, l0, 214874, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	Fn57590(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = 1
		goto b
	}
a:
	return 0
}
func Fn57655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn57839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, d, g, e, h, j, k, c, l, n i
	if l2 == 0 {
		goto a
	}
	b = l2
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if f != 265 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	Fn57839(m, l0, l1, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if e != 0 {
		b = e
		goto c
	}
a:
	return
d:
	h = Fn57841(m, b, l0, l1+1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = k + l1*424
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57834(m, 1, l, c+208, c, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
}
func Fn58255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, c, g i
	var h, k, l j
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	*I(p.Add(a, v(u(b))+8)) = e
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = l
	c = b + 8
	Fn58256(m, b+40, l0+304, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn58310(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, d, j, b, k, e, f, l i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if h == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+16))
	d = *I(p.Add(a, v(u(g))+12))
	if u(d) <= u(c) {
		f = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	b = c
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+i(u(b)>>3))), 0, 1))))
	if i(u(k)>>(uint(b&7)%32))&1 != 0 {
		f = b
		goto a
	}
	e = b + 1
	*I(p.Add(a, v(u(l0))+16)) = e
	if d != e {
		b = e
		goto c
	}
	f = d
a:
	return f
b:
	l = *I(p.Add(a, v(u(l0))+16))
	return l
}
func Fn58323(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, k, e, f, b i
	var l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	l = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(g)+112) <= v(l) {
		e = c
		f = g
		goto a
	}
	d = Fn59052(m, l0, 108)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 0
	*I(p.Add(a, v(u(b))+36)) = 1
	*I(p.Add(a, u(b))) = 6
	return b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 112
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
func Fn58341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn58866(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	Fn58939(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == e {
		goto b
	}
	Fn58989(m, 1464523, 339501, 206)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = b
	Fn9058(m, b)
	a = m.M
c:
	return l0
a:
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
	return 0
}
func Fn59179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < d {
		c = -1
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if b < 1 {
		goto b
	}
	*I(p.Add(a, u(l1))) = b
	return -1
a:
	return c
b:
	e = i(*B(p.Add(a, v(u(l0))+106)))
	if e == 0 {
		*I(p.Add(a, u(l1))) = 66306
		return -1
	}
	f = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if !(-1 < h) {
		*I(p.Add(a, u(l1))) = 8
		return -1
	}
	j = *I(p.Add(a, v(u(l0))+112))
	c = j
	goto a
}
func Fn59211(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	_, _, _, _ = f, h, k, n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11201752
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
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
	f = Fn60622(m, l0+412)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn60622(m, l0+388)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn60645(m, l0+352)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn60353(m, l0+280)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l0
	}
a:
	return 0
}
func Fn59718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, b, f, g, h, k, l, n i
	var c j
	_ = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 0 < d {
		goto c
	}
	if l1&8192 != 0 {
		goto a
	}
	if l4 == 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+16)), 0, 8))) = c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = Fn59656(m, e, l1, b, b+f, l3, l4, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	m.T0[l].(func(*base.Module, i))(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn59853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, h, j, b, k, e, l, n, c i
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d < f {
		c = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	h = *I(p.Add(a, v(u(l0))+108))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	if g == j {
		goto b
	}
	*I(p.Add(a, u(l1))) = 25
	return 0
a:
	return c
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	k = *I(p.Add(a, v(u(l0))+120))
	if k <= b {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+140)) = b + 1
	e = 0
	if b < e {
		c = e
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+128))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+b<<2)), 0, 4)))
	c = n
	goto a
}
func Fn59961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, j, k, l, n, o, e, q, r, s, b i
	if l0 == l1 {
		b = 1
	} else {
		c = 0
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		d = -4
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f+d)), 0, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j+d)), 0, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		if h != l {
			b = c
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if n != o {
				b = c
			} else {
				e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
				q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
				if e != q {
					b = c
				} else {
					if e == 0 {
						b = 1
					} else {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
						s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
						b = base.B2i32(r == s)
					}
				}
			}
		}
	}
	return b
}
func Fn60070(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, a, e, g, f, c, h i
	b = l0
	a = l1
b:
	if -1 < a {
		goto c
	}
	e = i(*H(p.Add(d, base.MemoryEA(m, v(u(b)), 0, 2))))
	if e != 0 {
		f = a
		c = e
		goto a
	}
d:
	return 1
e:
	return 0
a:
	if 127 < u(c&65535) {
		goto f
	}
	h = *I(p.Add(d, base.MemoryEA(m, v(u(i(u(c)>>3)&8188)), 11477312, 4)))
	if i(u(h)>>(uint(c)%32))&1 != 0 {
		b = b + 2
		a = f
		goto b
	}
f:
	goto e
c:
	if a == 0 {
		goto d
	}
	g = i(*H(p.Add(d, base.MemoryEA(m, v(u(b)), 0, 2))))
	f = a + -1
	c = g
	goto a
}
func Fn60089(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, h, d, j, e, f, g, k, a i
	c = 0
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(h) < 3 {
		a = c
		goto a
	}
	d = *I(p.Add(b, u(l0)))
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	if j != 45 {
		a = c
		goto a
	}
	e = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	f = e + -84
	if 4 < u(f) {
		goto b
	}
	if i(1)<<(uint(f)%32)&19 != 0 {
		goto c
	}
b:
	g = e + -116
	if 4 < u(g) {
		a = c
		goto a
	}
	if i(1)<<(uint(g)%32)&19 == 0 {
		a = c
		goto a
	}
c:
	k = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	a = base.B2i32(k == 45)
a:
	return a
}
func Fn60258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, j, q, k, x, y, z, A, l, B, e, b, C, f, r i
	var s, n, D, g, h, t, c, w i
	_ = D
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if o != 0 {
		k = o
		goto b
	}
	d = l0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if j == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	if q == 0 {
		d = j + 4
		goto c
	}
	k = q
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, k, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	return z
d:
	if 1114111 < l1 {
		w = 0
		goto f
	}
	l = *I(p.Add(a, v(u(d))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if l1 < B {
		c = 0
		goto a
	}
	e = *I(p.Add(a, v(u(d))+16))
	b = e + -1
	if e < 2 {
		c = b
		goto a
	}
	if e == 2 {
		c = b
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l+e<<2+-8)), 0, 4)))
	if C <= l1 {
		c = b
		goto a
	}
	f = i(u(b) >> 1)
	r = b
	s = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+f<<2)), 0, 4)))
	D = base.B2i32(l1 < n)
	if l1 < n {
		goto h
	}
	g = f
i:
	if l1 < n {
		goto j
	}
	h = r
k:
	t = i(u(g+h) >> 1)
	if g != t {
		f = t
		r = h
		s = g
		goto g
	}
	c = h
a:
	w = c & 1
f:
	return w
e:
	return 0
h:
	g = s
	goto i
j:
	h = f
	goto k
}
func Fn60277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, j, k, d, y, e, f, z, g, l, b, n, o, q, c, h i
	var A, B, r, s, C, t, w i
	_ = A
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
	A = Fn60237(m, l0, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto l
	}
	if u(h) < 65536 {
		goto m
	}
	r = 2
n:
	s = r + d
	C = *I(p.Add(a, v(u(l1))+8))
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
	return l0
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
	return 0
m:
	r = 1
	goto n
o:
	w = C
	goto p
}
func Fn60355(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, k, l i
	var n, o, q j
	_, _ = e, k
	c = m.G0
	b = c - 16
	m.G0 = b
	d = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(d)
	*I(p.Add(a, u(l0))) = 11515044
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = o
	e = Fn60356(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		q = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		k = Fn60353(m, l0)
		a = m.M
		l = m.ExcPending
		if l != 0 {
		} else {
			{
				m.ExcTag = u(g)
				m.ExcVals[0] = v(q)
				m.ExcPending = 1
			}
		}
		return
	}
	m.G0 = b + 16
	return
}
func Fn60383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var o, d, e, f, q, g, a, h, c, j, k, l, r, s, n i
	if l3 == 0 {
		n = l0
		goto a
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = i(*H(p.Add(b, v(u(l1))+4)))
	if d&2 != 0 {
		goto b
	}
	e = o
c:
	f = 0
	q = *I(p.Add(b, v(u(l1))+8))
	g = base.I32_extend16_s(d)
	if g < f {
		goto d
	}
	a = g >> 5
e:
	if l2 < a {
		goto f
	}
	h = a
g:
	if l2 < 0 {
		goto h
	}
	c = h
i:
	j = a - c
	if l3 < j {
		goto j
	}
	k = j
k:
	if l3 < 0 {
		goto l
	}
	l = k
m:
	r = Fn60342(m, l0, e, c, l)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto n
	}
	n = r
a:
	return n
b:
	e = l1 + 6
	goto c
d:
	a = q
	goto e
f:
	h = l2
	goto g
h:
	c = f
	goto i
j:
	k = l3
	goto k
l:
	l = 0
	goto m
n:
	return 0
}
func Fn60392(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, k, l, c i
	d = m.G0
	if l0 == 0 {
		return 11206224
	}
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if b == e {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	g = m.T0[b].(func(*base.Module, i, i) i)(m, f, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = g
d:
	return c
b:
	k = Fn9055(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto d
c:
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
func Fn60394(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, k, l, c i
	d = m.G0
	if l0 == 0 {
		return 11206224
	}
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if b == e {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	g = m.T0[b].(func(*base.Module, i, i) i)(m, f, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = g
d:
	return c
b:
	k = Fn9055(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto d
c:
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
func Fn60487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, j, k, f, l, g, n, h, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if k+-1 <= j {
		c = e
		d = e
		goto b
	}
	f = Fn60461(m, b, b+112, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = Fn9478(m, g)
	a = m.M
	c = g
	d = n
b:
	if l1 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
d:
	return c
a:
	h = 0
	c = h
	d = h
	goto b
c:
	return 0
}
func Fn60596(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	e := m.M
	var f, b, a, c j
	var g, h, d, k i
	f = 0
	g = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 44, 4)))
	b = base.I64_extend_i32_s(g)
	if l1 < f {
		a = f
		goto a
	}
	if l1 <= b {
		a = l1
		goto a
	}
	*I(p.Add(e, v(u(l0))+40)) = g
	c = b
	d = base.B2i32(l2 == 0)
b:
	k = d & base.B2i32(0 < c)
c:
	return k
a:
	*U(p.Add(e, v(u(l0))+40)) = u(a)
	h = base.B2i32(l2 == 0)
	if l2 == 0 {
		c = a
		d = h
		goto b
	}
	if a < b {
		k = 1
		goto c
	}
	c = a
	d = h
	goto b
}
func Fn61048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, f, s, c, g, h, t, d, w, x, y, z, A, C i
	var b, j, k, l, e, D, E, n, F, G, J i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 272, 4)))
	r = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 312, 4)))
	if f != 0 {
		goto c
	}
	l = 0
d:
	e = Fn52206(m, q+l+93, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		E = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(E+496)), 0, 4))) = 128
		return -1
	}
	n = e + 24
	F = Fn61038(m, l0, n, l1)
	a = m.M
	G = Fn61039(m, l0, n, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn9058(m, e)
	a = m.M
	return G
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = s
	g = f * 12
	h = 0
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = l1 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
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
		b = 0
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = b
	j = b + h
	k = g + -12
	if k != 0 {
		c = c + 12
		g = k
		h = j
		goto e
	}
	l = j
	goto d
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = C
	goto a
h:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	b = z | A<<16
	goto a
g:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	b = y
	goto a
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	b = x
	goto a
b:
	return 0
}
func Fn61069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, d, j, k, l, e, b, f, n, o, q, r, g, s, t i
	_, _, _ = k, q, t
	c = 18400732
	h = i(*B(p.Add(a, base.MemoryEA(m, 18400732, 0, 1))))
	if h&15 != 0 {
		goto a
	}
	d = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if j == d {
		goto b
	}
a:
	k = Fn9547(m, c, 0)
	a = m.M
b:
	l = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18527624, 4)))
	if e == l {
		goto c
	}
	b = e
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 464, 4)))
	if o != l0 {
		goto e
	}
	q = Fn61068(m, f, 0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
e:
	g = *I(p.Add(a, v(u(b))+4))
	if g != 0 {
		b = g
		goto d
	}
c:
	Fn52129(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = Fn9550(m, 18400732)
		a = m.M
		return
	}
f:
	return
}
func Fn61312(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, e, n, o, f, g, h, q, k, r i
	var d j
	_, _ = o, r
	c = l0 + 116
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l&15 != 0 {
		goto b
	}
	e = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if n == e {
		goto c
	}
b:
	o = Fn9547(m, c, 0)
	a = m.M
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if f == 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))) = b(g)
	h = f << 4
	if h == g {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, q, i(0), h)
a:
	d = 0
	*J(p.Add(a, v(u(l0))+16)) = d
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = d
	r = Fn9550(m, c)
	a = m.M
	return k
}
func Fn61358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, f, q, g, r, s, t, b, h, d, w, x, e, y, z, A i
	var C, j, D, c, l, n, E, F i
	_, _ = s, F
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if o != 0 {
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
		goto b
	}
c:
	s = Fn9547(m, f, 0)
	a = m.M
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	if t != 0 {
		n = 128
		goto d
	}
	b = 0
	h = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 196, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 204, 4)))
	if d == b {
		c = b
		goto a
	}
	x = 0
	e = *I(p.Add(a, k[51]))
	if e == x {
		c = b
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if z == y {
		goto e
	}
	A = Fn9467(m, d, e)
	a = m.M
	j = A
f:
	if j != 0 {
		c = 0
		goto a
	}
	D = Fn61659(m, w)
	a = m.M
	c = D
a:
	if c != 0 {
		goto g
	}
	l = b
h:
	n = l
d:
	E = i(*B(p.Add(a, k[52])))
	if E != 0 {
		goto i
	}
	F = Fn9550(m, 18667108)
	a = m.M
i:
	return n
e:
	C = Fn9471(m, d, e)
	a = m.M
	j = C
	goto f
g:
	l = 128
	goto h
}
func Fn61386(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, d, g, b, h, o, q, r, j, k, s, l, n, t i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			d = c + 12
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
			if g == 0 {
			} else {
				b = g
				for {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
					if -1 < o {
					} else {
						q = *I(p.Add(a, v(u(b))+8))
						r = *I(p.Add(a, v(u(b))+16))
						Fn9018(m, q, r&2147483647)
						a = m.M
					}
					Fn9018(m, b, 24)
					a = m.M
					if h != 0 {
						b = h
						continue
					}
					break
					break
				}
			}
			j = *I(p.Add(a, u(d)))
			k = 0
			*I(p.Add(a, u(d))) = k
			if j == k {
			} else {
				s = *I(p.Add(a, v(u(d))+4))
				Fn9018(m, j, s<<2)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	l = *I(p.Add(a, u(l0)))
	n = 0
	*I(p.Add(a, u(l0))) = n
	if l == n {
	} else {
		t = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, l, t<<2)
		a = m.M
	}
	return l0
}
func Fn61417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, f, c, g, h, j, l, n, e, o, q, a i
	d = 0
	if l0 == d {
		a = d
		goto a
	}
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if f != 1 {
		a = d
		goto a
	}
	c = 0
	g = i(*B(p.Add(b, base.MemoryEA(m, 0, 18700036, 1))))
	h = i(*B(p.Add(b, base.MemoryEA(m, 0, 18700228, 1))))
	if (g|h)&1 == c {
		a = c
		goto a
	}
	j = 0
	l = i(*B(p.Add(b, k[53])))
	if l&1 == j {
		a = c
		goto a
	}
	n = m.G1
	e = *I(p.Add(b, base.MemoryEA(m, v(u(n+544)), 0, 4)))
	if e == 0 {
		a = c
		goto a
	}
	o = Fn61843(m, l0, e, l1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	a = o
a:
	return a
b:
	return 0
}
func Fn61824(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = l0 + 1412
	c = l0 + 1512
	d = Fn61612(m, l0, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3768, 4))) = d
	if d != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+1508))
	if f == 0 {
		goto c
	}
	g = Fn62152(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+3764)) = g
	j = *I(p.Add(a, v(u(l0))+3768))
	if j != 0 {
		goto b
	}
c:
	k = *I(p.Add(a, v(u(l0))+1768))
	if k == 0 {
		goto b
	}
	l = Fn61779(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+3760)) = l
b:
	return
a:
	return
}
func Fn61825(m *base.Module, l0 int64) int32 {
	var c u
	a := m.M
	var l, C, b, n, o, h, q, d, D, e, E, F, r, s, t, G i
	var H, w, k, f, K, L, x, y, z, A, N, B, g i
	var O j
	_ = E
	l = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	*I(p.Add(a, v(u(b))+8)) = l
	*I(p.Add(a, v(u(b))+4)) = 18574840
	n = b + 8
c:
	c++
	if c&2047 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 65535 < u(h) {
		goto a
	}
	q = h & 255
	d = i(u(h) >> 8)
d:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o+148+d<<2, i(0), 4)))))
	if e == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	r = 3904
	s = q * r
	t = F + s
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	w = G + H*r
	if u(w) <= u(t) {
		goto b
	}
	k = s
	f = t
e:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f+464, i(0), 4)))))
	if K&3 != 2 {
		goto f
	}
	L = base.I32_div_s(k, i(3904))
	x = L + d<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = x
	B = x + 1
	g = f
g:
	*I(p.Add(a, u(n))) = B
	if g == 0 {
		goto h
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 504, 8)))
	if O != l0 {
		goto c
	}
h:
	m.G0 = b + 16
	return g
a:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(8), 4)))))
	B = N
	g = 0
	goto g
b:
	A = d + 1
	if A != 256 {
		q = 0
		d = A
		goto d
	}
	goto a
f:
	y = 3904
	z = f + y
	if u(z) < u(w) {
		k = k + y
		f = z
		goto e
	}
	goto b
	goto b
}
func Fn61997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, o, e, q, r, s, t, c, w, x, y, g, z, A, h i
	var k, l, d i
	var C j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if n&o == 0 {
		goto a
	}
	d = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(d)
	return
a:
	c = *I(p.Add(a, v(u(l0))+4))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if w != 1 {
		goto d
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	l = x | y<<16
e:
	C = base.I64_extend_i32_s(l)
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(C)
	d = 0
	goto b
c:
	e = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if q != e {
		goto f
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if r == 0 {
		goto a
	}
	d = e
	goto b
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1690, 1))))
	if t != 0 {
		d = e
		goto b
	}
	goto a
d:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	z = i(*B(p.Add(a, u(c))))
	A = i(*B(p.Add(a, v(u(c))+1)))
	h = g&255<<16 | z | A<<8
	if g < 0 {
		goto g
	}
	k = h
h:
	l = k
	goto e
g:
	k = h | -16777216
	goto h
}
func Fn61998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, o, e, q, r, s, t, c, w, x, y, g, z, A, h i
	var k, l, d i
	var C j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if n&o == 0 {
		goto a
	}
	d = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(d)
	return
a:
	c = *I(p.Add(a, v(u(l0))+4))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if w != 1 {
		goto d
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	l = x | y<<16
e:
	C = base.I64_extend_i32_s(l)
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(C)
	d = 0
	goto b
c:
	e = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if q != e {
		goto f
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if r == 0 {
		goto a
	}
	d = e
	goto b
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1690, 1))))
	if t != 0 {
		d = e
		goto b
	}
	goto a
d:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	z = i(*B(p.Add(a, u(c))))
	A = i(*B(p.Add(a, v(u(c))+1)))
	h = g&255<<16 | z | A<<8
	if g < 0 {
		goto g
	}
	k = h
h:
	l = k
	goto e
g:
	k = h | -16777216
	goto h
}
func Fn62005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, d, h, j, k, l, n, o, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if f&g == 0 {
		goto a
	}
	c = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(c)
	return
a:
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	c = 0
	goto b
c:
	d = 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != d {
		goto d
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if j == 0 {
		goto a
	}
	c = d
	goto b
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))))
	if l != 0 {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn62006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, d, h, j, k, l, n, o, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if f&g == 0 {
		goto a
	}
	c = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(c)
	return
a:
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	c = 0
	goto b
c:
	d = 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != d {
		goto d
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if j == 0 {
		goto a
	}
	c = d
	goto b
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))))
	if l != 0 {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn62020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, e, j, k, l, n, o, c i
	var q d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto c
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if g&h == 0 {
		goto a
	}
	c = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(c)
	return
a:
	q = Fn10682(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = q
	c = 0
	goto b
c:
	e = 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if j != e {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto a
	}
	c = e
	goto b
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		c = e
		goto b
	}
	goto a
d:
	return
}
func Fn62021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, j, e, f, g, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z, A d
	_ = w
	h = m.G0
	c = h - 16
	m.G0 = c
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if j != 1 {
		goto b
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == e {
		goto c
	}
	g = f + e
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	n = k | l
	*B(p.Add(a, u(g))) = b(n)
a:
	m.G0 = c + 16
	return
b:
	z = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
	w = Fn10754(m, l0, c+8, d(3.4028234663852886e+38))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *D(p.Add(a, v(u(c))+8))
	*F(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = base.F32_demote_f64(A)
	goto a
c:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if o != 1 {
		goto e
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(q)
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = t
e:
	goto a
d:
	return
}
func Fn62022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, h, d, j, k, l, n, o, c i
	var q f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto c
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if g&h == 0 {
		goto a
	}
	c = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(c)
	return
a:
	o = *I(p.Add(a, v(u(l0))+4))
	q = *F(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = base.F64_promote_f32(q)
	c = 0
	goto b
c:
	d = 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if j != d {
		goto d
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto a
	}
	c = d
	goto b
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn62023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, j, e, f, g, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z, A d
	_ = w
	h = m.G0
	c = h - 16
	m.G0 = c
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if j != 1 {
		goto b
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == e {
		goto c
	}
	g = f + e
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	n = k | l
	*B(p.Add(a, u(g))) = b(n)
a:
	m.G0 = c + 16
	return
b:
	z = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
	w = Fn10754(m, l0, c+8, d(1.7976931348623157e+308))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = A
	goto a
c:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if o != 1 {
		goto e
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(q)
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = t
e:
	goto a
d:
	return
}
func Fn62024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, e, j, k, l, n, o, c i
	var q d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto c
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if g&h == 0 {
		goto a
	}
	c = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(c)
	return
a:
	o = *I(p.Add(a, v(u(l0))+4))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = q
	c = 0
	goto b
c:
	e = 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if j != e {
		goto d
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k == 0 {
		goto a
	}
	c = e
	goto b
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))))
	if n != 0 {
		c = e
		goto b
	}
	goto a
	goto a
}
func Fn62172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j, l i
	d = m.G0
	b = d - 4608
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4600, 8))) = 17
	*I(p.Add(a, v(u(b))+v(k[54]))) = l2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(b))+v(k[55]))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1003272, 4)))
	h = Fn62184(m, b, f, b+4592, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn62183(m, c+32, h)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 4608
		return
	}
a:
	return
}
func Fn62201(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, j, e, l, n, f, o, g, h, q i
	_, _ = n, q
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4588, 4)))
	*I(p.Add(a, v(u(b))+v(k[56]))) = c + 1
	if c != 0 {
		goto a
	}
	d = 17820884
	j = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if j&15 != 0 {
		goto b
	}
	e = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if l == e {
		goto a
	}
b:
	n = Fn9547(m, d, 0)
	a = m.M
a:
	f = 1
	Fn62195(m, l0, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4588, 4)))
	*I(p.Add(a, v(u(g))+v(k[56]))) = h + -1
	if h != 1 {
		goto d
	}
	q = Fn9550(m, 17820884)
	a = m.M
d:
	return 1
c:
	return 0
}
func Fn62418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var f u
	b := m.M
	var d, g, h, a, j, k, l, n, e, c i
	_, _ = h, n
	d = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, l1, i(12), 4)))))
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if g != 1 {
		goto b
	}
	h = i(base.AtomicRmwAddU32(U(p.Add(b, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(i(-1))))
b:
	if d == 0 {
		c = d
		goto a
	}
	a = d
c:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	j = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, a, i(16), 4)))))
	if j&l2 == 0 {
		goto d
	}
	k = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 1))))
	if k != 1 {
		c = a
		goto a
	}
	l = i(base.AtomicRmwAddU32(U(p.Add(b, base.AtomicEA(m, a, i(8), 4))), base.Ui32(i(1))))
	if -1 < l {
		c = a
		goto a
	}
	n = i(base.AtomicRmwAddU32(U(p.Add(b, base.AtomicEA(m, a, i(8), 4))), base.Ui32(i(-1))))
d:
	e = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, a, i(12), 4)))))
	if e != 0 {
		a = e
		goto c
	}
	c = e
a:
	return c
}
func Fn62614(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 352)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15042100
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 280, 4))) = d
	*I(p.Add(c, u(a))) = 11550620
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 328, 8))) = e
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 328
	*J(p.Add(c, base.MemoryEA(m, v(u(a+336)), 0, 8))) = e
	*I(p.Add(c, base.MemoryEA(m, v(u(a+344)), 0, 4))) = d
	return a
}
func Fn62646(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 192)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15042356
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11551012
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 168, 8))) = e
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 168
	*J(p.Add(c, base.MemoryEA(m, v(u(a+176)), 0, 8))) = e
	*I(p.Add(c, base.MemoryEA(m, v(u(a+184)), 0, 4))) = d
	return a
}
func Fn62880(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c i
	var d j
	a = Fn9012(m, 288)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15044148
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 280, 4))) = c
	d = 4294967296
	*J(p.Add(b, v(u(a))+272)) = d
	*J(p.Add(b, v(u(a))+264)) = d
	*I(p.Add(b, u(a))) = 11554520
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*I(p.Add(b, v(u(a))+8)) = a + 264
	return a
}
func Fn62957(m *base.Module, l0 int32) int32 {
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
	*I(p.Add(b, v(u(a))+4)) = 15044788
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = c
	d = 4294967296
	*J(p.Add(b, v(u(a))+192)) = d
	*J(p.Add(b, v(u(a))+184)) = d
	*I(p.Add(b, u(a))) = 11555544
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*I(p.Add(b, v(u(a))+8)) = a + 184
	return a
}
func Fn63146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, d, b, e, t, w, f, g, n, x, y, z, o, h, A i
	var C, q, j, l, D, E, F, G, H, c i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r != 0 {
		s = 0
		d = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
		if u(b) < u(d) {
			c = s
		} else {
			e = 0
			t = *I(p.Add(a, k[57]))
			if u(d+t*320) <= u(b) {
				c = e
			} else {
				w = base.I32_rem_u_s(b-d, i(320))
				if b == 0 {
					c = e
				} else {
					if w != 0 {
						c = e
					} else {
						f = l0 + 36
						g = b + 24
						n = 128
						x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
						if x != 0 {
							y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
							z = Fn27273(m)
							a = m.M
							o = *I(p.Add(a, v(u(b))+156))
							if u(z+-1) < u(y) {
								h = o
							} else {
								h = g
							}
							if o == 0 {
								j = n
								l = h
							} else {
								A = *I(p.Add(a, v(u(b))+164))
								C = Fn27273(m)
								a = m.M
								if u(C+-1) < u(A) {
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
						D = *I(p.Add(a, base.MemoryEA(m, v(u(g+j)), 0, 4)))
						E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 656, 4)))
						F = i(*B(p.Add(a, v(u(f))+12)))
						G = *I(p.Add(a, v(u(f))+8))
						H = Fn63386(m, 0, l, D, l0+49, E, F, G)
						a = m.M
						c = H
					}
				}
			}
		}
		return c
	}
	return 1
}
func Fn63380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, a, c i
	if l2 == 0 {
		goto b
	}
	a = l0 ^ 1
a:
	switch l4 {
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
	default:
		c = 0
	}
h:
	return c
b:
	b = -1
	if l0 != 0 {
		a = b
		goto a
	}
	if l1 < l3 {
		a = b
		goto a
	}
	a = base.B2i32(l3 < l1)
	goto a
f:
	c = base.B2i32(0 < a)
	goto h
g:
	return i(u(a) >> 31)
e:
	return base.B2i32(a < 1)
d:
	return base.B2i32(-1 < a)
c:
	return base.B2i32(a == 0)
}
func Fn63381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, a, c i
	if l2 == 0 {
		goto b
	}
	a = l0 ^ 1
a:
	switch l4 {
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
	default:
		c = 0
	}
h:
	return c
b:
	b = -1
	if l0 != 0 {
		a = b
		goto a
	}
	if u(l1) < u(l3) {
		a = b
		goto a
	}
	a = base.B2i32(u(l3) < u(l1))
	goto a
f:
	c = base.B2i32(0 < a)
	goto h
g:
	return i(u(a) >> 31)
e:
	return base.B2i32(a < 1)
d:
	return base.B2i32(-1 < a)
c:
	return base.B2i32(a == 0)
}
func Fn63382(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32 {
	var b, a, c i
	if l2 == 0 {
		goto b
	}
	a = l0 ^ 1
a:
	switch l4 {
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
	default:
		c = 0
	}
h:
	return c
b:
	b = -1
	if l0 != 0 {
		a = b
		goto a
	}
	if l1 < l3 {
		a = b
		goto a
	}
	a = base.B2i32(l3 < l1)
	goto a
f:
	c = base.B2i32(0 < a)
	goto h
g:
	return i(u(a) >> 31)
e:
	return base.B2i32(a < 1)
d:
	return base.B2i32(-1 < a)
c:
	return base.B2i32(a == 0)
}
func Fn63383(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32 {
	var b, a, c i
	if l2 == 0 {
		goto b
	}
	a = l0 ^ 1
a:
	switch l4 {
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
	default:
		c = 0
	}
h:
	return c
b:
	b = -1
	if l0 != 0 {
		a = b
		goto a
	}
	if v(l1) < v(l3) {
		a = b
		goto a
	}
	a = base.B2i32(v(l3) < v(l1))
	goto a
f:
	c = base.B2i32(0 < a)
	goto h
g:
	return i(u(a) >> 31)
e:
	return base.B2i32(a < 1)
d:
	return base.B2i32(-1 < a)
c:
	return base.B2i32(a == 0)
}
func Fn64380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, j, k i
	_ = j
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	c = *I(p.Add(a, v(u(l3))+4))
	if u(e-c) < 512 {
		goto b
	}
	*I(p.Add(a, v(u(l3))+4)) = c + 512
	b = c
c:
	if b == 0 {
		goto d
	}
	j = Fn64386(m, b, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	return b
b:
	f = Fn52150(m, l3, 512)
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
func Fn64383(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, e, f, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto a
	}
	b = c
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn64448(m, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	Fn9018(m, b, 176)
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
func Fn64698(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q i
	_ = j
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 23988032 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn64694(m, e, b+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	g = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = Fn28317(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn24008(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = c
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
func Fn64809(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l0
	*I(p.Add(b, v(u(a))+24)) = 11581224
	*I(p.Add(b, v(u(a))+20)) = 28207
	*I(p.Add(b, v(u(a))+12)) = a + 28
	d = Fn64812(m, a+12, 1)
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
		m.G0 = a + 32
		return d
	}
}
func Fn64810(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l0
	*I(p.Add(b, v(u(a))+24)) = 11581280
	*I(p.Add(b, v(u(a))+20)) = 28208
	*I(p.Add(b, v(u(a))+12)) = a + 28
	d = Fn64812(m, a+12, 1)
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
		m.G0 = a + 32
		return d
	}
}
func Fn64917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	h = *I(p.Add(a, k[58]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	l = m.T0[j].(func(*base.Module, i, i, i, i, i, i, i) i)(m, g, l1, l2, l3, l4, l5, l6)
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
func Fn65095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c, g i
	if l0 != 0 {
		b = l0
	} else {
		d = m.G1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6340, 4)))
		b = f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if c != 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
		return 0
	}
	return 1
}
func Fn65177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, f, r, b, g, s, t, d, w, x, y, z, c, k, l i
	var e, A, n, C i
	var D, E j
	o = m.G4
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	g = Fn9145(m, q, b+8, 1, f, b+4, b+2)
	a = m.M
	if g == f {
		goto d
	}
	s = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 4))) = g
	d = -1
e:
	m.G0 = b + 16
	if d != -1 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if w != 6 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 1))))
	if x != 1 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	z = m.G0
	c = z - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	D = *J(p.Add(a, u(l0)))
	*U(p.Add(a, v(u(c))+8)) = u(D)
	E = j(base.Ui64(j(8590065665)) >> (uint(base.I64_extend_i32_u(i(0))) % 64))
	*H(p.Add(a, v(u(c))+12)) = h(E)
	k = m.G4
	l = -1
f:
	e = Fn9072(m, c+8, 1, y)
	a = m.M
	if -1 < e {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if A != 27 {
		goto b
	}
	n = l + 1
	C = *I(p.Add(a, v(u(l0))+24))
	if n < C {
		l = n
		goto f
	}
b:
	m.G0 = c + 16
	if u(e+-1) < 4294967294 {
		goto c
	}
a:
	return d
d:
	t = *I(p.Add(a, v(u(b))+4))
	d = t
	goto e
g:
	if e != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 73
	goto b
}
func Fn65181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, b, t, f, g, k, w, x, d, y, z, A, C, c i
	var l, n, e, D, o, E i
	var F, G j
	q = m.G4
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = m.G0
	b = s - 16
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	t = m.G1
	f = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(t+f)), 0, 4))) = f
	d = -1
c:
	m.G0 = b + 16
	if d != -1 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if y != 6 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 1))))
	if z != 1 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+20))
	C = m.G0
	c = C - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	F = *J(p.Add(a, u(l0)))
	*U(p.Add(a, v(u(c))+8)) = u(F)
	G = j(base.Ui64(j(8590065665)) >> (uint(base.I64_extend_i32_u(i(16))) % 64))
	*H(p.Add(a, v(u(c))+12)) = h(G)
	l = m.G4
	n = -1
f:
	e = Fn9072(m, c+8, 1, A)
	a = m.M
	if -1 < e {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if D != 27 {
		goto b
	}
	o = n + 1
	E = *I(p.Add(a, v(u(l0))+24))
	if o < E {
		n = o
		goto f
	}
b:
	m.G0 = c + 16
	if u(e+-1) < 4294967294 {
		goto d
	}
a:
	return d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	g = 0
	k = Fn9146(m, r, b+8, 1, g, b+4)
	a = m.M
	if k != g {
		w = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 4))) = k
		d = -1
		goto c
	}
	x = *I(p.Add(a, v(u(b))+4))
	d = x
	goto c
g:
	if e != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 73
	goto b
}
func Fn65294(m *base.Module, l0 int32, l1 int32) int32 {
	var c, a, d, b i
	if !(255 < u(l1)) {
		return base.B2i32(u(l1) < 129) | base.B2i32(l1 == 255)
	}
	if 32255 < u(l1+-33024) {
		b = 0
		goto a
	}
	c = 2
	a = l1 & 255
	if u(a+-64) < 63 {
		b = c
		goto a
	}
	if u(a) < 128 {
		goto b
	}
	if a != 255 {
		b = c
		goto a
	}
b:
	if u(a+-48) < 10 {
		goto c
	}
	d = 0
d:
	b = d
a:
	return b
c:
	d = 4
	goto d
}
func Fn65634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, b, d, e, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	if l1 == c {
		b = c
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	f = Fn9012(m, l1<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
b:
	*I(p.Add(a, u(l0))) = b
	d = 2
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
func Fn65817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, f, g i
	if 31 < u(l3) {
		d = 2
	} else {
		d = 1
	}
	c = d + base.B2i32(4095 < u(l3))
	switch c + -1 {
	default:
		e = l3<<3 | 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	case 1:
		f = l3<<4 | 5
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(f)
	case 2:
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l3<<4 | 13
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(g)
	return c + 1
}
func Fn66013(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var k, e, c, f, a, g, h, l i
	k = m.G0
	e = k - 16
	c = i(*B(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 1))))
	f = base.I32_clz(c)
	a = i(u((32-f)&255*575) >> 12)
	g = a + 1
	h = -1
	l = i(j(c<<(uint(g)%32)) | j(i(j(h<<(uint(a)%32))^j(h))))
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(l)
	if f != 24 {
	} else {
		*J(p.Add(d, base.MemoryEA(m, v(u(e)), 8, 8))) = j(v(base.I64_extend_i32_u(c)) >> 6)
		if a == 0 {
		} else {
			base.MemoryCopy(m, l0+1, e+8, a)
		}
	}
	return g
}
func Fn66014(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var h, e, c, a, f, g, k i
	h = m.G0
	e = h - 16
	c = *I(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = i(u((32-base.I32_clz(c))*575) >> 12)
	f = a + 1
	g = -1
	k = i(j(c<<(uint(f)%32)) | j(i(j(g<<(uint(a)%32))^j(g))))
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(k)
	if u(c) < 128 {
	} else {
		*J(p.Add(d, base.MemoryEA(m, v(u(e)), 8, 8))) = j(v(base.I64_extend_i32_u(c)) >> (uint(base.I64_extend_i32_u(7-a)) % 64))
		if a == 0 {
		} else {
			base.MemoryCopy(m, l0+1, e+8, a)
		}
	}
	return f
}
func Fn66089(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, d, j, f, b, k, l, n, o, q, r, s, t, w, g i
	var c, x, y, z i
	_, _, _ = o, r, t
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if h&1 == 0 {
		goto b
	}
	e = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d&1 == 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
	f = j
e:
	if f != 0 {
		goto b
	}
	b = d & -2
	if b == 0 {
		goto f
	}
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < k {
		goto g
	}
	l = *I(p.Add(a, v(u(b))+4))
	n = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, n&2147483647)
	a = m.M
g:
	Fn9018(m, b, 16)
	a = m.M
f:
	*I(p.Add(a, u(e))) = 0
b:
	o = Fn66031(m, l0+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn66055(m, l0+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn66078(m, l0+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4)))
	if g == 2 {
		goto c
	}
	c = g ^ 2
	if c&3 != 0 {
		goto c
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto h
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
h:
	Fn9018(m, c, 12)
	a = m.M
c:
	return l0
d:
	f = d
	goto e
a:
	return 0
}
func Fn66533(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, l, d, n, o, b, e, f, q, r, s, t, g, w, x i
	var y, h, j i
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k == 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l == 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+28))
	if d == 0 {
		b = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n != l0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	b = base.B2i32(u(o+-16212) < 4294967264)
a:
	if b != 0 {
		j = -2
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	if f == 0 {
		g = e
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	r = *I(p.Add(a, v(u(l0))+36))
	m.T0[r].(func(*base.Module, i, i))(m, q, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+28))
	g = t
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	x = *I(p.Add(a, v(u(l0))+36))
	m.T0[x].(func(*base.Module, i, i))(m, w, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = 0
	*I(p.Add(a, v(u(l0))+28)) = h
	j = h
c:
	return j
b:
	return 0
}
