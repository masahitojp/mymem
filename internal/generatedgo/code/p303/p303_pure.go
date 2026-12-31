package p303

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p302"
	"sync/atomic"
	p "unsafe"
)

func Fn106(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 4))) = 1000000
	*J(p.Add(a, v(u(b))+360)) = 0
	*I(p.Add(a, v(u(b))+352)) = 0
	c = *I(p.Add(a, v(u(l0))+40))
	Fn105(m, c, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn95(m, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn180(m *base.Module) int32 {
	b := m.M
	var c, d, e, f, g, h, a i
	c = -1
	d = Fn4030(m, 17636676, 50)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if d == 0 {
		a = c
	} else {
		f = 0
		g = *I(p.Add(b, base.MemoryEA(m, 0, 17636680, 4)))
		if g == f {
			a = c
		} else {
			h = *I(p.Add(b, k[0]))
			a = h
		}
	}
	return a
}
func Fn181(m *base.Module) {
	b := m.M
	var a, c, d, e, f i
	_ = e
	a = 0
	c = Fn3570(m, 5, a, 321955, a, a, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	*I(p.Add(b, base.MemoryEA(m, 0, 14758016, 4))) = c
	e = 0
	f = *I(p.Add(b, k[0]))
	*I(p.Add(b, base.MemoryEA(m, 0, 17636680, 4))) = i(u(f^-1) >> 31)
	return
}
func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	if l1 == 0 {
		goto a
	}
	if l3 == 0 {
		goto a
	}
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4))), base.Ui32(i(1))))
	if !(0 < d) {
		return 0
	}
a:
	if l2 != 0 {
		goto b
	}
	b = 64
c:
	c = l0 + b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn5391(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = l1
	return 1
b:
	b = 60
	goto c
d:
	return 0
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, a, d, c i
	b = l0
	a = 0
a:
	if l1 != a {
		goto b
	}
	c = -1
c:
	return c
b:
	d = *I(p.Add(e, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == l2 {
		c = a
		goto c
	}
	b = b + 8
	a = a + 1
	goto a
}
func Fn232(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, b, j, k, l, n, c, e, f, o, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if d != 0 {
		goto c
	}
	e = -1
b:
	f = i(u(e)>>8) & 255
	if 13 < u(f) {
		g = 0
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h+f<<2)), 716, 4)))
	g = o
d:
	return g
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	j = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 1))))
	if l&4 == 0 {
		goto e
	}
	if b != 2313 {
		c = b
		goto a
	}
	e = 1028
	goto b
a:
	e = c
	goto b
e:
	n = i(*H(p.Add(a, v(u(d))+16)))
	if n&456 == 0 {
		c = b
		goto a
	}
	if b != 1285 {
		c = b
		goto a
	}
	c = 2313
	goto a
}
func Fn233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = Fn234(m, l0+16, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = Fn235(m, l0, l0+8, l0+12, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4)))
	b = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b == 0 {
		c = d
		goto a
	}
	if l2 != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h == 0 {
		c = d
		goto a
	}
c:
	c = b
a:
	return c
b:
	return 0
}
func Fn271(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, b, 531362, 163)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3229(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3734(m, l0, 531362, 165)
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
func Fn313(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, e, b i
	if l0 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	if c != 0 {
		b = c
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if e != 0 {
		b = e
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	c = Fn3074(m, b, l1, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return c
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	f = Fn596(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c, d i
	if l3 == 0 {
		goto b
	}
	a = Fn565(m, l0, l1, l2, 393232)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 399
	}
c:
	return 1
b:
	c = Fn565(m, l0, l1, l2, 393233)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	return 397
a:
	return 0
}
func Fn609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2380, 4)))
	if l1&1 == 0 {
		f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
		g = f + 1
		*H(p.Add(a, v(u(b))+2)) = h(g)
		return
	}
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	d = c + 1
	*H(p.Add(a, u(b))) = h(d)
	Fn94(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn656(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, f, d, c, a i
	b = 1
	if l0 != 0 {
		f = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 4)))
		d = f
	} else {
		d = 0
	}
	c = *I(p.Add(e, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(c+-672) < 4 {
		a = b
	} else {
		if c == 4 {
			a = b
		} else {
			if c == 64 {
				a = b
			} else {
				a = 0
			}
		}
	}
	return a
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	var b, c, a, d i
	if l1 == 0 {
		return 1
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 527372, 28, 374450)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 20, 786691, a, a)
	d = m.ExcPending
	if d == 0 {
		return -2
	}
a:
	return 0
}
func Fn752(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, e, b i
	if l0 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2268, 4)))
	if c != 0 {
		b = c
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 484, 4)))
	if e != 0 {
		b = e
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = l1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2324, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	m.T0[c].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn1011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, c, l, f, d, n, g, o, q, h, r, s, b, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = 256
	c = k & e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == l&e {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = 1
d:
	return f
b:
	d = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, u(l1)))
	g = d - n
	if g != 0 {
		b = g
		goto a
	}
	if d == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = Fn9463(m, o, q, d)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
e:
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, v(u(l1))+4))
	b = r - s
a:
	if c != 0 {
		goto f
	}
	j = b
g:
	return j
c:
	f = -1
	goto d
f:
	j = 0 - b
	goto g
}
func Fn1075(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	if l0 == 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if c&16 != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	Fn3737(m, b, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	Fn1071(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn1189(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, d, f, g, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if e == 0 {
			b = a
		} else {
			d = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 16, 4)))
			if d == 0 {
				b = a
			} else {
				f = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 4, 1))))
				if f&2 == 0 {
					b = a
				} else {
					g = *I(p.Add(c, base.MemoryEA(m, v(u(d)), 20, 4)))
					b = e + g
				}
			}
		}
	}
	return b
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l3
	d = Fn1309(m, l0, l1, l2, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn1318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(c)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	f = Fn9382(m, l1, l2, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f == 0 {
		d = c
	} else {
		h = i(*B(p.Add(a, u(l1))))
		if h == 0 {
			d = c
		} else {
			j = Fn9478(m, l1)
			a = m.M
			d = j
		}
	}
	return d
}
func Fn1393(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, d, f, g, b i
	a = 0
	if l1 < a {
		b = a
	} else {
		e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
		d = i(u(l1) >> 5)
		if e <= d {
			b = a
		} else {
			f = *I(p.Add(c, u(l0)))
			g = *I(p.Add(c, base.MemoryEA(m, v(u(f+d<<2)), 0, 4)))
			b = i(u(g)>>(uint(l1)%32)) & 1
		}
	}
	return b
}
func Fn1462(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, d, e j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = d
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 0
	*J(p.Add(a, v(u(l0))+64)) = 0
	return
}
func Fn1552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d, f i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = 24
	c = 65280
	d = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l0<<(uint(b)%32) | l0&c<<(uint(d)%32) | (i(u(l0)>>(uint(d)%32))&c | i(u(l0)>>(uint(b)%32)))
	f = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = f + 4
	return 1
}
func Fn1617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_ = g
	b = Fn1605(m, l0, l1, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	*I(p.Add(a, v(u(b))+112)) = d + 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = Fn3238(m, l0, f, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 1
	}
a:
	return 0
}
func Fn1637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if c&1 == 0 {
		goto b
	}
	Fn1360(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
d:
	*I(p.Add(a, u(l0))) = 0
a:
	return
b:
	Fn1363(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
c:
	return
}
func Fn1660(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	if l0 == 0 {
		goto b
	}
	Fn1363(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn1363(m, l0+20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if d&1 == 0 {
		goto b
	}
	Fn3734(m, l0, 524696, 40)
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
func Fn1797(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, d, U, o, g, V, C, D, E, l, e, q, r, F, W, s i
	var X, Y, Z, G, H, aa, ab, ac, b, h, t, j, ad, J, K, L i
	var n, f, w, x, N, ae, y, af, ag, ah, O, P, ai, aj, ak, k i
	var c, Q, R, S, T, z i
	_, _ = W, ae
	A = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		z = A
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if U == 0 {
		z = A
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = o + -1
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if V&4 == 0 {
		goto f
	}
	C = *I(p.Add(a, v(u(d))+8))
	D = 0
	if D < C {
		goto g
	}
	E = D
h:
	l = 0
	e = l
	q = l
	r = l
	F = l
i:
	if E == e {
		goto j
	}
	W = base.B2i32(g == e)
	if g == e {
		goto k
	}
	s = F
l:
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+q)), 0, 4)))
	Z = Fn1357(m, Y)
	a = m.M
	if g == e {
		goto m
	}
	G = 0
n:
	e = e + 1
	q = q + 4
	r = (s^-1)&32 + r + G
	F = s
	goto i
b:
	return z
c:
	h = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = t + -1
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if ad&4 == 0 {
		goto o
	}
	J = *I(p.Add(a, v(u(h))+8))
	K = 0
	if K < J {
		goto p
	}
	L = K
q:
	n = 0
	f = n
	w = n
	x = n
	N = n
r:
	if L == f {
		goto s
	}
	ae = base.B2i32(j == f)
	if j == f {
		goto t
	}
	y = N
u:
	af = *I(p.Add(a, u(h)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+w)), 0, 4)))
	ah = Fn1357(m, ag)
	a = m.M
	if j == f {
		goto v
	}
	O = 0
w:
	f = f + 1
	w = w + 4
	x = (y^-1)&32 + x + O
	N = y
	goto r
f:
	if o != 0 {
		goto x
	}
	b = 0
	goto c
g:
	E = C
	goto h
j:
	if o != 0 {
		goto y
	}
	H = 0
z:
	b = H
	goto c
k:
	s = -1
	goto l
m:
	G = Z
	goto n
y:
	H = r
	goto z
x:
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g<<2)), 0, 4)))
	ac = Fn1357(m, ab)
	a = m.M
	b = ac + g<<5
	goto c
d:
	if b <= 15359 {
		goto A
	}
	c = 256
a:
	if k == -1 {
		S = c
		goto B
	}
	if k < 160 {
		goto e
	}
	Q = i(u(k) >> 1)
	if u(Q) < u(c) {
		goto C
	}
	R = c
D:
	S = R
B:
	T = S
E:
	z = T
	goto b
o:
	if t != 0 {
		goto F
	}
	k = 0
	goto d
p:
	L = J
	goto q
s:
	if t != 0 {
		goto G
	}
	P = 0
H:
	k = P
	goto d
t:
	y = -1
	goto u
v:
	O = ah
	goto w
G:
	P = x
	goto H
F:
	ai = *I(p.Add(a, u(h)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+j<<2)), 0, 4)))
	ak = Fn1357(m, aj)
	a = m.M
	k = ak + j<<5
	goto d
e:
	T = 0
	goto E
A:
	if !(b <= 7679) {
		c = 192
		goto a
	}
	if !(b <= 3071) {
		c = 128
		goto a
	}
	if !(b <= 2047) {
		c = 112
		goto a
	}
	if b < 1024 {
		goto e
	}
	c = 80
	goto a
C:
	R = Q
	goto D
}
func Fn2018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, d, e, f, g, b i
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == 0 {
		b = a
		goto a
	}
	e = *I(p.Add(c, v(u(l0))+12))
	if e == 0 {
		b = a
		goto a
	}
	f = Fn2093(m, e, d, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = f
a:
	return b
b:
	return 0
}
func Fn2062(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, c, d, e, a i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != g {
		a = 0
	} else {
		c = 1
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 4)))
		if d == 0 {
			a = c
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
			if e == 0 {
				a = c
			} else {
				a = base.B2i32(d == e)
			}
		}
	}
	return a
}
func Fn2090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, c, d, e, a i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != g {
		a = 0
	} else {
		c = 1
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 4)))
		if d == 0 {
			a = c
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
			if e == 0 {
				a = c
			} else {
				a = base.B2i32(d == e)
			}
		}
	}
	return a
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, e, n, o, C, az, q, Q, aA, R, D, S, T, E, aB, U j
	var r, aC, V, W, F, aD, G, X, aE, H, aF, Y, Z, aG, s, f j
	var t, w, I, aH, x, aa, aI, ab, K, ac, ad, L, aJ, ae, y, aK j
	var af, ag, N, aL, O, ah, aM, P, aN, ai, aj, aO, aP, ak, aQ, aR j
	var aS, al, aT, aU, aV, am, aW, aX, an, aY, aZ j
	var a0, b, g, ao, ap, aq, ar, a1, c, h, as, at, au, d, z, av i
	var aw, A, ax, ay i
	if l2 < 1 {
		ar = 0
		s = 0
		a1 = m.G0
		c = a1 - 32
		m.G0 = c
		h = ar
		f = s
		t = s
		w = s
		I = s
		for {
			if h == 32 {
				break
			}
			as = l1 + h
			aH = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
			x = 0
			aa = base.I64_extend_i32_u(ar - l2)
			Fn9611(m, c, aH, x, aa, x)
			a = m.M
			at = 32
			aI = *J(p.Add(a, base.MemoryEA(m, v(u(as+at)), 0, 8)))
			Fn9611(m, c+16, aI, x, aa, x)
			a = m.M
			au = l0 + h
			ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			K = ab + w
			ac = 72057594037927935
			*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = K & ac
			ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			L = ad + f
			*J(p.Add(a, base.MemoryEA(m, v(u(au+at)), 0, 8))) = L & ac
			aJ = *J(p.Add(a, v(u(c))+8))
			ae = aJ + I + base.I64_extend_i32_u(base.B2i32(v(K) < v(ab)))
			y = 56
			aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			af = aK + t + base.I64_extend_i32_u(base.B2i32(v(L) < v(ad)))
			ag = 8
			h = h + 8
			f = j(v(L)>>(uint(y)%64)) | af<<(uint(ag)%64)
			t = j(v(af) >> (uint(y) % 64))
			w = j(v(K)>>(uint(y)%64)) | ae<<(uint(ag)%64)
			I = j(v(ae) >> (uint(y) % 64))
			continue
			break
		}
		N = w + f
		aL = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		O = N + aL
		ah = 72057594037927935
		*J(p.Add(a, v(u(l0))+32)) = O & ah
		aM = *J(p.Add(a, u(l0)))
		P = f + aM
		*J(p.Add(a, u(l0))) = P & ah
		aN = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		ai = 56
		aj = 8
		*J(p.Add(a, v(u(l0))+40)) = aN + (j(v(O)>>(uint(ai)%64)) | (I+t+base.I64_extend_i32_u(base.B2i32(v(N) < v(w)))+base.I64_extend_i32_u(base.B2i32(v(O) < v(N))))<<(uint(aj)%64))
		aO = *J(p.Add(a, v(u(l0))+8))
		*J(p.Add(a, v(u(l0))+8)) = aO + (j(v(P)>>(uint(ai)%64)) | (t+base.I64_extend_i32_u(base.B2i32(v(P) < v(f))))<<(uint(aj)%64))
		m.G0 = c + 32
		d = 0
		for {
			if d == 64 {
				break
			}
			aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 8)))
			if d == 32 {
				ak = 144115188075855868
			} else {
				ak = 144115188075855870
			}
			aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = aP + ak - aQ
			d = d + 8
			continue
			break
		}
		aR = *J(p.Add(a, v(u(l0))+32))
		aS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
		al = j(v(aS) >> 56)
		*J(p.Add(a, v(u(l0))+32)) = aR + al
		z = 0
		for {
			if z == -56 {
				break
			}
			av = l0 + z
			aw = av + 56
			aT = j(*B(p.Add(a, base.MemoryEA(m, v(u(av+55)), 0, 1))))
			aU = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
			*J(p.Add(a, u(aw))) = aT + aU&72057594037927935
			z = z + -8
			continue
			break
		}
		aV = *J(p.Add(a, u(l0)))
		am = aV&72057594037927935 + al
		*J(p.Add(a, u(l0))) = am
		aW = *J(p.Add(a, v(u(l0))+32))
		aX = *J(p.Add(a, v(u(l0))+56))
		an = j(v(aX) >> 56)
		*J(p.Add(a, v(u(l0))+32)) = aW + an
		A = 0
		for {
			if A == -56 {
				break
			}
			ax = l0 + A
			ay = ax + 56
			aY = j(*B(p.Add(a, base.MemoryEA(m, v(u(ax+55)), 0, 1))))
			aZ = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
			*J(p.Add(a, u(ay))) = aY + aZ&72057594037927935
			A = A + -8
			continue
			break
		}
		*J(p.Add(a, u(l0))) = am&72057594037927935 + an
		return
	}
	l = 0
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	g = 0
	e = l
	n = l
	o = l
	C = l
	for {
		if g == 32 {
			break
		}
		ao = l1 + g
		az = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
		q = 0
		Q = base.I64_extend_i32_u(l2)
		Fn9611(m, b, az, q, Q, q)
		a = m.M
		ap = 32
		aA = *J(p.Add(a, base.MemoryEA(m, v(u(ao+ap)), 0, 8)))
		Fn9611(m, b+16, aA, q, Q, q)
		a = m.M
		aq = l0 + g
		R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		D = R + o
		S = 72057594037927935
		*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = D & S
		T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		E = T + e
		*J(p.Add(a, base.MemoryEA(m, v(u(aq+ap)), 0, 8))) = E & S
		aB = *J(p.Add(a, v(u(b))+8))
		U = aB + C + base.I64_extend_i32_u(base.B2i32(v(D) < v(R)))
		r = 56
		aC = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
		V = aC + n + base.I64_extend_i32_u(base.B2i32(v(E) < v(T)))
		W = 8
		g = g + 8
		e = j(v(E)>>(uint(r)%64)) | V<<(uint(W)%64)
		n = j(v(V) >> (uint(r) % 64))
		o = j(v(D)>>(uint(r)%64)) | U<<(uint(W)%64)
		C = j(v(U) >> (uint(r) % 64))
		continue
		break
	}
	F = o + e
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	G = F + aD
	X = 72057594037927935
	*J(p.Add(a, v(u(l0))+32)) = G & X
	aE = *J(p.Add(a, u(l0)))
	H = e + aE
	*J(p.Add(a, u(l0))) = H & X
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	Y = 56
	Z = 8
	*J(p.Add(a, v(u(l0))+40)) = aF + (j(v(G)>>(uint(Y)%64)) | (C+n+base.I64_extend_i32_u(base.B2i32(v(F) < v(o)))+base.I64_extend_i32_u(base.B2i32(v(G) < v(F))))<<(uint(Z)%64))
	aG = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = aG + (j(v(H)>>(uint(Y)%64)) | (n+base.I64_extend_i32_u(base.B2i32(v(H) < v(e))))<<(uint(Z)%64))
	m.G0 = b + 32
	return
}
func Fn2273(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, e, c, a i
	b = 253
	e = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch c + -1034 {
	case 0:
		a = b
		goto a
	case 1:
		goto b
	default:
	}
	if c == 1087 {
		a = b
		goto a
	}
	a = 456
a:
	return a
b:
	return 448
}
func Fn2327(m *base.Module) int32 {
	var a, b, c, d i
	a = Fn3730(m, 8, 524791, 25)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		c = 1
		atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(0), 4))), u(c))
		return a
	}
	Fn3734(m, 0, 524791, 28)
	d = m.ExcPending
	if d == 0 {
		return a
	}
a:
	return 0
}
func Fn2403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, j, d, k, f, g, l, h, n i
	if l0 == 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
a:
	if l0 != 0 {
		goto c
	}
	e = base.B2i32(l1 != 0)
d:
	return e
b:
	if l2 == 0 {
		goto e
	}
	b = l0
	c = l1
f:
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = Fn3556(m, j)
	a = m.M
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = Fn3556(m, k)
	a = m.M
	if d != f {
		h = f
		goto g
	}
	g = 1
	l = i(*B(p.Add(a, u(b))))
	if l != 0 {
		b = b + g
		c = c + g
		goto f
	}
	h = d
g:
	return d - h
c:
	e = -1
	goto d
e:
	n = Fn9471(m, l0, l1)
	a = m.M
	return n
}
func Fn2404(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3459(m, b, 743)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	Fn3453(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	Fn4029(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, l0, 520464, 793)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn2742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	if e == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	g = m.T0[e].(func(*base.Module, i, i) i)(m, f, l1)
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
func Fn2820(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 531193, 800, 361202)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 159, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return -1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	return f
a:
	return 0
}
func Fn2821(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 531193, 809, 360257)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 159, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return -1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	return f
a:
	return 0
}
func Fn2836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if c&4 != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3351(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	f = *I(p.Add(a, v(u(l0))+12))
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	*I(p.Add(a, v(u(l0))+12)) = f&-1025 | b
	return
b:
	return
c:
	b = 1024
	goto d
}
func Fn2970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, c, d, e, f, b i
	a = Fn2993(m, l1, l2, l3, l4)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	d = Fn2956(m, l0, l1, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		b = a
		goto c
	}
b:
	Fn2988(m, l1, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
c:
	return b
a:
	return 0
}
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	}
	if l2 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	}
	if l3 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	}
	return
}
func Fn3423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	}
	if l2 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	}
	if l3 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	}
	return
}
func Fn3447(m *base.Module) int32 {
	var a, b, c, d, e i
	a = Fn3731(m, 20, 530976, 166)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn3441(m, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	return a
b:
	return 0
a:
	return 0
c:
	Fn3448(m, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3551(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f i
	_ = e
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	d = *I(p.Add(b, base.MemoryEA(m, 0, 9720776, 4)))
	e = Fn9430(m, d, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, d, b, e, f, c i
	_ = f
	a = 0
	if l0 == a {
		c = a
		goto a
	}
	d = Fn9478(m, l0)
	b = Fn3730(m, d+1, l1, l2)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if b == 0 {
		c = a
		goto a
	}
	f = Fn9465(m, b, l0)
	c = b
a:
	return c
b:
	return 0
}
func Fn3787(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	d := m.M
	var a j
	var c i
	if l0 != 0 {
		a = l1
		c = l2
		for {
			if c == 0 {
				break
			}
			*B(p.Add(d, base.MemoryEA(m, v(u(l0+-1+c)), 0, 1))) = b(a)
			a = j(v(a) >> 8)
			c = c + -1
			continue
			break
		}
		return base.B2i32(a == 0)
	}
	return 1
}
func Fn3797(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a = c
a:
	if a == 0 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn3734(m, a, 523054, 533)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	a = d
	goto a
b:
	*I(p.Add(b, v(u(l0))+20)) = 0
	return
c:
	return
}
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var f, g, b, c, e, h, a, j, k i
	if l0 == 0 {
		goto c
	}
	f = Fn3810(m, l0, l2, l3, l4)
	d = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return f
c:
	b = 0
	if l1 == b {
		a = b
		goto a
	}
	if l2 == 0 {
		a = b
		goto a
	}
	c = l1
d:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e == 0 {
		a = b
		goto a
	}
	h = Fn9471(m, l2, e)
	d = m.M
	if h != 0 {
		goto e
	}
	a = c
a:
	if a != 0 {
		goto f
	}
	return 1
b:
	return 0
f:
	j = Fn3861(m, a, l3, l4)
	d = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return j
e:
	c = c + 20
	goto d
}
func Fn3817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var f, g, b, c, e, h, a, j, k i
	if l0 == 0 {
		goto c
	}
	f = Fn3806(m, l0, l2, l3)
	d = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return f
c:
	b = 0
	if l1 == b {
		a = b
		goto a
	}
	if l2 == 0 {
		a = b
		goto a
	}
	c = l1
d:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e == 0 {
		a = b
		goto a
	}
	h = Fn9471(m, l2, e)
	d = m.M
	if h != 0 {
		goto e
	}
	a = c
a:
	if a != 0 {
		goto f
	}
	return 1
b:
	return 0
f:
	j = Fn3854(m, a, l3)
	d = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return base.B2i32(0 < j)
e:
	c = c + 20
	goto d
}
func Fn3862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b i
	if l2 == 0 {
		b = l3
	} else {
		if l3 != 0 {
			b = l3
		} else {
			c = Fn9478(m, l2)
			a = m.M
			b = c
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = 4
	*I(p.Add(a, u(l0))) = l1
	return
}
func Fn3876(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, f, g, h, j, a i
	_, _ = b, f
	b = Fn2576(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn3864(m, l0, l1)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn2578(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		a = 1
		goto b
	}
	h = Fn3877(m, l0, l1, 0, 4)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	a = h
b:
	return a
a:
	return 0
}
func Fn3924(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, b, 529502, 282)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, d, 529502, 283)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn4796(m, f, 1127)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn3925(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, b, 529502, 252)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, d, 529502, 253)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3734(m, l0, 529502, 254)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn3937(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, j, c i
	b = 1
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(b)))
	d = e + b
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if f&b == 0 {
		c = d
		goto a
	}
	g = Fn3914(m, l0, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		c = d
		goto a
	}
	Fn3930(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = 0
a:
	return c
b:
	return 0
}
func Fn4048(m *base.Module, l0 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+16, i(0), i(76))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 1167088121787636990
	*J(p.Add(a, u(l0))) = -1167088121787636991
	return 1
}
func Fn4053(m *base.Module, l0 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+16, i(0), i(76))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 1167088121787636990
	*J(p.Add(a, u(l0))) = -1167088121787636991
	return 1
}
func Fn4064(m *base.Module, l0 int32) {
	e := m.M
	var a, c, f, d i
	a = 15
a:
	c = l0 + a
	f = i(*B(p.Add(e, base.MemoryEA(m, v(u(c)), 0, 1))))
	d = f + 1
	*B(p.Add(e, u(c))) = b(d)
	if a == 8 {
		goto b
	}
	if d&255 == 0 {
		a = a + -1
		goto a
	}
b:
	return
}
func Fn4069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var c, a, b i
	c = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))))
	a = 2
	if l2 != i(u(c)>>(uint(a)%32))&14+a {
		b = 0
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, l1, l0+16, l2)
		}
		b = l2
	}
	return b
}
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	var a, b, c, e, d i
	a = l0
	b = l1
	c = l2
a:
	if c == 0 {
		goto b
	}
	Fn4072(m, a, b, 8, l3, l4, l6, l7)
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	d = 1
	a = a + d
	b = b + d
	c = c + -1
	goto a
b:
	return
c:
	return
}
func Fn4097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	g := m.M
	var a, c, d, e, h, j, k, f i
	a = l0
	c = l1
	d = l2
	e = l3
	for {
		if d == 0 {
			break
		}
		h = i(*B(p.Add(g, base.MemoryEA(m, v(u(c)), 0, 1))))
		j = i(*B(p.Add(g, base.MemoryEA(m, v(u(a)), 0, 1))))
		k = h ^ j
		*B(p.Add(g, base.MemoryEA(m, v(u(e)), 0, 1))) = b(k)
		f = 1
		a = a + f
		c = c + f
		d = d + -1
		e = e + f
		continue
		break
	}
	return
}
func Fn4129(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f, g i
	_ = f
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17638416, 4)))
	if c < d {
		goto b
	}
	if c != b {
		goto a
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn4124(m, e, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	return
c:
	return
}
func Fn4135(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = d + -1
	*I(p.Add(a, v(u(b))+8)) = c
	if c != 0 {
		goto a
	}
	Fn1109(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	Fn3734(m, l0, 523176, 207)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
}
func Fn4167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, g, r, s, c, d, e, h, j, k, l, n, f, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = b - q
	if g != 0 {
		o = g
		goto a
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return o
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = 0
	if b == c {
		f = c
		goto b
	}
	d = r
	e = s
	h = b
d:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if j != k {
		goto e
	}
	l = 1
	n = h + -1
	if n != 0 {
		d = d + l
		e = e + l
		h = n
		goto d
	}
	f = c
b:
	o = f
	goto a
e:
	f = j - k
	goto b
}
func Fn4177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, g, e, h, j, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = g - d
	if e != 0 {
		f = e
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = h - j
b:
	return f
}
func Fn4393(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	_ = g
	b = Fn3750(m, l1, 12, 520256, 563)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = Fn4777(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = e
	g = Fn4792(m, l2, b)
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
func Fn4488(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, c i
	_ = k
	d = 0
	b = Fn4476(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if b == 0 {
		c = d
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		g = Fn9558(m, f)
		a = m.M
		if base.B2i32(g == 0) == 0 {
			c = d
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			j = *I(p.Add(a, u(b)))
			k = Fn9562(m, j)
			a = m.M
			c = h
		}
	}
	return c
}
func Fn4613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	}
	if l2 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	}
	if l3 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	}
	return
}
func Fn4617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	}
	if l2 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	}
	if l3 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	}
	return
}
func Fn4738(m *base.Module, l0 int32) int32 {
	var a i
	switch l0 + -672 {
	case 0:
		return 52
	case 1:
		return 54
	case 2:
		return 53
	default:
		if l0 == 64 {
			a = 51
		} else {
			a = -1
		}
		return a
	}
}
func Fn4910(m *base.Module) {
	a := m.M
	var c, d, e, f, g i
	_ = f
	c = 0
	d = Fn3570(m, 14, c, c, 1398, 1399, 1400)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = 0
	g = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17638556, 1))) = b(g)
	*I(p.Add(a, k[2])) = d
	return
}
func Fn4917(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, b, 524181, 151)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn4796(m, d, 1402)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3734(m, l0, 524181, 153)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn5224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, d, k, g, h, b, c, l, n, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if f&4 == 0 {
		goto d
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 1))))
	if j&4 == 0 {
		goto c
	}
d:
	if l2 == 0 {
		goto e
	}
	d = Fn5215(m, l1)
	a = m.M
	if d == 0 {
		b = d
		goto a
	}
	if d != 5 {
		b = d
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 1))))
	if k&2 == 0 {
		goto c
	}
	b = d
a:
	c = b
f:
	if l2 != 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = i(*B(p.Add(a, v(u(l1))+132)))
	if l&2 == 0 {
		e = c
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 1))))
	if n&192 != 0 {
		e = c
		goto b
	}
	e = 0
b:
	return e
c:
	c = 0
	goto f
e:
	g = 1
	if f&8 == 0 {
		b = g
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if h&32 != 0 {
		b = g
		goto a
	}
	b = i(u(h)>>6) & 2
	goto a
}
func Fn5358(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c, d, e, f, b i
	a = 0
	if l1 == a {
		b = a
		goto a
	}
	c = Fn5395(m, l0, 14759472)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		b = a
		goto a
	}
	e = Fn5384(m, c, 2, l1, 1, 0)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = base.B2i32(0 < e)
a:
	return b
b:
	return 0
}
func Fn5399(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch c + -1 {
	case 0:
		goto a
	case 1:
		goto b
	default:
		b = 1
	}
c:
	return b
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4))), base.Ui32(i(1))))
	b = base.B2i32(0 < g)
	goto c
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(112), 4))), base.Ui32(i(1))))
	return base.B2i32(0 < e)
}
func Fn5434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, g, f, c, h, j, k, a, d i
	if l0 != 0 {
		e = 0
		if l0 != 0 {
			g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
			f = g
		} else {
			f = -1
		}
		if l1 < 0 {
			d = e
		} else {
			if f <= l1 {
				d = e
			} else {
				c = 0
				if l0 == c {
					a = c
				} else {
					if l1 < 0 {
						a = c
					} else {
						h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
						if h <= l1 {
							a = 0
						} else {
							j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
							k = *I(p.Add(b, base.MemoryEA(m, v(u(j+l1<<2)), 0, 4)))
							a = k
						}
					}
				}
				d = a
			}
		}
		return d
	}
	return 0
}
func Fn5439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1109(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn4166(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = d
	c = base.B2i32(d != 0)
a:
	return c
b:
	return 0
}
func Fn5446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, a i
	c = Fn5205(m, l1, -1, 0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c != 1 {
		a = 3
		goto a
	}
	if l2&4 != 0 {
		goto c
	}
	e = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 133, 1))))
	if e&32 != 0 {
		a = 1
		goto a
	}
c:
	a = 3
a:
	return a
b:
	return 0
}
func Fn5498(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	if l0 == 0 {
		goto b
	}
	Fn5499(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	Fn3734(m, c, 520340, 2686)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn3734(m, l0, 520340, 2687)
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
func Fn5555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, a, d, e, f, g, c i
	b = 0
	a = Fn5556(m, b, l1, l2, l3, l4)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		c = b
		goto b
	}
	e = Fn5552(m, l0, a, l5, l6)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn5598(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = e
b:
	return c
a:
	return 0
}
func Fn5606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == l1 {
		return base.B2i32(l1 != 0)
	}
	b = Fn5605(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	e = *I(p.Add(a, u(l0)))
	Fn5604(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, u(l0))) = b
		return 1
	}
a:
	return 0
}
func Fn5700(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17639728, 4)))
	if b == d {
		goto a
	}
	e = m.T0[b].(func(*base.Module, i) i)(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return 1
b:
	return 0
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	g := m.M
	var a, c, d, e, h, j, k, f i
	a = l0
	c = l1
	d = l2
	e = l3
	for {
		if d == 0 {
			break
		}
		h = i(*B(p.Add(g, base.MemoryEA(m, v(u(c)), 0, 1))))
		j = i(*B(p.Add(g, base.MemoryEA(m, v(u(a)), 0, 1))))
		k = h ^ j
		*B(p.Add(g, base.MemoryEA(m, v(u(e)), 0, 1))) = b(k)
		f = 1
		a = a + f
		c = c + f
		d = d + -1
		e = e + f
		continue
		break
	}
	return
}
func Fn6089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	d = Fn6088(m, l0, l1, l2, a, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if d == 0 {
		b = a
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
		b = 1
	}
	return b
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, e, a i
	b = 0
	if u(l3) < 16 {
		a = b
		goto a
	}
	d = Fn4052(m, l1, l0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 16
	a = 1
a:
	return a
b:
	return 0
}
func Fn6101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, e, a i
	b = 0
	if u(l3) < 36 {
		a = b
		goto a
	}
	d = Fn4056(m, l1, l0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 36
	a = 1
a:
	return a
b:
	return 0
}
func Fn6113(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, f, d i
	a = Fn3730(m, 1, 521254, 52)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a == 0 {
		d = 0
	} else {
		f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
		*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))) = b(f)
		d = a
	}
	return d
}
func Fn6118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, e, a i
	b = 0
	if u(l3) < 20 {
		a = b
		goto a
	}
	d = Fn4743(m, l1, l0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 20
	a = 1
a:
	return a
b:
	return 0
}
func Fn6127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, e, a i
	b = 0
	if u(l3) < 28 {
		a = b
		goto a
	}
	d = Fn4752(m, l1, l0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 28
	a = 1
a:
	return a
b:
	return 0
}
func Fn6134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, e, a i
	b = 0
	if u(l3) < 32 {
		a = b
		goto a
	}
	d = Fn4753(m, l1, l0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 32
	a = 1
a:
	return a
b:
	return 0
}
func Fn6141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, e, a i
	b = 0
	if u(l3) < 24 {
		a = b
		goto a
	}
	d = Fn4753(m, l1, l0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 24
	a = 1
a:
	return a
b:
	return 0
}
func Fn6148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, a i
	b = 0
	if u(l3) < 48 {
		a = b
	} else {
		d = Fn4770(m, l1, l0)
		c = m.M
		if d == 0 {
			a = b
		} else {
			*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 48
			a = 1
		}
	}
	return a
}
func Fn6155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, a i
	b = 0
	if u(l3) < 64 {
		a = b
	} else {
		d = Fn4770(m, l1, l0)
		c = m.M
		if d == 0 {
			a = b
		} else {
			*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 64
			a = 1
		}
	}
	return a
}
func Fn6162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, a i
	b = 0
	if u(l3) < 28 {
		a = b
	} else {
		d = Fn4770(m, l1, l0)
		c = m.M
		if d == 0 {
			a = b
		} else {
			*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 28
			a = 1
		}
	}
	return a
}
func Fn6169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, a i
	b = 0
	if u(l3) < 32 {
		a = b
	} else {
		d = Fn4770(m, l1, l0)
		c = m.M
		if d == 0 {
			a = b
		} else {
			*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 32
			a = 1
		}
	}
	return a
}
func Fn6290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 260, 4)))
	a = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4)))
	if c&4 == 0 {
		return base.B2i32(a != 1172)
	}
	return base.B2i32(a == 1172) | base.B2i32(a == 408)
}
func Fn6314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn1380(m, e, l1, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	if c == 0 {
		d = b
	} else {
		g = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = g + l1
		d = 1
	}
	return d
}
func Fn6877(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b i
	a = Fn3731(m, 68, 528873, 108)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a == 0 {
		b = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = l0
		b = a
	}
	return b
}
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, c, d, b i
	a = 0
	if l1&3 == a {
		b = a
		goto a
	}
	if l0 == 0 {
		b = a
		goto a
	}
	c = Fn2261(m, l0, l2, l1&1)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = base.B2i32(c != 0)
a:
	return b
b:
	return 0
}
func Fn7240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, d, e, f, c, a i
	b = 0
	d = Fn4566(m, l0, l1, l2, l4)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	if l3 == 4096 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
	c = 1
e:
	if c == 0 {
		a = b
		goto a
	}
c:
	a = 1
a:
	return a
b:
	return 0
d:
	f = Fn9463(m, l0, 17638484, 20)
	c = base.B2i32(f == 0)
	goto e
}
func Fn7344(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, a, d, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	a = l0
b:
	d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 0, 4)))
	if d == 0 {
		c = b
		goto a
	}
	if d != l1 {
		goto c
	}
	c = a
a:
	return c
c:
	a = a + 8
	goto b
}
func Fn7351(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, e, k, l, b i
	var f j
	c = Fn3740(m, 144, 524063, 638)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 1
	*I(p.Add(a, v(u(l0))+68)) = 65536
	d = *I(p.Add(a, v(u(l0))+140))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if h == 0 {
		goto c
	}
	*J(p.Add(a, v(u(l0))+88)) = 9223372034707292159
	f = 9223372032559808512
	*J(p.Add(a, v(u(l0))+80)) = f
	*J(p.Add(a, v(u(l0))+72)) = f
	e = *I(p.Add(a, v(u(d))+20))
	if e == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+72)) = e
	*I(p.Add(a, v(u(l0))+80)) = i(u(e) >> 1)
d:
	return 1
b:
	return 0
a:
	goto d
c:
	k = *I(p.Add(a, v(u(d))+20))
	if k != 0 {
		goto e
	}
	b = 2147483647
f:
	*I(p.Add(a, v(u(l0))+92)) = b
	*I(p.Add(a, v(u(l0))+88)) = b
	*J(p.Add(a, v(u(l0))+80)) = 0
	*I(p.Add(a, v(u(l0))+76)) = b
	*I(p.Add(a, v(u(l0))+72)) = b
	goto a
e:
	l = *I(p.Add(a, v(u(l0))+132))
	b = l
	goto f
}
func Fn7471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, d i
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e&1 != 0 {
		d = c
		goto a
	}
	f = Fn7460(m, l0, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = i(*B(p.Add(a, v(u(l0))+16)))
	j = h | 2
	*B(p.Add(a, v(u(l0))+16)) = b(j)
	d = f
a:
	return d
b:
	return 0
}
func Fn7542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, d i
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e&1 != 0 {
		d = c
		goto a
	}
	f = Fn7531(m, l0, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = i(*B(p.Add(a, v(u(l0))+16)))
	j = h | 2
	*B(p.Add(a, v(u(l0))+16)) = b(j)
	d = f
a:
	return d
b:
	return 0
}
func Fn7613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, c, k, l, n, o, q, d, r, e, s, t, f i
	g = Fn7598(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		return 0
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 76, 4)))
	switch i(2) {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	}
	if c != 2 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = k & -29
b:
	*I(p.Add(a, v(u(l0))+268)) = 3
	r = d&252 | 1 | 0
	*B(p.Add(a, v(u(l0))+272)) = b(r)
	e = 1
h:
	if e == 0 {
		f = 0
		goto i
	}
	s = Fn7599(m, l0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	f = s
i:
	return f
c:
	return 0
a:
	e = 0
	goto h
g:
	if c != 3 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = q&-25 | 8
	goto b
f:
	if c != 3 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = o & -25
	goto b
e:
	if c != 2 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = n&-29 | 12
	goto b
d:
	if c != 2 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = l&-29 | 20
	goto b
}
func Fn7616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, e, k, c, l, n, o, q, r, d, s, f, t, w, g i
	h = Fn7598(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h == 0 {
		return 0
	}
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4)))
	switch e {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	}
	if c != 2 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = l & -29
b:
	*I(p.Add(a, v(u(l0))+268)) = 2
	s = d&252 | e | 0
	*B(p.Add(a, v(u(l0))+272)) = b(s)
	f = 1
h:
	if f == 0 {
		g = 0
		goto i
	}
	t = Fn7599(m, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	g = t
i:
	return g
c:
	return 0
a:
	f = 0
	goto h
g:
	if c != 3 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = r&-25 | 8
	goto b
f:
	if c != 3 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = q & -25
	goto b
e:
	if c != 2 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = o&-29 | 12
	goto b
d:
	if c != 2 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = n&-29 | 20
	goto b
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, c, k, l, n, o, q, d, r, e, s, t, f i
	g = Fn7598(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		return 0
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 76, 4)))
	switch i(4) {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	}
	if c != 2 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = k & -29
b:
	*I(p.Add(a, v(u(l0))+268)) = 5
	r = d&252 | 1 | 0
	*B(p.Add(a, v(u(l0))+272)) = b(r)
	e = 1
h:
	if e == 0 {
		f = 0
		goto i
	}
	s = Fn7599(m, l0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	f = s
i:
	return f
c:
	return 0
a:
	e = 0
	goto h
g:
	if c != 3 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = q&-25 | 8
	goto b
f:
	if c != 3 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = o & -25
	goto b
e:
	if c != 2 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = n&-29 | 12
	goto b
d:
	if c != 2 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = l&-29 | 20
	goto b
}
func Fn7632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, c, e, f, b i
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	c = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		b = a
		goto a
	}
	e = Fn3074(m, c, l1, l2, l3)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = e
a:
	return b
b:
	return 0
}
func Fn7663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, d i
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e&1 != 0 {
		d = c
		goto a
	}
	f = Fn7649(m, l0, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = i(*B(p.Add(a, v(u(l0))+16)))
	j = h | 2
	*B(p.Add(a, v(u(l0))+16)) = b(j)
	d = f
a:
	return d
b:
	return 0
}
func Fn7812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, e, a i
	b = 0
	if u(l3) < 16 {
		a = b
		goto a
	}
	d = Fn4047(m, l1, l0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 16
	a = 1
a:
	return a
b:
	return 0
}
func Fn7929(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto b
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[e].(func(*base.Module, i))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return
c:
	return
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	h := m.M
	var a, c, e, f, d, g i
	if l1 == l2 {
		g = l1
	} else {
		a = l1
		c = l4
		for {
			e = *I(p.Add(h, base.MemoryEA(m, v(u(a)), 0, 4)))
			if u(e) < 128 {
				f = e
			} else {
				f = l3
			}
			*B(p.Add(h, base.MemoryEA(m, v(u(c)), 0, 1))) = b(f)
			d = a + 4
			if d != l2 {
				a = d
				c = c + 1
				continue
			}
			break
			break
		}
		g = d
	}
	return g
}
func Fn8445(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9688284
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
		if c&1 == 0 {
		} else {
			Fn9016(m, b)
			a = m.M
		}
	}
	return l0
}
func Fn8510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	*J(p.Add(a, v(u(l0))+8)) = 188978561070
	*I(p.Add(a, u(l0))) = 9689456
	*I(p.Add(a, v(u(l0))+4)) = l1 + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = 0
	return l0
}
func Fn8907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if base.I32_extend8_s(c) < -64 {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return f
	}
	return base.B2i32(u(c&255) < 64)
}
func Fn8909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	c = i(u(d)>>10) & 3
	if c == 2 {
		e = *I(p.Add(a, u(b)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		g = m.T0[f].(func(*base.Module, i, i) i)(m, b, l1)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return g
	}
	return base.B2i32(c == 0)
}
func Fn8931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if base.I32_extend8_s(c) < -64 {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return f
	}
	return base.B2i32(u(c&255) < 64)
}
func Fn8937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if base.I32_extend8_s(c) < -64 {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return f
	}
	return base.B2i32(u(c&255) < 64)
}
func Fn8941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if base.I32_extend8_s(c) < -64 {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return f
	}
	return base.B2i32(u(c&255) < 64)
}
func Fn9021(m *base.Module, l0 int32) int32 {
	var b, a, c, d, e, g, h, j, f i
	b = 1
	if u(b) < u(l0) {
		goto b
	}
	a = b
c:
	c = (a + 15) & -16
	if u(c) < u(a) {
		goto d
	}
	d = c
e:
	e = Fn9065(m, 16, d)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto f
	}
	h = Fn9022(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = h
f:
	return f
b:
	a = l0
	goto c
d:
	d = a
	goto e
a:
	return 0
}
func Fn9087(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b, d i
	if u(l1+-4) < 4294967293 {
		b = 28
		goto a
	}
	a = Fn9147(m, l0, l1)
	c = m.M
	if a != 0 {
		b = a
		goto a
	}
	return 0
a:
	d = m.G1
	*I(p.Add(c, base.MemoryEA(m, v(u(d+28)), 0, 4))) = b
	return -1
}
func Fn9100(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.M
	var a, b, d i
	if 0 <= l1 {
		goto a
	}
	b = 28
b:
	d = m.G1
	*I(p.Add(c, base.MemoryEA(m, v(u(d+28)), 0, 4))) = b
	return -1
a:
	a = Fn9123(m, l0, l1)
	c = m.M
	if a != 0 {
		b = a
		goto b
	}
	return 0
}
func Fn9205(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b, d i
	if 256 < u(l1) {
		b = 29
		goto a
	}
	a = Fn9144(m, l0, l1)
	c = m.M
	if a != 0 {
		b = a
		goto a
	}
	return 0
a:
	d = m.G1
	*I(p.Add(c, base.MemoryEA(m, v(u(d+28)), 0, 4))) = b
	return -1
}
func Fn9265(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, j, l, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if c != 0 {
		e = c
	} else {
		d = 17643464
		*I(p.Add(a, k[3])) = d
		e = d
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if b != 0 {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		f = Fn9269(m, j, l, l0)
		a = m.M
		if f != 0 {
			g = f
		} else {
			g = l0
		}
		h = g
	} else {
		h = l0
	}
	return h
}
func Fn9414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	d = Fn9430(m, 14762144, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn9423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l3
	d = Fn9444(m, l0, l1, l2, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn9426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, O, d, n, o, P, Q, h, R, q, S, b, r, T, s i
	var t, U, w, x, c, e, j, y, z, V, W, f, X, A, g, Y i
	var C, D, E, F, Z, G, aa, H, K, k, ab, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 4184
	L = i(*B(p.Add(a, u(l0))))
	if L&64 != 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	O = m.G0
	d = O - 32
	m.G0 = d
	n = Fn9120(m, N, d+8)
	a = m.M
	if n != 0 {
		h = n
		goto a
	}
	o = 59
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if P != 2 {
		h = o
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if Q&36 != 0 {
		h = o
		goto a
	}
	q = 1
e:
	m.G0 = d + 32
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = -1
b:
	S = m.G0
	b = S - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	r = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, u(b))) = r
	T = *I(p.Add(a, v(u(l0))+20))
	s = T - r
	*I(p.Add(a, v(u(b))+4)) = s
	t = 2
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	w = Fn9365(m, U, b, t)
	a = m.M
	x = s + l2
	if w == x {
		goto c
	}
	c = w
	e = b
	j = t
	y = x
f:
	if -1 < c {
		goto g
	}
	z = 0
	*I(p.Add(a, v(u(l0))+24)) = z
	*J(p.Add(a, v(u(l0))+16)) = 0
	V = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = V | 32
	if j == 2 {
		l = z
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	l = l2 - W
d:
	m.G0 = b + 16
	return l
a:
	R = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(R+28)), 0, 4))) = h
	q = 0
	goto e
c:
	k = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+24)) = k
	*I(p.Add(a, v(u(l0))+20)) = k
	ab = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+16)) = k + ab
	l = l2
	goto d
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	X = base.B2i32(u(f) < u(c))
	if u(f) < u(c) {
		goto h
	}
	A = 0
i:
	g = e + A
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(f) < u(c) {
		goto j
	}
	C = 0
k:
	D = c - C
	*I(p.Add(a, u(g))) = Y + D
	if u(f) < u(c) {
		goto l
	}
	E = 4
m:
	F = e + E
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, u(F))) = Z - D
	G = y - c
	aa = *I(p.Add(a, v(u(l0))+56))
	H = j - X
	K = Fn9365(m, aa, g, H)
	a = m.M
	if G != K {
		c = K
		e = g
		j = H
		y = G
		goto f
	}
	goto c
h:
	A = 8
	goto i
j:
	C = f
	goto k
l:
	E = 12
	goto m
}
func Fn9476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, h, at, d, j, o, S, T, U, D, q, V, W, r, X, Y i
	var E, s, Z, aa, t, ab, N, F, w, ac, ad, x, ae, af, ag, e i
	var c, f, g, au, G, H, O, P, ah, ai, aj, ak, Q, y, z, A i
	var k, l, n, J, K, al, am, an, ao, ap, aq, C, L, av, ar, as i
	var aw i
	R = Fn9462(m, l0, 0, l2)
	a = m.M
	if R != 0 {
		goto f
	}
	h = l2
g:
	if l2 == h {
		at = Fn9478(m, l1)
		a = m.M
		return at + h
	}
	d = l0 + h
	j = l2 - h
	if j != 0 {
		goto h
	}
	ar = d
	as = l1
i:
	aw = Fn9478(m, as)
	a = m.M
	return ar - d + aw + h
f:
	h = R - l0
	goto g
h:
	o = j + -1
	if (l1^d)&3 == 0 {
		goto j
	}
	y = d
	z = l1
	A = o
c:
	if A == 0 {
		C = y
		L = z
		goto d
	}
	k = y
	l = z
	n = A
b:
	J = k
	K = l
	al = n
k:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(am)
	if am == 0 {
		C = J
		L = K
		goto d
	}
	an = 1
	ao = J + an
	ap = K + an
	aq = al + -1
	if aq != 0 {
		J = ao
		K = ap
		al = aq
		goto k
	}
	C = ao
	L = ap
d:
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(av)
	ar = C
	as = L
	goto i
j:
	S = 0
	if l1&3 == S {
		goto e
	}
	if o == 0 {
		goto e
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(T)
	if T != 0 {
		goto l
	}
	k = d
	l = l1
	n = o
	goto b
a:
	if g == 0 {
		C = e
		L = c
		goto d
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if au == 0 {
		y = e
		z = c
		A = f
		goto c
	}
	if u(f) < 4 {
		y = e
		z = c
		A = f
		goto c
	}
	G = e
	H = c
	O = f
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ah = -2139062144
	if (16843008-P|P)&ah != ah {
		k = G
		l = H
		n = O
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = P
	ai = 4
	aj = G + ai
	ak = H + ai
	Q = O + -4
	if 3 < u(Q) {
		G = aj
		H = ak
		O = Q
		goto m
	}
	y = aj
	z = ak
	A = Q
	goto c
e:
	e = d
	c = l1
	f = o
	g = base.B2i32(o != S)
	goto a
l:
	U = 1
	D = d + U
	q = j + -2
	V = 0
	W = base.B2i32(q != V)
	r = l1 + U
	if r&3 == V {
		e = D
		c = r
		f = q
		g = W
		goto a
	}
	if q == 0 {
		e = D
		c = r
		f = q
		g = W
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(X)
	if X == 0 {
		k = D
		l = r
		n = q
		goto b
	}
	Y = 2
	E = d + Y
	s = j + -3
	Z = 0
	aa = base.B2i32(s != Z)
	t = l1 + Y
	if t&3 == Z {
		e = E
		c = t
		f = s
		g = aa
		goto a
	}
	if s == 0 {
		e = E
		c = t
		f = s
		g = aa
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ab)
	if ab == 0 {
		k = E
		l = t
		n = s
		goto b
	}
	N = 3
	F = d + N
	w = j + -4
	ac = 0
	ad = base.B2i32(w != ac)
	x = l1 + N
	if x&N == ac {
		e = F
		c = x
		f = w
		g = ad
		goto a
	}
	if w == 0 {
		e = F
		c = x
		f = w
		g = ad
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ae)
	if ae == 0 {
		k = F
		l = x
		n = w
		goto b
	}
	af = 4
	ag = j + -5
	e = d + af
	c = l1 + af
	f = ag
	g = base.B2i32(ag != 0)
	goto a
}
func Fn9587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if b != 0 {
		d = b
	} else {
		c = 17643464
		*I(p.Add(a, k[3])) = c
		d = c
	}
	e = Fn9586(m, l0, l1, l2, l3, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn9621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, v(u(b))+44))
				g = *I(p.Add(a, v(u(b))+52))
				Fn9018(m, f, g&2147483647)
				a = m.M
			}
			h = i(*S(p.Add(a, v(u(b))+43)))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+32))
				k = *I(p.Add(a, v(u(b))+40))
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
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn9622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 71, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, v(u(b))+60))
				g = *I(p.Add(a, v(u(b))+68))
				Fn9018(m, f, g&2147483647)
				a = m.M
			}
			h = i(*S(p.Add(a, v(u(b))+59)))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+48))
				k = *I(p.Add(a, v(u(b))+56))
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
			q = i(*S(p.Add(a, v(u(b))+27)))
			if -1 < q {
			} else {
				r = *I(p.Add(a, v(u(b))+16))
				s = *I(p.Add(a, v(u(b))+24))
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
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn9711(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 17697952, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 17697956, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 17697960, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn9727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, j i
	_, _ = f, j
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	b = 17706348
	d = i(*B(p.Add(a, base.MemoryEA(m, 17706348, 0, 1))))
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
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17704336, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	j = Fn9550(m, 17706348)
	a = m.M
	return g
}
func Fn9745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, o, q, r, s, g, t, w, h, x, y, z, A, e, C i
	var D, j, E, F, k, G, H, l, J, c, f, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 5
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4292, 4)))
	if b != 0 {
		goto g
	}
	n = 9359917
h:
	*I(p.Add(a, v(u(l1))+4)) = n
	return 0
g:
	d = 0
	if b == d {
		c = d
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if o != 0 {
		c = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if q == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if r == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 936, 4)))
	if s == 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 1))))
	if w&8 != 0 {
		goto d
	}
	h = *I(p.Add(a, u(g)))
	if h < 772 {
		goto d
	}
	if h != 65536 {
		goto a
	}
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1880, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 728, 4)))
	f = y
e:
	n = f
	goto h
b:
	f = c
	goto e
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2068, 4)))
	c = J
	goto b
c:
	z = Fn858(m, b)
	a = m.M
	if z == 0 {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2068, 4)))
	if A != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+1880))
	if e == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if C == 772 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 728, 4)))
	f = D
	goto e
i:
	j = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 1))))
	if F&8 != 0 {
		goto f
	}
	k = *I(p.Add(a, u(j)))
	if k < 772 {
		goto f
	}
	if k != 65536 {
		goto a
	}
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 936, 4)))
	if G == 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 728, 4)))
	if l != 0 {
		c = l
		goto b
	}
	goto a
	goto a
}
func Fn9858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, d i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 2))) = h(b)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if c == b {
		d = b
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+116))
	f = Fn12008(m, l1, c, e, 15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = f
a:
	return d
b:
	return 0
}
func Fn9895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if c != 1 {
		b = 0
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if d == 0 {
		b = 1
		goto a
	}
	e = Fn12001(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = e
a:
	return b
b:
	return 0
}
func Fn10018(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e i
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
	return l0
}
func Fn10440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, d, e, f i
	c = Fn9841(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if c != 0 {
	} else {
		h = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(h)
		j = *I(p.Add(a, v(u(l0))+44))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
		e = -1
		if e < d {
			f = d << 1
		} else {
			f = e
		}
		*I(p.Add(a, v(u(l0))+80)) = f
	}
	return c
}
func Fn10491(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+24)) = c
		*B(p.Add(a, v(u(l0))+28)) = b(c)
		e = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, e)
		a = m.M
		*J(p.Add(a, v(u(l0))+12)) = 0
	}
	return l0
}
func Fn10492(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if d != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+24)) = c
		*B(p.Add(a, v(u(l0))+28)) = b(c)
		e = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, e)
		a = m.M
	}
	Fn9018(m, l0, 116)
	a = m.M
	return
}
func Fn10528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(c)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if d == c {
		e = c
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+116))
	g = Fn12008(m, l1, d, f, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = g
a:
	return e
b:
	return 0
}
func Fn10638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, c, f, a i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 108, 4)))
	c = m.T0[e].(func(*base.Module, i) i)(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if u(l3) < u(c) {
		a = l3
	} else {
		a = c
	}
	if a == 0 {
	} else {
		base.MemoryCopy(m, l1, l2, a)
	}
	return l1 + a
}
func Fn10655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, c, g i
	d = l5
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	c = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if c == 0 {
	} else {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))) = b(d)
		*I(p.Add(a, v(u(c))+12)) = l4
		*I(p.Add(a, v(u(c))+4)) = l3
	}
	return c
}
func Fn10728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	f = d ^ (e^-1)<<7
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(f)
	g = *I(p.Add(a, v(u(l0))+4))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(h)
	j = *I(p.Add(a, v(u(l0))+4))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(k)
	return 3
}
func Fn10750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, c, f, a i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 108, 4)))
	c = m.T0[e].(func(*base.Module, i) i)(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if u(l3) < u(c) {
		a = l3
	} else {
		a = c
	}
	if a == 0 {
	} else {
		base.MemoryCopy(m, l1, l2, a)
	}
	return l1 + a
}
func Fn10819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	e = *I(p.Add(a, v(u(l0))+4))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(f)
	g = *I(p.Add(a, v(u(l0))+4))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(h)
	j = *I(p.Add(a, v(u(l0))+4))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(k)
	return 4
}
func Fn11066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != f {
		b = 0
		goto b
	}
	h = Fn16374(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	b = base.B2i32(h == k)
b:
	return b
a:
	return 0
}
func Fn11112(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, e, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 228, 4)))
	b = a + -14
	if 5 < u(b) {
		c = a
	} else {
		if i(base.Ui32(i(57))>>(uint(b&255)%32))&1 == 0 {
			c = a
		} else {
			e = *I(p.Add(d, base.MemoryEA(m, v(u(b<<2)), 9781176, 4)))
			c = e
		}
	}
	return c
}
func Fn11242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, c, f, a i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 108, 4)))
	c = m.T0[e].(func(*base.Module, i) i)(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if u(l3) < u(c) {
		a = l3
	} else {
		a = c
	}
	if a == 0 {
	} else {
		base.MemoryCopy(m, l1, l2, a)
	}
	return l1 + a
}
func Fn11475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = 0
	d = Fn11163(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if d == 0 {
		b = c
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
		if f != g {
			b = c
		} else {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 1))))
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 1))))
			b = base.B2i32(h == j)
		}
	}
	return b
}
func Fn11510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	if l1 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		b = 0
		c = Fn64572(m, d, 512, b, b)
		a = m.M
		if c == b {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
			e = Fn9478(m, l1)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
		}
	}
	return l0
}
func Fn11511(m *base.Module) {
	a := m.M
	var c, f, n, o, g, b, d, h, e, q, r, j, s, l i
	c = -40
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	o = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14844552, 4)))
	if g == o {
		goto a
	}
	d = g
	e = 14844552
	b = d
	h = e
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if q != f {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if r == f+n+-1 {
		goto e
	}
d:
	j = *I(p.Add(a, u(b)))
	if j != 0 {
		d = j
		e = b
		b = d
		h = e
		goto c
	}
a:
	l = c + 4
	if l != 0 {
		c = l
		goto b
	}
	return
e:
	s = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = s
	Fn9058(m, b)
	a = m.M
	goto a
}
func Fn11525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var b, c, a, d, e, f, g, h i
	_, _, _ = b, e, g
	b = Fn28764(m, l2, 1493726, 5)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = l0 + 208
	d = Fn9478(m, a)
	e = Fn28764(m, l2, a, d)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9813(m, l2, 39)
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn11528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var b, c, a, d, e, f, g, h i
	_, _, _ = b, e, g
	b = Fn28764(m, l2, 1493349, 10)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = l0 + 208
	d = Fn9478(m, a)
	e = Fn28764(m, l2, a, d)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9813(m, l2, 39)
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn11531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var b, c, a, d, e, f, g, h i
	_, _, _ = b, e, g
	b = Fn28764(m, l2, 1493732, 5)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = l0 + 208
	d = Fn9478(m, a)
	e = Fn28764(m, l2, a, d)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9813(m, l2, 39)
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn11639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = 0
	d = Fn12019(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if d == 0 {
		b = c
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
		if f != g {
			b = c
		} else {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 1))))
			b = base.B2i32(h == j)
		}
	}
	return b
}
func Fn11822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4)))
	b = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, l1, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if b != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
		*I(p.Add(a, v(u(l1))+8)) = 0
		*J(p.Add(a, u(l1))) = 0
	}
	return b
}
func Fn12043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+116))
	f = Fn12008(m, l1, c, e, 15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		d = 1
		goto c
	}
a:
	h = 1
	*B(p.Add(a, v(u(l0))+107)) = b(h)
	d = 0
c:
	return d
b:
	return 0
}
func Fn12060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	d = *I(p.Add(a, v(u(l0))+116))
	e = Fn12049(m, c, d, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = 1
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = Fn9863(m, h, l1, 8, 0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn12064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	d = *I(p.Add(a, v(u(l0))+116))
	e = Fn12049(m, c, d, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = 1
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = Fn9863(m, h, l1, 8, 0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn12106(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, c, f, g, h, j, k, l i
	var n d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	n = m.T0[g].(func(*base.Module, i) d)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return d(0)
	}
	j = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return base.F64_neg(n)
}
func Fn12111(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, c, f, g, h, j, k, l i
	var n d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	n = m.T0[g].(func(*base.Module, i) d)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return d(0)
	}
	j = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return base.F64_abs(n)
}
func Fn12151(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, c, f, g, h, j, k, l i
	var n d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	n = m.T0[g].(func(*base.Module, i) d)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return d(0)
	}
	j = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return base.F64_ceil(n)
}
func Fn12154(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, c, f, g, h, j, k, l i
	var n d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	n = m.T0[g].(func(*base.Module, i) d)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return d(0)
	}
	j = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return base.F64_floor(n)
}
func Fn12178(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f, g, h i
	var j, k d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if b == 0 {
		goto a
	}
	c = i(*B(p.Add(a, v(u(l0))+98)))
	if c&255 != 15 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 740, 4)))
	j = m.T0[f].(func(*base.Module, i) d)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return j
a:
	k = Fn12054(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return k
	}
b:
	return d(0)
}
func Fn12179(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, f, g i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if b == 0 {
		goto a
	}
	c = i(*B(p.Add(a, v(u(l0))+98)))
	if c&255 != 15 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 736, 4)))
	h = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return h
a:
	k = Fn12055(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return k
	}
b:
	return 0
}
func Fn12210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	c = (l1 + 7) & -8
	if u(d-b) < u(c) {
		e = Fn52150(m, l0, c)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		return e
	}
	*I(p.Add(a, v(u(l0))+4)) = b + c
	return b
}
func Fn12226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c d
	var e, f, g, h, j, b i
	_ = h
	c = Fn12225(m, l0)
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
	g = i(*B(p.Add(a, v(u(l0))+104)))
	h = Fn28754(m, l1, c, g, 15060140)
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
func Fn12228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c j
	var d, e, f, g, h, b i
	_ = g
	c = Fn12227(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 0 {
		b = 0
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	g = Fn28753(m, l1, c, f, 15060140)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = l1
b:
	return b
a:
	return 0
}
func Fn12597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, e i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+80)) = 10
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if d == c {
		e = c
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+116))
	g = Fn12008(m, l1, d, f, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = g
a:
	return e
b:
	return 0
}
func Fn12950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.M
	var a, c, f, d i
	if l2 == 1213 {
		goto b
	}
	if l2 != 1205 {
		d = 0
		goto a
	}
	a = 1
	*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(a)
	return a
a:
	return d
b:
	c = 0
	Fn52178(m, 3058, c, c)
	e = m.M
	f = m.ExcPending
	if f == 0 {
		d = 1
		goto a
	}
	return 0
}
func Fn13024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16390(m, d, 20000, a+15)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn13088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	c = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 236, 4)))
	d = m.T0[j].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
		return d
	}
a:
	return 0
}
func Fn13091(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6340, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+b<<2)), 0, 4)))
	return g
}
func Fn13092(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6340, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+b<<2)), 0, 4)))
	return g
}
func Fn13096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, j, c, d, e, f, k, l, n, o, q, r, s, t, w i
	var x i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+j<<2)), 0, 4)))
	if l3 != 0 {
		w = Fn23120(m, l1, 0, c, l3)
		a = m.M
		x = m.ExcPending
		if x != 0 {
			return 0
		}
		return w
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e == d {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if o != 1 {
		} else {
			q = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(q)
			r = m.G1
			s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 6244, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = t
		}
	} else {
		f = e + d
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		n = k | l
		*B(p.Add(a, u(f))) = b(n)
	}
	return 0
}
func Fn13097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, j, c, d, e, f, k, l, n, o, q, r, s, t, w i
	var x i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+j<<2)), 0, 4)))
	if l3 != 0 {
		w = Fn23120(m, l1, 0, c, l3)
		a = m.M
		x = m.ExcPending
		if x != 0 {
			return 0
		}
		return w
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e == d {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if o != 1 {
		} else {
			q = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(q)
			r = m.G1
			s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 6244, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = t
		}
	} else {
		f = e + d
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		n = k | l
		*B(p.Add(a, u(f))) = b(n)
	}
	return 0
}
func Fn13132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c i
	Fn13124(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if b != 0 {
		e = Fn9478(m, b)
		a = m.M
		c = e
	} else {
		c = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = c
	*I(p.Add(a, v(u(l0))+56)) = b
	return
}
func Fn13225(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, c, f, g, h, j, k, l i
	var n d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	n = m.T0[g].(func(*base.Module, i) d)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return d(0)
	}
	j = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return n
}
func Fn13227(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, c, e, f, g, h, k, l i
	var n j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	n = m.T0[f].(func(*base.Module, i) j)(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return n
}
func Fn13229(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, c, e, f, g, h, k, l i
	var n j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 4)))
	n = m.T0[f].(func(*base.Module, i) j)(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return n
}
func Fn13231(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, c, e, f, g, h, k, l i
	var n j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	n = m.T0[f].(func(*base.Module, i) j)(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return n
}
func Fn13233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return g
}
func Fn13235(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return g
}
func Fn13237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return g
}
func Fn13296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, l, n, o, c, d, e, z, f, q, r, s, A, C i
	var g, h, D, k, t, E j
	_ = A
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	g = m.T0[x].(func(*base.Module, i) j)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(l)
	if base.B2i32(g == 0) == l {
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	k = g
	f = e<<2 + z + -4
	q = e
g:
	t = base.I64_div_u_s(k, j(1000000000))
	E = t*3294967296 + k
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(E)
	r = q + -1
	if r != 0 {
		k = t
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
	A = Fn28811(m, l1, 30, s)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return l1
	}
a:
	return 0
b:
	n = 0
	h = g
j:
	o = n + 1
	D = base.I64_div_u_s(h, j(1000000000))
	if 999999999 < v(h) {
		n = o
		h = D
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
func Fn13337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return g
}
func Fn13338(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return g
}
func Fn13521(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, c, d, e, g, a i
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 124, 1))))
	if f != 0 {
		a = 1
	} else {
		c = 0
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 156, 4)))
		if d == c {
			a = c
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 24, 4)))
			if e == 0 {
				a = c
			} else {
				g = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 1702, 1))))
				a = g
			}
		}
	}
	return a & 1
}
func Fn13595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	return g
}
func Fn13810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, k i
	var l j
	_ = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	l = m.T0[c].(func(*base.Module, i) j)(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = m.T0[g].(func(*base.Module, i, j, i) i)(m, l2, l, i(u(e&32)>>5))
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn13822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	b = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	return
}
func Fn14272(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, e i
	var g j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if f != 1 {
		e = -1
	} else {
		c = 0
		*B(p.Add(a, v(u(l0))+8)) = b(c)
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if d == c {
			e = c
		} else {
			g = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			*J(p.Add(a, u(d))) = g + 1
			e = c
		}
	}
	return e
}
func Fn14278(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		k = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(k)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return 0
	}
a:
	return 0
}
func Fn14300(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14334(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn14342(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn14346(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn14358(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn14371(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn14375(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14416(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14428(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+76)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14440(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14452(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 68
	Fn13937(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = a + 16
	return l0
}
func Fn14464(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14476(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14488(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14500(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14512(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn14694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, f, g, h i
	_ = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if d == 0 {
		goto a
	}
	f = m.T0[d].(func(*base.Module, i, i) i)(m, c, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(h)
a:
	return 0
b:
	return 0
}
func Fn14753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, h, f, g, j, k, l, c i
	d = l1
	e = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 260, 1))) = b(d)
	if d == e {
		c = e
		goto a
	}
	f = 0
	g = Fn14682(m, l0, f, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto a
	}
	k = Fn28313(m, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	return c
b:
	return 0
}
func Fn14840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, g, b, f i
	if l1 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if c == 0 {
		} else {
			d = 0
			*I(p.Add(a, u(l1))) = d
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = d
			e = 18399584
			*I(p.Add(a, v(u(l1))+8)) = e
			*I(p.Add(a, v(u(l1))+4)) = e
			g = *I(p.Add(a, v(u(l1))+16))
			*I(p.Add(a, v(u(l1))+12)) = g
			b = c
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				Fn9058(m, b)
				a = m.M
				if f != 0 {
					b = f
					continue
				}
				break
				break
			}
		}
		Fn9018(m, l1, 40)
		a = m.M
	}
	return
}
func Fn14977(m *base.Module, l0 int32) {
	var c u
	a := m.M
	var g, o, q, b, d, r, e, f, s, h, t, j, k, l, n, w i
	_, _ = t, w
	g = l0 + 436
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if o == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
		if q == 0 {
		} else {
			b = l0 + 448
			for {
				c++
				if c&16383 == 0 {
					base.SpinRelax()
				}
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(d|-2147483648)))
				if d != r {
					continue
				}
				break
				break
			}
			e = l0 + 444
			for {
				c++
				if c&16383 == 0 {
					base.SpinRelax()
				}
				f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
				if f != s {
					continue
				}
				break
				break
			}
			h = 2147483647
			t = Fn9368(m, e, h)
			a = m.M
			j = *I(p.Add(a, u(b)))
			if j&h == 0 {
			} else {
				k = j
				for {
					l = 0
					Fn9503(m, b, l, k, l)
					a = m.M
					n = *I(p.Add(a, u(b)))
					if n&2147483647 != 0 {
						k = n
						continue
					}
					break
					break
				}
			}
		}
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0+412)), 0, 4)))
	return
}
func Fn14989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var o, c, d, g, j, q, f, e, k, l, n, r, s, t, w i
	o = l1
	c = l0 + 20
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(o)
	d = 0
a:
	g = c + d
	if d == 192 {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+7)), 0, 1))) = b(j)
	if j != 0 {
		d = d + 1
		goto a
	}
c:
	*H(p.Add(a, v(u(c))+2)) = h(d)
	f = 0
	e = d + 8
d:
	k = c + e
	if f == 192 {
		goto e
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(l)
	n = 1
	if l != 0 {
		f = f + n
		e = e + n
		goto d
	}
f:
	s = e + -5
	*H(p.Add(a, u(c))) = h(s)
	t = i(*H(p.Add(a, v(u(c))+2)))
	w = e - t + -8
	*H(p.Add(a, v(u(c))+4)) = h(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))) = l7
	*I(p.Add(a, v(u(l0))+416)) = l6
	*I(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, v(u(l0))+4)) = l5
	*I(p.Add(a, u(l0))) = l4
	return
b:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+7)), 0, 1))) = b(q)
	goto c
e:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(r)
	goto f
}
func Fn14991(m *base.Module, l0 int32, l1 int32) int32 {
	var g u
	a := m.M
	var h, e, j, k, f, b, l, n, o, c, d, q, r, s i
	_, _, _, _ = k, n, r, s
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h&15 != 0 {
		goto b
	}
	e = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if j == e {
		goto c
	}
b:
	k = Fn9547(m, l0, 0)
	a = m.M
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = l1
	b = l0 + 28
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l != 0 {
		goto d
	}
	n = Fn9521(m, b, 1)
	a = m.M
a:
	s = Fn9550(m, l0)
	a = m.M
	return base.B2i32(f != 0)
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if o == 0 {
		goto e
	}
	c = l0 + 36
f:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(d), base.Ui32(d+1)))
	if d != q {
		goto f
	}
	r = Fn9368(m, c, 1)
	a = m.M
e:
	goto a
}
func Fn15202(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c-b)
		a = m.M
	}
	Fn9018(m, l0, 12)
	a = m.M
	return
}
func Fn15221(m *base.Module, l0 int32) int32 {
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
func Fn15276(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, e, f, j i
	_, _ = g, h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			g = Fn15513(m, b+44)
			a = m.M
			h = Fn15513(m, b+8)
			a = m.M
			Fn9018(m, b, 80)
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
		j = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, j<<2)
		a = m.M
	}
	return l0
}
func Fn15283(m *base.Module, l0 int32) int32 {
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
func Fn15285(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15499(m, b+8)
			a = m.M
			Fn9018(m, b, 60)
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
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn15493(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	var f j
	b = Fn9012(m, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9967540
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = f
	c = 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = e
	return b
}
func Fn15501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g, h i
	_ = h
	if l1 == 0 {
	} else {
		b = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = b + 8
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, v(u(c))+36))
				g = *I(p.Add(a, v(u(c))+44))
				Fn9018(m, f, g&2147483647)
				a = m.M
			}
			h = Fn15513(m, c)
			a = m.M
			Fn9018(m, b, 60)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn15674(m *base.Module, l0 int32) int32 {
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
func Fn15713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, c, k, f, g, b, l, h, n, o, q, d i
	e = Fn15676(m, l1, l0+104)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	k = *I(p.Add(a, v(u(l0))+80))
	if c&k != c {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		if f == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
			if g == 0 {
			} else {
				b = g
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
					h = l & (c ^ -1)
					*I(p.Add(a, v(u(b))+20)) = h
					if h != 0 {
						q = *I(p.Add(a, u(b)))
						d = q
					} else {
						n = *I(p.Add(a, v(u(e))+4))
						o = Fn15686(m, n, b)
						a = m.M
						d = o
					}
					if d != 0 {
						b = d
						continue
					}
					break
					break
				}
			}
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = 3
	return
}
func Fn15744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = 0
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			*I(p.Add(a, v(u(b))+12)) = e
			if f == e {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			g = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < g {
			} else {
				h = *I(p.Add(a, u(b)))
				j = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, h, j&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn15778(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15894(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn15779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g i
	if l1 == 0 {
	} else {
		b = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = b + 8
			Fn15895(m, b+20, 0)
			a = m.M
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, u(c)))
				g = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, f, g&2147483647)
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
	return
}
func Fn15803(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn15838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g i
	if l1 == 0 {
	} else {
		b = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = b + 8
			Fn15932(m, b+20)
			a = m.M
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, u(c)))
				g = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, f, g&2147483647)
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
	return
}
func Fn15842(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = c
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 4)))
	Fn52056(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		m.ExcPending = 0
		m.G0 = b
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
		return l0
	}
}
func Fn15853(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn15912(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn15879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b i
	var f, g j
	if l0 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+16))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	g = *J(p.Add(a, base.MemoryEA(m, 0, 17821896, 8)))
	if v(f+2) <= v(g) {
		b = 1
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn15890(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9969512
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+44))
		d = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 56)
	a = m.M
	return
}
func Fn15893(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15894(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn15912(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn15382(m, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn15913(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn15914(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn15914(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn15392(m, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn15921(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f, g, h i
	if l0 == 0 {
	} else {
		b = l0
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = b + 8
			e = b + 20
			Fn15673(m, e)
			a = m.M
			Fn15673(m, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, u(c)))
				h = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, g, h&2147483647)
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
	return
}
func Fn15951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, d, e, c, f, t, w, x, g, h, y, z, A, j i
	var n, k, C, D, E, l, F, G, H, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = Fn25075(m, q, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	if r != 0 {
		o = 1
	} else {
		d = *I(p.Add(a, u(l0)))
		e = 1
		c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1736, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
		if c == f {
			g = e
		} else {
			if f == 0 {
				g = 1
			} else {
				if f == 15060140 {
					g = 1
				} else {
					t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
					x = Fn9471(m, t, w)
					a = m.M
					g = base.B2i32(c == 15060140) | base.B2i32(x == 0)
				}
			}
		}
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6332, 1))) = b(g)
		h = *I(p.Add(a, v(u(d))+1752))
		if c == h {
			j = e
		} else {
			if h == 0 {
				j = e
			} else {
				if h == 15060140 {
					j = e
				} else {
					y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
					A = Fn9471(m, y, z)
					a = m.M
					j = base.B2i32(c == 15060140) | base.B2i32(A == 0)
				}
			}
		}
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6333, 1))) = b(j)
		n = 1
		k = *I(p.Add(a, v(u(d))+1732))
		if c == k {
			l = n
		} else {
			if k == 0 {
				l = n
			} else {
				if k == 15060140 {
					l = n
				} else {
					C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
					E = Fn9471(m, C, D)
					a = m.M
					l = base.B2i32(c == 15060140) | base.B2i32(E == 0)
				}
			}
		}
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6334, 1))) = b(l)
		F = *I(p.Add(a, u(l0)))
		G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8964, 4)))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
		o = base.B2i32(H == 3)
	}
	return o
}
func Fn15953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	if l1 == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		b = 0
		c = Fn64572(m, d, 1024, b, b)
		a = m.M
		if c == b {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
			e = Fn9478(m, l1)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
		}
	}
	return l0
}
func Fn16022(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn16182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn15689(m, b+8, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn9058(m, b)
	a = m.M
a:
	return
b:
	return
}
func Fn16306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, e, j, f, c i
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if g&1 == 0 {
		c = d
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+36))
	e = Fn2615(m, h, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(base.B2i32(e != f))
	c = base.B2i32(e == f)
a:
	return c
b:
	return 0
}
func Fn16494(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn16501(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn16511(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn16518(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn16523(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn16530(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn16535(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn16541(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn16550(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn16551(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn16552(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn16648(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn16658(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn16854(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, e, f, c, g, h i
	var j d
	b = Fn16855(m, l0, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		return d(0)
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	j = Fn13009(m, f, c, c+g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return j
	}
a:
	return d(0)
}
func Fn16981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, h, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+f<<2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	d = m.T0[h].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	return d
}
func Fn17013(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, b, h, j, k i
	_ = f
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 170, 1))))
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 772, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+160))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	m.T0[j].(func(*base.Module, i))(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn17228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == 0 {
		goto a
	}
	if d != c {
		goto b
	}
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn28159(m, c, b, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return 0
c:
	return 0
}
func Fn17523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h i
	b = Fn12006(m, l0, l1, 0, 2, 1, 245)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	m.T0[g].(func(*base.Module, i))(m, c)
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
func Fn17564(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9058(m, d)
		a = m.M
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
	} else {
		Fn9018(m, b, 1)
		a = m.M
	}
	return l0
}
func Fn17565(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	_, _ = c, e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	c = Fn17566(m, b+28)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8423(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	Fn9058(m, g)
	a = m.M
b:
	return l0
a:
	return 0
}
func Fn17566(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn17586(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	Fn17587(m, b+32)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = c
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
		return l0
	}
}
func Fn17737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b&1008 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = b | 512
b:
	c = Fn17738(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == l2 {
		goto c
	}
	Fn17739(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
a:
	return
}
func Fn17884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = -994
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = d
	e = *I(p.Add(a, v(u(l1))+16))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = e + f*12
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 1))) = b(g)
	h = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4))) = h
	return
}
func Fn17905(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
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
	return l0
b:
	return 0
}
func Fn17985(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	return
}
func Fn17992(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	return
}
func Fn17993(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+128)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 150, 2))) = h(e)
	return
}
func Fn18002(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	return
}
func Fn18039(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	return
}
func Fn18044(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	return
}
func Fn18045(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+120)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 142, 2))) = h(e)
	return
}
func Fn18051(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	return
}
func Fn18138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, c i
	d = Fn12002(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	if f != 0 {
		c = 1
	} else {
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1434, 1))))
		c = base.B2i32(g&96 != 0)
	}
	*B(p.Add(a, v(u(l0))+105)) = b(c)
	return d
}
func Fn18484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, d, e i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	d = g << 24
	*I(p.Add(a, v(u(l0))+80)) = d
	if d != 0 {
		e = -5
	} else {
		e = 15
	}
	*B(p.Add(a, v(u(l0))+98)) = b(e)
	return 0
}
func Fn18489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, d, e i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	d = g << 24
	*I(p.Add(a, v(u(l0))+80)) = d
	if d != 0 {
		e = -5
	} else {
		e = 15
	}
	*B(p.Add(a, v(u(l0))+98)) = b(e)
	return 0
}
func Fn18626(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = e
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = Fn13846(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return l0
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
	return 0
}
func Fn18631(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = e
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = Fn13846(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return l0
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
	return 0
}
func Fn18654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, c, f, d, j, g, k, b, l i
	if l1 == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		if e == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			Fn9018(m, e, h<<3)
			a = m.M
		}
		*I(p.Add(a, v(u(l1))+12)) = 0
		c = *I(p.Add(a, u(l1)))
		f = *I(p.Add(a, v(u(l1))+4))
		if c == f {
			b = c
		} else {
			d = c
			for {
				j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				Fn9018(m, j, 4096)
				a = m.M
				g = d + 4
				if g != f {
					d = g
					continue
				}
				break
				break
			}
			k = *I(p.Add(a, u(l1)))
			b = k
		}
		if b == 0 {
		} else {
			*I(p.Add(a, v(u(l1))+4)) = b
			l = *I(p.Add(a, v(u(l1))+8))
			Fn9018(m, b, l-b)
			a = m.M
		}
		Fn9018(m, l1, 36)
		a = m.M
	}
	return
}
func Fn18755(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var P, e, g, h, k, l, F, Q, n, o, c, f, q, r, s, t i
	var G, R, w, x, b i
	var y, z, S, T, A, B, U, V, W j
	var H, X, Y, Z, C, K, L, aa, ab, ac, N, E, O d
	_, _ = Q, R
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	switch P {
	case 0:
		goto c
	case 1:
		goto d
	default:
		O = d(0)
	}
e:
	return O
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if q == 0 {
		b = f
		goto f
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	r = f
	s = q
g:
	t = i(u(s) >> 1)
	G = r + t<<5
	B = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	R = base.B2i32(B < A)
	if B < A {
		goto h
	}
	w = r
i:
	if B < A {
		goto j
	}
	x = t
k:
	if x != 0 {
		r = w
		s = x
		goto g
	}
	b = w
f:
	L = d(0)
	if b == f+q<<5 {
		E = L
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if U < V {
		E = L
		goto b
	}
	if b != f {
		goto l
	}
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	N = aa
m:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	E = base.F64_div(N, base.F64_convert_i64_u(W))
b:
	O = E
	goto e
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if g == 0 {
		c = e
		goto n
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	h = e
	k = g
o:
	l = i(u(k) >> 1)
	F = h + l<<4
	z = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	Q = base.B2i32(z < y)
	if z < y {
		goto p
	}
	n = h
q:
	if z < y {
		goto r
	}
	o = l
s:
	if o != 0 {
		h = n
		k = o
		goto o
	}
	c = n
n:
	H = d(0)
	if c == e+g<<4 {
		C = H
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if S < T {
		C = H
		goto a
	}
	if c != e {
		goto t
	}
	X = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	K = X
u:
	return K
p:
	n = F + 16
	goto q
r:
	o = k + (l ^ -1)
	goto s
a:
	K = C
	goto u
t:
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	C = base.F64_sub(Y, Z)
	goto a
h:
	w = G + 32
	goto i
j:
	x = s + (t ^ -1)
	goto k
l:
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
	N = base.F64_sub(ab, ac)
	goto m
}
func Fn18800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, k i
	var l j
	_, _ = d, g
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Fn9646(m, l1, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
a:
	return
c:
	f = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	if f == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = b
	g = Fn9042(m, i(l))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn19059(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h i
	_ = f
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if d != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	e = Fn9478(m, c)
	a = m.M
	f = Fn9639(m, l0+4, c, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	*B(p.Add(a, v(u(l0))+144)) = b(h)
	return l0 + 4
b:
	return 0
}
func Fn19149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 309592
	Fn52178(m, 1815, 0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	m.G0 = a + 16
	return 0
}
func Fn19305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn19321(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn19323(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn19344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn19346(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn19357(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn19363(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn19377(m *base.Module, l0 int32) int32 {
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
func Fn20251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, d i
	e = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = j(-9223372036854775807 - 1)
	f = *I(p.Add(a, v(u(l0))+44))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	c = g << 24
	*I(p.Add(a, v(u(l0))+80)) = c
	if c != 0 {
		d = -5
	} else {
		d = 15
	}
	*B(p.Add(a, v(u(l0))+98)) = b(d)
	return 0
}
func Fn20381(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var r, J, h, s, t, w, x, K, j, e, l, n, f, g, d, y i
	var L, z, A, C, N, D, o, E, q, F, G, a, H i
	r = 0
	J = m.G0
	h = J - 16
	m.G0 = h
	s = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = h + 12
	if u(t+-16) < 4294967287 {
		a = r
		goto a
	}
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(s)), 0, 1))))
	if x == 0 {
		a = r
		goto a
	}
	K = *I(p.Add(c, base.MemoryEA(m, 36, 15078284, 4)))
	j = 0
	e = x
	l = K
	n = j
	f = 1
	g = j
	d = j
b:
	y = e & 255
	L = i(*B(p.Add(c, base.MemoryEA(m, v(u(l+y)), 1, 1))))
	if L&4 == 0 {
		goto c
	}
	z = 0
	if 2 < g {
		a = z
		goto a
	}
	A = n*10 + base.I32_extend8_s(e) + -48
	if 255 < A {
		a = z
		goto a
	}
	D = l
	o = A
	E = g + 1
	q = d
d:
	if t <= f {
		goto e
	}
	F = i(*B(p.Add(c, base.MemoryEA(m, v(u(s+f)), 0, 1))))
	if F != 0 {
		e = F
		l = D
		n = o
		f = f + 1
		g = E
		d = q
		goto b
	}
e:
	G = 0
	if e&255 == 46 {
		a = G
		goto a
	}
	if q != 3 {
		a = G
		goto a
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(w)), 3, 1))) = b(o)
	a = 1
a:
	H = a
f:
	m.G0 = h + 16
	return H
g:
	H = 0
	goto f
c:
	C = 0
	if y != 46 {
		a = C
		goto a
	}
	if g == 0 {
		a = C
		goto a
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(w+d)), 0, 1))) = b(n)
	if 2 < d {
		goto g
	}
	N = *I(p.Add(c, k[6]))
	D = N
	o = 0
	E = 0
	q = d + 1
	goto d
}
func Fn20473(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	_ = b
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn20470(m, l0, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return l0
}
func Fn20477(m *base.Module) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn52206(m, 32, 1040)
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
	return b
a:
	return 0
}
func Fn20526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, d, h, b, j, k, l, e, c, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Fn9382(m, l0, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if l3 == 0 {
	} else {
		if d != 0 {
			f = 0
		} else {
			b = *I(p.Add(a, u(l2)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
			if -1 < j {
				l = Fn9369(m, b)
				a = m.M
				e = *I(p.Add(a, u(b)))
				if l == 0 {
					c = e
				} else {
					Fn9370(m, b)
					a = m.M
					c = e
				}
			} else {
				k = *I(p.Add(a, u(b)))
				c = k
			}
			f = i(u(c)>>5) & 1
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	}
	return d
}
func Fn20529(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l0
	Fn52179(m, 1105, 202486, 0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn20794(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, d, e, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	Fn21299(m, b, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, e, g-e)
	a = m.M
a:
	return
b:
	return
}
func Fn20864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, e, f, g, h, d i
	a = 0
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 4, 4))) = 8
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 76, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn26118(m, e, l1, f, a, 1, 11, 10, a, a, a, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g != 0 {
		d = l0 + 24
	} else {
		d = a
	}
	return d
}
func Fn21034(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g == 0 {
		b = c
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		if j != 0 {
			b = c
		} else {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			b = base.B2i32(k == 0)
		}
	}
	return b
}
func Fn21459(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1800, 4)))
	if b == 0 {
		return 0
	}
	c = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn26247(m, b, g+32)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn21666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = Fn21658(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		b = 1
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10235184, 4)))
	g = Fn21561(m, l1, l0+140, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = g
b:
	return b
a:
	return 0
}
func Fn21732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	c = b + g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn21736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-76)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	c = b + g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn21737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-80)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	c = b + g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn21740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = Fn21728(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		b = 1
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10235184, 4)))
	g = Fn21561(m, l1, l0+16, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = g
b:
	return b
a:
	return 0
}
func Fn22043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j i
	Fn22037(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	b = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	m.T0[h].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn22084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	Fn24160(m, d, e, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn22128(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn22140(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn22175(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn22233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = 0
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			*I(p.Add(a, v(u(b))+12)) = e
			if f == e {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			g = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < g {
			} else {
				h = *I(p.Add(a, u(b)))
				j = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, h, j&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn22239(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9757(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn22240(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9758(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn22281(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q, r, s i
	if l0 == 0 {
	} else {
		c = l0
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, v(u(b))+44))
				g = *I(p.Add(a, v(u(b))+52))
				Fn9018(m, f, g&2147483647)
				a = m.M
			}
			h = i(*S(p.Add(a, v(u(b))+43)))
			if -1 < h {
			} else {
				j = *I(p.Add(a, v(u(b))+32))
				k = *I(p.Add(a, v(u(b))+40))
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
			Fn9018(m, c, 72)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn22294(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn22275(m, a+8, d+112, l1, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn22297(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn22275(m, a+8, d+140, l1, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn22316(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9757(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn22317(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9758(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn22342(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g, j i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	c = b + 12
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
	} else {
		Fn14958(m, d, e)
		a = m.M
		f = *I(p.Add(a, u(c)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
		Fn9018(m, g, j-g)
		a = m.M
	}
	Fn9018(m, l0, 12)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn22689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, b i
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		b = c
		goto a
	}
	d = l0 + 4
	f = Fn22687(m, l1, d, l2+-1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	Fn22661(m, h, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = 0
a:
	return b
b:
	return 0
}
func Fn22713(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn22728(m, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn22856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, f, s, c, t, d, w, b, e, g, k, h, l, n, x i
	var y i
	var z, A, B, o, C j
	_ = s
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	s = base.B2i32(f < 0)
	if f < 0 {
		goto c
	}
	c = l0
d:
	t = *I(p.Add(a, v(u(l0))+4))
	if f < 0 {
		goto e
	}
	d = f
f:
	w = m.G0
	b = w - 32
	m.G0 = b
	if c == 0 {
		goto a
	}
	if u(d) < 32 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 7046029288634856825
	*J(p.Add(a, v(u(b))+8)) = -4417276706812531889
	*J(p.Add(a, u(b))) = 6983438078262162902
	e = c
	g = 0
b:
	k = b + g<<3
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(k))) = base.I64_rotl(z*-4417276706812531889+A, j(31)) * -7046029288634856825
	h = e + 8
	l = g + 1
	if l != 4 {
		e = h
		g = l
		goto b
	}
	if u(h) < u(c+d+-31) {
		e = h
		g = 0
		goto b
	}
	B = Fn60661(m, b)
	a = m.M
	n = e + 8
	o = B
g:
	C = Fn60662(m, o+base.I64_extend_i32_u(d), n, d)
	a = m.M
	m.G0 = b + 32
	x = Fn22828(m, q+320, C)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	return x
c:
	c = r
	goto d
e:
	d = t
	goto f
a:
	n = c
	o = 2870177450012600261
	goto g
h:
	return 0
}
func Fn22864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = 0
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			*I(p.Add(a, v(u(b))+12)) = e
			if f == e {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			g = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < g {
			} else {
				h = *I(p.Add(a, u(b)))
				j = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, h, j&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn22869(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn22871(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn22895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, k, l, h, c, j, d, n, o, q, r, e, f, s, t, w i
	var x, y, z, A i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g == 0 {
		goto b
	}
	k = 424961
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if l != 0 {
		goto c
	}
	s = k
	t = 0
d:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t-w == 0 {
		x = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(x)
		return
	}
b:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1040, 1))) = b(A)
	return
c:
	h = g + 1
	c = k
	j = 25
	d = l
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&255 != n {
		e = c
		f = d
		goto a
	}
	if n == 0 {
		e = c
		f = d
		goto a
	}
	if j == 0 {
		e = c
		f = d
		goto a
	}
	o = 1
	q = c + o
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r != 0 {
		h = h + o
		c = q
		j = j + -1
		d = r
		goto e
	}
	e = q
	f = 0
a:
	s = e
	t = f & 255
	goto d
}
func Fn23059(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn23128(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn23180(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn23193(m, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn23192(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn23180(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn23208(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn23536(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10279624
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if b&2 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == 0 {
		goto a
	}
	Fn23541(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	e = Fn23508(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn23540(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, d, e j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	c = *J(p.Add(a, v(u(l0))+16))
	d = c | 8
	if c&549755813376 == 0 {
		e = d
	} else {
		e = d & -4947802324481
	}
	*J(p.Add(a, v(u(l0))+16)) = e
	return
}
func Fn23553(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10278312
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if b&2 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == 0 {
		goto a
	}
	Fn23617(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	e = Fn23508(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn23619(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, d, e j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	c = *J(p.Add(a, v(u(l0))+16))
	d = c | 8
	if c&549755813376 == 0 {
		e = d
	} else {
		e = d & -4947802324481
	}
	*J(p.Add(a, v(u(l0))+16)) = e
	return
}
func Fn23623(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10278192
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if b&2 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == 0 {
		goto a
	}
	Fn23627(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	e = Fn23508(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn23681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f j
	var b, e, g, c i
	var h d
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	b = base.I32_wrap_i64(j(v(f)>>9)) & 1073741823
	if u(b) < 8 {
		c = 1
	} else {
		e = base.B2i32(u(b) < 16)
		if u(b) < 16 {
			c = e
		} else {
			g = *I(p.Add(a, v(u(l0))+8))
			h = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = h
			c = e
		}
	}
	return c
}
func Fn23684(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, d, e j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	c = *J(p.Add(a, v(u(l0))+16))
	d = c | 8
	if c&549755813376 == 0 {
		e = d
	} else {
		e = d & -4947802324481
	}
	*J(p.Add(a, v(u(l0))+16)) = e
	return
}
func Fn23689(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10278072
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if b&2 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == 0 {
		goto a
	}
	Fn23624(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	e = Fn23508(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn23691(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, d, e j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	c = *J(p.Add(a, v(u(l0))+16))
	d = c | 8
	if c&549755813376 == 0 {
		e = d
	} else {
		e = d & -4947802324481
	}
	*J(p.Add(a, v(u(l0))+16)) = e
	return
}
func Fn23694(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, d, e j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	c = *J(p.Add(a, v(u(l0))+16))
	d = c | 8
	if c&549755813376 == 0 {
		e = d
	} else {
		e = d & -4947802324481
	}
	*J(p.Add(a, v(u(l0))+16)) = e
	return
}
func Fn23867(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, j, k, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1029, 1))))
	if f != 0 {
		d = 0
		goto a
	}
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1032, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1036, 4)))
	j = Fn26993(m, b, c, g, h, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = base.B2i32(j != 0)
a:
	return d
b:
	return 0
}
func Fn23902(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn23906(m, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn23957(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn24015(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn23902(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn24029(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn24031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d i
	if l2 == 1168 {
		goto a
	}
	if l2 != 1146 {
		goto b
	}
a:
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(c)
c:
	return base.B2i32(l2 == 1146) | base.B2i32(l2 == 1168)
b:
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))) = b(d)
	goto c
}
func Fn24076(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn24113(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn24078(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn24139(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn24080(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn24081(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn24139(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn24083(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn24229(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn24084(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn24085(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, b, g, h, j, k, l i
	d = m.G0
	Fn24202(m, l0)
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
		c = l0 + 4
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15219(m, c, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn15219(m, c, h)
			a = m.M
			j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < j {
			} else {
				k = *I(p.Add(a, v(u(b))+16))
				l = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, k, l&2147483647)
				a = m.M
			}
			Fn9018(m, b, 28)
			a = m.M
		}
		return l0
	}
}
func Fn24087(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			e = 0
			*I(p.Add(a, v(u(b))+12)) = e
			f = *I(p.Add(a, u(b)))
			if d == e {
			} else {
				Fn9058(m, d)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
			if f != 0 {
				b = f
				continue
			}
			break
			break
		}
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
func Fn24093(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			e = 0
			*I(p.Add(a, v(u(b))+12)) = e
			f = *I(p.Add(a, u(b)))
			if d == e {
			} else {
				Fn9058(m, d)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
			if f != 0 {
				b = f
				continue
			}
			break
			break
		}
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
func Fn24094(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, d, e, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	Fn24227(m, b, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, e, g-e)
	a = m.M
a:
	return
b:
	return
}
func Fn24098(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn24099(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn24229(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn24102(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn24113(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn24110(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn24112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = 0
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			*I(p.Add(a, v(u(b))+12)) = e
			if f == e {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			g = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < g {
			} else {
				h = *I(p.Add(a, u(b)))
				j = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, h, j&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn24113(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn12272(m, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn24139(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn24141(m, a+12, 0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn24162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l3
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn24160(m, l0, d, l2, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24232(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = b
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		Fn9018(m, b, c-b)
		a = m.M
	}
	Fn9018(m, l0, 48)
	a = m.M
	return
}
func Fn24418(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 112, 4)))
	e = Fn16390(m, d, 20000, a+15)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn24426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16390(m, d, 20000, a+15)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn24444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16390(m, d, 20000, a+15)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn24454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16390(m, d, 20000, a+15)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn24557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 20
	d = Fn20923(m, l1, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn24787(m *base.Module, l0 int32) {
	a := m.M
	var c, e, d, b, f, g, h i
	c = l0 + 48
	Fn8039(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = l0 + 36
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn18597(m, d, f)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn18597(m, d, g)
	a = m.M
	Fn9018(m, b, 24)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+36)) = l0 + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = 0
	Fn8040(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn24908(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	return
}
func Fn24915(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	return
}
func Fn24916(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+128)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 150, 2))) = h(e)
	return
}
func Fn24926(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+104)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(e)
	return
}
func Fn24963(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	return
}
func Fn24968(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	return
}
func Fn24969(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+120)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 142, 2))) = h(e)
	return
}
func Fn24975(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e i
	var c j
	b = Fn17561(m, l0+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	e = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 118, 2))) = h(e)
	return
}
func Fn25023(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.M
	var d j
	var e, a, f, g i
	d = l1
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 15, 1))) = b(d)
	f = Fn25021(m, l0, a+15, 1)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return f
}
func Fn25024(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.M
	var c j
	var d, a, e, f i
	c = l1
	d = m.G0
	a = d - 16
	m.G0 = a
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 2))) = h(c)
	e = Fn25021(m, l0, a+14, 2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn25025(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.M
	var c j
	var d, a, e, f i
	c = l1
	d = m.G0
	a = d - 16
	m.G0 = a
	*U(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = u(c)
	e = Fn25021(m, l0, a+12, 4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn25026(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	c := m.M
	var d, a, b, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = l1
	b = 8
	e = Fn25021(m, l0, a+b, b)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn25032(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*F(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	d = Fn25021(m, l0, a+12, 4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn25033(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	c := m.M
	var d, a, b, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	*D(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = l1
	b = 8
	e = Fn25021(m, l0, a+b, b)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn25073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = 0
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			*I(p.Add(a, v(u(b))+12)) = e
			if f == e {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			g = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < g {
			} else {
				h = *I(p.Add(a, u(b)))
				j = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, h, j&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25080(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn25064(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn25124(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return
}
func Fn25215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 220, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	e = *I(p.Add(a, v(u(l2))+200))
	b = Fn25216(m, l0, l1, c, l2+224, d, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	Fn25208(m, b, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn25470(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn25488(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		Fn9058(m, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9058(m, d)
		a = m.M
	}
	return l0
}
func Fn25612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j i
	_, _ = e, g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if d != 1 {
		goto a
	}
	e = Fn7951(m, l0, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return l0
a:
	g = Fn9646(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		j = 1
		*B(p.Add(a, v(u(l0))+12)) = b(j)
		return l0
	}
b:
	return 0
}
func Fn26200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	d = *I(p.Add(a, v(u(l0))+204))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = *I(p.Add(a, v(u(l0))+72))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 256, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, b, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	k = base.I32_rem_u_s(h, c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	return 0
}
func Fn26201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 264, 4)))
	e = *I(p.Add(b, v(u(l0))+124))
	f = Fn26251(m, d, e, l1, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return f
}
func Fn26393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k i
	var l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	l = m.T0[d].(func(*base.Module, i) j)(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = l
	f = *I(p.Add(a, u(b)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 244, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return h
	}
a:
	return 0
}
func Fn26395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, j, k i
	var l d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	l = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = l
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn26688(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, l, d, c, s, g, h, t, w, x, y, n, z, o, j i
	var A, C, k, D, E, b, q, e i
	f = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	if r == f {
		e = f
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+8))
	if l == 0 {
		e = f
		goto b
	}
	d = l
c:
	c = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1072, 4)))
	if s != 2 {
		b = c
		goto a
	}
	g = *I(p.Add(a, v(u(d))+100))
	if g == 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == 0 {
		b = c
		goto a
	}
	t = *I(p.Add(a, v(u(d))+144))
	if t != 0 {
		b = c
		goto a
	}
	w = i(*B(p.Add(a, v(u(d))+1070)))
	if w&1 != 0 {
		b = c
		goto a
	}
	x = *I(p.Add(a, v(u(d))+120))
	y = *I(p.Add(a, v(u(d))+156))
	if x|y != 0 {
		b = c
		goto a
	}
	n = *I(p.Add(a, u(g)))
	if n == 0 {
		goto d
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 584, 1))))
	if z != 1 {
		j = h
		goto e
	}
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 248, 4)))
	if o == 0 {
		b = c
		goto a
	}
	j = o
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 194, 1))))
	if C&32 == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, v(u(j))+4))
	if k == 0 {
		b = c
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 584, 1))))
	E = *I(p.Add(a, v(u(k))+156))
	b = (D ^ -1) & base.B2i32(E != 0)
a:
	if b != 0 {
		e = b
		goto b
	}
	q = *I(p.Add(a, v(u(d))+4))
	if q != 0 {
		d = q
		goto c
	}
	e = b
b:
	return e
}
func Fn26792(m *base.Module) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn52206(m, 24, 1040)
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
	return b
a:
	return 0
}
func Fn26809(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn26878(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 17906800, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 17906804, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 17906808, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn26913(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		goto b
	}
	e = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	Fn9058(m, b)
	a = m.M
a:
	return 0
c:
	return 0
}
func Fn27004(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn27005(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn27127(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn15036(m, d, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return l0
b:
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
func Fn27253(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, e)
		a = m.M
	}
	return
}
func Fn27272(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b, e i
	if l0 != 0 {
		b = l0
		goto a
	}
	d = m.G1
	a = *I(p.Add(c, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if a != 0 {
		b = a
		goto a
	}
	return 0
a:
	e = i(atomic.LoadUint32(U(p.Add(c, base.AtomicEA(m, b, i(6288), 4)))))
	return e
}
func Fn27362(m *base.Module) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn52206(m, 24, 1040)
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
	return b
a:
	return 0
}
func Fn27379(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn27631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	c = Fn27632(m, l2, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		return 1
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn27708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if e != 0 {
		b = c
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if f&1 != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+v(k[7])))
	if g == 0 {
		b = c
		goto a
	}
b:
	d = 0
	Fn52178(m, 1568, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	b = 1
a:
	return b
c:
	return 0
}
func Fn27710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if e != 0 {
		b = c
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if f&1 != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+v(k[7])))
	if g == 0 {
		b = c
		goto a
	}
b:
	d = 0
	Fn52178(m, 1568, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	b = 1
a:
	return b
c:
	return 0
}
func Fn27734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, f, o, q, d, c, g, e, r, h, s, j, l, t, w i
	_ = t
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708072, 1))))
	if n&2 != 0 {
		goto b
	}
	b = 3795
	f = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	d = f
	c = -40
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	if b < e {
		goto a
	}
	if g+e <= b {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	h = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+(b-e)<<(uint(h)%32)+d<<(uint(h)%32))), 0, 4)))
	l = s
d:
	t = Fn24115(m, l1, b, f, 1, l, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
b:
	return 0
f:
	l = 433701
	goto d
a:
	j = c + 4
	if j != 0 {
		d = g + d
		c = j
		goto c
	}
	goto f
e:
	return 0
}
func Fn27791(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b&2048 == 0 {
		c = b
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 4)))
		Fn9058(m, e)
		a = m.M
		f = *I(p.Add(a, v(u(l0))+28))
		c = f
	}
	*I(p.Add(a, v(u(l0))+28)) = c & -2049
	return
}
func Fn28073(m *base.Module) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn52206(m, 16, 1040)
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
	return b
a:
	return 0
}
func Fn28089(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, f, g, h, j, k i
	_, _, _ = f, h, j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	if d == 0 {
		Fn28088(m, l0)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return
		}
		return
	}
	c = d
	for {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		b = *I(p.Add(a, v(u(c))+4))
		f = Fn9546(m, b)
		a = m.M
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
		if g != 0 {
		} else {
			*I(p.Add(a, v(u(b))+80)) = 1
			h = Fn9517(m, b+28)
			a = m.M
		}
		j = Fn9550(m, b)
		a = m.M
		if e != 0 {
			c = e
			continue
		}
		break
		break
	}
	return
}
func Fn28372(m *base.Module) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn52206(m, 24, 1040)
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
	return b
a:
	return 0
}
func Fn28422(m *base.Module, l0 int32) int64 {
	b := m.M
	var c, d, e, a j
	var f, g i
	c = 0
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f != 20 {
		a = c
	} else {
		g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if g != 0 {
			a = c
		} else {
			d = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 8)))
			if d != 7235411361152596301 {
				a = c
			} else {
				e = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 8)))
				a = e
			}
		}
	}
	return a
}
func Fn28438(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn28445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, e, g, h, j, c i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if e == 0 {
		c = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	h = m.T0[e].(func(*base.Module, i, i) i)(m, b, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = base.B2i32(h != 0)
a:
	return c
b:
	return 0
}
func Fn28455(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn28456(m, d, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
func Fn28480(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f i
	_ = f
	b = Fn9012(m, 8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	if c == 0 {
	} else {
		f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(1))))
	}
	return b
}
func Fn28489(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn28456(m, d, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
func Fn28500(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn28456(m, d, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
func Fn28507(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn28508(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn28508(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn28533(m, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn28532(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn28508(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn28674(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	if l0 == 0 {
	} else {
		c = l0
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, v(u(b))+12))
				g = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, f, g&2147483647)
				a = m.M
			}
			h = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < h {
			} else {
				j = *I(p.Add(a, u(b)))
				k = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn28704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, a, d, e i
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l4
	d = Fn28707(m, l0, l1, l2, a, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return 0
}
func Fn28774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(e+l1) <= u(b) {
		d = 0
		goto a
	}
	if u(l2) < u(l1) {
		goto b
	}
	c = l2
c:
	f = Fn28751(m, l0, c+b+-1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	d = f
a:
	return d
b:
	c = l1
	goto c
d:
	return 0
}
func Fn28888(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if d != 1 {
		c = Fn28850(m, l0)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		g = 1
		*B(p.Add(a, v(u(l0))+24)) = b(g)
		*I(p.Add(a, u(l0))) = c
		h = 0
		*B(p.Add(a, v(u(l0))+4)) = b(h)
		return c
	}
	e = *I(p.Add(a, u(l0)))
	return e
}
func Fn28900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, c, k, l, f, d, n, g, o, q, r i
	var s j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if h != 1 {
		o = *I(p.Add(a, v(u(l0))+12))
		q = Fn28853(m, e, o, l1)
		a = m.M
		r = m.ExcPending
		if r != 0 {
			return 0
		}
		return q
	}
	c = e + 8
	if l1 == c {
	} else {
		s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = s
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = k
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(l)
		f = 20
		d = f
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4))) = n
			g = d + 4
			if g != 56 {
				d = g
				continue
			}
			break
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + f
	}
	return 0
}
func Fn29247(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if d != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
		goto a
	}
	e = 1
	*B(p.Add(a, v(u(l0))+96)) = b(e)
	f = *I(p.Add(a, v(u(l0))+8))
	g = m.T0[c].(func(*base.Module, i) i)(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+92)) = g
a:
	j = *I(p.Add(a, v(u(l0))+92))
	return j
b:
	return 0
}
func Fn29314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c i
	d = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		c = d
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if e != f {
			c = d
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			c = base.B2i32(g != h)
		}
	}
	*I(p.Add(a, u(l0))) = l1
	return c
}
func Fn29400(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, a, e, f i
	Fn29785(m, l0, l1+4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = d
b:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != e {
		goto c
	}
	return
a:
	return
c:
	Fn29785(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	a = a + 24
	goto b
}
func Fn29462(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e i
	var f, g, h, j d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = g
	h = *D(p.Add(a, u(c)))
	*D(p.Add(a, v(u(b))+8)) = h
	j = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	return
}
func Fn29475(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	e = d(1)
	f = base.F64_abs(c)
	if base.F64_lt(f, e) != 0 {
		g = e
	} else {
		g = f
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(c, base.F64_mul(g, d(-2.220446049250313e-16)))
	return
}
func Fn29476(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	e = d(1)
	f = base.F64_abs(c)
	if base.F64_lt(f, e) != 0 {
		g = e
	} else {
		g = f
	}
	*D(p.Add(a, v(u(b))+24)) = base.F64_add(c, base.F64_mul(g, d(2.220446049250313e-16)))
	return
}
func Fn29505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn29506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	b = e
	for {
		if b != d {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = f + 24
			Fn29492(m, l0, c)
			a = m.M
			Fn29493(m, l0, c)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn29552(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	c = *I(p.Add(a, v(u(l0))+196))
	d = *I(p.Add(a, v(u(l0))+200))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+32))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn29556(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	c = *I(p.Add(a, v(u(l0))+196))
	d = *I(p.Add(a, v(u(l0))+200))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+32))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn29693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn29695(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn29696(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn29699(m *base.Module, l0 int32) int32 {
	d := m.M
	var e, b, a, f, c, g i
	e = m.G0
	b = 16
	a = e - b
	m.G0 = a
	*J(p.Add(d, base.MemoryEA(m, v(u(a)), 8, 8))) = 0
	f = m.G0
	c = f - b
	m.G0 = c
	g = Fn29441(m, l0, a+8, c+15)
	d = m.M
	m.G0 = c + b
	m.G0 = a + 16
	return g
}
func Fn29702(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var c, a, b i
	c = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = l1 + 8
	b = c - a
	if c == a {
	} else {
		if b == 0 {
		} else {
			base.MemoryCopy(m, l1, a, b)
		}
	}
	*I(p.Add(d, v(u(l0))+4)) = l1 + b
	return l1
}
func Fn29728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn29730(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn29731(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn29743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, e, g, h, c, j, d, f, b, l, n, o, q i
	k = m.G0
	e = k - 16
	m.G0 = e
	g = e + 15
	h = e + 14
	c = l1
	j = l2
	d = (l2 - l1) >> 4
a:
	if d == 0 {
		goto d
	}
	f = i(u(d) >> 1)
	b = c + f<<4
	l = Fn29759(m, b, l3)
	a = m.M
	if l == 0 {
		goto e
	}
	c = b + 16
	d = d + (f ^ -1)
	goto a
b:
	m.G0 = e + 16
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = c
	goto b
c:
	o = Fn29777(m, c, b, l3, g, h)
	a = m.M
	q = Fn29778(m, b+16, j, l3, g, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = q
	*I(p.Add(a, u(l0))) = o
	goto b
e:
	n = Fn29759(m, l3, b)
	a = m.M
	if n != 0 {
		j = b
		d = f
		goto a
	}
	goto c
	goto c
}
func Fn29773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, n, b, h, f, c, g, k, l i
	var o, q, r, s, t, w, x, y j
	e = l1
	d = (l1 - l0) >> 4
	for {
		if 1 < d {
			n = m.G0
			b = n - 16
			m.G0 = b
			if d < 2 {
			} else {
				h = 8
				f = b + h
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = o
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = q
				c = Fn29775(m, l0, l2, d)
				a = m.M
				g = e + -16
				if c != g {
					t = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
					k = e + -8
					w = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = w
					x = *J(p.Add(a, u(b)))
					*J(p.Add(a, u(g))) = x
					y = *J(p.Add(a, u(f)))
					*J(p.Add(a, u(k))) = y
					l = c + 16
					Fn29776(m, l0, l, l2, (l-l0)>>4)
					a = m.M
				} else {
					r = *J(p.Add(a, u(b)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
					s = *J(p.Add(a, u(f)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = s
				}
			}
			m.G0 = b + 16
			e = e + -16
			d = d + -1
			continue
		}
		break
		break
	}
	return
}
func Fn29829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, d, r, b, g, e, h, k, l, n, o, s, f i
	var t, w, x, y, z, A, B, C j
	q = base.I32_div_s(l1-l0, i(24))
	c = l1
	d = q
	for {
		if 1 < d {
			r = m.G0
			b = r - 32
			m.G0 = b
			if d < 2 {
			} else {
				g = 16
				t = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = t
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = w
				e = Fn29831(m, l0, l2, d)
				a = m.M
				h = e + 8
				k = b + g
				if e != c+-24 {
					l = c + -16
					z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = z
					n = c + -8
					A = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = A
					B = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(l))) = B
					f = 24
					C = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
					*J(p.Add(a, u(n))) = C
					o = e + f
					s = base.I32_div_s(o-l0, f)
					Fn29832(m, l0, o, l2, s)
					a = m.M
				} else {
					x = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = x
					y = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = y
				}
			}
			m.G0 = b + 32
			c = c + -24
			d = d + -1
			continue
		}
		break
		break
	}
	return
}
func Fn29865(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e i
	var f, g, h, j d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = g
	h = *D(p.Add(a, u(c)))
	*D(p.Add(a, v(u(b))+8)) = h
	j = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	return
}
func Fn29926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, f, k, c, l, g, h, j i
	var n, o d
	if l0 == l1 {
		j = l0
	} else {
		b = l0
		a = l0 + 16
		for {
			if a == l1 {
				j = b
				break
			}
			f = 0
			k = m.G0
			c = k - 16
			m.G0 = c
			n = *D(p.Add(e, base.MemoryEA(m, v(u(a)), 0, 8)))
			o = *D(p.Add(e, base.MemoryEA(m, v(u(b)), 0, 8)))
			if base.F64_lt(n, o) == f {
				g = f
			} else {
				l = Fn29441(m, b, a, c+15)
				e = m.M
				g = l ^ 1
			}
			m.G0 = c + 16
			if g != 0 {
				h = a
			} else {
				h = b
			}
			b = h
			a = a + 16
			continue
			break
		}
	}
	return j
}
func Fn29962(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	e = d(1)
	f = base.F64_abs(c)
	if base.F64_lt(f, e) != 0 {
		g = e
	} else {
		g = f
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(c, base.F64_mul(g, d(-2.220446049250313e-16)))
	return
}
func Fn29963(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	e = d(1)
	f = base.F64_abs(c)
	if base.F64_lt(f, e) != 0 {
		g = e
	} else {
		g = f
	}
	*D(p.Add(a, v(u(b))+24)) = base.F64_add(c, base.F64_mul(g, d(2.220446049250313e-16)))
	return
}
func Fn29988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn29989(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn29964(m, l0, e+24)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn30033(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	c = *I(p.Add(a, v(u(l0))+220))
	d = *I(p.Add(a, v(u(l0))+224))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+56))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn30037(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	c = *I(p.Add(a, v(u(l0))+220))
	d = *I(p.Add(a, v(u(l0))+224))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+56))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn30063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h d
	var j, e, c, k, l, f, a, g, n i
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_le(base.F64_abs(h), d(1e-08)) != 0 {
		j = m.G0
		e = 16
		c = j - e
		m.G0 = c
		k = Fn29441(m, l0, 10841008, c+15)
		b = m.M
		m.G0 = c + e
		if k == 0 {
			l = m.G0
			f = 32
			a = l - f
			m.G0 = a
			g = a + 16
			Fn29839(m, l1, g)
			b = m.M
			Fn29839(m, l2, a)
			b = m.M
			n = Fn29840(m, g, a)
			b = m.M
			m.G0 = a + f
			return n
		}
		return 1
	}
	return 0
}
func Fn30132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn30134(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn30135(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn30140(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var c, a, b i
	c = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = l1 + 8
	b = c - a
	if c == a {
	} else {
		if b == 0 {
		} else {
			base.MemoryCopy(m, l1, a, b)
		}
	}
	*I(p.Add(d, v(u(l0))+4)) = l1 + b
	return l1
}
func Fn30166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn30168(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn30169(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn30181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var b, a, c i
	b = m.G0
	a = b - 16
	m.G0 = a
	Fn30188(m, l0, l1, l2, l3, a+15, a+14)
	c = m.ExcPending
	if c != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var b, a, c i
	b = l1
	a = (l1 - l0) >> 4
a:
	if !(1 < a) {
		return
	}
	Fn30216(m, l0, b, l2, a)
	c = m.ExcPending
	if c == 0 {
		b = b + -16
		a = a + -1
		goto a
	}
	return
}
func Fn30353(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(144))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 144
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				c = Fn30355(m, l0, l2, a)
				e = d + -144
				if c != e {
					base.MemoryCopy(m, c, e, i(144))
					base.MemoryCopy(m, e, b, i(144))
					f = 144
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn30356(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(144))
				}
			}
			m.G0 = b + 144
			d = d + -144
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn30410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, b, a, d i
	c = base.I32_div_s(l1-l0, i(24))
	b = l1
	a = c
a:
	if !(1 < a) {
		return
	}
	Fn30411(m, l0, b, l2, a)
	d = m.ExcPending
	if d == 0 {
		b = b + -24
		a = a + -1
		goto a
	}
	return
}
func Fn30434(m *base.Module) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn9012(m, 20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10844356
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*J(p.Add(a, v(u(b))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	return b
}
func Fn30436(m *base.Module) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn9012(m, 20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10844076
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*J(p.Add(a, v(u(b))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	return b
}
func Fn30437(m *base.Module) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn9012(m, 20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10844552
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*J(p.Add(a, v(u(b))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	return b
}
func Fn30439(m *base.Module) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn9012(m, 20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10844232
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*J(p.Add(a, v(u(b))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	return b
}
func Fn30442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*I(p.Add(a, v(u(l0))+8)) = 0
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	e = base.I32_div_s(c-b, i(44))
	Fn30443(m, l0, b, c, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn30452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30455(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn30457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*I(p.Add(a, v(u(l0))+8)) = 0
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	e = base.I32_div_s(c-b, i(24))
	Fn30460(m, l0, b, c, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn30461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*I(p.Add(a, v(u(l0))+8)) = 0
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	e = base.I32_div_s(c-b, i(24))
	Fn30462(m, l0, b, c, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn30484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30456(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn30495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*I(p.Add(a, v(u(l0))+8)) = 0
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	e = base.I32_div_s(c-b, i(44))
	Fn30496(m, l0, b, c, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn30505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30508(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn30510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*I(p.Add(a, v(u(l0))+8)) = 0
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	e = base.I32_div_s(c-b, i(24))
	Fn30513(m, l0, b, c, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn30514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*I(p.Add(a, v(u(l0))+8)) = 0
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	e = base.I32_div_s(c-b, i(24))
	Fn30515(m, l0, b, c, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn30537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30509(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn30554(m *base.Module) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn9012(m, 20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10844876
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*J(p.Add(a, v(u(b))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	return b
}
func Fn30655(m *base.Module) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn9012(m, 20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10844680
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*J(p.Add(a, v(u(b))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	return b
}
func Fn30678(m *base.Module) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn9012(m, 20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842616
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*J(p.Add(a, v(u(b))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	return b
}
func Fn30682(m *base.Module) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn9012(m, 20)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842696
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*J(p.Add(a, v(u(b))+4)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	return b
}
func Fn30697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, c, k, A, l, C, n, E, F, G, o, q, r, s, t, g i
	var w i
	var H, I, J, x, y, f, h, e, j d
	z = m.G0
	c = z - 32
	m.G0 = c
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = H
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = I
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = J
	k = c + 24
	A = Fn29370(m, c+16, k)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(A)
	l = Fn29370(m, c+8, k)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(l)
	C = i(*B(p.Add(a, u(l4))))
	n = l & C
	if n != 1 {
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_le(y, f) == 0 {
		goto c
	}
	if base.F64_ge(x, f) != 0 {
		goto d
	}
c:
	if base.F64_ge(y, f) == 0 {
		goto a
	}
	if base.F64_le(x, f) == 0 {
		goto a
	}
d:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))) = b(E)
a:
	m.G0 = c + 32
	if n != 0 {
		w = 0
		goto e
	}
	F = i(*B(p.Add(a, u(l4))))
	G = i(*B(p.Add(a, u(l5))))
	h = *D(p.Add(a, v(u(l2))+8))
	e = *D(p.Add(a, v(u(l0))+8))
	if F == 0 {
		goto f
	}
	if base.F64_gt(h, e) != 0 {
		goto g
	}
	o = -1
h:
	g = o
b:
	w = g
e:
	return w
f:
	j = *D(p.Add(a, v(u(l1))+8))
	if G == 0 {
		goto i
	}
	if base.F64_gt(j, e) != 0 {
		goto j
	}
	q = 1
k:
	g = q
	goto b
g:
	o = 1
	goto h
i:
	if base.F64_lt(j, e) == 0 {
		goto l
	}
	if base.F64_gt(h, e) != 0 {
		t = 2
		goto m
	}
l:
	if base.F64_lt(h, e) != 0 {
		goto n
	}
	r = 0
o:
	if base.F64_gt(j, e) != 0 {
		goto p
	}
	s = 0
q:
	t = s
m:
	g = t
	goto b
j:
	q = -1
	goto k
n:
	r = -2
	goto o
p:
	s = r
	goto q
}
func Fn30711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, c, f i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a = d
a:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if a != e {
		goto b
	}
	return -1
c:
	return c
b:
	c = Fn30703(m, l0, a, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if c < 0 {
		a = a + 44
		goto a
	}
	goto c
d:
	return 0
}
func Fn30743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, g, h, l i
	var n, o j
	k = m.G0
	d = k - 16
	m.G0 = d
	e = d + 8
	b = l0
	c = l2
	for {
		if b == l1 {
			break
		}
		f = 16
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = n
		g = 8
		o = *J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = o
		h = 24
		b = b + h
		c = c + h
		continue
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	*I(p.Add(a, u(e))) = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	m.G0 = d + 16
	return l
}
func Fn30768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn30770(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn30771(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn30816(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e i
	var f, g, h, j d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	h = *D(p.Add(a, u(c)))
	*D(p.Add(a, v(u(b))+16)) = h
	j = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = j
	return
}
func Fn30831(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	e = d(1)
	f = base.F64_abs(c)
	if base.F64_lt(f, e) != 0 {
		g = e
	} else {
		g = f
	}
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(c, base.F64_mul(g, d(-2.220446049250313e-16)))
	return
}
func Fn30832(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	e = d(1)
	f = base.F64_abs(c)
	if base.F64_lt(f, e) != 0 {
		g = e
	} else {
		g = f
	}
	*D(p.Add(a, v(u(b))+40)) = base.F64_add(c, base.F64_mul(g, d(2.220446049250313e-16)))
	return
}
func Fn30863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn30864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	b = e
	for {
		if b != d {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = f + 24
			Fn30850(m, l0, c)
			a = m.M
			Fn30851(m, l0, c)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn30918(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	c = *I(p.Add(a, v(u(l0))+212))
	d = *I(p.Add(a, v(u(l0))+216))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+32))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn31107(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = m.G0
	b = d - 16
	m.G0 = b
	a = l0
a:
	e = base.B2i32(a == l1)
	if a == l1 {
		goto b
	}
	f = *I(p.Add(c, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	g = *I(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 4)))
	if f == g {
		a = a + 24
		goto a
	}
b:
	m.G0 = b + 16
	return e
}
func Fn31326(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 1 {
		goto b
	}
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1 + 24
	Fn31328(m, a+12)
	b = m.M
	m.G0 = a + c
a:
	Fn9018(m, l1, 36)
	b = m.M
c:
	return
b:
	if l1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn31387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, s, c, g, h, k, b, f, l, t, n, o, q, r i
	var w, x, y, z, A, B, C, D j
	d = l1
	e = (l1 - l0) >> 5
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				g = 24
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = w
				x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
				h = *I(p.Add(a, u(l0)))
				k = c + 16
				b = Fn31389(m, l0, l2, e)
				a = m.M
				f = d + -32
				if b != f {
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
					n = 24
					o = d + -16
					q = d + -8
					A = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = A
					B = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = B
					C = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(o))) = C
					*I(p.Add(a, u(f))) = h
					D = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
					*J(p.Add(a, u(q))) = D
					r = b + 32
					Fn31390(m, l0, r, l2, (r-l0)>>5)
					a = m.M
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
					y = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = y
					l = 24
					z = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = z
				}
			}
			m.G0 = c + 32
			d = d + -32
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn31410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn31412(m, a+8, l0, l1, l2, l2)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return e
}
func Fn31431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 36)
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
func Fn31447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn31448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn31452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn31453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn31455(m *base.Module, l0 int32, l1 int32) {
	var c, a, b, d i
	c = 0
	a = c
	b = c
a:
	if a == 208 {
		return
	}
	Fn31456(m, l1, b, l0+a)
	d = m.ExcPending
	if d == 0 {
		a = a + 104
		b = b + 1
		goto a
	}
	return
}
func Fn31467(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 1 {
		goto b
	}
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1 + 28
	Fn31469(m, a+12)
	b = m.M
	m.G0 = a + c
a:
	Fn9018(m, l1, 40)
	b = m.M
c:
	return
b:
	if l1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn31492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, c, j, d, k, e, l, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch g {
	case 0:
		goto a
	case 1:
		goto b
	default:
		f = 0
	}
c:
	return f
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < d {
		goto d
	}
	e = l1 + 4
e:
	l = Fn31496(m, e, l2, l3, l4)
	a = m.M
	f = l
	goto c
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < b {
		goto f
	}
	c = l0 + 4
g:
	j = Fn31495(m, c, l2, l3, l4)
	a = m.M
	return j
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = h + b*24
	goto g
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = k + d*24
	goto e
}
func Fn31493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, d, k, l, n, e, f, g i
	var o, q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < c {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		b = h + c*24
	} else {
		b = l0 + 4
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = *I(p.Add(a, v(u(b))+4))
	n = base.I32_div_s(l-d, i(-24))
	e = n + -1
	f = base.I32_rem_s(k+l2, e)
	g = d + (0-(f+f>>31&e))*24
	o = *J(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8))) = q
	return 1
}
func Fn31494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, l, b, e, f, n, o, c, q, g, h, k i
	var r, s j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < d {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		b = l + d*24
	} else {
		b = l0 + 4
	}
	e = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = 24
	q = base.I32_div_s(o-f, c)
	g = q + -1
	h = base.I32_rem_s(n+l2, g)
	k = f + h>>31&g*c + h*c
	r = *J(p.Add(a, base.MemoryEA(m, v(u(k+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+e)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = s
	return 1
}
func Fn31499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn31501(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn31502(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn31543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, d, e, r, b, c, f, g, h, k, l, n, o, s i
	var t, w, x, y, z, A, B, C j
	q = base.I32_div_s(l1-l0, i(80))
	d = l1
	e = q
	for {
		if 1 < e {
			r = m.G0
			b = r - 80
			m.G0 = b
			if e < 2 {
			} else {
				t = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = t
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = w
				base.MemoryCopy(m, b+8, l0+24, i(52))
				c = Fn31545(m, l0, l2, e)
				a = m.M
				f = c + 8
				g = b + 64
				if c != d+-80 {
					h = d + -72
					z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = z
					k = d + -64
					A = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = A
					l = d + -56
					base.MemoryCopy(m, c+24, l, i(52))
					B = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
					*J(p.Add(a, u(k))) = B
					C = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
					*J(p.Add(a, u(h))) = C
					base.MemoryCopy(m, l, b+8, i(52))
					n = 80
					o = c + n
					s = base.I32_div_s(o-l0, n)
					Fn31546(m, l0, o, l2, s)
					a = m.M
				} else {
					x = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = x
					y = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = y
					base.MemoryCopy(m, c+24, b+8, i(52))
				}
			}
			m.G0 = b + 80
			d = d + -80
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn31548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, g, d, e, a, h i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, u(l0)))
	g = base.I32_div_s(f-c, i(80))
	d = l2
	for {
		e = d + 1
		if u(e) < u(g) {
			a = e
		} else {
			a = 0
		}
		h = *I(p.Add(b, base.MemoryEA(m, v(u(c+a*80)), 56, 4)))
		if h != l1 {
			d = a
			continue
		}
		break
		break
	}
	return a
}
func Fn31575(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(f, v(u(l1))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn31576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn31587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 44)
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
func Fn31590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn31594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, d, g, h, c, j, k i
	_ = j
	e = Fn9012(m, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = e
	d = 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = m.G0
	c = h - d
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	j = Fn31599(m, e+d, c+12, c+11)
	a = m.M
	m.G0 = c + d
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	return
}
func Fn31601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_, _ = c, d
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = Fn31580(m, l1+40)
	a = m.M
	d = Fn31349(m, l1+28)
	a = m.M
a:
	Fn9018(m, l1, 52)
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
func Fn31607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 36)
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
func Fn31608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn31611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn31612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn31806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn31827(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 1 {
		goto b
	}
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1 + 96
	Fn31816(m, a+12)
	b = m.M
	m.G0 = a + c
a:
	Fn9018(m, l1, 112)
	b = m.M
c:
	return
b:
	if l1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn31840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, e, f, h, c, k, l i
	var n j
	_ = k
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	e = 8
	f = b + e
	h = m.G0
	c = h - d
	m.G0 = c
	Fn31842(m, c+e, l0)
	a = m.M
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = n
	k = Fn31843(m, f, l1)
	a = m.M
	m.G0 = c + d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	m.G0 = b + 16
	return l
}
func Fn31856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, f, b, k, g, l, c, n, h i
	var o, q d
	e = 0
	j = m.G0
	f = 16
	b = j - f
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_convert_i32_s(k)
	g = b + 8
	l = m.G0
	c = l - f
	m.G0 = c
	o = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_lt(o, q) == e {
		h = e
	} else {
		n = Fn29441(m, l0, g, c+15)
		a = m.M
		h = n ^ 1
	}
	m.G0 = c + 16
	m.G0 = b + 16
	return h
}
func Fn31857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, f, b, k, g, l, c, n, h i
	var o, q d
	e = 0
	j = m.G0
	f = 16
	b = j - f
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_convert_i32_s(k)
	g = b + 8
	l = m.G0
	c = l - f
	m.G0 = c
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_lt(o, q) == e {
		h = e
	} else {
		n = Fn29441(m, g, l0, c+15)
		a = m.M
		h = n ^ 1
	}
	m.G0 = c + 16
	m.G0 = b + 16
	return h
}
func Fn31869(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	b = e
	for {
		if b != d {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = f + 32
			Fn30850(m, l0, c)
			a = m.M
			Fn30851(m, l0, c)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn31872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn31912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn31944(m *base.Module, l0 int32, l1 int32) int32 {
	var c, b, a, d, e i
	c = m.G0
	b = c - 16
	m.G0 = b
	a = l0
a:
	d = base.B2i32(a == l1)
	if a == l1 {
		goto b
	}
	e = Fn30618(m, a)
	if e != 0 {
		a = a + 44
		goto a
	}
b:
	m.G0 = b + 16
	return d
}
func Fn31999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, k, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch e {
	case 0:
		goto a
	case 1:
		goto b
	default:
		d = 0
	}
c:
	return d
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = Fn31494(m, h+j*44, l2, l3, l4)
	a = m.M
	d = k
	goto c
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < b {
		goto d
	}
	c = l0 + 4
e:
	g = Fn31495(m, c, l2, l3, l4)
	a = m.M
	return g
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = f + b*24
	goto e
}
func Fn32003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn32005(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn32006(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn32028(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(f, v(u(l1))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn32029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn32040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 44)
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
func Fn32042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn32046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, d, g, h, c, j, k i
	_ = j
	e = Fn9012(m, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = e
	d = 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = m.G0
	c = h - d
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	j = Fn32051(m, e+d, c+12, c+11)
	a = m.M
	m.G0 = c + d
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	return
}
func Fn32053(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_, _ = c, d
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = Fn32033(m, l1+40)
	a = m.M
	d = Fn31349(m, l1+28)
	a = m.M
a:
	Fn9018(m, l1, 52)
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
func Fn32059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 36)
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
func Fn32060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn32063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn32064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn32108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, j, k, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == f {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b != g {
			c = 8
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
			if h != j {
				d = 0
			} else {
				e = 28
				k = Fn31809(m, l0+e, l1+e)
				a = m.M
				d = k
			}
			return d
		}
		return 1
	}
	return 0
}
func Fn32147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, d i
	var c j
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*J(p.Add(b, v(u(a))+8)) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = c
	*J(p.Add(b, v(u(a))+32)) = c
	d = 10841320
	*I(p.Add(b, u(a))) = d
	*I(p.Add(b, v(u(a))+24)) = d
	Fn32172(m, l2, a, f)
	b = m.M
	Fn30850(m, l1, a)
	b = m.M
	Fn30851(m, l1, a)
	b = m.M
	m.G0 = a + 48
	return
}
func Fn32184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>3))
	}
	return b
}
func Fn32187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>3) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn32231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, d i
	var c j
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*J(p.Add(b, v(u(a))+8)) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = c
	*J(p.Add(b, v(u(a))+32)) = c
	d = 10841320
	*I(p.Add(b, u(a))) = d
	*I(p.Add(b, v(u(a))+24)) = d
	Fn32172(m, l2, a, f)
	b = m.M
	Fn30850(m, l1, a)
	b = m.M
	Fn30851(m, l1, a)
	b = m.M
	m.G0 = a + 48
	return
}
func Fn32254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>4))
	}
	return b
}
func Fn32257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>4) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn32320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn32323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn32329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*I(p.Add(a, v(u(l0))+8)) = 0
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	e = base.I32_div_s(c-b, i(20))
	Fn32330(m, l0, b, c, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn32339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30459(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn32373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l3
	a = d
a:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return b
	}
	f = Fn30780(m, a, l1, l2, b, l4)
	c = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		a = a + 20
		goto a
	}
	return 0
}
func Fn32401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l3
	a = d
a:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return b
	}
	f = Fn31044(m, a, l1, l2, b, l4)
	c = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		a = a + 20
		goto a
	}
	return 0
}
func Fn32490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, c, k, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch e {
	case 0:
		goto a
	case 1:
		goto b
	default:
		d = 0
	}
c:
	return d
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < b {
		goto d
	}
	c = l1 + 4
e:
	k = Fn31496(m, c, l2, l3, l4)
	a = m.M
	d = k
	goto c
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = Fn31493(m, f+g*44, l2, l3, l4)
	a = m.M
	return h
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	c = j + b*24
	goto e
}
func Fn32494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn32496(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn32497(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn32519(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(f, v(u(l1))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn32520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn32531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 44)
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
func Fn32533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn32537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, d, g, h, c, j, k i
	_ = j
	e = Fn9012(m, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = e
	d = 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = m.G0
	c = h - d
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	j = Fn32542(m, e+d, c+12, c+11)
	a = m.M
	m.G0 = c + d
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	return
}
func Fn32544(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_, _ = c, d
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = Fn32524(m, l1+40)
	a = m.M
	d = Fn31349(m, l1+28)
	a = m.M
a:
	Fn9018(m, l1, 52)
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
func Fn32550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 36)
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
func Fn32551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn32554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn32555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn32637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch c {
	case 0:
		goto a
	case 1:
		goto b
	default:
		b = 0
	}
c:
	return b
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = Fn31494(m, g+h*44, l2, l3, l4)
	a = m.M
	b = j
	goto c
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = Fn31493(m, d+e*44, l2, l3, l4)
	a = m.M
	return f
}
func Fn32640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn32642(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn32643(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn32665(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(f, v(u(l1))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn32666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn32677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 44)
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
func Fn32679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn32683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, d, g, h, c, j, k i
	_ = j
	e = Fn9012(m, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = e
	d = 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = m.G0
	c = h - d
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	j = Fn32688(m, e+d, c+12, c+11)
	a = m.M
	m.G0 = c + d
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	return
}
func Fn32690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_, _ = c, d
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = Fn32670(m, l1+40)
	a = m.M
	d = Fn31349(m, l1+28)
	a = m.M
a:
	Fn9018(m, l1, 52)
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
func Fn32696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 36)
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
func Fn32697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn32700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn32701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn32750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, c, f i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a = d
a:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if a != e {
		goto b
	}
	return -1
c:
	return c
b:
	c = Fn32743(m, l0, a, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if c < 0 {
		a = a + 44
		goto a
	}
	goto c
d:
	return 0
}
func Fn32780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, g, h, l i
	var n, o j
	k = m.G0
	d = k - 16
	m.G0 = d
	e = d + 8
	b = l0
	c = l2
	for {
		if b == l1 {
			break
		}
		f = 16
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = n
		g = 8
		o = *J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = o
		h = 24
		b = b + h
		c = c + h
		continue
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	*I(p.Add(a, u(e))) = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	m.G0 = d + 16
	return l
}
func Fn32805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn32807(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn32808(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn32855(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e i
	var f, g, h, j d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	h = *D(p.Add(a, u(c)))
	*D(p.Add(a, v(u(b))+16)) = h
	j = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = j
	return
}
func Fn32879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var h, j, d, c, a, k, e, f i
	h = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	*B(p.Add(g, base.MemoryEA(m, v(u(d)), 15, 1))) = b(h)
	if l0 == l1 {
		f = l0
	} else {
		c = l0
		a = l0 + 48
		for {
			if a == l1 {
				f = c
				break
			}
			k = Fn32882(m, l2, a, c)
			g = m.M
			if k != 0 {
				e = a
			} else {
				e = c
			}
			c = e
			a = a + 48
			continue
			break
		}
	}
	m.G0 = d + 16
	return f
}
func Fn32886(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	e = d(1)
	f = base.F64_abs(c)
	if base.F64_lt(f, e) != 0 {
		g = e
	} else {
		g = f
	}
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(c, base.F64_mul(g, d(-2.220446049250313e-16)))
	return
}
func Fn32887(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c, e, f, g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	e = d(1)
	f = base.F64_abs(c)
	if base.F64_lt(f, e) != 0 {
		g = e
	} else {
		g = f
	}
	*D(p.Add(a, v(u(b))+40)) = base.F64_add(c, base.F64_mul(g, d(2.220446049250313e-16)))
	return
}
func Fn32914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn32915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn32894(m, l0, e+24)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn32968(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	c = *I(p.Add(a, v(u(l0))+236))
	d = *I(p.Add(a, v(u(l0))+240))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+56))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn33138(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = m.G0
	b = d - 16
	m.G0 = b
	a = l0
a:
	e = base.B2i32(a == l1)
	if a == l1 {
		goto b
	}
	f = *I(p.Add(c, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	g = *I(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 4)))
	if f == g {
		a = a + 24
		goto a
	}
b:
	m.G0 = b + 16
	return e
}
func Fn33372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, s, c, g, h, k, b, f, l, t, n, o, q, r i
	var w, x, y, z, A, B, C, D j
	d = l1
	e = (l1 - l0) >> 5
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				g = 24
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = w
				x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
				h = *I(p.Add(a, u(l0)))
				k = c + 16
				b = Fn33374(m, l0, l2, e)
				a = m.M
				f = d + -32
				if b != f {
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
					n = 24
					o = d + -16
					q = d + -8
					A = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = A
					B = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = B
					C = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(o))) = C
					*I(p.Add(a, u(f))) = h
					D = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
					*J(p.Add(a, u(q))) = D
					r = b + 32
					Fn33375(m, l0, r, l2, (r-l0)>>5)
					a = m.M
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
					y = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = y
					l = 24
					z = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = z
				}
			}
			m.G0 = c + 32
			d = d + -32
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn33397(m *base.Module, l0 int32, l1 int32) {
	var c, a, b, d i
	c = 0
	a = c
	b = c
a:
	if a == 208 {
		return
	}
	Fn33398(m, l1, b, l0+a)
	d = m.ExcPending
	if d == 0 {
		a = a + 104
		b = b + 1
		goto a
	}
	return
}
func Fn33408(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 1 {
		goto b
	}
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1 + 28
	Fn33410(m, a+12)
	b = m.M
	m.G0 = a + c
a:
	Fn9018(m, l1, 40)
	b = m.M
c:
	return
b:
	if l1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn33433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, c, j, d, k, e, l, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch g {
	case 0:
		goto a
	case 1:
		goto b
	default:
		f = 0
	}
c:
	return f
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < d {
		goto d
	}
	e = l1 + 4
e:
	l = Fn33437(m, e, l2, l3, l4)
	a = m.M
	f = l
	goto c
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < b {
		goto f
	}
	c = l0 + 4
g:
	j = Fn33436(m, c, l2, l3, l4)
	a = m.M
	return j
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = h + b*24
	goto g
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = k + d*24
	goto e
}
func Fn33434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, d, k, l, n, e, f, g i
	var o, q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < c {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		b = h + c*24
	} else {
		b = l0 + 4
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = *I(p.Add(a, v(u(b))+4))
	n = base.I32_div_s(l-d, i(-24))
	e = n + -1
	f = base.I32_rem_s(k+l2, e)
	g = d + (0-(f+f>>31&e))*24
	o = *J(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8))) = q
	return 1
}
func Fn33435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, l, b, e, f, n, o, c, q, g, h, k i
	var r, s j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < d {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		b = l + d*24
	} else {
		b = l0 + 4
	}
	e = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = 24
	q = base.I32_div_s(o-f, c)
	g = q + -1
	h = base.I32_rem_s(n+l2, g)
	k = f + h>>31&g*c + h*c
	r = *J(p.Add(a, base.MemoryEA(m, v(u(k+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+e)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = s
	return 1
}
func Fn33440(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn33442(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn33443(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn33483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, b, a, d i
	c = base.I32_div_s(l1-l0, i(80))
	b = l1
	a = c
a:
	if !(1 < a) {
		return
	}
	Fn33484(m, l0, b, l2, a)
	d = m.ExcPending
	if d == 0 {
		b = b + -80
		a = a + -1
		goto a
	}
	return
}
func Fn33488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, g, d, e, a, h i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, u(l0)))
	g = base.I32_div_s(f-c, i(80))
	d = l2
	for {
		e = d + 1
		if u(e) < u(g) {
			a = e
		} else {
			a = 0
		}
		h = *I(p.Add(b, base.MemoryEA(m, v(u(c+a*80)), 56, 4)))
		if h != l1 {
			d = a
			continue
		}
		break
		break
	}
	return a
}
func Fn33511(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(f, v(u(l1))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn33512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn33523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 44)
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
func Fn33525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn33529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, d, g, h, c, j, k i
	_ = j
	e = Fn9012(m, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = e
	d = 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = m.G0
	c = h - d
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	j = Fn33534(m, e+d, c+12, c+11)
	a = m.M
	m.G0 = c + d
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	return
}
func Fn33536(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_, _ = c, d
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = Fn33516(m, l1+40)
	a = m.M
	d = Fn31349(m, l1+28)
	a = m.M
a:
	Fn9018(m, l1, 52)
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
func Fn33542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 36)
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
func Fn33543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn33546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn33547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn33784(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, a i
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 1 {
		goto b
	}
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1 + 96
	Fn31816(m, a+12)
	b = m.M
	m.G0 = a + c
a:
	Fn9018(m, l1, 112)
	b = m.M
c:
	return
b:
	if l1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn33797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, e, f, h, c, k, l i
	var n j
	_ = k
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	e = 8
	f = b + e
	h = m.G0
	c = h - d
	m.G0 = c
	Fn33813(m, c+e, l0)
	a = m.M
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = n
	k = Fn33814(m, f, l1)
	a = m.M
	m.G0 = c + d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	m.G0 = b + 16
	return l
}
func Fn33838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn32894(m, l0, e+32)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn33841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn33873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn33894(m *base.Module, l0 int32, l1 int32) int32 {
	var c, b, a, d, e i
	c = m.G0
	b = c - 16
	m.G0 = b
	a = l0
a:
	d = base.B2i32(a == l1)
	if a == l1 {
		goto b
	}
	e = Fn30556(m, a)
	if e != 0 {
		a = a + 44
		goto a
	}
b:
	m.G0 = b + 16
	return d
}
func Fn33949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, k, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch e {
	case 0:
		goto a
	case 1:
		goto b
	default:
		d = 0
	}
c:
	return d
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = Fn33435(m, h+j*44, l2, l3, l4)
	a = m.M
	d = k
	goto c
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < b {
		goto d
	}
	c = l0 + 4
e:
	g = Fn33436(m, c, l2, l3, l4)
	a = m.M
	return g
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = f + b*24
	goto e
}
func Fn33953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn33955(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn33956(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn33978(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(f, v(u(l1))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn33979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn33990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 44)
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
func Fn33992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn33996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, d, g, h, c, j, k i
	_ = j
	e = Fn9012(m, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = e
	d = 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = m.G0
	c = h - d
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	j = Fn34001(m, e+d, c+12, c+11)
	a = m.M
	m.G0 = c + d
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	return
}
func Fn34003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_, _ = c, d
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = Fn33983(m, l1+40)
	a = m.M
	d = Fn31349(m, l1+28)
	a = m.M
a:
	Fn9018(m, l1, 52)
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
func Fn34009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 36)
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
func Fn34010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn34013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn34014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn34058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, j, k, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == f {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b != g {
			c = 8
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
			if h != j {
				d = 0
			} else {
				e = 28
				k = Fn33720(m, l0+e, l1+e)
				a = m.M
				d = k
			}
			return d
		}
		return 1
	}
	return 0
}
func Fn34098(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 48
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn34124(m, a, l2, d)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32894(m, l1, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
}
func Fn34137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>3))
	}
	return b
}
func Fn34140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>3) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn34190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 48
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn34124(m, a, l2, d)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32894(m, l1, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
}
func Fn34214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>4))
	}
	return b
}
func Fn34217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>4) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn34275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var h, j, d, c, a, k, e, f i
	h = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	*B(p.Add(g, base.MemoryEA(m, v(u(d)), 15, 1))) = b(h)
	if l0 == l1 {
		f = l0
	} else {
		c = l0
		a = l0 + 32
		for {
			if a == l1 {
				f = c
				break
			}
			k = Fn29911(m, l2, a, c)
			g = m.M
			if k != 0 {
				e = a
			} else {
				e = c
			}
			c = e
			a = a + 32
			continue
			break
		}
	}
	m.G0 = d + 16
	return f
}
func Fn34308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn34311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u((c-d)>>2) < u(l2) {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = *I(p.Add(a, u(l1)))
		b = base.B2i32(u(l3) < 100) & base.B2i32(u(l2) <= u((e-f)>>2))
	}
	return b
}
func Fn34317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*I(p.Add(a, v(u(l0))+8)) = 0
	b = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	e = base.I32_div_s(c-b, i(20))
	Fn34318(m, l0, b, c, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn34327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30512(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn34361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l3
	a = d
a:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return b
	}
	f = Fn32817(m, a, l1, l2, b, l4)
	c = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		a = a + 20
		goto a
	}
	return 0
}
func Fn34389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l3
	a = d
a:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return b
	}
	f = Fn33077(m, a, l1, l2, b, l4)
	c = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		a = a + 20
		goto a
	}
	return 0
}
func Fn34474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, c, k, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch e {
	case 0:
		goto a
	case 1:
		goto b
	default:
		d = 0
	}
c:
	return d
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < b {
		goto d
	}
	c = l1 + 4
e:
	k = Fn33437(m, c, l2, l3, l4)
	a = m.M
	d = k
	goto c
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = Fn33434(m, f+g*44, l2, l3, l4)
	a = m.M
	return h
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	c = j + b*24
	goto e
}
func Fn34478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn34480(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn34481(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn34503(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(f, v(u(l1))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn34504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn34515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 44)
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
func Fn34517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn34521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, d, g, h, c, j, k i
	_ = j
	e = Fn9012(m, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = e
	d = 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = m.G0
	c = h - d
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	j = Fn34526(m, e+d, c+12, c+11)
	a = m.M
	m.G0 = c + d
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	return
}
func Fn34528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_, _ = c, d
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = Fn34508(m, l1+40)
	a = m.M
	d = Fn31349(m, l1+28)
	a = m.M
a:
	Fn9018(m, l1, 52)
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
func Fn34534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 36)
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
func Fn34535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn34538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn34539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn34621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch c {
	case 0:
		goto a
	case 1:
		goto b
	default:
		b = 0
	}
c:
	return b
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = Fn33435(m, g+h*44, l2, l3, l4)
	a = m.M
	b = j
	goto c
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = Fn33434(m, d+e*44, l2, l3, l4)
	a = m.M
	return f
}
func Fn34624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn34626(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn34627(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn34649(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(f, v(u(l1))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn34650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn34661(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 44)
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
func Fn34663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, n, o, c, k, l, q i
	b = l2
	d = l3
	for {
		if b == 0 {
			break
		}
		e = b + 16
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if f == g {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if h == j {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				c = base.B2i32(n < o)
			} else {
				c = base.B2i32(h < j)
			}
		} else {
			c = base.B2i32(f < g)
		}
		if c != 0 {
			k = d
		} else {
			k = b
		}
		if c != 0 {
			l = 4
		} else {
			l = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
		b = q
		d = k
		continue
		break
	}
	return d
}
func Fn34667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, d, g, h, c, j, k i
	_ = j
	e = Fn9012(m, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = e
	d = 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = m.G0
	c = h - d
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	j = Fn34672(m, e+d, c+12, c+11)
	a = m.M
	m.G0 = c + d
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	return
}
func Fn34674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_, _ = c, d
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = Fn34654(m, l1+40)
	a = m.M
	d = Fn31349(m, l1+28)
	a = m.M
a:
	Fn9018(m, l1, 52)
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
func Fn34680(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if c != 1 {
		goto b
	}
	b = l1 + 24
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31411(m, b, d)
	a = m.M
a:
	Fn9018(m, l1, 36)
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
func Fn34681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, l, g, h, n, o, q, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = k
	c = d
c:
	if b == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = base.B2i32(f < e)
	if f < e {
		goto e
	}
	g = b
f:
	if f < e {
		goto g
	}
	h = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	b = n
	c = g
	goto c
a:
	return j
b:
	j = d
	goto a
d:
	if c == d {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		j = c
		goto a
	}
	goto b
e:
	g = c
	goto f
g:
	h = 4
	goto h
}
func Fn34684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn34685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, a, c, d, h, f, g, j i
	_ = h
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = l2
	c = l3
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(e, base.MemoryEA(m, v(u(a)), 16, 4)))
		h = base.B2i32(d < b)
		if d < b {
			f = c
		} else {
			f = a
		}
		if d < b {
			g = 4
		} else {
			g = 0
		}
		j = *I(p.Add(e, base.MemoryEA(m, v(u(a+g)), 0, 4)))
		a = j
		c = f
		continue
		break
	}
	return c
}
func Fn34756(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30509(m, l0, l1)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn34808(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30459(m, l0, l1)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn34818(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30512(m, l0, l1)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn34829(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30455(m, l0, l1)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn34839(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30508(m, l0, l1)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn34964(m *base.Module, l0 int32, l1 int32) {
	d := m.M
	var c, a, b i
	c = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = l1 + 4
	b = c - a
	if c == a {
	} else {
		if b == 0 {
		} else {
			base.MemoryCopy(m, l1, a, b)
		}
	}
	*I(p.Add(d, v(u(l0))+4)) = l1 + b
	return
}
func Fn35085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn30456(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn35112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var e, a, b, f, d i
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = l1
	b = e
	for {
		if a == l2 {
			break
		}
		f = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
		*I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4))) = f
		d = 4
		a = a + d
		b = b + d
		continue
		break
	}
	*I(p.Add(c, v(u(l0))+4)) = b
	return
}
func Fn35133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, g, h, l i
	var n, o j
	k = m.G0
	d = k - 16
	m.G0 = d
	e = d + 8
	b = l0
	c = l2
	for {
		if b == l1 {
			break
		}
		f = 16
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = n
		g = 8
		o = *J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = o
		h = 24
		b = b + h
		c = c + h
		continue
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	*I(p.Add(a, u(e))) = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	m.G0 = d + 16
	return l
}
func Fn35135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, e, b, c, f, g, h, l i
	var n, o j
	k = m.G0
	d = k - 16
	m.G0 = d
	e = d + 8
	b = l0
	c = l2
	for {
		if b == l1 {
			break
		}
		f = 16
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = n
		g = 8
		o = *J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = o
		h = 24
		b = b + h
		c = c + h
		continue
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	*I(p.Add(a, u(e))) = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	m.G0 = d + 16
	return l
}
func Fn35438(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	c = *I(p.Add(a, v(u(l0))+196))
	d = *I(p.Add(a, v(u(l0))+200))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+32))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn35453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, c, k, A, l, C, n, E, F, G, o, q, r, s, t, g i
	var w i
	var H, I, J, x, y, f, h, e, j d
	z = m.G0
	c = z - 32
	m.G0 = c
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = H
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = I
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = J
	k = c + 24
	A = Fn29370(m, c+16, k)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(A)
	l = Fn29370(m, c+8, k)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(l)
	C = i(*B(p.Add(a, u(l4))))
	n = l & C
	if n != 1 {
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_le(y, f) == 0 {
		goto c
	}
	if base.F64_ge(x, f) != 0 {
		goto d
	}
c:
	if base.F64_ge(y, f) == 0 {
		goto a
	}
	if base.F64_le(x, f) == 0 {
		goto a
	}
d:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))) = b(E)
a:
	m.G0 = c + 32
	if n != 0 {
		w = 0
		goto e
	}
	F = i(*B(p.Add(a, u(l4))))
	G = i(*B(p.Add(a, u(l5))))
	h = *D(p.Add(a, v(u(l2))+8))
	e = *D(p.Add(a, u(l0)))
	if F == 0 {
		goto f
	}
	if base.F64_gt(h, e) != 0 {
		goto g
	}
	o = -1
h:
	g = o
b:
	w = g
e:
	return w
f:
	j = *D(p.Add(a, v(u(l1))+8))
	if G == 0 {
		goto i
	}
	if base.F64_gt(j, e) != 0 {
		goto j
	}
	q = 1
k:
	g = q
	goto b
g:
	o = 1
	goto h
i:
	if base.F64_lt(j, e) == 0 {
		goto l
	}
	if base.F64_gt(h, e) != 0 {
		t = 2
		goto m
	}
l:
	if base.F64_lt(h, e) != 0 {
		goto n
	}
	r = 0
o:
	if base.F64_gt(j, e) != 0 {
		goto p
	}
	s = 0
q:
	t = s
m:
	g = t
	goto b
j:
	q = -1
	goto k
n:
	r = -2
	goto o
p:
	s = r
	goto q
}
func Fn35474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, d i
	var c j
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*J(p.Add(b, v(u(a))+8)) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = c
	*J(p.Add(b, v(u(a))+32)) = c
	d = 10841320
	*I(p.Add(b, u(a))) = d
	*I(p.Add(b, v(u(a))+24)) = d
	Fn32172(m, l2, a, f)
	b = m.M
	Fn30850(m, l1, a)
	b = m.M
	Fn30851(m, l1, a)
	b = m.M
	m.G0 = a + 48
	return
}
func Fn35519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, c, f i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a = d
a:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if a != e {
		goto b
	}
	return -1
c:
	return c
b:
	c = Fn35449(m, l0, a, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if c < 0 {
		a = a + 44
		goto a
	}
	goto c
d:
	return 0
}
func Fn35520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, e, f, g, h, a i
	b = 0
	c = Fn35521(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn35522(m, l0, l1, l2)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		a = b
		goto b
	}
	g = Fn35522(m, l1, l0, l2)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = g ^ 1
b:
	return a
a:
	return 0
}
func Fn35609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = Fn35611(m, a, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f != 0 {
		a = a + 20
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn35623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, e, f, g, h, a i
	b = 0
	c = Fn35624(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn35625(m, l0, l1, l2)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		a = b
		goto b
	}
	g = Fn35626(m, l1, l0, l2)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = g ^ 1
b:
	return a
a:
	return 0
}
func Fn35661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, d i
	var c j
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*J(p.Add(b, v(u(a))+8)) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = c
	*J(p.Add(b, v(u(a))+32)) = c
	d = 10841320
	*I(p.Add(b, u(a))) = d
	*I(p.Add(b, v(u(a))+24)) = d
	Fn32172(m, l2, a, f)
	b = m.M
	Fn30850(m, l1, a)
	b = m.M
	Fn30851(m, l1, a)
	b = m.M
	m.G0 = a + 48
	return
}
func Fn35690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = Fn35692(m, a, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f != 0 {
		a = a + 20
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn35704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, e, f, g, h, a i
	b = 0
	c = Fn35705(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn35706(m, l0, l1, l2)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		a = b
		goto b
	}
	g = Fn35706(m, l1, l0, l2)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = g ^ 1
b:
	return a
a:
	return 0
}
func Fn35831(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	c = *I(p.Add(a, v(u(l0))+220))
	d = *I(p.Add(a, v(u(l0))+224))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+56))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn35848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 48
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn34124(m, a, l2, d)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32894(m, l1, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
}
func Fn35892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, e, f, g, h, a i
	b = 0
	c = Fn35893(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn35894(m, l0, l1, l2)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		a = b
		goto b
	}
	g = Fn35894(m, l1, l0, l2)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = g ^ 1
b:
	return a
a:
	return 0
}
func Fn35948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = Fn35950(m, a, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f != 0 {
		a = a + 20
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn35962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, e, f, g, h, a i
	b = 0
	c = Fn35963(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn35964(m, l0, l1, l2)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		a = b
		goto b
	}
	g = Fn35965(m, l1, l0, l2)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = g ^ 1
b:
	return a
a:
	return 0
}
func Fn36000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 48
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn34124(m, a, l2, d)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32894(m, l1, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
}
func Fn36030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = Fn36032(m, a, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f != 0 {
		a = a + 20
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn36044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, e, f, g, h, a i
	b = 0
	c = Fn36045(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn36046(m, l0, l1, l2)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		a = b
		goto b
	}
	g = Fn36046(m, l1, l0, l2)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = g ^ 1
b:
	return a
a:
	return 0
}
func Fn36065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, g i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(b, v(u(l0))+4))
	a = d
a:
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = Fn35309(m, a, l1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f != 0 {
		a = a + 24
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn36066(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, g i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(b, v(u(l0))+4))
	a = d
a:
	e = base.B2i32(a == c)
	if a == c {
		goto b
	}
	f = Fn35311(m, a, l1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f != 0 {
		a = a + 24
		goto a
	}
b:
	return e
c:
	return 0
}
func Fn36100(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn36121(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn36128(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn36147(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn36169(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn36176(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn36213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn36215(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn36216(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn36224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, g, d, e, a, h i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, u(l0)))
	g = base.I32_div_s(f-c, i(80))
	d = l2
	for {
		e = d + 1
		if u(e) < u(g) {
			a = e
		} else {
			a = 0
		}
		h = *I(p.Add(b, base.MemoryEA(m, v(u(c+a*80)), 56, 4)))
		if h != l1 {
			d = a
			continue
		}
		break
		break
	}
	return a
}
func Fn36259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, d, e, r, b, c, f, g, h, k, l, n, o, s i
	var t, w, x, y, z, A, B, C j
	q = base.I32_div_s(l1-l0, i(80))
	d = l1
	e = q
	for {
		if 1 < e {
			r = m.G0
			b = r - 80
			m.G0 = b
			if e < 2 {
			} else {
				t = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = t
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = w
				base.MemoryCopy(m, b+8, l0+24, i(52))
				c = Fn36261(m, l0, l2, e)
				a = m.M
				f = c + 8
				g = b + 64
				if c != d+-80 {
					h = d + -72
					z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = z
					k = d + -64
					A = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = A
					l = d + -56
					base.MemoryCopy(m, c+24, l, i(52))
					B = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
					*J(p.Add(a, u(k))) = B
					C = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
					*J(p.Add(a, u(h))) = C
					base.MemoryCopy(m, l, b+8, i(52))
					n = 80
					o = c + n
					s = base.I32_div_s(o-l0, n)
					Fn36262(m, l0, o, l2, s)
					a = m.M
				} else {
					x = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = x
					y = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = y
					base.MemoryCopy(m, c+24, b+8, i(52))
				}
			}
			m.G0 = b + 80
			d = d + -80
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn36301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, k, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch e {
	case 0:
		goto a
	case 1:
		goto b
	default:
		d = 0
	}
c:
	return d
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = Fn31493(m, h+j*44, l2, l3, l4)
	a = m.M
	d = k
	goto c
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < b {
		goto d
	}
	c = l0 + 4
e:
	g = Fn31495(m, c, l2, l3, l4)
	a = m.M
	return g
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = f + b*24
	goto e
}
func Fn36304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn36306(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn36307(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn36345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn36347(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn36348(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn36387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn36389(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn36390(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn36398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, g, d, e, a, h i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(b, u(l0)))
	g = base.I32_div_s(f-c, i(80))
	d = l2
	for {
		e = d + 1
		if u(e) < u(g) {
			a = e
		} else {
			a = 0
		}
		h = *I(p.Add(b, base.MemoryEA(m, v(u(c+a*80)), 56, 4)))
		if h != l1 {
			d = a
			continue
		}
		break
		break
	}
	return a
}
func Fn36433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var c, b, a, d i
	c = base.I32_div_s(l1-l0, i(80))
	b = l1
	a = c
a:
	if !(1 < a) {
		return
	}
	Fn36434(m, l0, b, l2, a)
	d = m.ExcPending
	if d == 0 {
		b = b + -80
		a = a + -1
		goto a
	}
	return
}
func Fn36475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, k, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch e {
	case 0:
		goto a
	case 1:
		goto b
	default:
		d = 0
	}
c:
	return d
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = Fn33434(m, h+j*44, l2, l3, l4)
	a = m.M
	d = k
	goto c
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if -1 < b {
		goto d
	}
	c = l0 + 4
e:
	g = Fn33436(m, c, l2, l3, l4)
	a = m.M
	return g
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = f + b*24
	goto e
}
func Fn36478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn36480(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn36481(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn36519(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, e, s, c, k, f, t, g, b, h, w, l, x, n, y i
	var o, q, z i
	var A, B, C, D, E, F, G, H j
	r = base.I32_div_s(l1-l0, i(20))
	d = l1
	e = r
	for {
		if 1 < e {
			s = m.G0
			c = s - 32
			m.G0 = c
			if e < 2 {
			} else {
				k = 16
				f = c + 24
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
				g = c + k
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = A
				B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
				b = Fn36521(m, l0, l2, e)
				a = m.M
				h = d + -20
				if b != h {
					E = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = E
					l = d + -4
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = x
					n = d + -12
					F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = F
					G = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, u(h))) = G
					H = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = H
					y = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(l))) = y
					o = 20
					q = b + o
					z = base.I32_div_s(q-l0, o)
					Fn36522(m, l0, q, l2, z)
					a = m.M
				} else {
					C = *J(p.Add(a, v(u(c))+8))
					*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
					w = *I(p.Add(a, u(f)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = w
					D = *J(p.Add(a, u(g)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = D
				}
			}
			m.G0 = c + 32
			d = d + -20
			e = e + -1
			continue
		}
		break
		break
	}
	return
}
func Fn36640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	e = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(e)
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+80)) = -1
	f = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if f&4096 != 0 {
		d = c
	} else {
		d = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = d
	return 0
}
func Fn36714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	var d j
	a = Fn23550(m, l0, l1, l2, l3, l4, 1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 10278700
	d = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8)))
	*J(p.Add(b, v(u(a))+16)) = d&-497 | 64
	return a
}
func Fn36716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	var d j
	a = Fn23550(m, l0, l1, l2, l3, l4, 1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 10278476
	d = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8)))
	*J(p.Add(b, v(u(a))+16)) = d&-497 | 32
	return a
}
func Fn36730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	var d j
	a = Fn23621(m, l0, l1, l2, l3, l4, 1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 10279056
	d = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8)))
	*J(p.Add(b, v(u(a))+16)) = d&-497 | 96
	return a
}
func Fn36754(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	Fn37050(m, l0, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, c, e-c)
	a = m.M
a:
	return l0
b:
	return 0
}
func Fn36757(m *base.Module, l0 int32) int32 {
	a := m.M
	var e j
	var b, f, c, d i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = e | 2199023255552
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		c = -1
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		c = f
	}
	if b != 0 {
		d = 0
	} else {
		d = -1
	}
	return base.B2i32(c == d)
}
func Fn36760(m *base.Module, l0 int32) int32 {
	a := m.M
	var e j
	var b, f, c, d i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = e | 2199023255552
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		c = -1
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		c = f
	}
	if b != 0 {
		d = 0
	} else {
		d = -1
	}
	return base.B2i32(c == d)
}
func Fn36850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r i
	d = Fn36686(m, l0, l1, 0, 1, 255)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if d != 0 {
	} else {
		f = m.G1
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1752, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = h
		j = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(j)
		k = *I(p.Add(a, v(u(l0))+44))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 88, 4)))
		c = l * 15
		*I(p.Add(a, v(u(l0))+80)) = c
		if 65535 < u(c) {
			if 16777215 < u(c) {
				q = 251
				*B(p.Add(a, v(u(l0))+98)) = b(q)
			} else {
				o = 250
				*B(p.Add(a, v(u(l0))+98)) = b(o)
			}
		} else {
			n = 15
			*B(p.Add(a, v(u(l0))+98)) = b(n)
		}
		r = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(r)
	}
	return d
}
func Fn36990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, e, g, h, j, b, k, c, f, d, l, r, s, n, o i
	q = m.G0
	e = q - 16
	m.G0 = e
	g = e + 15
	h = e + 14
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = l1
	k = l2
	c = (l2 - l1) >> 2
a:
	if c != 0 {
		goto c
	}
	n = b
	o = b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = o
	*I(p.Add(a, u(l0))) = n
	m.G0 = e + 16
	return
b:
	r = Fn36992(m, b, d, l3, g, h)
	a = m.M
	s = Fn36993(m, d+4, k, l3, g, h)
	a = m.M
	n = r
	o = s
	goto d
c:
	f = i(u(c) >> 1)
	d = b + f<<2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if !(u(j) <= u(l)) {
		b = d + 4
		c = c + (f ^ -1)
		goto a
	}
	if u(j) < u(l) {
		k = d
		c = f
		goto a
	}
	goto b
	goto b
}
func Fn36995(m *base.Module, l0 int32) int32 {
	a := m.M
	var e j
	var b, f, c, d i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = e | 2199023255552
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		c = -1
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		c = f
	}
	if b != 0 {
		d = 0
	} else {
		d = -1
	}
	return base.B2i32(c == d)
}
func Fn37153(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, g, b, h, j, f i
	var k, l d
	if l0 == l1 {
		return l1
	}
	a = l0 + 24
a:
	if a == l1 {
		goto b
	}
	e = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	k = *D(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8)))
	*D(p.Add(c, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	l = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(c, u(b))) = l
	h = Fn29370(m, b+8, b)
	c = m.M
	if h == e {
		f = e
		goto c
	}
	j = Fn29440(m, a, l0)
	c = m.M
	f = j
c:
	m.G0 = b + 16
	if f != 0 {
		a = a + 24
		goto a
	}
b:
	return a
}
func Fn37168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	b = d
	for {
		if b != c {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			f = Fn37172(m, e)
			a = m.M
			Fn30839(m, l0, f)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn37170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37180(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37181(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37182(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37181(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(144))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 144
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				c = Fn37248(m, l0, l2, a)
				e = d + -144
				if c != e {
					base.MemoryCopy(m, c, e, i(144))
					base.MemoryCopy(m, e, b, i(144))
					f = 144
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn37249(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(144))
				}
			}
			m.G0 = b + 144
			d = d + -144
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn37266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(144))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 144
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				c = Fn37268(m, l0, l2, a)
				e = d + -144
				if c != e {
					base.MemoryCopy(m, c, e, i(144))
					base.MemoryCopy(m, e, b, i(144))
					f = 144
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn37269(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(144))
				}
			}
			m.G0 = b + 144
			d = d + -144
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn37309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	b = d
	for {
		if b != c {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			f = Fn37312(m, e)
			a = m.M
			Fn30839(m, l0, f)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn37311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37319(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37320(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37321(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37320(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	b = d
	for {
		if b != c {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			f = Fn37341(m, e)
			a = m.M
			Fn30839(m, l0, f)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn37330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37350(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37351(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37352(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37351(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37374(m *base.Module, l0 int32, l1 int32) int32 {
	var a, e, c, b, d, f i
	if l0 == l1 {
		return l1
	}
	a = l0 + 24
a:
	if a == l1 {
		goto b
	}
	e = m.G0
	c = 32
	b = e - c
	m.G0 = b
	d = b + 16
	Fn29839(m, a, d)
	Fn29839(m, l0, b)
	f = Fn29840(m, d, b)
	m.G0 = b + c
	if f != 0 {
		a = a + 24
		goto a
	}
b:
	return a
}
func Fn37391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn37101(m, l2, l0, e)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn37393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37403(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37404(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37405(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37404(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn37081(m, l2, l0, e)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn37462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37470(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37471(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37472(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37471(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn37094(m, l2, l0, e)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn37481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37501(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37502(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if u(c-d) < 64 {
		b = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	b = base.B2i32(u(l3) < 100) & base.B2i32(60 < u(e-f))
a:
	if b == 0 {
		goto b
	}
	g = Fn37503(m, l0, l1, l2, l3+1, l4, l5, l6, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	j = Fn37502(m, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
c:
	return 0
}
func Fn37535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d, e i
	a = l0
a:
	if a == l1 {
		goto b
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	a = a + 24
	goto a
b:
	return l2
c:
	return 0
}
func Fn37536(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, c, o, e, f, q, b, r, s, g, h i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if l != 2 {
		h = 0
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		e = o + -24
		f = 0
		q = m.G0
		b = q - 16
		m.G0 = b
		t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
		w = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		*D(p.Add(a, u(b))) = w
		r = Fn29370(m, b+8, b)
		a = m.M
		if r == f {
			g = f
		} else {
			s = Fn29440(m, c, e)
			a = m.M
			g = s
		}
		m.G0 = b + 16
		h = g
	}
	return h
}
func Fn37550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, e, c, f i
	var h, j, k, l d
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	e = b + 8
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(c))) = base.F64_sub(h, j)
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = base.F64_sub(k, l)
	m.G0 = b + 16
	return
}
func Fn37551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, e, c, f i
	var h, j, k, l d
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	e = b + 8
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(c))) = base.F64_mul(h, j)
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	l = *D(p.Add(a, u(f)))
	*D(p.Add(a, v(u(c))+8)) = base.F64_mul(k, l)
	m.G0 = b + 16
	return
}
func Fn37552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, e, c, f i
	var h, j, k, l d
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	e = b + 8
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(c))) = base.F64_add(h, j)
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = base.F64_add(k, l)
	m.G0 = b + 16
	return
}
func Fn37564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d, e i
	a = l0
a:
	if a == l1 {
		goto b
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	a = a + 24
	goto a
b:
	return l2
c:
	return 0
}
func Fn37570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn37571(m, a+8, l0, l1, l2)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	m.G0 = a + 16
	return e
}
func Fn38139(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38141(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38142(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38164(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38165(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, g, b, h, y, j, f, z, k, c, l, A, n, o, B, q i
	var e, r, C, s, t, w i
	var E, F, G, H, I, K d
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	h = b + 24
	E = Fn38177(m, l0, l1, l2, h)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = E
	*J(p.Add(a, v(u(b))+8)) = 0
	y = Fn29574(m, b+16, b+8, h)
	a = m.M
	F = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + g
	if base.F64_gt(F, d(0)) != 0 {
		j = 1
	} else {
		j = -1
	}
	if y != 0 {
		f = 0
	} else {
		f = j
	}
	z = m.G0
	k = 32
	c = z - k
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	l = c + 24
	G = Fn38177(m, l0, l1, l5, l)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = G
	*J(p.Add(a, v(u(c))+8)) = 0
	A = Fn29574(m, c+16, c+8, l)
	a = m.M
	H = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + k
	if base.F64_gt(H, d(0)) != 0 {
		n = 1
	} else {
		n = -1
	}
	if A != 0 {
		o = 0
	} else {
		o = n
	}
	if f*o == -1 {
		w = f
	} else {
		B = m.G0
		q = 32
		e = B - q
		m.G0 = e
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
		r = e + 24
		I = Fn29585(m, l4, l5, l2, r)
		a = m.M
		*D(p.Add(a, v(u(e))+16)) = I
		*J(p.Add(a, v(u(e))+8)) = 0
		C = Fn29574(m, e+16, e+8, r)
		a = m.M
		K = *D(p.Add(a, v(u(e))+16))
		m.G0 = e + q
		if base.F64_gt(K, d(0)) != 0 {
			s = 1
		} else {
			s = -1
		}
		if C != 0 {
			t = 0
		} else {
			t = s
		}
		w = t
	}
	return base.B2i32(w == -1)
}
func Fn38173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, g, b, h, y, j, f, z, k, c, l, A, n, o, B, q i
	var e, r, C, s, t, w i
	var E, F, G, H, I, K d
	x = m.G0
	g = 32
	b = x - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	h = b + 24
	E = Fn38177(m, l0, l1, l2, h)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = E
	*J(p.Add(a, v(u(b))+8)) = 0
	y = Fn29574(m, b+16, b+8, h)
	a = m.M
	F = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + g
	if base.F64_gt(F, d(0)) != 0 {
		j = 1
	} else {
		j = -1
	}
	if y != 0 {
		f = 0
	} else {
		f = j
	}
	z = m.G0
	k = 32
	c = z - k
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	l = c + 24
	G = Fn38177(m, l0, l1, l5, l)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = G
	*J(p.Add(a, v(u(c))+8)) = 0
	A = Fn29574(m, c+16, c+8, l)
	a = m.M
	H = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + k
	if base.F64_gt(H, d(0)) != 0 {
		n = 1
	} else {
		n = -1
	}
	if A != 0 {
		o = 0
	} else {
		o = n
	}
	if f*o == -1 {
		w = f
	} else {
		B = m.G0
		q = 32
		e = B - q
		m.G0 = e
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
		r = e + 24
		I = Fn38180(m, l4, l5, l2, r)
		a = m.M
		*D(p.Add(a, v(u(e))+16)) = I
		*J(p.Add(a, v(u(e))+8)) = 0
		C = Fn29574(m, e+16, e+8, r)
		a = m.M
		K = *D(p.Add(a, v(u(e))+16))
		m.G0 = e + q
		if base.F64_gt(K, d(0)) != 0 {
			s = 1
		} else {
			s = -1
		}
		if C != 0 {
			t = 0
		} else {
			t = s
		}
		w = t
	}
	return base.B2i32(w == -1)
}
func Fn38194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38196(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38197(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38215(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38216(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if c != 1 {
	} else {
		Fn38230(m, l1)
		a = m.M
		Fn37907(m, l1)
		a = m.M
		d = 0
		*B(p.Add(a, v(u(l0))+13)) = b(d)
	}
	e = i(*B(p.Add(a, v(u(l0))+12)))
	if e != 1 {
	} else {
		Fn38299(m, l1)
		a = m.M
		Fn37905(m, l1)
		a = m.M
		Fn37992(m, l1)
		a = m.M
		f = 0
		*B(p.Add(a, v(u(l0))+12)) = b(f)
	}
	return
}
func Fn38279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if c != 1 {
	} else {
		Fn37992(m, l1)
		a = m.M
		Fn37919(m, l1)
		a = m.M
		d = 0
		*B(p.Add(a, v(u(l0))+13)) = b(d)
	}
	e = i(*B(p.Add(a, v(u(l0))+12)))
	if e != 1 {
	} else {
		Fn38299(m, l1)
		a = m.M
		Fn38103(m, l1)
		a = m.M
		Fn38230(m, l1)
		a = m.M
		f = 0
		*B(p.Add(a, v(u(l0))+12)) = b(f)
	}
	return
}
func Fn38446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38448(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38449(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38471(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38472(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38498(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38499(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38517(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38518(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if c != 1 {
	} else {
		Fn38230(m, l1)
		a = m.M
		Fn37907(m, l1)
		a = m.M
		d = 0
		*B(p.Add(a, v(u(l0))+13)) = b(d)
	}
	e = i(*B(p.Add(a, v(u(l0))+12)))
	if e != 1 {
	} else {
		Fn38299(m, l1)
		a = m.M
		Fn37905(m, l1)
		a = m.M
		Fn37992(m, l1)
		a = m.M
		f = 0
		*B(p.Add(a, v(u(l0))+12)) = b(f)
	}
	return
}
func Fn38593(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if c != 1 {
	} else {
		Fn37992(m, l1)
		a = m.M
		Fn37919(m, l1)
		a = m.M
		d = 0
		*B(p.Add(a, v(u(l0))+13)) = b(d)
	}
	e = i(*B(p.Add(a, v(u(l0))+12)))
	if e != 1 {
	} else {
		Fn38299(m, l1)
		a = m.M
		Fn38103(m, l1)
		a = m.M
		Fn38230(m, l1)
		a = m.M
		f = 0
		*B(p.Add(a, v(u(l0))+12)) = b(f)
	}
	return
}
func Fn38731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38733(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38734(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38755(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38756(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38776(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38777(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38795(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38796(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn38832(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38833(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38976(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38977(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn38996(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn38998(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn38999(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn39017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn39019(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn39020(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn39036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(168))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 176
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				c = Fn39038(m, l0, l2, a)
				e = d + -168
				if c != e {
					base.MemoryCopy(m, c, e, i(164))
					base.MemoryCopy(m, e, b+8, i(164))
					f = 168
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn39039(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b+8, i(164))
				}
			}
			m.G0 = b + 176
			d = d + -168
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn39080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn39082(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn39083(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn39242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, e, f, j, c, k, l, g i
	var n, o d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = h
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b == e {
		goto b
	}
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, u(c))) = o
	k = Fn29370(m, c+8, c)
	a = m.M
	if k == f {
		g = f
		goto c
	}
	l = Fn29440(m, l0, b)
	a = m.M
	g = l
c:
	m.G0 = c + 16
	if g == 0 {
		b = b + 24
		goto a
	}
b:
	return base.B2i32(b != e)
}
func Fn39253(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, d, h, e, b, f, j i
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a = g
a:
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if a == d {
		goto b
	}
	h = m.G0
	e = 32
	b = h - e
	m.G0 = b
	f = b + 16
	Fn29839(m, l0, f)
	c = m.M
	Fn29839(m, a, b)
	c = m.M
	j = Fn29840(m, f, b)
	c = m.M
	m.G0 = b + e
	if j == 0 {
		a = a + 24
		goto a
	}
b:
	return base.B2i32(a != d)
}
func Fn39267(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, f, a, g, h, b, e, j i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(c, v(u(l0))+4))
	a = f
a:
	g = base.B2i32(a == d)
	if a == d {
		goto b
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = h
c:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b == e {
		goto d
	}
	j = Fn29296(m, a, b)
	c = m.M
	if j == 0 {
		b = b + 24
		goto c
	}
d:
	if b != e {
		a = a + 24
		goto a
	}
b:
	return g
}
func Fn39317(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, f, a, g, h, b, e, j i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(c, v(u(l0))+4))
	a = f
a:
	g = base.B2i32(a == d)
	if a == d {
		goto b
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = h
c:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b == e {
		goto d
	}
	j = Fn29294(m, a, b)
	c = m.M
	if j == 0 {
		b = b + 24
		goto c
	}
d:
	if b != e {
		a = a + 24
		goto a
	}
b:
	return g
}
func Fn39368(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d, f i
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	a = 255
	e = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	d = 70
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 5, 1))))
	return (base.B2i32(c == 84) | base.B2i32(u((c+-48)&a) < 10)) & base.B2i32(e&a == d) & base.B2i32(f&a == d)
}
func Fn39650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn29964(m, l0, e+24)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn39684(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	c = *I(p.Add(a, v(u(l0))+220))
	d = *I(p.Add(a, v(u(l0))+224))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+56))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn39687(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	c = *I(p.Add(a, v(u(l0))+220))
	d = *I(p.Add(a, v(u(l0))+224))
	if c|d != 0 {
		return base.B2i32(b == 1)
	}
	e = *I(p.Add(a, v(u(l0))+56))
	if e != 2 {
		return base.B2i32(b == 0)
	}
	return base.B2i32(b != -1)
}
func Fn39712(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn39714(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn39715(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn39731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, d, a, j, b, c, e, f, g, k i
	h = base.I32_div_s(l1-l0, i(160))
	d = l1
	a = h
	for {
		if 1 < a {
			j = m.G0
			b = j - 160
			m.G0 = b
			if a < 2 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				c = Fn39733(m, l0, l2, a)
				e = d + -160
				if c != e {
					base.MemoryCopy(m, c, e, i(160))
					base.MemoryCopy(m, e, b, i(160))
					f = 160
					g = c + f
					k = base.I32_div_s(g-l0, f)
					Fn39734(m, l0, g, l2, k)
				} else {
					base.MemoryCopy(m, c, b, i(160))
				}
			}
			m.G0 = b + 160
			d = d + -160
			a = a + -1
			continue
		}
		break
		break
	}
	return
}
func Fn39871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, K, f, g, L, N, h, k, O, P, b, Q, l, n, o, q i
	var R, r, s, S, T, t, w, U, V, c, W, x, y, z, A, X i
	var B, C, Y, Z, D, E, aa, ab, d, ac, F, G, H i
	var ad, ae, af, ag, ah, ai j
	e = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch K {
	case 0:
		f = l0
		goto b
	case 1:
		goto e
	default:
		q = e
	}
f:
	if q == 0 {
		goto a
	}
	R = *I(p.Add(a, u(l2)))
	switch R {
	case 0:
		r = l0
		goto c
	case 1:
		goto g
	default:
		A = 0
	}
h:
	if A == 0 {
		goto a
	}
	X = *I(p.Add(a, u(l2)))
	switch X {
	case 0:
		B = l0
		goto d
	case 1:
		goto i
	default:
	}
a:
	return
b:
	g = 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = L + N*28
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	b = 24
	Q = base.I32_div_s(P-k, b)
	l = Q + -1
	n = base.I32_rem_s(O+e, l)
	o = k + n>>31&l*b + n*b
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(o+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = ae
	q = 1
	goto f
e:
	f = l1
	goto b
c:
	s = 16
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	t = S + T*28
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	c = 24
	W = base.I32_div_s(V-w, c)
	x = W + -1
	y = base.I32_rem_s(U+1, x)
	z = w + y>>31&x*c + y*c
	af = *J(p.Add(a, base.MemoryEA(m, v(u(z+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+s)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = ag
	A = 1
	goto h
g:
	r = l1
	goto c
d:
	C = 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	D = Y + Z*28
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	d = 24
	ac = base.I32_div_s(ab-E, d)
	F = ac + -1
	G = base.I32_rem_s(aa+2, F)
	H = E + G>>31&F*d + G*d
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(H+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+C)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(H+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8))) = ai
	goto a
i:
	B = l1
	goto d
}
func Fn39888(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	Fn39891(m, l0, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, c, e-c)
	a = m.M
a:
	return l0
b:
	return 0
}
func Fn39910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	b = e
	for {
		if b != d {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = f + 24
			Fn30850(m, l0, c)
			a = m.M
			Fn30851(m, l0, c)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn39960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, c, e, b, f i
	var k, l, n, o, q, r, s, t d
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch h + -3 {
	case 0, 2:
		f = g
	default:
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 1))))
		if j != 1 {
			f = g
		} else {
			c = l1 + 120
			e = 1
			k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
			l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			if base.F64_lt(k, l) != 0 {
				b = e
			} else {
				n = *D(p.Add(a, v(u(l0))+8))
				o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
				if base.F64_gt(n, o) != 0 {
					b = e
				} else {
					q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
					r = *D(p.Add(a, v(u(c))+16))
					if base.F64_lt(q, r) != 0 {
						b = e
					} else {
						s = *D(p.Add(a, v(u(l0))+16))
						t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
						if base.F64_gt(s, t) != 0 {
							b = e
						} else {
							b = 0
						}
					}
				}
			}
			f = b ^ 1
		}
	}
	return f
}
func Fn40004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	b = e
	for {
		if b != d {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = f + 32
			Fn30850(m, l0, c)
			a = m.M
			Fn30851(m, l0, c)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn40069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	b = e
	for {
		if b != d {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = f + 16
			Fn30850(m, l0, c)
			a = m.M
			Fn30851(m, l0, c)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn40082(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = m.G0
	b = d - 16
	m.G0 = b
	a = l0
a:
	e = base.B2i32(a == l1)
	if a == l1 {
		goto b
	}
	f = *I(p.Add(c, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	g = *I(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 4)))
	if f == g {
		a = a + 20
		goto a
	}
b:
	m.G0 = b + 16
	return e
}
func Fn40113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, K, f, g, L, N, h, k, O, P, b, Q, l, n, o, q i
	var R, r, s, S, T, t, w, U, V, c, W, x, y, z, A, X i
	var B, C, Y, Z, D, E, aa, ab, d, ac, F, G, H i
	var ad, ae, af, ag, ah, ai j
	e = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch K {
	case 0:
		f = l0
		goto b
	case 1:
		goto e
	default:
		q = e
	}
f:
	if q == 0 {
		goto a
	}
	R = *I(p.Add(a, u(l2)))
	switch R {
	case 0:
		r = l0
		goto c
	case 1:
		goto g
	default:
		A = 0
	}
h:
	if A == 0 {
		goto a
	}
	X = *I(p.Add(a, u(l2)))
	switch X {
	case 0:
		B = l0
		goto d
	case 1:
		goto i
	default:
	}
a:
	return
b:
	g = 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = L + N*28
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	b = 24
	Q = base.I32_div_s(P-k, b)
	l = Q + -1
	n = base.I32_rem_s(O+e, l)
	o = k + n>>31&l*b + n*b
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(o+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = ae
	q = 1
	goto f
e:
	f = l1
	goto b
c:
	s = 16
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	t = S + T*28
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	c = 24
	W = base.I32_div_s(V-w, c)
	x = W + -1
	y = base.I32_rem_s(U+1, x)
	z = w + y>>31&x*c + y*c
	af = *J(p.Add(a, base.MemoryEA(m, v(u(z+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+s)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = ag
	A = 1
	goto h
g:
	r = l1
	goto c
d:
	C = 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	D = Y + Z*28
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	d = 24
	ac = base.I32_div_s(ab-E, d)
	F = ac + -1
	G = base.I32_rem_s(aa+2, F)
	H = E + G>>31&F*d + G*d
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(H+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+C)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(H+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8))) = ai
	goto a
i:
	B = l1
	goto d
}
func Fn40127(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	Fn40131(m, l0, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, c, e-c)
	a = m.M
a:
	return l0
b:
	return 0
}
func Fn40140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, f, g, l, n, h d
	var o, b, q i
	var k j
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	o = m.G0
	b = o - 96
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = e
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = c
	*D(p.Add(a, v(u(b))+72)) = f
	*D(p.Add(a, v(u(b))+64)) = g
	Fn40141(m, b+48, c, e, f, g, l5)
	a = m.M
	q = i(*B(p.Add(a, v(u(b))+56)))
	if q != 1 {
		Fn30067(m, b+8, b+88, b+80, b+72, b+64, l5)
		a = m.M
		n = *D(p.Add(a, v(u(b))+8))
		h = n
	} else {
		l = *D(p.Add(a, v(u(b))+48))
		h = l
	}
	m.G0 = b + 96
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = k
	*D(p.Add(a, u(l0))) = h
	return
}
func Fn40144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var h, b i
	var c, e, f, j, k, l, g, n, o, q, r, s, t d
	h = m.G0
	b = h - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = Fn11986(m, e)
	a = m.M
	j = Fn11987(m, c)
	a = m.M
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	g = base.F64_sub(k, l)
	n = Fn11986(m, g)
	a = m.M
	o = Fn11986(m, c)
	a = m.M
	q = Fn11987(m, e)
	a = m.M
	r = Fn11987(m, g)
	a = m.M
	s = Fn11981(m, base.F64_mul(f, r), base.F64_sub(base.F64_mul(o, q), base.F64_mul(n, base.F64_mul(j, f))))
	a = m.M
	*D(p.Add(a, u(b))) = s
	t = *D(p.Add(a, u(b)))
	m.G0 = b + 16
	return t
}
func Fn40164(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn32894(m, l0, e+24)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn40212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, w, x, c, y, b, j, e, f i
	var k, l, n, g, o, z, q, r, s, t, A, C, E, F d
	h = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch w + -3 {
	case 0, 2:
		f = h
		goto c
	default:
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 1))))
	if x != 1 {
		f = h
		goto c
	}
	c = l1 + 120
	y = m.G0
	b = y - 16
	m.G0 = b
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, u(b))) = n
	if base.F64_lt(base.F64_sub(l, k), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	o = base.F64_sub(g, n)
	if base.F64_lt(o, d(6.283185307179586)) == 0 {
		goto a
	}
	z = Fn29993(m, b+8, b)
	a = m.M
	q = *D(p.Add(a, v(u(b))+8))
	r = base.F64_add(z, q)
	if base.F64_gt(r, l) == 0 {
		goto a
	}
	s = base.F64_add(o, base.F64_add(r, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(s, g)), d(3.141592653589793)) != 0 {
		goto d
	}
	t = s
e:
	if base.F64_lt(t, q) != 0 {
		e = 1
		goto b
	}
a:
	j = 1
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_lt(A, C) != 0 {
		e = j
		goto b
	}
	E = *D(p.Add(a, v(u(l0))+16))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if base.F64_gt(E, F) != 0 {
		e = j
		goto b
	}
	e = 0
b:
	m.G0 = b + 16
	f = e ^ 1
c:
	return f
d:
	t = g
	goto e
}
func Fn40261(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn32894(m, l0, e+32)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn40354(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e, f, g i
	d = m.G0
	b = d - 16
	m.G0 = b
	a = l0
a:
	e = base.B2i32(a == l1)
	if a == l1 {
		goto b
	}
	f = *I(p.Add(c, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	g = *I(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 4)))
	if f == g {
		a = a + 20
		goto a
	}
b:
	m.G0 = b + 16
	return e
}
func Fn40406(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b, e, f, g i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
	b = 0
a:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return b
	}
	f = Fn33130(m, a)
	c = m.M
	g = m.ExcPending
	if g == 0 {
		a = a + 44
		b = f + b
		goto a
	}
	return 0
}
func Fn40407(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b, e, f, g i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
	b = 0
a:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return b
	}
	f = Fn40439(m, a)
	c = m.M
	g = m.ExcPending
	if g == 0 {
		a = a + 44
		b = f + b
		goto a
	}
	return 0
}
func Fn40450(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b, e, f, g i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
	b = 0
a:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return b
	}
	f = Fn31099(m, a)
	c = m.M
	g = m.ExcPending
	if g == 0 {
		a = a + 44
		b = f + b
		goto a
	}
	return 0
}
func Fn40451(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b, e, f, g i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = d
	b = 0
a:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == e {
		return b
	}
	f = Fn40478(m, a)
	c = m.M
	g = m.ExcPending
	if g == 0 {
		a = a + 44
		b = f + b
		goto a
	}
	return 0
}
func Fn40489(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a = d
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if a == c {
		goto b
	}
	e = Fn40491(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e < 0 {
		a = a + 44
		goto a
	}
b:
	return base.B2i32(a != c)
c:
	return 0
}
func Fn40492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, q, f, d, c, r, g, s, t, w, x, h, y, z, A i
	var k, l, n i
	var C, D j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	q = *I(p.Add(a, u(l1)))
	if e == q {
	} else {
		f = 8
		d = l0 + f
		c = l1 + f
		C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = C
		k = 13
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = D
		r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = r
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = g
		s = *I(p.Add(a, v(u(c))+16))
		if g == s {
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = t
			l = 36
			w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 1))) = b(w)
		}
		x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = x
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = h
		y = *I(p.Add(a, v(u(c))+32))
		if h == y {
		} else {
			z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = z
			n = 52
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 1))) = b(A)
		}
	}
	return l0
}
func Fn40496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, f, b, c, g, n, o, h, q, r, s, t, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != k {
		return 0
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == l {
		return 1
	}
	f = 8
	b = l0 + f
	c = l1 + f
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != o {
		d = g
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if h != q {
		d = g
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if h != r {
		goto b
	}
	j = 1
c:
	return j
a:
	j = d
	goto c
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = base.B2i32(s == t)
	goto a
}
func Fn40512(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var b, a, c, e i
	var g, h d
	if l0 == l1 {
		e = l0
	} else {
		b = l0
		a = l0 + 8
		for {
			if a == l1 {
				e = b
				break
			}
			g = *D(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 8)))
			h = *D(p.Add(f, base.MemoryEA(m, v(u(b)), 0, 8)))
			if base.F64_lt(g, h) != 0 {
				c = a
			} else {
				c = b
			}
			b = c
			a = a + 8
			continue
			break
		}
	}
	return e
}
func Fn40531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, d, e, f, h i
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	c = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d>>31 != d {
		f = l0 + 8
		if d < 0 {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			Fn40570(m, c, h)
			a = m.M
		} else {
			Fn40570(m, c, f)
			a = m.M
		}
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn40569(m, e)
		a = m.M
		Fn9018(m, e, 376)
		a = m.M
	}
	m.G0 = b + 16
	return
}
func Fn40598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	b = e
	for {
		if b != d {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = f + 24
			Fn29492(m, l0, c)
			a = m.M
			Fn29493(m, l0, c)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn40646(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	Fn40653(m, l0, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn40677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a = d
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if a == c {
		goto b
	}
	e = Fn40621(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e < 0 {
		a = a + 44
		goto a
	}
b:
	return base.B2i32(a != c)
c:
	return 0
}
func Fn40732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, f, g, l, n, h d
	var o, b, q i
	var k j
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	o = m.G0
	b = o - 96
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = e
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = c
	*D(p.Add(a, v(u(b))+72)) = f
	*D(p.Add(a, v(u(b))+64)) = g
	Fn40141(m, b+48, c, e, f, g, l5)
	a = m.M
	q = i(*B(p.Add(a, v(u(b))+56)))
	if q != 1 {
		Fn30067(m, b+8, b+88, b+80, b+72, b+64, l5)
		a = m.M
		n = *D(p.Add(a, v(u(b))+8))
		h = n
	} else {
		l = *D(p.Add(a, v(u(b))+48))
		h = l
	}
	m.G0 = b + 96
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = k
	*D(p.Add(a, u(l0))) = h
	return
}
func Fn40742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a = d
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if a == c {
		goto b
	}
	e = Fn40744(m, l0, a, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e < 0 {
		a = a + 44
		goto a
	}
b:
	return base.B2i32(a != c)
c:
	return 0
}
func Fn40745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, q, f, d, c, r, g, s, t, w, x, h, y, z, A i
	var k, l, n i
	var C, D j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	q = *I(p.Add(a, u(l1)))
	if e == q {
	} else {
		f = 8
		d = l0 + f
		c = l1 + f
		C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = C
		k = 13
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = D
		r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = r
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = g
		s = *I(p.Add(a, v(u(c))+16))
		if g == s {
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = t
			l = 36
			w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 1))) = b(w)
		}
		x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = x
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = h
		y = *I(p.Add(a, v(u(c))+32))
		if h == y {
		} else {
			z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = z
			n = 52
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 1))) = b(A)
		}
	}
	return l0
}
func Fn40749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, f, b, c, g, n, o, h, q, r, s, t, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != k {
		return 0
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == l {
		return 1
	}
	f = 8
	b = l0 + f
	c = l1 + f
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != o {
		d = g
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if h != q {
		d = g
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if h != r {
		goto b
	}
	j = 1
c:
	return j
a:
	j = d
	goto c
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = base.B2i32(s == t)
	goto a
}
func Fn40772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h d
	var j, e, c, k, l, f, a, g, n i
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_le(base.F64_abs(h), d(1e-08)) != 0 {
		j = m.G0
		e = 16
		c = j - e
		m.G0 = c
		k = Fn29441(m, l0, 10890984, c+15)
		b = m.M
		m.G0 = c + e
		if k == 0 {
			l = m.G0
			f = 32
			a = l - f
			m.G0 = a
			g = a + 16
			Fn29839(m, l1, g)
			b = m.M
			Fn29839(m, l2, a)
			b = m.M
			n = Fn29840(m, g, a)
			b = m.M
			m.G0 = a + f
			return n
		}
		return 1
	}
	return 0
}
func Fn40786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, d, e, f, h i
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	c = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d>>31 != d {
		f = l0 + 8
		if d < 0 {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			Fn40810(m, c, h)
			a = m.M
		} else {
			Fn40810(m, c, f)
			a = m.M
		}
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn40809(m, e)
		a = m.M
		Fn9018(m, e, 376)
		a = m.M
	}
	m.G0 = b + 16
	return
}
func Fn40847(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn29964(m, l0, e+24)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn40897(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	Fn40905(m, l0, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn40931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a = d
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if a == c {
		goto b
	}
	e = Fn40871(m, l0, a, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e < 0 {
		a = a + 44
		goto a
	}
b:
	return base.B2i32(a != c)
c:
	return 0
}
func Fn40974(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	Fn40978(m, l0, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41028(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn41053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 48
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn34124(m, a, l2, d)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32894(m, l1, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
}
func Fn41063(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn41077(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn41094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 48
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn34124(m, a, l2, d)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn32894(m, l1, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
}
func Fn41112(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn41137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, d i
	var c j
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*J(p.Add(b, v(u(a))+8)) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = c
	*J(p.Add(b, v(u(a))+32)) = c
	d = 10841320
	*I(p.Add(b, u(a))) = d
	*I(p.Add(b, v(u(a))+24)) = d
	Fn32172(m, l2, a, f)
	b = m.M
	Fn30850(m, l1, a)
	b = m.M
	Fn30851(m, l1, a)
	b = m.M
	m.G0 = a + 48
	return
}
func Fn41148(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn41162(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn41179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, d i
	var c j
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*J(p.Add(b, v(u(a))+8)) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = c
	*J(p.Add(b, v(u(a))+32)) = c
	d = 10841320
	*I(p.Add(b, u(a))) = d
	*I(p.Add(b, v(u(a))+24)) = d
	Fn32172(m, l2, a, f)
	b = m.M
	Fn30850(m, l1, a)
	b = m.M
	Fn30851(m, l1, a)
	b = m.M
	m.G0 = a + 48
	return
}
func Fn41271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, n, o, q, c, d, h, j, k, l i
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+8)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(l0))) = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = g + n<<3
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	c = q
b:
	if c == o {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	j = base.I32_div_s(h-d, i(24))
	if u(j) < 2 {
		goto c
	}
	k = -24
d:
	if d != h+k {
		goto e
	}
	l = c + 8
	*I(p.Add(a, u(l0))) = l
	c = l
	goto b
f:
	return
a:
	goto f
e:
	*I(p.Add(a, v(u(l0))+8)) = d
	*B(p.Add(a, v(u(l0))+12)) = b(base.B2i32(u(j) < 2))
	goto a
c:
	k = 0
	goto d
}
func Fn41273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, d i
	var c j
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*J(p.Add(b, v(u(a))+8)) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = c
	*J(p.Add(b, v(u(a))+32)) = c
	d = 10841320
	*I(p.Add(b, u(a))) = d
	*I(p.Add(b, v(u(a))+24)) = d
	Fn32172(m, l2, a, f)
	b = m.M
	Fn30850(m, l1, a)
	b = m.M
	Fn30851(m, l1, a)
	b = m.M
	m.G0 = a + 48
	return
}
func Fn41366(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, a, e, f i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(b, u(l1)))
	a = d
a:
	if a == c {
		return
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn32894(m, l0, e+24)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		a = a + 4
		goto a
	}
	return
}
func Fn41478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, n, o, q, c, d, h, j, k, l i
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+8)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(l0))) = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = g + n<<3
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	c = q
b:
	if c == o {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	j = base.I32_div_s(h-d, i(24))
	if u(j) < 2 {
		goto c
	}
	k = -24
d:
	if d != h+k {
		goto e
	}
	l = c + 8
	*I(p.Add(a, u(l0))) = l
	c = l
	goto b
f:
	return
a:
	goto f
e:
	*I(p.Add(a, v(u(l0))+8)) = d
	*B(p.Add(a, v(u(l0))+12)) = b(base.B2i32(u(j) < 2))
	goto a
c:
	k = 0
	goto d
}
func Fn41615(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, a, f, g, h, j, d i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, u(l0)))
	a = e
a:
	f = base.B2i32(a == c)
	if a == c {
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	if g != h {
		d = 0
		goto c
	}
	j = Fn31106(m, a+28)
	b = m.M
	d = j
c:
	if d != 0 {
		a = a + 44
		goto a
	}
b:
	return f
}
func Fn41622(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, b, e, g, h, j, c i
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	e = f - b
	g = base.I32_div_s(e, i(44))
	if u(d) < u(g) {
		c = d
	} else {
		if e != 44 {
			c = 0
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
			j = *I(p.Add(a, v(u(b))+28))
			c = base.B2i32(h != j)
		}
	}
	return c
}
func Fn41625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, c, f i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = d
a:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if a != e {
		goto b
	}
	return -1
c:
	return c
b:
	c = Fn30703(m, l0, a, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if c < 0 {
		a = a + 44
		goto a
	}
	goto c
d:
	return 0
}
func Fn41627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, h, c, j, k, l, d, n, e, o, q, r, f, s, g, t i
	var w, x i
	_ = x
	b = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch h {
	case 0:
		c = l0
		goto b
	case 1:
		goto e
	default:
		d = b
	}
f:
	if d == 0 {
		goto a
	}
	n = *I(p.Add(a, u(l2)))
	switch n {
	case 0:
		e = l0
		goto c
	case 1:
		goto g
	default:
		f = 0
	}
h:
	if f == 0 {
		goto a
	}
	s = *I(p.Add(a, u(l2)))
	switch s {
	case 0:
		g = l0
		goto d
	case 1:
		goto i
	default:
	}
a:
	return
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = Fn31493(m, j+k*44, l2, b, l3)
	a = m.M
	d = l
	goto f
e:
	c = l1
	goto b
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	r = Fn31493(m, o+q*44, l2, 1, l4)
	a = m.M
	f = r
	goto h
g:
	e = l1
	goto c
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	x = Fn31493(m, t+w*44, l2, 2, l5)
	a = m.M
	goto a
i:
	g = l1
	goto d
}
func Fn41632(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn41704(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, a, f, g, h, j, d i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, u(l0)))
	a = e
a:
	f = base.B2i32(a == c)
	if a == c {
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	if g != h {
		d = 0
		goto c
	}
	j = Fn33137(m, a+28)
	b = m.M
	d = j
c:
	if d != 0 {
		a = a + 44
		goto a
	}
b:
	return f
}
func Fn41711(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, b, e, g, h, j, c i
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	e = f - b
	g = base.I32_div_s(e, i(44))
	if u(d) < u(g) {
		c = d
	} else {
		if e != 44 {
			c = 0
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
			j = *I(p.Add(a, v(u(b))+28))
			c = base.B2i32(h != j)
		}
	}
	return c
}
func Fn41714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, c, f i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = d
a:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if a != e {
		goto b
	}
	return -1
c:
	return c
b:
	c = Fn29357(m, l0, a, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if c < 0 {
		a = a + 44
		goto a
	}
	goto c
d:
	return 0
}
func Fn41716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, h, c, j, k, l, d, n, e, o, q, r, f, s, g, t i
	var w, x i
	_ = x
	b = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch h {
	case 0:
		c = l0
		goto b
	case 1:
		goto e
	default:
		d = b
	}
f:
	if d == 0 {
		goto a
	}
	n = *I(p.Add(a, u(l2)))
	switch n {
	case 0:
		e = l0
		goto c
	case 1:
		goto g
	default:
		f = 0
	}
h:
	if f == 0 {
		goto a
	}
	s = *I(p.Add(a, u(l2)))
	switch s {
	case 0:
		g = l0
		goto d
	case 1:
		goto i
	default:
	}
a:
	return
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = Fn33434(m, j+k*44, l2, b, l3)
	a = m.M
	d = l
	goto f
e:
	c = l1
	goto b
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	r = Fn33434(m, o+q*44, l2, 1, l4)
	a = m.M
	f = r
	goto h
g:
	e = l1
	goto c
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	x = Fn33434(m, t+w*44, l2, 2, l5)
	a = m.M
	goto a
i:
	g = l1
	goto d
}
func Fn41721(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = 1
	b = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = *I(p.Add(f, v(u(l0))+40))
	if c != a {
		goto a
	}
	if b == 1 {
		e = a
		goto b
	}
a:
	d = 2
	e = base.B2i32(c == d) & base.B2i32(b == d)
b:
	return e
}
func Fn41860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	c = Fn29415(m, l0+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if l1 < 0 {
		b = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e+l1<<2)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		b = base.B2i32(f&g != 0)
	}
	return b
}
func Fn41999(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) float64 {
	a := m.M
	var c, e, b, f, g, h, i d
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = base.F64_mul(l1, l1)
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 8)))
	g = *D(p.Add(a, v(u(l3))+24))
	h = *D(p.Add(a, v(u(l3))+16))
	i = *D(p.Add(a, v(u(l3))+8))
	return base.F64_sub(base.F64_mul(c, e), base.F64_mul(base.F64_mul(l1, l2), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, f), g)), h)), i)))
}
func Fn42236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, b, k, l, n, o, e d
	var q, c, f, r i
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(g, d(0.7071067811865476))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	b = base.F64_mul(h, d(0.5))
	q = m.G0
	c = q - 16
	m.G0 = c
	f = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(f) {
		if u(f) < 2146435072 {
			r = Fn11984(m, b, c)
			a = m.M
			l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			o = Fn11988(m, l, n, r&1)
			a = m.M
			e = o
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(f) < 1044381696 {
			e = b
		} else {
			k = Fn11988(m, b, d(0), 0)
			a = m.M
			e = k
		}
	}
	m.G0 = c + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(e, d(1.7071067811865475))
	return
}
func Fn43031(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, a, b, e i
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	b = 4
	Fn43032(m, a+b, l0+b, a+12)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn43038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, d, f, c, g i
	e = m.G0
	a = e - 16
	m.G0 = a
	d = a + 8
	if l0 == l1 {
		c = l2
	} else {
		if l1 != l2 {
			f = Fn43040(m, l0, l1, l2)
			b = m.M
			c = f
		} else {
			c = l0
		}
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 4, 4))) = l2
	*I(p.Add(b, u(d))) = c
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	m.G0 = a + 16
	return g
}
func Fn43545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, a, b, e i
	d = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))))
	a = l0
	b = 0
	for {
		if a == l1 {
			break
		}
		e = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
		a = a + 1
		b = b + base.B2i32(e == d&255)
		continue
		break
	}
	return b
}
func Fn43560(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	c = Fn43556(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9018(m, c, 928)
	a = m.M
b:
	Fn9018(m, l0, 4)
	a = m.M
a:
	return
c:
	return
}
func Fn43608(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn43693(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn43708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, S, C, l, n, D, o, q, E, F, r, s, G, e, c, g i
	var H, t, J, K, L, N, w, h, O, f, x, j, y, P, Q, z i
	var R, k, A, T, U i
	d = l0 + 36
	if l2 == 0 {
		goto f
	}
	if (l2^d)&3 == 0 {
		goto g
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	f = d
	x = l2
	j = S
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(j)
	if j&255 != 0 {
		goto h
	}
	A = f
d:
	if A != 0 {
		goto e
	}
i:
	return 1
e:
	return 0
f:
	T = Fn43706(m, d, l1, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto j
	}
	if T != 0 {
		goto i
	}
	goto e
b:
	A = k
	goto d
g:
	if l2&3 == 0 {
		e = d
		c = l2
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(C)
	if C != 0 {
		goto k
	}
	A = d
	goto d
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = -2139062144
	if (16843008-g|g)&H != H {
		f = e
		x = c
		j = g
		goto c
	}
	t = e
	J = c
	K = g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = K
	L = 4
	N = t + L
	w = J + L
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	O = -2139062144
	if (16843008-h|h)&O == O {
		t = N
		J = w
		K = h
		goto l
	}
	f = N
	x = w
	j = h
	goto c
k:
	l = l0 + 37
	n = l2 + 1
	if n&3 == 0 {
		e = l
		c = n
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(D)
	if D == 0 {
		k = l
		goto b
	}
	o = l0 + 38
	q = l2 + 2
	if q&3 == 0 {
		e = o
		c = q
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(E)
	if E == 0 {
		k = o
		goto b
	}
	F = 3
	r = l0 + 39
	s = l2 + F
	if s&F == 0 {
		e = r
		c = s
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(G)
	if G == 0 {
		k = r
		goto b
	}
	e = l0 + 40
	c = l2 + 4
	goto a
h:
	y = x + 1
	P = f
m:
	Q = 1
	z = P + Q
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(R)
	if R != 0 {
		y = y + Q
		P = z
		goto m
	}
	k = z
	goto b
j:
	return 0
}
func Fn43793(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var b, d, e, c, f i
	var g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = m.T0[e].(func(*base.Module, i, i, j) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
	} else {
		g = *J(p.Add(a, v(u(l0))+8))
		*J(p.Add(a, v(u(l0))+8)) = g + l2
	}
	return c
}
func Fn43811(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10997512
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))))
	if b&2 == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+92))
		Fn9058(m, c)
		a = m.M
	}
	Fn9018(m, l0, 112)
	a = m.M
	return
}
func Fn43874(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10998240
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, b, c-b)
		a = m.M
	}
	return l0
}
func Fn43899(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn43901(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn43902(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn43903(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn43949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = m.T0[e].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if b < 1 {
	} else {
		g = *J(p.Add(a, v(u(l0))+8))
		*J(p.Add(a, v(u(l0))+8)) = g + base.I64_extend_i32_u(b)
	}
	return b
}
func Fn44196(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn44197(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn44197(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn44646(m, a+12, 0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn44235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 104, 1))))
	if d&1 == 0 {
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6328, 8)))
		*J(p.Add(a, v(u(l1))+v(k[9]))) = l
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	f = Fn45647(m, l1, h)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn44242(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, f, d, g, a i
	c = 1
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 172, 4)))
	d = m.T0[f].(func(*base.Module, i) i)(m, l0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if u(d+-252) < 3 {
		a = c
	} else {
		if d == 15 {
			a = c
		} else {
			a = 0
		}
	}
	return a
}
func Fn44275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = Fn44274(m, l0, l1, base.B2i32(d == 1))
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8964, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if h == 3 {
		goto b
	}
	c = 0
	Fn52178(m, 1105, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn44438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	b = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = b
		return b
	}
a:
	return 0
}
func Fn44589(m *base.Module, l0 int32) {
	a := m.M
	var h, j, f, k, b, g, c, l, d, n, e, o i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	f = Fn44199(m, l0+j, 11002456)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	b = f + 352
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if g == 0 {
	} else {
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, v(u(b))+164)) = 0
	}
	c = *I(p.Add(a, v(u(b))+144))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(b))+148)) = c
		l = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, l-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		n = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, n-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		o = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, o-e)
		a = m.M
	}
	Fn9058(m, f)
	a = m.M
	return
}
func Fn44601(m *base.Module, l0 int32) {
	a := m.M
	var h, j, f, k, b, g, c, l, d, n, e, o i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	f = Fn44199(m, l0+j, 11002648)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	b = f + 352
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if g == 0 {
	} else {
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, v(u(b))+164)) = 0
	}
	c = *I(p.Add(a, v(u(b))+144))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(b))+148)) = c
		l = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, l-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		n = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, n-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		o = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, o-e)
		a = m.M
	}
	Fn9058(m, f)
	a = m.M
	return
}
func Fn44643(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn44197(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn44660(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11010248
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+92))
		d = *I(p.Add(a, v(u(l0))+100))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 112)
	a = m.M
	return
}
func Fn44741(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11013000
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	return l0
}
func Fn44745(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11012844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
	} else {
		Fn9016(m, b)
		a = m.M
		c = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
		*I(p.Add(a, v(u(l0))+16)) = c
	}
	return l0
}
func Fn44763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = 0
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			*I(p.Add(a, v(u(b))+12)) = e
			if f == e {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			g = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < g {
			} else {
				h = *I(p.Add(a, u(b)))
				j = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, h, j&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn44769(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn44797(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn44825(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn44797(m, b+8)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn44840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, G, K, q, r, s, L, t, N, g, w, O, d, P, k, x i
	var e, y, Q, l, z, n, R, T i
	var c, A, C, D, o, E, F j
	_ = G
	f = 1028868
	G = Fn65747(m, l1, l2)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
	if q < 0 {
		r = K
	} else {
		r = q
	}
	if r != 0 {
		s = Fn9478(m, f)
		a = m.M
		if s == 0 {
		} else {
			base.MemoryCopy(m, l2+36, f, s)
		}
		L = Fn9478(m, f)
		a = m.M
		t = L + 36
		N = Fn65732(m, l1+16, l2+t)
		a = m.M
		g = t + N
	} else {
		g = 36
	}
	w = l2 + g
	O = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(O)
	d = w + 1
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	P = m.G0
	k = P - 16
	m.G0 = k
	if -1 < c {
	} else {
	}
	x = Fn65655(m, k+15, c)
	a = m.M
	e = d + x
	if x&1 != 0 {
		y = e + -1
		A = 10
		C = base.I64_div_u_s(c, A)
		Q = base.I32_wrap_i64(c-C*A) | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(Q)
		l = y
		D = C
	} else {
		l = e
		D = c
	}
	if u(l) <= u(d) {
	} else {
		z = l
		o = D
		for {
			n = z + -2
			E = 100
			F = base.I64_div_u_s(o, E)
			R = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(o-F*E)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(R)
			if u(d) < u(n) {
				z = n
				o = F
				continue
			}
			break
			break
		}
	}
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(T)
	m.G0 = k + 16
	return g - d + e + 1
}
func Fn44872(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			e = 0
			*I(p.Add(a, v(u(b))+16)) = e
			f = *I(p.Add(a, u(b)))
			if d == e {
			} else {
				Fn9058(m, d)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
			if f != 0 {
				b = f
				continue
			}
			break
			break
		}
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
func Fn44943(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < g {
			} else {
				h = *I(p.Add(a, v(u(b))+24))
				j = *I(p.Add(a, v(u(b))+32))
				Fn9018(m, h, j&2147483647)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn44956(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < g {
			} else {
				h = *I(p.Add(a, v(u(b))+24))
				j = *I(p.Add(a, v(u(b))+32))
				Fn9018(m, h, j&2147483647)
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
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn45157(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11014160
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	return l0
}
func Fn45162(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11014576
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	return l0
}
func Fn45176(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = d, g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch b {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
d:
	return l0
a:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto d
b:
	f = *I(p.Add(a, v(u(l0))+4))
	g = Fn45178(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	goto a
c:
	c = *I(p.Add(a, v(u(l0))+4))
	d = Fn45177(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
e:
	return 0
}
func Fn45475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	c = e + i(u(l1)>>3)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	g = f & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(c))) = b(g)
	h = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = Fn45491(m, l2, j+l1*20)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn45628(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn45630(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn45629(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn45630(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn45630(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn45693(m, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn45874(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, f, g, h, j, k, l, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == e {
		} else {
			b = e + -48
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 11013000
				f = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
				if f == 0 {
				} else {
					Fn9058(m, f)
					a = m.M
				}
				g = 0
				*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = g
				*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = 0
				*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 11013000
				h = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
				if h == g {
				} else {
					Fn9058(m, h)
					a = m.M
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11019948
				j = 0
				*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = j
				*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = 0
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
				if k == j {
				} else {
					Fn9058(m, k)
					a = m.M
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 8))) = 0
				if b+-8 != c {
					b = b + -56
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, v(u(d))+4)) = c
		l = *I(p.Add(a, u(l0)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		Fn9018(m, n, o-n)
		a = m.M
	}
	return
}
func Fn45901(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11019948
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	return l0
}
func Fn45937(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	var k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != -2 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return e
a:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1056, 8)))
	g = Fn45934(m, l0, l0+540, k)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
b:
	return 0
}
func Fn45971(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11020616
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+8))
		d = *I(p.Add(a, v(u(l0))+16))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 24)
	a = m.M
	return
}
func Fn46370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, o, q, e, f, g, r, s, t, w i
	var x, y, h i
	j = 0
	if u(l3) <= u(l1+5) {
		h = j
		goto a
	}
	b = 0
	if l1 == b {
		e = b
		goto b
	}
	c = l2
	d = l0
	k = l1
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l != n {
		goto d
	}
	o = 1
	q = k + -1
	if q != 0 {
		c = c + o
		d = d + o
		k = q
		goto c
	}
	e = b
b:
	if e != 0 {
		h = j
		goto a
	}
	f = l2 + l1
	g = 11021400
	r = 5
e:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if s != t {
		goto f
	}
	w = 1
	x = r + -1
	if x != 0 {
		f = f + w
		g = g + w
		r = x
		goto e
	}
	y = 0
g:
	h = base.B2i32(y == 0)
a:
	return h
d:
	e = l - n
	goto b
f:
	y = s - t
	goto g
}
func Fn46382(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn46526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		b = 0
		goto b
	}
	g = Fn46585(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn46358(m, g, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn46529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, e i
	f = Fn46585(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn46347(m, f, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		return 3557
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if u(c+-3) < 4 {
		goto b
	}
	d = 3557
c:
	if u(c) < 3 {
		goto d
	}
	e = d
e:
	return e
a:
	return 0
b:
	d = 3556
	goto c
d:
	e = 3555
	goto e
}
func Fn46582(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return
}
func Fn46587(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, j, k, l, n i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46587(m, e)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46587(m, f)
			a = m.M
			Fn46609(m, b+16)
			a = m.M
			Fn9018(m, b, 44)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46587(m, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46587(m, h)
			a = m.M
			Fn46609(m, c+16)
			a = m.M
			Fn9018(m, c, 44)
			a = m.M
		}
		d = l0 + 16
		j = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
		if -1 < j {
		} else {
			k = *I(p.Add(a, v(u(d))+12))
			Fn9058(m, k)
			a = m.M
		}
		l = i(*S(p.Add(a, v(u(d))+11)))
		if -1 < l {
		} else {
			n = *I(p.Add(a, u(d)))
			Fn9058(m, n)
			a = m.M
		}
		Fn9018(m, l0, 44)
		a = m.M
	}
	return
}
func Fn46590(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, j, k, l, n i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46590(m, e)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46590(m, f)
			a = m.M
			Fn46611(m, b+16)
			a = m.M
			Fn9018(m, b, 44)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46590(m, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46590(m, h)
			a = m.M
			Fn46611(m, c+16)
			a = m.M
			Fn9018(m, c, 44)
			a = m.M
		}
		d = l0 + 16
		j = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
		if -1 < j {
		} else {
			k = *I(p.Add(a, v(u(d))+12))
			Fn9058(m, k)
			a = m.M
		}
		l = i(*S(p.Add(a, v(u(d))+11)))
		if -1 < l {
		} else {
			n = *I(p.Add(a, u(d)))
			Fn9058(m, n)
			a = m.M
		}
		Fn9018(m, l0, 44)
		a = m.M
	}
	return
}
func Fn46593(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, j, k, l, n i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46593(m, e)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46593(m, f)
			a = m.M
			Fn46613(m, b+16)
			a = m.M
			Fn9018(m, b, 44)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if c == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46593(m, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46593(m, h)
			a = m.M
			Fn46613(m, c+16)
			a = m.M
			Fn9018(m, c, 44)
			a = m.M
		}
		d = l0 + 16
		j = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
		if -1 < j {
		} else {
			k = *I(p.Add(a, v(u(d))+12))
			Fn9058(m, k)
			a = m.M
		}
		l = i(*S(p.Add(a, v(u(d))+11)))
		if -1 < l {
		} else {
			n = *I(p.Add(a, u(d)))
			Fn9058(m, n)
			a = m.M
		}
		Fn9018(m, l0, 44)
		a = m.M
	}
	return
}
func Fn46609(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return
}
func Fn46610(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn46611(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return
}
func Fn46612(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn46613(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return
}
func Fn46740(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn46768(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn47304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47306(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47313(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47330(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47349(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47368(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47387(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47406(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47425(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47444(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47463(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g i
	var h j
	_, _ = b, e
	a = m.G0
	b = Fn47482(m, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto c
	}
a:
	return
c:
	d = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	if d == 0 {
		goto d
	}
	m.ExcPending = 1
b:
	return
d:
	m.G0 = a
	e = Fn9042(m, i(h))
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn9043(m)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn48249(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = e
	for {
		if b == 0 {
			break
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		g = Fn43015(m, b+8)
		a = m.M
		Fn9058(m, b)
		a = m.M
		b = f
		continue
		break
	}
	c = *I(p.Add(a, u(l0)))
	d = 0
	*I(p.Add(a, u(l0))) = d
	if c == d {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	return l0
}
func Fn48355(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11042028
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48372(m *base.Module, l0 int32) {
	a := m.M
	var b, g, d, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, f, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11042840
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11042728
	b = l0 + 164
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 300
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+288, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+276, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+264, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+252, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+240, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+228, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+216, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+204, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	f = 12
	c = l0 + f
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 148
	Fn23093(m, e+f)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+136, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+124, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+112, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+100, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+88, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+76, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+64, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+52, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, l0, 316)
	a = m.M
	return
}
func Fn48383(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11043532
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48395(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11044724
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48429(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11046220
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, e, t, f, w, g, h, d, j, c, l, x, n, b, o i
	var y, q, z i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-40)), 0, 4)))
	e = 48
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if 80299 < u(t) {
		goto b
	}
	f = 200
c:
	w = i(*B(p.Add(a, k[10])))
	if w != 0 {
		goto d
	}
	g = f
e:
	h = l0 + s + g
	d = h + 4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j == 0 {
		goto a
	}
	c = j
	l = d
f:
	x = Fn25398(m, c+16, l1)
	a = m.M
	n = base.I32_extend8_s(x)
	if n < 0 {
		goto g
	}
	b = c
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		c = o
		l = b
		goto f
	}
	if b == d {
		goto a
	}
	y = Fn25398(m, l1, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(y) {
		q = b
		goto i
	}
a:
	q = d
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	return z
b:
	f = e
	goto c
d:
	g = e
	goto e
g:
	b = l
	goto h
}
func Fn48474(m *base.Module, l0 int32) {
	a := m.M
	var b, g, d, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, f, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11048944
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11048832
	b = l0 + 164
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 300
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+288, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+276, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+264, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+252, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+240, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+228, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+216, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+204, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	f = 12
	c = l0 + f
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 148
	Fn23093(m, e+f)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+136, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+124, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+112, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+100, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+88, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+76, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+64, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+52, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, l0, 320)
	a = m.M
	return
}
func Fn48495(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11050448
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48506(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11051360
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48514(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11052264
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48522(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11053168
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48535(m *base.Module, l0 int32) {
	a := m.M
	var b, g, d, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, f, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11054744
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11054632
	b = l0 + 164
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 300
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+288, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+276, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+264, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+252, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+240, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+228, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+216, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+204, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	f = 12
	c = l0 + f
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 148
	Fn23093(m, e+f)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+136, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+124, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+112, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+100, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+88, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+76, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+64, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+52, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, l0, 320)
	a = m.M
	return
}
func Fn48558(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11056036
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48570(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	f = l0 + -312
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11057228
	b = l0 + -152
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + -16
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+-28, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+-40, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+-52, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+-64, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+-76, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+-88, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+-100, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+-112, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	c = l0 + -304
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + -168
	Fn23093(m, e+12)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+-180, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+-192, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+-204, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+-216, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+-228, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+-240, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+-252, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+-264, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, f, 316)
	a = m.M
	return
}
func Fn48577(m *base.Module, l0 int32) {
	a := m.M
	var b, g, d, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, f, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11057984
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11057872
	b = l0 + 164
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 300
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+288, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+276, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+264, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+252, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+240, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+228, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+216, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+204, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	f = 12
	c = l0 + f
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 148
	Fn23093(m, e+f)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+136, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+124, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+112, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+100, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+88, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+76, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+64, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+52, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, l0, 316)
	a = m.M
	return
}
func Fn48586(m *base.Module, l0 int32) {
	a := m.M
	var b, g, d, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, f, c, A, e, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11058516
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11058404
	b = l0 + 164
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 300
	Fn23093(m, d+12)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn46651(m, l0+288, h)
	a = m.M
	j = *I(p.Add(a, v(u(b))+116))
	Fn46652(m, l0+276, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+104))
	Fn46651(m, l0+264, k)
	a = m.M
	l = *I(p.Add(a, v(u(b))+92))
	Fn46652(m, l0+252, l)
	a = m.M
	n = *I(p.Add(a, v(u(b))+80))
	Fn46651(m, l0+240, n)
	a = m.M
	o = *I(p.Add(a, v(u(b))+68))
	Fn46652(m, l0+228, o)
	a = m.M
	q = *I(p.Add(a, v(u(b))+56))
	Fn46651(m, l0+216, q)
	a = m.M
	r = *I(p.Add(a, v(u(b))+44))
	Fn46652(m, l0+204, r)
	a = m.M
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+28))
		Fn9058(m, t)
		a = m.M
	}
	w = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, x)
		a = m.M
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
	} else {
		z = *I(p.Add(a, v(u(b))+4))
		Fn9058(m, z)
		a = m.M
	}
	m.G0 = d + 16
	f = 12
	c = l0 + f
	A = m.G0
	e = A - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 148
	Fn23093(m, e+f)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	Fn46651(m, l0+136, B)
	a = m.M
	C = *I(p.Add(a, v(u(c))+116))
	Fn46652(m, l0+124, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+104))
	Fn46651(m, l0+112, D)
	a = m.M
	E = *I(p.Add(a, v(u(c))+92))
	Fn46652(m, l0+100, E)
	a = m.M
	F = *I(p.Add(a, v(u(c))+80))
	Fn46651(m, l0+88, F)
	a = m.M
	G = *I(p.Add(a, v(u(c))+68))
	Fn46652(m, l0+76, G)
	a = m.M
	H = *I(p.Add(a, v(u(c))+56))
	Fn46651(m, l0+64, H)
	a = m.M
	J = *I(p.Add(a, v(u(c))+44))
	Fn46652(m, l0+52, J)
	a = m.M
	K = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < K {
	} else {
		L = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, L)
		a = m.M
	}
	N = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < N {
	} else {
		O = *I(p.Add(a, v(u(c))+16))
		Fn9058(m, O)
		a = m.M
	}
	P = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < P {
	} else {
		Q = *I(p.Add(a, v(u(c))+4))
		Fn9058(m, Q)
		a = m.M
	}
	m.G0 = e + 16
	Fn9018(m, l0, 316)
	a = m.M
	return
}
func Fn48766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	_, _ = c, f
	Fn46690(m, l0, 5)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn46691(m, l0, l2, base.I64_extend_i32_u(l3))
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	Fn46690(m, l0, 6)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn46692(m, l0, h)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn48974(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11062676
	*I(p.Add(a, u(l0))) = 11062548
	b = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, c)
		a = m.M
	}
	return l0
}
func Fn49029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, c, g, h, j i
	_, _ = e, h
	Fn46690(m, l0, 5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn46691(m, l0, l2, base.I64_extend_i32_u(l3))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if b != 0 {
		goto b
	}
	c = 1
c:
	Fn46690(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn49031(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
b:
	c = 2
	goto c
}
func Fn49030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	_, _ = c, f
	Fn46690(m, l0, 5)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn46691(m, l0, l2, base.I64_extend_i32_u(l3))
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	h = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	Fn46690(m, l0, 6)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn46692(m, l0, h)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn49269(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11066220
	*I(p.Add(a, u(l0))) = 11066112
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, c)
		a = m.M
	}
	return l0
}
func Fn49450(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11068244
	*I(p.Add(a, u(l0))) = 11068124
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, c)
		a = m.M
	}
	return l0
}
func Fn49853(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var b, e, f, c, d, g i
	if l2 == -1 {
		goto a
	}
	b = Fn46682(m, l0, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if c < 0 {
		goto c
	}
	d = c
d:
	if d == 0 {
		goto a
	}
	Fn48764(m, l1, b, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return
b:
	return
c:
	d = f
	goto d
}
func Fn49957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, e, t, f, w, g, h, d, j, c, l, x, n, b, o i
	var y, q, z i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-40)), 0, 4)))
	e = 48
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if 80299 < u(t) {
		goto b
	}
	f = 200
c:
	w = i(*B(p.Add(a, k[10])))
	if w != 0 {
		goto d
	}
	g = f
e:
	h = l0 + s + g
	d = h + 4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j == 0 {
		goto a
	}
	c = j
	l = d
f:
	x = Fn25398(m, c+16, l1)
	a = m.M
	n = base.I32_extend8_s(x)
	if n < 0 {
		goto g
	}
	b = c
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		c = o
		l = b
		goto f
	}
	if b == d {
		goto a
	}
	y = Fn25398(m, l1, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(y) {
		q = b
		goto i
	}
a:
	q = d
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	return z
b:
	f = e
	goto c
d:
	g = e
	goto e
g:
	b = l
	goto h
}
func Fn50097(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11075864
	*I(p.Add(a, u(l0))) = 11075764
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, c)
		a = m.M
	}
	return l0
}
func Fn50289(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11077776
	*I(p.Add(a, u(l0))) = 11077636
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, c)
		a = m.M
	}
	return l0
}
func Fn50620(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, b, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return base.B2i32(j == 3)
	}
a:
	return 0
}
func Fn50672(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var b, f, g, h, j, k, l, n i
	var c, e d
	b = l0 + -32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	c = m.T0[g].(func(*base.Module, i, d) d)(m, b, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 176, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = base.F64_neg(c)
c:
	return e
a:
	return d(0)
b:
	e = c
	goto c
}
func Fn50673(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var b, f, g, h, j, k, l, n i
	var c, e d
	b = l0 + -32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 188, 4)))
	c = m.T0[g].(func(*base.Module, i, d) d)(m, b, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 176, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = base.F64_neg(c)
c:
	return e
a:
	return d(0)
b:
	e = c
	goto c
}
func Fn50816(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, k i
	var e j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11084236
	c = l0 + 8
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(f)
	e = 9221120237041090560
	*J(p.Add(a, v(u(c))+88)) = e
	*J(p.Add(a, v(u(c))+80)) = e
	*J(p.Add(a, v(u(c))+16)) = e
	*J(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, u(c))) = 11084088
	d = 24
	for {
		if d == 80 {
			break
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = 9221120237041090560
		d = d + 8
		continue
		break
	}
	g = 0
	*H(p.Add(a, v(u(c))+96)) = h(g)
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 2))) = h(k)
	*J(p.Add(a, v(u(l0))+112)) = 9221120237041090560
	return l0
}
func Fn51164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, f, g, e, c i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == f {
		c = d
	} else {
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		if g|32 != 101 {
			c = d
		} else {
			e = 1
			*I(p.Add(a, u(l0))) = b + e
			c = e
		}
	}
	return c
}
func Fn51316(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	var f j
	b = l0 + 400
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		Fn9018(m, c, d-c)
		a = m.M
		*I(p.Add(a, v(u(b))+8)) = 0
		*J(p.Add(a, u(b))) = 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4))) = e
	f = *J(p.Add(a, v(u(l0))+392))
	*I(p.Add(a, v(u(l0))+396)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 8))) = f
	*J(p.Add(a, v(u(l0))+388)) = 0
	return
}
func Fn51567(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, e)
		a = m.M
	}
	return l0
}
func Fn51887(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 18389944, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 18389948, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 18389952, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn51917(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn28088(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return l0
b:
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
func Fn52120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = 0
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			*I(p.Add(a, v(u(b))+12)) = e
			if f == e {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			g = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < g {
			} else {
				h = *I(p.Add(a, u(b)))
				j = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, h, j&2147483647)
				a = m.M
			}
			Fn9058(m, c)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn52291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, b, a, e i
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l3
	e = Fn52292(m, l0, l1, l2, l3)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn52330(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, d, g, h, b, j, k, l, n, o, q i
	if l0 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if c == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn52330(m, e)
			a = m.M
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn52330(m, f)
			a = m.M
			Fn52361(m, c+16)
			a = m.M
			Fn9018(m, c, 44)
			a = m.M
		}
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if d == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn52330(m, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			Fn52330(m, h)
			a = m.M
			Fn52361(m, d+16)
			a = m.M
			Fn9018(m, d, 44)
			a = m.M
		}
		b = l0 + 16
		j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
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
		Fn9018(m, l0, 44)
		a = m.M
	}
	return
}
func Fn52402(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11143928
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		d = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 28)
	a = m.M
	return
}
func Fn52465(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15483(m, b+8)
			a = m.M
			Fn9018(m, b, 32)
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
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn52466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	if l1 == 0 {
	} else {
		c = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			b = c + 8
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, v(u(b))+12))
				g = *I(p.Add(a, v(u(b))+20))
				Fn9018(m, f, g&2147483647)
				a = m.M
			}
			h = i(*S(p.Add(a, v(u(b))+11)))
			if -1 < h {
			} else {
				j = *I(p.Add(a, u(b)))
				k = *I(p.Add(a, v(u(b))+8))
				Fn9018(m, j, k&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
			if d != 0 {
				c = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn52632(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11144944
	c = l0 + 144
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn15228(m, c, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn15228(m, c, e)
		a = m.M
		Fn15483(m, b+16)
		a = m.M
		Fn9018(m, b, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+144)) = l0 + 148
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 8))) = 0
	return l0
}
func Fn52682(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 11147476
	*I(p.Add(a, u(l0))) = 11147456
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn52734(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn52915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e i
	var f j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2080, 8)))
			*J(p.Add(a, v(u(b))+2080)) = f + 1
		}
	}
	d = Fn52914(m, l0, l1, 1, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn52916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA32(m, u(c), 44, 48)))
		if b == 0 {
		} else {
			g = *J(p.Add(a, base.MemoryEA32(m, u(b), 2080, 2088)))
			*J(p.Add(a, v(u(b))+2080)) = g + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA32(m, u(l0), 540, 544)))
	e = Fn52914(m, l0, l1, 1, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn52917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e i
	var f j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2088, 8)))
			*J(p.Add(a, v(u(b))+2088)) = f + 1
		}
	}
	d = Fn52914(m, l0, l1, 2, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn53060(m *base.Module, l0 int64) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = l0
	Fn18596(m, a+8, 18406844, a, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn53078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if c != 1 {
		goto a
	}
	b = 0
	Fn52178(m, 1836, b, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return 1836
a:
	e = *I(p.Add(a, k[11]))
	f = Fn55037(m, e, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn53081(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if c != 1 {
		goto a
	}
	b = 0
	Fn52178(m, 1836, b, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return 1836
a:
	e = *I(p.Add(a, k[11]))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	g = Fn55013(m, f, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
b:
	return 0
}
func Fn53082(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if c != 1 {
		goto a
	}
	b = 0
	Fn52178(m, 1836, b, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return 1836
a:
	e = 0
	f = *I(p.Add(a, k[11]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 244, 4)))
	h = Fn55000(m, g, e, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
b:
	return 0
}
func Fn53091(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, c, e i
	d = Fn9478(m, l1)
	b = m.M
	a = d + 1
	c = Fn9055(m, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	if a == 0 {
	} else {
		base.MemoryCopy(m, c, l1, a)
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	return
}
func Fn53119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9055(m, l1)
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
	return b
a:
	return 0
}
func Fn53167(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, d, e, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto a
	}
	Fn53264(m, b, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, e, g-e)
	a = m.M
a:
	return
b:
	return
}
func Fn53173(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn53239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, d, e, j, f, h, c, k, l, n i
	if l1 == l2 {
	} else {
		b = l1
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if g != 0 {
				f = g
				for {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if h != 0 {
						f = h
						continue
					}
					break
					break
				}
				c = f
			} else {
				d = b
				for {
					e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					if d != j {
						d = e
						continue
					}
					break
					break
				}
				c = e
			}
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
			if k != b {
			} else {
				*I(p.Add(a, u(l0))) = c
			}
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			*I(p.Add(a, v(u(l0))+8)) = l + -1
			n = *I(p.Add(a, v(u(l0))+4))
			Fn15374(m, n, b)
			a = m.M
			Fn9058(m, b)
			a = m.M
			if c != l2 {
				b = c
				continue
			}
			break
			break
		}
	}
	return l2
}
func Fn53276(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 18405804, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 18405808, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 18405812, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn53283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = Fn57668(m, l0+212, 1, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		b = 0
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	g = Fn53282(m, e, f, l1, 0, 1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = g
b:
	return b
a:
	return 0
}
func Fn53413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, q, r, s, e, t, f, g, k, l, w, n, d, o, x i
	var y j
	c = Fn53409(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	if c != -1 {
		s = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(s)
		e = 6
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
		f = i(u(c)>>(uint(e)%32)) & 15
		if f != 0 {
			g = i(512) << (uint(f) % 32)
		} else {
			g = 16384
		}
		k = g & 130560
		l = t<<16&-131072 | k
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		n = i(u(c)>>1) & 15
		if n != 0 {
			d = l | 131072
			o = i(512) << (uint(n) % 32) & 130048
		} else {
			d = l & 16645632
			o = k
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(d)
		x = i(u(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+6)), 0, 1))) = b(x)
		*I(p.Add(a, u(l0))) = o | w&-131072
		return
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(r)
	y = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	return
}
func Fn53494(m *base.Module) {
	a := m.M
	var c, d, e, b, g, h, f i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == e {
		goto a
	}
	b = d
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn53388(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	f = b + 4
	if f != e {
		b = f
		goto b
	}
a:
	return
c:
	return
}
func Fn53563(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, b, c, e, f, g, h, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = m.G0
	b = j - 16
	m.G0 = b
	if d == 0 {
	} else {
		c = d
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			f = 12
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + f
			Fn53614(m, b+f)
			a = m.M
			Fn9018(m, c, 24)
			a = m.M
			if e != 0 {
				c = e
				continue
			}
			break
			break
		}
	}
	m.G0 = b + 16
	g = *I(p.Add(a, u(l0)))
	h = 0
	*I(p.Add(a, u(l0))) = h
	if g == h {
	} else {
		k = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, g, k<<2)
		a = m.M
	}
	return l0
}
func Fn53596(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, h, j, k, f, g, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == e {
		} else {
			b = e + -28
			for {
				h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
				if -1 < h {
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					Fn9018(m, j, k&2147483647)
					a = m.M
				}
				if b != c {
					b = b + -28
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, v(u(d))+4)) = c
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
		Fn9018(m, g, l-g)
		a = m.M
	}
	return
}
func Fn53716(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g i
	_, _, _ = a, c, e
	a = Fn8028(m, l0+24)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn53173(m, l0+16)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8033(m, l0+12)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn53170(m, l0, 0)
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 52)
		return
	}
a:
	return
}
func Fn53885(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	_ = d
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4)))))
	if c != 2 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if b == 0 {
		goto a
	}
	d = Fn58607(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+208))
	Fn9058(m, f)
	a = m.M
a:
	return
b:
	return
}
func Fn53927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, d, n, o, q, r, s, b, h, e, f, t, g, j, k i
	var w, x, y i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l0 + 4
	d = Fn54024(m, l0, l1, l, c)
	a = m.M
	if d == c {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = Fn9471(m, o, r)
	a = m.M
	if -1 < s {
		b = d
		goto b
	}
a:
	b = c
b:
	if b == l0+4 {
		return 0
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if h != 0 {
		goto c
	}
	e = b
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != t {
		e = f
		goto d
	}
	k = f
e:
	w = *I(p.Add(a, u(l0)))
	if w != b {
		goto f
	}
	*I(p.Add(a, u(l0))) = k
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + -1
	y = *I(p.Add(a, v(u(l0))+4))
	Fn15374(m, y, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
	return 1
c:
	g = h
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if j != 0 {
		g = j
		goto g
	}
	k = g
	goto e
}
func Fn54353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))))
	if base.B2i32(c < 0) == e&1 {
		goto b
	}
	Fn54441(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn58989(m, 0, 338796, 159)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	return
}
func Fn54445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g i
	b = Fn54443(m, l0, 1, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 65, 1))))
	f = i(*B(p.Add(a, v(u(c))+64)))
	Fn57566(m, l1, b, 1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return e | f<<8
	}
a:
	return 0
}
func Fn54548(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, h, j, k, f, g, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == e {
		} else {
			b = e + -16
			for {
				h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
				if -1 < h {
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					Fn9018(m, j, k&2147483647)
					a = m.M
				}
				if b+-4 != c {
					b = b + -20
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, v(u(d))+4)) = c
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
		Fn9018(m, g, l-g)
		a = m.M
	}
	return
}
func Fn54550(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 18407764, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 18407768, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 18407772, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn54687(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g i
	_, _, _ = a, c, e
	a = Fn8028(m, l0+24)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn53173(m, l0+16)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8033(m, l0+12)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn53170(m, l0, 0)
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 36)
		return
	}
a:
	return
}
func Fn54917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
		c = 0
		*I(p.Add(a, v(u(l1))+84)) = c
		if b == c {
		} else {
			Fn9058(m, b+-16)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn55084(m *base.Module, l0 int32) int32 {
	var a, b, d, e, f, c i
	a = l0 + 16
	b = Fn55089(m, a, 11158664, 11158673, 1, 49152)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 10 {
		c = b
		goto b
	}
	e = Fn55090(m, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = e
b:
	return c
a:
	return 0
}
func Fn55094(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn55106(m, b+8)
			a = m.M
			Fn9018(m, b, 128)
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
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn55105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g, h i
	_ = e
	if l1 == 0 {
	} else {
		b = l1
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = b + 8
			e = Fn55107(m, b+24)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, u(c)))
				h = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 128)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	return
}
func Fn55297(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11160600
	b = l0 + 24
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if e == 0 {
	} else {
		Fn9058(m, e+-16)
		a = m.M
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	f = 0
	*I(p.Add(a, v(u(b))+60)) = f
	if c == f {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
		Fn9058(m, c-g)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+8))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+12)) = d
		Fn9058(m, d)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11160656
	Fn54065(m, l0+16, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return l0
}
func Fn55322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, j, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = Fn55321(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 10 {
		d = b
		goto b
	}
	c = Fn55318(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = c
	h = Fn55302(m, c, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = h
b:
	return d
a:
	return 0
}
func Fn55358(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11160748
	Fn54065(m, l0+32, 0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11160656
	Fn54065(m, l0+16, 0)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		Fn9018(m, l0, 44)
		a = m.M
		return
	}
a:
	return
}
func Fn55422(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11161460
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
		Fn9058(m, b)
		a = m.M
	}
	c = Fn54064(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn55429(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if g == 1 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn58202(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(l)
a:
	return 10
b:
	return 0
}
func Fn55533(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e i
	_ = d
	a = m.G0
	Fn53150(m, l0+32)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	d = Fn55532(m, l0+80)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return l0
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
func Fn55579(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, b, g, h i
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 6771, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+v(k[12])))
		f = *I(p.Add(a, v(u(l0))+v(k[13])))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	c = l0 + 44
	b = *I(p.Add(a, v(u(l0))+48))
	if b == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn44265(m, c, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn44265(m, c, h)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	return l0
}
func Fn55744(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g i
	_, _, _ = a, c, e
	a = Fn8028(m, l0+24)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn53173(m, l0+16)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8033(m, l0+12)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn53170(m, l0, 0)
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 36)
		return
	}
a:
	return
}
func Fn55995(m *base.Module, l0 int32, l1 int32) {
	f := m.M
	var a, b, c, d, g, e i
	if l1 == 0 {
		goto a
	}
	a = l0
	b = l1
b:
	c = *I(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 4)))
	if c == 0 {
		goto c
	}
	d = 0
	Fn53890(m, c, d, d)
	f = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	e = b + -1
	if e != 0 {
		a = a + 4
		b = e
		goto b
	}
a:
	return
d:
	return
}
func Fn56364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f i
	if l1 == 10 {
		goto a
	}
	c = base.AtomicLoad32_8u(m, l0, i(85))
	if c != 0 {
		goto a
	}
	b = l0 + 12
	Fn8039(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = 1
	base.AtomicStore32_8(m, l0, i(85), e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = l1
	Fn8040(m, b)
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
func Fn56558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, j, k, c, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	j = Fn56561(m, d, f, l1, h, 0, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	c = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = j + l
	return
}
func Fn56572(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11173144
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = b
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		Fn9018(m, b, c-b)
		a = m.M
	}
	return l0
}
func Fn56574(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11173248
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = b
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		Fn9018(m, b, c-b)
		a = m.M
	}
	return l0
}
func Fn56689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn57541(m, c, l1, 4, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	b = 4
	Fn57541(m, e+b, l2, b, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	Fn57541(m, g+8, l3, 4, l4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn56809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	Fn56795(m, l0, l1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn54504(m, l4, c, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn56810(m, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn54503(m, l5, g, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn56823(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, j i
	b = Fn56778(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1152, 4)))
	Fn57541(m, c+12, e, 4, l0+8)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = *I(p.Add(a, v(u(b))+64))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = h
		j = *I(p.Add(a, v(u(l0))+4))
		return j
	}
a:
	return 0
}
func Fn56849(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 9, 1))))
	e = i(*B(p.Add(a, v(u(b))+8)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if d|e|f|g != 0 {
		goto a
	}
	h = Fn56848(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return h
a:
	k = Fn56850(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
b:
	return 0
}
func Fn56932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
		c = 0
		*I(p.Add(a, v(u(l1))+40)) = c
		if b == c {
		} else {
			Fn9058(m, b+-16)
			a = m.M
		}
		Fn9058(m, l1)
		a = m.M
	}
	return
}
func Fn57142(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11177248
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, v(u(l0))+12))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 24)
	a = m.M
	return
}
func Fn57257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2624, 4)))
	if b == d {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		*I(p.Add(a, v(u(l2))+28)) = g
		return
	}
	Fn58989(m, 140737, 507661, 1825)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57326(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g i
	_, _, _ = a, c, e
	a = Fn8028(m, l0+24)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn53173(m, l0+16)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8033(m, l0+12)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn53170(m, l0, 0)
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 36)
		return
	}
a:
	return
}
func Fn57466(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, e, f, h i
	_ = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			g = Fn57496(m, b+16)
			a = m.M
			Fn9018(m, b, 36)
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
		h = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, h<<2)
		a = m.M
	}
	return l0
}
func Fn57495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, f, d, g, h, j, k i
	if l1 == 0 {
	} else {
		b = l1
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = b + 16
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			if f == 0 {
			} else {
				d = f
				for {
					g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					Fn9018(m, d, 16)
					a = m.M
					if g != 0 {
						d = g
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
				k = *I(p.Add(a, v(u(c))+4))
				Fn9018(m, h, k<<2)
				a = m.M
			}
			Fn9018(m, b, 36)
			a = m.M
			if e != 0 {
				b = e
				continue
			}
			break
			break
		}
	}
	return
}
func Fn57603(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c, b, d, e, f i
	_ = d
	a = Fn9225(m, l0, l1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	b = 0
	d = Fn57589(m, l0, 398873, b, b)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	return base.B2i32(a == 0)
b:
	Fn57590(m, l1)
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	return 0
}
func Fn57653(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g i
	_, _, _ = a, c, e
	a = Fn8028(m, l0+24)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn53173(m, l0+16)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8033(m, l0+12)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn53170(m, l0, 0)
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 36)
		return
	}
a:
	return
}
func Fn57663(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 18424920, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 18424924, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 18424928, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn57685(m *base.Module, l0 int32) {
	a := m.M
	var q, e, d, r, f, b, g, h, k, l, n, o i
	var c, s, t, w, x, y, z j
	Fn54028(m, l0+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	e = 40
	d = l0 + e
	r = m.G0
	f = 48
	b = r - f
	g = b + 8
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = c
	h = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = c
	k = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = c
	l = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = c
	n = b + e
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	s = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = s
	t = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = t
	w = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = w
	x = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = x
	y = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = y
	z = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = z
	o = *I(p.Add(a, base.MemoryEA(m, 18424936, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = o & 2147483647
	if -1 < o {
	} else {
		*I(p.Add(a, u(d))) = -1
	}
	return
}
func Fn57690(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, e, f, g i
	var h j
	c = l0 + 16
	Fn53125(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e != 1 {
		goto b
	}
	f = 0
	*B(p.Add(a, u(l0))) = b(f)
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	Fn53127(m, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return h
	}
a:
	return 0
}
func Fn57817(m *base.Module, l0 int32) {
	a := m.M
	var b, d, f, c, e, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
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
	return
a:
	return
}
func Fn58022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9055(m, l1)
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
	return b
a:
	return 0
}
func Fn58094(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+24))
	e = Fn58323(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, v(u(l0))+24))
	j = Fn57815(m, e, g, h, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, v(u(l0))+80)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 1
b:
	return
a:
	return
}
func Fn58172(m *base.Module, l0 int32) {
	a := m.M
	var b, d, f, c, e, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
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
	return
a:
	return
}
func Fn58195(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn58207(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn58219(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g i
	_, _, _ = a, c, e
	a = Fn8028(m, l0+24)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn53173(m, l0+16)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8033(m, l0+12)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn53170(m, l0, 0)
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 44)
		return
	}
a:
	return
}
func Fn58225(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn58350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var c, d, a, e, f, b i
	if l0 == 0 {
		goto c
	}
	c = Fn56607(m, l2, l3)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	if l1 != 0 {
		goto d
	}
	a = 1502
e:
	return a
b:
	return 10
c:
	e = Fn54338(m, l2, l3)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	if l1 != 0 {
		goto f
	}
	b = 1502
g:
	return b
a:
	return 0
d:
	a = 1500
	goto e
f:
	b = 1500
	goto g
}
func Fn58655(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, b, g, h, j, k, l i
	d = m.G0
	Fn54291(m, l0)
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
		c = l0 + 24
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn58622(m, c, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn58622(m, c, h)
			a = m.M
			j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
			if -1 < j {
			} else {
				k = *I(p.Add(a, v(u(b))+20))
				l = *I(p.Add(a, v(u(b))+28))
				Fn9018(m, k, l&2147483647)
				a = m.M
			}
			Fn9058(m, b)
			a = m.M
		}
		return l0
	}
}
func Fn58722(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	_ = d
	Fn58546(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn58607(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+12))
	Fn9058(m, f)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = 0
	Fn53150(m, 18516420)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn58743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, b, c, d, f, g i
	if l1 != 0 {
		f = Fn54526(m, l0, l1, l2)
		e = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return f
	}
	a = i(*H(p.Add(e, base.MemoryEA(m, v(u(l0)), 1, 2))))
	b = 8
	c = (a<<(uint(b)%32) | i(u(a)>>(uint(b)%32))) & 65535
	if u(c) < 2 {
		d = 3
	} else {
		d = c + 1
	}
	return l0 + d
}
func Fn58814(m *base.Module, l0 int32) {
	var a, b, c, d, e, f, g i
	_, _, _ = a, c, e
	a = Fn8028(m, l0+24)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn53173(m, l0+16)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8033(m, l0+12)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn53170(m, l0, 0)
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 48)
		return
	}
a:
	return
}
func Fn58861(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 18516784, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 18516788, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 18516792, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn58862(m *base.Module) {
	a := m.M
	var c, b, d, e i
	c = 0
	b = Fn58863(m, c, 11200044)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18516768, 4))) = b
	if b != 0 {
		goto b
	}
	Fn58989(m, 205404, 503479, 436)
	a = m.M
	e = m.ExcPending
	if e != 0 {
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
func Fn58879(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	Fn58874(m, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn58876(m, a+12)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn58969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	f = Fn58970(m, b, 0, c, d, e, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+200)) = f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	*I(p.Add(a, v(u(l0))+204)) = h + -1
	return
}
func Fn58996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d i
	if l2 != 0 {
		goto a
	}
	Fn58989(m, 341666, 505753, 665)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn58997(m, l0, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l2
		return b
	}
b:
	return 0
}
func Fn59141(m *base.Module, l0 int32) int32 {
	var b, a i
	if l0&-8368 != 0 {
		a = 0
	} else {
		b = 1
		if u(l0+-10) < 4 {
			a = b
		} else {
			if u(l0+-8232) < 2 {
				a = b
			} else {
				if l0 == 133 {
					a = b
				} else {
					a = 0
				}
			}
		}
	}
	return a
}
func Fn59255(m *base.Module) int32 {
	a := m.M
	var d, c, e, f, g, b i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525388, 4)))
	if c == d {
		goto b
	}
	e = Fn59253(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn60393(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	b = 0
	*I(p.Add(a, k[14])) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18525380), 4))), u(b))
	return 1
a:
	return 0
}
func Fn59269(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_, _ = b, d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11295884
	b = Fn60353(m, l0+72)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11295156
	d = Fn60353(m, l0+4)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return l0
	}
a:
	return 0
}
func Fn59277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b < d {
		c = b
	} else {
		if 0 < l2 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
		} else {
			*I(p.Add(a, u(l3))) = 15
		}
		c = 1
	}
	return c
}
func Fn59289(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f i
	_ = e
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = Fn59301(m, d, l1, l2, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn59340(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e i
	c = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	Fn60451(m, b, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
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
func Fn59538(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11254864
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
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
	Fn60393(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
}
func Fn59545(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11254896
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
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
	Fn60393(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
}
func Fn59561(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn60054(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	Fn60451(m, e, 1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return l0
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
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
func Fn59756(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11294444
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn60048(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		m.ExcPending = 0
		m.G0 = b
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
		return l0
	}
}
func Fn59760(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11294468
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn60048(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		m.ExcPending = 0
		m.G0 = b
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
		return l0
	}
}
func Fn59852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b < d {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	f = *I(p.Add(a, v(u(l0))+108))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if e == g {
		goto b
	}
	*I(p.Add(a, u(l1))) = 25
	return 0
a:
	return c
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	c = h
	goto a
}
func Fn59862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, e, g, h i
	_ = g
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 2))))
	if b&1 != 0 {
		goto a
	}
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	d = base.I32_extend16_s(b)
	if d < c {
		goto b
	}
	e = d >> 5
c:
	g = Fn60383(m, l1, l0+200, c, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
a:
	return l1
b:
	e = f
	goto c
d:
	return 0
}
func Fn59874(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_, _ = b, d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11295884
	b = Fn60353(m, l0+72)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11295156
	d = Fn60353(m, l0+4)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return l0
	}
a:
	return 0
}
func Fn59997(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d <= b {
		c = 65535
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		f = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+b<<1)), 0, 2))))
		c = f
	}
	return c & 65535
}
func Fn60175(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18526260, 4)))
	Fn8039(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(d))
	Fn8040(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18526268, 4)))
	Fn8006(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn60224(m *base.Module) int32 {
	a := m.M
	var d, c, e, f, g, b i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18527420, 4)))
	if c == d {
		goto b
	}
	e = Fn60221(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn60393(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	b = 0
	*I(p.Add(a, k[15])) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18527424), 4))), u(b))
	return 1
a:
	return 0
}
func Fn60428(m *base.Module, l0 int32, l1 int32) int32 {
	switch l1 + -4102 {
	case 0:
		return 104
	case 1:
		return 5
	default:
		if l1 != 4096 {
			if l1 == 4117 {
				return 2
			}
			return -1
		}
		return 22
	}
}
func Fn60439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, n, c, d, h, o, j, k, l, e, q, a, f i
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	d = c + 12
	h = -1
	if d == g {
		a = h
		goto a
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 0 < o {
		a = h
		goto a
	}
	if u(l1) < 1114112 {
		goto c
	}
	*I(p.Add(b, u(d))) = 1
	f = -1
b:
	m.G0 = c + 16
	return f
a:
	f = a
	goto b
c:
	j = 0
	k = Fn59903(m, l1, j)
	b = m.M
	l = k & 1023
	e = k & 4095
	if !(1024 <= u(e)) {
		f = l
		goto b
	}
	if u(e) < 2048 {
		a = j
		goto a
	}
	if u(e) < 3072 {
		a = 1
		goto a
	}
	q = i(*H(p.Add(b, base.MemoryEA(m, v(u(l<<1)), 11354736, 2))))
	a = q
	goto a
}
func Fn60441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, e, h, j, l, b, n, o, f, q, c i
	d = 0
	if 65535 < l1 {
		c = d
	} else {
		if 55295 < u(l1) {
			if 65535 < u(l1) {
				if 1114111 < u(l1) {
					b = 5364
				} else {
					j = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>10)&4194302)), 11407600, 2))))
					l = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>4)&126+j<<1)), 11403440, 2))))
					b = l<<2 + l1&31
				}
			} else {
				if u(l1) < 56320 {
					e = 640
				} else {
					e = 0
				}
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+i(u(l1)>>4)&268435454)), 11403440, 2))))
				b = h<<2 + l1&31
			}
		} else {
			g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>4)&268435454)), 11403440, 2))))
			b = g<<2 + l1&31
		}
		n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11403440, 2))))
		o = *I(p.Add(a, base.MemoryEA(m, v(u((2+n)<<2+i(k[16]))), 0, 4)))
		f = i(u(o)>>5) & 31
		if 9 < u(f) {
			c = d
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 11516864, 4)))
			c = q
		}
	}
	return c
}
func Fn60497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, t, g, f, h, o, w, x, b, d, q, j, y, r, z, A i
	var B, s, C, k, D, c, e, l i
	n = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if n < t {
		l = n
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if f&-268435456 != 1610612736 {
			s = 0
			if 268435455 < u(f) {
				c = s
				e = s
			} else {
				if f != 0 {
					C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
					k = C + f<<2
				} else {
					k = 11533088
				}
				D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				c = k + 4
				e = D
			}
		} else {
			h = f & 268435455
			o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
			if o <= h {
				x = *I(p.Add(a, v(u(g))+8))
				b = x + (h-o)<<1
			} else {
				w = *I(p.Add(a, v(u(g))+24))
				b = w + h<<1
			}
			d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
			if d&64512 == 56320 {
				if 57326 < u(d) {
					if 57342 < u(d) {
						A = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
						B = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
						c = b + 6
						e = A<<16 | B
					} else {
						z = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
						c = b + 4
						e = d<<16 | z + 537985024
					}
				} else {
					c = b + 2
					e = d & 1023
				}
			} else {
				if d == 0 {
					r = b
				} else {
					q = b
					for {
						j = q + 2
						y = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
						if y != 0 {
							q = j
							continue
						}
						break
						break
					}
					r = j
				}
				c = b
				e = (r - b) >> 1
			}
		}
		if l1 == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
		}
		if c != 0 {
			l = c
		} else {
			*I(p.Add(a, u(l2))) = 17
			l = 0
		}
	}
	return l
}
func Fn60600(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if c&32 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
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
	*I(p.Add(a, v(u(l0))+60)) = 0
a:
	return
c:
	return
}
func Fn60630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, b, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn60626(m, l0, c+1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	if d == 0 {
	} else {
		b = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = b + 1
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(f+b<<2)), 0, 4))) = l1
	}
	return
}
func Fn60691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, d, h, j, e, k, l i
	_, _ = j, l
	if l1 != 35 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	c = f + 536
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g&15 != 0 {
		goto b
	}
	d = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if h == d {
		goto c
	}
b:
	j = Fn9547(m, c, 0)
	a = m.M
c:
	e = *I(p.Add(a, v(u(l0))+508))
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 1))) = b(k)
	l = Fn9550(m, e+536)
	a = m.M
a:
	return 0
}
func Fn60704(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, f, e, g i
	_ = g
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18527552, 4)))
	*I(p.Add(a, k[17])) = c
	if b == c {
	} else {
		d = 0
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		Fn60716(m, f)
		a = m.M
		e = *I(p.Add(a, u(b)))
		*I(p.Add(a, u(b))) = d
		if e == d {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		Fn9018(m, b, 44)
		a = m.M
	}
	g = *I(p.Add(a, base.MemoryEA(m, 18527524, 0, 4)))
	return 0
}
func Fn60734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2080, 8)))
			*J(p.Add(a, v(u(b))+2080)) = g + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = Fn60810(m, d, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn60735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2088, 8)))
			*J(p.Add(a, v(u(b))+2088)) = g + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = Fn60811(m, d, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn60739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, f, b, x, d, c, n, y, z, o, q, A, r, C, D, g i
	var E, s, F, e, h, G, H, t, w, k i
	var K j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	if f == 0 {
		goto a
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 2104, 8)))
	*J(p.Add(a, v(u(f))+2104)) = K + 1
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = x + 1
	*I(p.Add(a, v(u(b))+12)) = d
	c = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(n) <= u(d) {
		goto c
	}
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	e = y + z
d:
	*I(p.Add(a, v(u(b))+4)) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 1))))
	if G != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 48
	H = m.G1
	t = 134
	*I(p.Add(a, base.MemoryEA(m, v(u(H+496)), 0, 4))) = t
	k = t
b:
	return k
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	q = o + n
	A = base.I32_rem_u_s(q, o)
	r = q - A
	*I(p.Add(a, v(u(b))+16)) = r
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	D = *I(p.Add(a, v(u(c))+124))
	g = C + D
	if u(r) < u(g) {
		goto f
	}
	*I(p.Add(a, v(u(b))+16)) = g
	if !(u(d) < u(g)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 0
		E = m.G1
		s = 137
		*I(p.Add(a, base.MemoryEA(m, v(u(E+496)), 0, 4))) = s
		k = s
		goto b
	}
f:
	F = Fn60775(m, c, d)
	a = m.M
	e = F
	goto d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 50
	if h == 0 {
		goto g
	}
	base.MemoryCopy(m, l1, e, h)
g:
	w = 0
	*I(p.Add(a, v(u(b))+8)) = w
	k = w
	goto b
}
func Fn60741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, f, g, e, h i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if f&2 == c {
		e = c
	} else {
		g = *I(p.Add(a, v(u(b))+4))
		e = g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = e
	h = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = h
	return
}
func Fn60745(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn60773(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 332, 4)))
	if h != 0 {
	} else {
		j = *I(p.Add(a, v(u(l0))+472))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
		*I(p.Add(a, v(u(b))+120)) = k + 1
	}
	return 0
}
func Fn60822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	Fn60821(m, l0, 256168, l1, l2)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn60843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2128, 8)))
			*J(p.Add(a, v(u(b))+2128)) = g + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = Fn61188(m, d, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn60844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2048, 8)))
			*J(p.Add(a, v(u(b))+2048)) = g + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = Fn61018(m, d, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn61160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 2))))
	b = l1 + d
	if b == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		base.MemoryCopy(m, l3, e, b)
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = i(*H(p.Add(a, v(u(l0))+14)))
	*I(p.Add(a, u(l2))) = f + l1 + c
	return c
}
func Fn61235(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if c != 0 {
		d = Fn61001(m, l0)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		f = *I(p.Add(a, v(u(l0))+960))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
		Fn9058(m, g)
		a = m.M
		h = *I(p.Add(a, v(u(l0))+960))
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4))) = 0
		return d
	}
	return 0
}
func Fn61271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2104, 8)))
			*J(p.Add(a, v(u(b))+2104)) = g + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = Fn61323(m, d, l1, -1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn61353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c i
	if l3 == -1 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
		if b != 0 {
		} else {
			*I(p.Add(a, v(u(l0))+492)) = l3
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0 + 472
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4))) = c
	return l2 + 4
}
func Fn61360(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+276)) = 64
	c = 0
	*I(p.Add(a, v(u(l0))+512)) = c
	return c
b:
	return 0
}
func Fn61456(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, j, k, l, d, c, e, n, o i
	_ = o
	f = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(f+544)), 0, 4))) = l0
	if l0 == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, 0, 18527928, 4)))
		h = m.G1
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h+376)), 0, 4)))
		if g == j {
		} else {
			k = 0
			l = m.G0
			d = 16
			c = l - d
			m.G0 = c
			e = Fn9482(m, c, l0+2164, 15)
			a = m.M
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(k)
			n = Fn9565(m)
			a = m.M
			o = Fn9567(m, n, e)
			a = m.M
			m.G0 = c + d
		}
	}
	return
}
func Fn61517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b i
	var e j
	if l0 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
		*I(p.Add(a, v(u(l0))+128)) = c + l1
		d = i(*B(p.Add(a, v(u(l0))+8)))
		if d&4 == 0 {
		} else {
			b = *I(p.Add(a, v(u(l0))+56))
			e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 816, 8)))
			*J(p.Add(a, v(u(b))+816)) = e + base.I64_extend_i32_u(l1)
		}
	}
	return
}
func Fn61656(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 18667096, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 18667100, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 18667104, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn61851(m *base.Module, l0 int32) {
	var j u
	a := m.M
	var c, e, k, d, l, g, n, o, q, h, f, r, s, t i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = 0
c:
	j++
	if j&8191 == 0 {
		base.SpinRelax()
	}
	k = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+e, i(0), 4)))))
	if d == k {
		goto a
	}
	l = 68
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(c) < u(g) {
		goto a
	}
	if u(n+o*704) <= u(c) {
		goto a
	}
	q = base.I32_rem_u_s(c-g, i(704))
	if q == 0 {
		f = c
		goto d
	}
a:
	h = e + 4
	if h != 16384 {
		e = h
		goto c
	}
	f = 0
d:
	if f == 0 {
		goto b
	}
	r = i(*B(p.Add(a, v(u(l0))+5)))
	if r != 1 {
		goto b
	}
	Fn61848(m, l0+40, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	t = 0
	*B(p.Add(a, v(u(l0))+5)) = b(t)
b:
	return
e:
	return
}
func Fn61896(m *base.Module) {
	var c u
	a := m.M
	var aF, z, q, aG, aa, aH, aI, aJ, ab, aK, A, aL, j, ac, e, aM i
	var aN, aO, C, D, ad, ae, E, r, aP, af, aQ, aR, ag, aS, F, aT i
	var l, ah, f, aU, aV, aW, G, H, ai, aj, J, s, aX, ak, aY, aZ i
	var al, a0, K, a1, a2, n, am, g, a3, a4, a5, L, N, an, ao, O i
	var t, a6, ap, a7, a8, aq, d, a9, P, Q, ar, as, ba, bb, R, bc i
	var at, bd, be, bf, bg, bh, bi, S, T, bj, bk, bl, au, av, V, w i
	var bm, aw, bn, bo, ax, bp, W, bq, o, ay, h, br, bs, bt, bu, X i
	var Y, az, aA, Z, x, bv, aB, bw, bx, aC, by, bz, bA, bB, bC, y i
	var aD, aE i
	_, _, _, _, _, _, _, _, _, _, _ = aG, aK, aP, aS, aX, a0, a6, bm, bp, bv, by
	Fn61888(m, 18543032, 25674)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto q
	}
	z = 0
r:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z<<2, i(18543188), 4)))))
	if q == 0 {
		goto e
	}
	aG = 68
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	aI = 72
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(72), 4)))))
	ab = aH + aJ*aI
	if u(ab) <= u(aa) {
		goto e
	}
	aK = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	aL = *I(p.Add(a, k[18]))
	j = aa
s:
	ac = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+24)), 0, 4)))
	if u(e) < u(A) {
		goto a
	}
	if u(A+aL<<8) <= u(e) {
		goto a
	}
	if e == 0 {
		goto a
	}
	if (e-A)&255 != 0 {
		C = ac
		D = 0
		goto f
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	aN = i(*B(p.Add(a, k[19])))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	C = aM & aN & 1
	D = aO
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(C)
	*B(p.Add(a, base.MemoryEA(m, v(u(j+8)), 0, 1))) = b(D)
	ad = j + 72
	if u(ad) < u(ab) {
		j = ad
		goto s
	}
e:
	ae = z + 1
	if ae != 1024 {
		z = ae
		goto r
	}
	E = 0
t:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E<<2, i(18547464), 4)))))
	if r == 0 {
		goto g
	}
	aP = 68
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	ag = aQ + aR<<6
	if u(ag) <= u(af) {
		goto g
	}
	aS = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	aT = *I(p.Add(a, k[20]))
	l = af
u:
	ah = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 4)))
	if u(f) < u(F) {
		goto b
	}
	if u(F+aT<<8) <= u(f) {
		goto b
	}
	if f == 0 {
		goto b
	}
	if (f-F)&255 != 0 {
		G = ah
		H = 0
		goto h
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	aV = i(*B(p.Add(a, k[19])))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))))
	G = aU & aV & 1
	H = aW
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(G)
	*B(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 1))) = b(H)
	ai = l + 64
	if u(ai) < u(ag) {
		l = ai
		goto u
	}
g:
	aj = E + 1
	if aj != 256 {
		E = aj
		goto t
	}
	J = 0
v:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, J<<2, i(18548668), 4)))))
	if s == 0 {
		goto i
	}
	aX = 68
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4)))))
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4)))))
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(72), 4)))))
	al = aY + aZ*704
	if u(al) <= u(ak) {
		goto i
	}
	a0 = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	a1 = *I(p.Add(a, k[21]))
	a2 = i(*B(p.Add(a, k[19])))
	n = ak
w:
	am = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n+540)), 0, 4)))
	if u(g) < u(K) {
		goto c
	}
	if u(K+a1*320) <= u(g) {
		goto c
	}
	a3 = base.I32_rem_u_s(g-K, i(320))
	if g == 0 {
		goto c
	}
	if a3 != 0 {
		L = am
		N = 0
		goto j
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	L = a4 & a2 & 1
	N = a5
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(n+5)), 0, 1))) = b(N)
	*B(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 1))) = b(L)
	an = n + 704
	if u(an) < u(al) {
		n = an
		goto w
	}
i:
	ao = J + 1
	if ao != 4096 {
		J = ao
		goto v
	}
	O = 0
x:
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O<<2, i(18565232), 4)))))
	if t == 0 {
		goto k
	}
	a6 = 68
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	a7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(72), 4)))))
	aq = a7 + a8*9216
	if u(aq) <= u(ap) {
		goto k
	}
	d = ap
y:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	P = Fn61959(m, 18576044, a9)
	a = m.M
	if P == 0 {
		goto z
	}
	Q = 0
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 1))))
	if ar != 1 {
		R = Q
		goto l
	}
	as = 0
	ba = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if ba&1 == as {
		R = as
		goto l
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700036, 1))))
	R = bb
l:
	bc = R & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(bc)
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 5, 1))))
	bd = 0
	be = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700037, 1))))
	bf = at & be
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(bf)
	if ar == bd {
		S = Q
		goto m
	}
	bg = 0
	bh = i(*B(p.Add(a, k[19])))
	if bh&1 == bg {
		S = Q
		goto m
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700228, 1))))
	S = bi
m:
	T = 1
	bj = S & T
	*B(p.Add(a, base.MemoryEA(m, v(u(d+T)), 0, 1))) = b(bj)
	bk = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700229, 1))))
	bl = at & bk & T
	*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))) = b(bl)
A:
	au = d + 9216
	if u(au) < u(aq) {
		d = au
		goto y
	}
k:
	av = O + 1
	if av != 1024 {
		O = av
		goto x
	}
	V = 0
B:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V<<2, i(18569508), 4)))))
	if w == 0 {
		goto n
	}
	bm = 68
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(68), 4)))))
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(68), 4)))))
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(72), 4)))))
	ax = bn + bo*224
	if u(ax) <= u(aw) {
		goto n
	}
	bp = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	bq = *I(p.Add(a, k[22]))
	o = aw
C:
	ay = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o+88)), 0, 4)))
	if u(h) < u(W) {
		goto d
	}
	if u(W+bq*320) <= u(h) {
		goto d
	}
	br = base.I32_rem_u_s(h-W, i(320))
	if h == 0 {
		goto d
	}
	if br != 0 {
		X = ay
		Y = 0
		goto o
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	bt = i(*B(p.Add(a, k[19])))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 5, 1))))
	X = bs & bt & 1
	Y = bu
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(X)
	*B(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 1))) = b(Y)
	az = o + 224
	if u(az) < u(ax) {
		o = az
		goto C
	}
n:
	aA = V + 1
	if aA != 256 {
		V = aA
		goto B
	}
	Z = 0
D:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Z<<2, i(18570712), 4)))))
	if x == 0 {
		goto p
	}
	bv = 68
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	bx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(72), 4)))))
	aC = bw + bx<<9
	if u(aC) <= u(aB) {
		goto p
	}
	by = 0
	bz = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700612, 1))))
	bA = i(*B(p.Add(a, k[19])))
	bB = bz & bA & 1
	bC = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700613, 1))))
	y = aB
E:
	*B(p.Add(a, base.MemoryEA(m, v(u(y+5)), 0, 1))) = b(bC)
	*B(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 1))) = b(bB)
	aD = y + 512
	if u(aD) < u(aC) {
		y = aD
		goto E
	}
p:
	aE = Z + 1
	if aE != 1024 {
		Z = aE
		goto D
	}
	return
q:
	return
a:
	C = ac
	D = 0
	goto f
b:
	G = ah
	H = 0
	goto h
c:
	L = am
	N = 0
	goto j
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	goto A
d:
	X = ay
	Y = 0
	goto o
}
func Fn62028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, j, k, c, d, e, l, n, o, q, r, s, t, w i
	_ = j
	if l1 == 0 {
		c = 0
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if d == c {
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
			if q != 1 {
			} else {
				r = 1
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(r)
				s = m.G1
				t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6244, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = w
			}
		} else {
			e = d + c
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
			o = l | n
			*B(p.Add(a, u(e))) = b(o)
		}
		return
	}
	f = Fn9478(m, l1)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, l0, l1, f, 16044356)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	return
}
func Fn62138(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 18733216, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 18733220, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 18733224, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn62457(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn62468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	var g j
	Fn62467(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	g = Fn62461(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if base.B2i32(g == 0) == 0 {
		goto b
	}
	return 137
a:
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, f, l1, b)
c:
	return 0
}
func Fn62823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, o, b, c, j, q, r, s, k, d, t, w, l, e, f i
	var x, y, z, A, C, g i
	h = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if n&2 != 0 {
		g = h
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(o) < 3 {
		goto c
	}
	b = l0 + 1828
	c = l1 + 24
	j = 128
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if q != 0 {
		goto d
	}
	e = j
	f = c
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 656, 4)))
	z = i(*B(p.Add(a, v(u(b))+12)))
	A = *I(p.Add(a, v(u(b))+8))
	C = Fn63386(m, 0, f, x, l0+1841, y, z, A)
	a = m.M
	if C == 0 {
		g = h
		goto a
	}
c:
	g = 1
a:
	return g
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	s = Fn27273(m)
	a = m.M
	k = *I(p.Add(a, v(u(l1))+156))
	if u(s+-1) < u(r) {
		goto e
	}
	d = c
f:
	if k == 0 {
		e = j
		f = d
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+164))
	w = Fn27273(m)
	a = m.M
	if u(w+-1) < u(t) {
		goto g
	}
	l = 128
h:
	e = l
	f = d
	goto b
e:
	d = k
	goto f
g:
	l = 136
	goto h
}
func Fn62854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, o, b, c, j, q, r, s, k, d, t, w, l, e, f i
	var x, y, z, A, C, g i
	h = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if n&2 != 0 {
		g = h
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(o) < 2 {
		goto c
	}
	b = l0 + 1328
	c = l1 + 24
	j = 128
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if q != 0 {
		goto d
	}
	e = j
	f = c
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 656, 4)))
	z = i(*B(p.Add(a, v(u(b))+12)))
	A = *I(p.Add(a, v(u(b))+8))
	C = Fn63386(m, 0, f, x, l0+1341, y, z, A)
	a = m.M
	if C == 0 {
		g = h
		goto a
	}
c:
	g = 1
a:
	return g
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	s = Fn27273(m)
	a = m.M
	k = *I(p.Add(a, v(u(l1))+156))
	if u(s+-1) < u(r) {
		goto e
	}
	d = c
f:
	if k == 0 {
		e = j
		f = d
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+164))
	w = Fn27273(m)
	a = m.M
	if u(w+-1) < u(t) {
		goto g
	}
	l = 128
h:
	e = l
	f = d
	goto b
e:
	d = k
	goto f
g:
	l = 136
	goto h
}
func Fn62898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, o, b, c, j, q, r, s, k, d, t, w, l, e, f i
	var x, y, z, A, C, g i
	h = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if n&2 != 0 {
		g = h
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(o) < 2 {
		goto c
	}
	b = l0 + 536
	c = l1 + 24
	j = 128
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if q != 0 {
		goto d
	}
	e = j
	f = c
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 656, 4)))
	z = i(*B(p.Add(a, v(u(b))+12)))
	A = *I(p.Add(a, v(u(b))+8))
	C = Fn63386(m, 0, f, x, l0+549, y, z, A)
	a = m.M
	if C == 0 {
		g = h
		goto a
	}
c:
	g = 1
a:
	return g
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	s = Fn27273(m)
	a = m.M
	k = *I(p.Add(a, v(u(l1))+156))
	if u(s+-1) < u(r) {
		goto e
	}
	d = c
f:
	if k == 0 {
		e = j
		f = d
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+164))
	w = Fn27273(m)
	a = m.M
	if u(w+-1) < u(t) {
		goto g
	}
	l = 128
h:
	e = l
	f = d
	goto b
e:
	d = k
	goto f
g:
	l = 136
	goto h
}
func Fn63348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	_ = t
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	if c != 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
		t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l0, l1, c, 16044356)
		a = m.M
		w = m.ExcPending
		if w != 0 {
			return
		}
		return
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == d {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
		if k != 1 {
		} else {
			l = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(l)
			n = m.G1
			o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 6244, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = q
		}
	} else {
		f = e + d
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
		j = g | h
		*B(p.Add(a, u(f))) = b(j)
	}
	return
}
func Fn63350(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	_ = t
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	if c != 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
		t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l0, l1, c, 16044356)
		a = m.M
		w = m.ExcPending
		if w != 0 {
			return
		}
		return
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == d {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
		if k != 1 {
		} else {
			l = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(l)
			n = m.G1
			o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 6244, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = q
		}
	} else {
		f = e + d
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
		j = g | h
		*B(p.Add(a, u(f))) = b(j)
	}
	return
}
func Fn64408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2136, 8)))
			*J(p.Add(a, v(u(b))+2136)) = g + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = Fn64491(m, d, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn64427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, d i
	e = 131
	if l1 != 1 {
		d = e
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if f == 0 {
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 57, 1))))
	if g&1 == 0 {
		d = e
		goto a
	}
b:
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 57, 1))) = b(h)
	d = 0
a:
	return d
}
func Fn64478(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn7929(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn64510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn64510(m, l0, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn64510(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn64505(m, l0+8, l1)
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
func Fn64540(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11578368
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	Fn64510(m, l0+400, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn64478(m, l0+408)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*I(p.Add(a, u(l0))) = 11578324
		return l0
	}
a:
	return 0
}
func Fn64546(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	_ = f
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	if c == b {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn64547(m, l0+8, c, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	f = Fn64478(m, l0+8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return l0
	}
b:
	return 0
}
func Fn64587(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l1 == 0 {
		goto a
	}
	a = l1
b:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	Fn64584(m, a+8)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	Fn9058(m, a)
	b = m.M
	if c != 0 {
		a = c
		goto b
	}
a:
	return
c:
	return
}
func Fn64591(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, e, c, d i
	a = 0
	b = 11578972
a:
	e = *I(p.Add(f, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == l0 {
		d = a
		goto b
	}
	c = a + 1
	if c != 31 {
		a = c
		b = b + 16
		goto a
	}
	d = -1
b:
	return d
}
func Fn64640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l3
	d = Fn9444(m, l0, l1, l2, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn64645(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn64587(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn64684(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn16220(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	return l0
b:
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
func Fn64794(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11581172
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, b, c-b)
		a = m.M
	}
	return l0
}
func Fn64806(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 23988064, 4)))
	if a == c {
	} else {
		d = 0
		*I(p.Add(b, base.MemoryEA(m, 0, 23988068, 4))) = a
		e = *I(p.Add(b, base.MemoryEA(m, 0, 23988072, 4)))
		Fn9018(m, a, e-a)
		b = m.M
	}
	return
}
func Fn64971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, b i
	switch l1 {
	case 0:
		a = l0
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
		b = 1
	}
d:
	return b
a:
	d = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	b = 0
	goto d
c:
	a = l0 + 16
	goto a
b:
	a = l0 + 8
	goto a
}
func Fn64992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, f, c, g, h, e i
	b = 0
	d = base.B2i32(l0 == b) | base.B2i32(l1 == b) | base.B2i32(l2 == b)
	if d != 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
		if h < 0 {
			e = g
		} else {
			e = c
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	}
	return d
}
func Fn65051(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, h, j, k, f, g, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == e {
		} else {
			b = e + -16
			for {
				h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
				if -1 < h {
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					Fn9018(m, j, k&2147483647)
					a = m.M
				}
				if b != c {
					b = b + -16
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, v(u(d))+4)) = c
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
		Fn9018(m, g, l-g)
		a = m.M
	}
	return
}
func Fn65183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, j, q, c, r, d, s, k, l, t, n, o, e i
	f = l1
	g = -1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if 4 < u(h) {
		e = g
	} else {
		if i(1)<<(uint(h)%32)&22 == 0 {
			e = g
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 1))) = b(f)
			j = 0
			q = m.G0
			c = q - 32
			m.G0 = c
			r = *I(p.Add(a, u(l0)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = j
			d = Fn9069(m, r, 3, c+16)
			a = m.M
			if j <= d {
				s = *I(p.Add(a, u(l0)))
				if f != 0 {
					k = d & 2147483643
				} else {
					k = d | 4
				}
				*I(p.Add(a, u(c))) = k
				l = -1
				t = Fn9069(m, s, 4, c)
				a = m.M
				if t == l {
					n = l
				} else {
					n = 0
				}
				o = n
			} else {
				o = -1
			}
			m.G0 = c + 32
			e = o
		}
	}
	return e
}
func Fn65220(m *base.Module, l0 int32) int32 {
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
func Fn65264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	q := m.M
	var a, f, c, d, e, g, h, j, k, l, b, n, o i
	if u(l4) < u(l2) {
		goto b
	}
	a = l2
c:
	if a != 0 {
		goto d
	}
	if l5 != 0 {
		goto e
	}
	f = l2
f:
	return f - l4
d:
	c = 0
	if a == c {
		b = c
		goto a
	}
	d = l1
	e = l3
	g = a
g:
	h = i(*B(p.Add(q, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = i(*B(p.Add(q, base.MemoryEA(m, v(u(e)), 0, 1))))
	if h != j {
		goto h
	}
	k = 1
	l = g + -1
	if l != 0 {
		d = d + k
		e = e + k
		g = l
		goto g
	}
	b = c
a:
	if l5 != 0 {
		goto i
	}
	n = l2
j:
	if b != 0 {
		goto k
	}
	o = n - l4
l:
	return o
b:
	a = l4
	goto c
e:
	f = 0
	goto f
h:
	b = h - j
	goto a
i:
	n = a
	goto j
k:
	o = b
	goto l
}
func Fn65347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	q := m.M
	var a, f, c, d, e, g, h, j, k, l, b, n, o i
	if u(l4) < u(l2) {
		goto b
	}
	a = l2
c:
	if a != 0 {
		goto d
	}
	if l5 != 0 {
		goto e
	}
	f = l2
f:
	return f - l4
d:
	c = 0
	if a == c {
		b = c
		goto a
	}
	d = l1
	e = l3
	g = a
g:
	h = i(*B(p.Add(q, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = i(*B(p.Add(q, base.MemoryEA(m, v(u(e)), 0, 1))))
	if h != j {
		goto h
	}
	k = 1
	l = g + -1
	if l != 0 {
		d = d + k
		e = e + k
		g = l
		goto g
	}
	b = c
a:
	if l5 != 0 {
		goto i
	}
	n = l2
j:
	if b != 0 {
		goto k
	}
	o = n - l4
l:
	return o
b:
	a = l4
	goto c
e:
	f = 0
	goto f
h:
	b = h - j
	goto a
i:
	n = a
	goto j
k:
	o = b
	goto l
}
func Fn65363(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, d, g, e i
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 44, 4)))
	a = 0
	for {
		d = l1 + a
		g = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
		e = i(*B(p.Add(c, base.MemoryEA(m, v(u(f+g)), 0, 1))))
		*B(p.Add(c, u(d))) = b(e)
		if e != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	return a + 0
}
func Fn65364(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, d, g, e i
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 4)))
	a = 0
	for {
		d = l1 + a
		g = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
		e = i(*B(p.Add(c, base.MemoryEA(m, v(u(f+g)), 0, 1))))
		*B(p.Add(c, u(d))) = b(e)
		if e != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	return a + 0
}
func Fn65365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var f, d, a, g, h, e i
	if l2 == 0 {
	} else {
		f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 44, 4)))
		d = l2
		a = l1
		for {
			g = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
			h = i(*B(p.Add(c, base.MemoryEA(m, v(u(f+g)), 0, 1))))
			*B(p.Add(c, u(a))) = b(h)
			e = d + -1
			if e != 0 {
				d = e
				a = a + 1
				continue
			}
			break
			break
		}
	}
	return l2
}
func Fn65366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var f, d, a, g, h, e i
	if l2 == 0 {
	} else {
		f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 4)))
		d = l2
		a = l1
		for {
			g = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
			h = i(*B(p.Add(c, base.MemoryEA(m, v(u(f+g)), 0, 1))))
			*B(p.Add(c, u(a))) = b(h)
			e = d + -1
			if e != 0 {
				d = e
				a = a + 1
				continue
			}
			break
			break
		}
	}
	return l2
}
func Fn65370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l4
	d = Fn9444(m, l1, l2, l3, l4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn65529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, b i
	if u(l2+2) <= u(l3) {
		if u(l1) <= 65535 {
			a = 8
			b = l1<<(uint(a)%32) | i(u(l1&65280)>>(uint(a)%32))
			*H(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(b)
			return 2
		}
		return 0
	}
	return -102
}
func Fn65532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	g := m.M
	var c, h, a, d, e, f i
	c = l3
	if u(l2) < 2 {
	} else {
		h = i(u(c) >> 8)
		a = l1
		d = l2
		for {
			*B(p.Add(g, base.MemoryEA(m, v(u(a)), 0, 1))) = b(h)
			e = 1
			*B(p.Add(g, base.MemoryEA(m, v(u(a+e)), 0, 1))) = b(c)
			f = d + -2
			if u(e) < u(f) {
				a = a + 2
				d = f
				continue
			}
			break
			break
		}
	}
	return
}
func Fn65719(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 14721240
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+20))
		d = *I(p.Add(a, v(u(l0))+28))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 40)
	a = m.M
	return
}
func Fn65740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, n, o, q, r, s, k, t, b, c, C, d, D, w, E i
	var e, F, x, G, f, H, g, y, z, A, l i
	_, _ = D, F
	h = l0
	j = l1
	n = 16
b:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if o != q {
		goto c
	}
	r = 1
	s = n + -1
	if s != 0 {
		h = h + r
		j = j + r
		n = s
		goto b
	}
	k = 0
d:
	if k < 0 {
		l = 1
		goto a
	}
	if k != 0 {
		l = 0
		goto a
	}
	t = 16
	b = l0 + t
	c = l1 + t
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	D = base.B2i32(d < 0)
	if d < 0 {
		goto e
	}
	w = b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	F = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	x = c
h:
	G = *I(p.Add(a, v(u(c))+4))
	if e < 0 {
		goto i
	}
	f = e
j:
	H = *I(p.Add(a, v(u(b))+4))
	if d < 0 {
		goto k
	}
	g = d
l:
	if u(f) < u(g) {
		goto m
	}
	y = g
n:
	z = Fn9463(m, w, x, y)
	a = m.M
	if z != 0 {
		goto o
	}
	A = base.B2i32(u(g) < u(f))
p:
	l = A
a:
	return l
c:
	k = o - q
	goto d
e:
	w = C
	goto f
g:
	x = E
	goto h
i:
	f = G
	goto j
k:
	g = H
	goto l
m:
	y = f
	goto n
o:
	A = base.B2i32(z < 0)
	goto p
}
func Fn65774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b, d, e, f, c i
	a = 0
	b = Fn65770(m, l0, l5, l6, a, a, a, l7, base.I64_extend_i32_u(l4), a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if 4294967176 < u(b) {
		c = b
		goto b
	}
	e = Fn65773(m, l0, l1, l2, l3, l4)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = e
b:
	return c
a:
	return 0
}
func Fn66031(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	if d != 0 {
		goto a
	}
	Fn66309(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
func Fn66055(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	if d != 0 {
		goto a
	}
	Fn66309(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
func Fn66078(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	if d != 0 {
		goto a
	}
	Fn66309(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
func Fn66127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k, l j
	c = m.G1
	b = c + 576
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if k != l {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	e = Fn66118(m, d, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return e
a:
	g = Fn66117(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
b:
	return 0
}
func Fn66257(m *base.Module, l0 int32) {
	a := m.M
	var f, o, q, g, r, h, s, k, c, b, t, l, w, x, n, d i
	var y i
	var e, z j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 7, 1))))
	if o == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = q + 1
	*I(p.Add(a, v(u(l0))+4)) = g
	r = i(*B(p.Add(a, v(u(f))+6)))
	if g < r {
		goto a
	}
b:
	h = *I(p.Add(a, u(l0)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 7, 1))))
	if s == 0 {
		goto c
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	k = base.I32_wrap_i64(e)
	z = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	if j(v(e)>>32) != z {
		goto a
	}
	c = k
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 7, 1))))
	if t != 0 {
		goto e
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, v(u(l0))+4)) = l
	w = i(*B(p.Add(a, v(u(b))+6)))
	if l == w {
		c = b
		goto d
	}
a:
	return
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = h + (x+1)&255<<2 + 248
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(l0))) = d
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	if y == 0 {
		n = d + 248
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto a
e:
	*J(p.Add(a, u(l0))) = e
	goto a
}
func Fn66278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g i
	_ = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < 0 {
		goto b
	}
	b = c
c:
	if u(l1) <= u(b) {
		goto d
	}
	Fn66279(m, l0, l1-b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
d:
	f = Fn16251(m, l0, l1, -1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	b = d
	goto c
a:
	return
}
func Fn66371(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = d + -1
	if b == 0 {
		goto b
	}
	Fn66379(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = 4
	g = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f)))
	if g&-7 != 0 {
		goto c
	}
	Fn66381(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn66460(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn66463(m, l0+48)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
