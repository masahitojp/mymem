package p298

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p297"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k i
	var l, n, c, d, e, b, f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 360, 8)))
	if base.B2i32(l == 0) == 0 {
		n = Fn4041(m)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		c = 0
		k = *I(p.Add(a, v(u(l0))+924))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 360, 8)))
		e = d - n
		if v(d) < v(e) {
			b = c
		} else {
			b = e
		}
		if v(b) < 15000001 {
			f = c
		} else {
			f = b
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = f
		return 1
	}
	return 0
}
func Fn131(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	var g, h, k, l j
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		return 0
	}
	a = c
a:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	if d != 0 {
		goto b
	}
	e = 0
c:
	k = *J(p.Add(b, u(a)))
	l = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if k == l {
		goto d
	}
	f = e
e:
	return f
f:
	e = a
	goto c
b:
	g = *J(p.Add(b, u(a)))
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if g != h {
		a = d
		goto a
	}
	goto f
d:
	f = a
	goto e
}
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, d, a, e, f, g, h, b i
	if l2 != 0 {
		goto c
	}
	c = Fn188(m, l0, l1, 0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return c
c:
	a = Fn5355(m, l2)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		b = 0
		goto b
	}
	f = Fn188(m, l0, l1, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		b = 1
		goto b
	}
	Fn4942(m, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn255(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 531362, 570, 238419)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 20, 188, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn293(m *base.Module, l0 int32) {
	a := m.M
	var c, e, d, b, f, g, h, j, k i
	_ = j
	c = 0
	if l0 == c {
		b = c
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto c
	}
	d = l0
d:
	b = d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = 0
	*I(p.Add(a, v(u(b))+60)) = 1
	Fn859(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	*I(p.Add(a, v(u(b))+56)) = h
	j = Fn615(m, b+2312)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
c:
	d = 0
	goto d
a:
	return
}
func Fn298(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, b, e, g, h, j, k, l i
	_ = k
	c = 0
	if l0 == c {
		b = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		goto c
	}
	d = l0
d:
	b = d
b:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = e
	*I(p.Add(a, v(u(b))+60)) = e
	Fn859(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	*I(p.Add(a, v(u(b))+56)) = j
	k = Fn615(m, b+2312)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
c:
	d = 0
	goto d
a:
	return
}
func Fn322(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, a, d, b, e, f, h i
	g = m.G0
	a = g - 16
	d = l0 + 588
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 584, 4)))
	if 3 < u(b) {
		f = d
	} else {
		e = 0
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = e
		if b == e {
		} else {
			base.MemoryCopy(m, a+12, d, b)
		}
		f = a + 12
	}
	h = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 4)))
	return h
}
func Fn495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, c, a, d, e, f, h i
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 848, 4)))
	c = g + 1
	a = 16
b:
	d = c + -1
	if d != 0 {
		goto c
	}
	return 0
a:
	return e + f + -56
c:
	e = *I(p.Add(b, v(u(l0))+844))
	f = a + 40
	h = i(*H(p.Add(b, base.MemoryEA(m, v(u(e+a)), 0, 2))))
	if h != l1 {
		c = d
		a = f
		goto b
	}
	goto a
	goto a
}
func Fn497(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, e, f, c i
	a = -368
b:
	b = a + 8
	if b != 0 {
		goto c
	}
	c = 0
d:
	return c & 65535
a:
	f = i(*H(p.Add(d, base.MemoryEA(m, v(u(a+i(k[0]))), 0, 2))))
	c = f
	goto d
c:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[1]))), 0, 4)))
	if e != l0 {
		a = b
		goto b
	}
	goto a
	goto a
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, d, f, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
	if e != 0 {
		c = l0 + 2148
		d = l0 + 2144
	} else {
		b = *I(p.Add(a, v(u(l0))+4))
		c = b + 392
		d = b + 388
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	return
}
func Fn520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, f, a, c, g, h, d i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 828, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 836, 4)))
	a = f
	c = e
a:
	if c == 0 {
		return 0
	}
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 2))))
	if g != l1 {
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a+36)), 0, 4)))
	if h != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	a = a + 60
	c = c + -1
	goto a
c:
	d = a
	goto d
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, c, d, e, a, f, g, h, j i
	b = Fn5349(m, l2)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	a = -1
c:
	if l0 == 0 {
		goto d
	}
	f = Fn218(m, l0, l3, a, 0, l2)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	d = Fn3221(m, b)
	e = m.ExcPending
	if e == 0 {
		a = d
		goto c
	}
a:
	return 0
d:
	h = Fn219(m, l1, l3, a, 0, l2)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
}
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h i
	c = Fn967(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e != 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 523407, 1272, 155548)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 50, 110, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn944(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, j, k, f, l i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if c != 0 {
		d = 16
	} else {
		d = 24
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4)))
	if c != 0 {
		e = 20
	} else {
		e = 28
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, h, j, l0+464)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 4))) = f
	return base.B2i32(f != 0)
}
func Fn948(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, e, f, g, a, h, c i
	b = 1
	d = Fn3788(m, l1, 1, b)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		c = b
		goto b
	}
	Fn2571(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531317, 979, 502318)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	a = 0
	Fn863(m, l0, 80, 786691, a, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = a
b:
	return c
a:
	return 0
}
func Fn999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, d, f, c i
	b = 0
	if l2 < b {
		c = b
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if u(e) < u(l2) {
			c = b
		} else {
			d = *I(p.Add(a, u(l0)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
			*I(p.Add(a, u(l0))) = d + l2
			f = *I(p.Add(a, v(u(l0))+4))
			*I(p.Add(a, v(u(l0))+4)) = f - l2
			c = 1
		}
	}
	return c
}
func Fn1014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	f := m.M
	var c, d, a, g, e i
	c = -1
	d = l3 & 1
	a = l2
	for {
		if a == 0 {
			break
		}
		g = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1+c+a)), 0, 1))))
		e = d + (g ^ l3)
		*B(p.Add(f, base.MemoryEA(m, v(u(l0+c+a)), 0, 1))) = b(e)
		d = i(u(e) >> 8)
		a = a + -1
		continue
		break
	}
	return
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, d, e, f, g, o, h, b, j, k, q, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if d&1 == 0 {
		goto a
	}
	if c == 0 {
		l = -1
		goto b
	}
a:
	e = 0
	f = i(u(d)>>1) & base.B2i32(c < e)
	if f != 0 {
		goto c
	}
	g = c
d:
	o = m.G0
	h = 16
	b = o - h
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	j = b + 4
	k = Fn1022(m, j, base.I64_extend_i32_u(g))
	a = m.M
	q = Fn1013(m, j+k, 8-k, f, b+12)
	a = m.M
	m.G0 = b + h
	l = q
b:
	return l
c:
	g = e - c
	goto d
}
func Fn1225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, q, f, b, g, h, r, k i
	var c, l, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if d&1 == 0 {
		goto a
	}
	if c == 0 {
		k = -1
		goto b
	}
a:
	l = 0
	e = i(u(d)>>1) & base.B2i32(c < l)
	if e != 0 {
		goto c
	}
	n = c
d:
	q = m.G0
	f = 16
	b = q - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	g = b + 4
	h = Fn1022(m, g, n)
	a = m.M
	r = Fn1013(m, g+h, 8-h, e, b+12)
	a = m.M
	m.G0 = b + f
	k = r
b:
	return k
c:
	n = l - c
	goto d
}
func Fn1320(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c i
	_ = f
	if l0 == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
		goto a
	}
	f = Fn9373(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	c = 0
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+40)) = c
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
b:
	return 1
c:
	return 0
}
func Fn1334(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	e = Fn1331(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		c = b
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn3734(m, g, 525595, 152)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, d, 525595, 153)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 1
b:
	return c
a:
	return 0
}
func Fn1360(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto c
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if c&2 != 0 {
		goto c
	}
	Fn1361(m, l0, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
c:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e&1 == 0 {
		goto b
	}
	Fn3737(m, l0, 20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn3734(m, l0, 531298, 220)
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
func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 531510, 254, 488335)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 14, 105, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, d i
	if l2 != -1 {
		b = l2
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		b = base.B2i32(e != 0)
	}
	c = 8
	f = Fn3424(m, l0+c, l1+c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f != 0 {
		if b != 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = h
		}
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
		d = 1
		*I(p.Add(a, v(u(l0))+112)) = j + d
		return d
	}
	return 0
}
func Fn1624(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 527284, 433, 321036)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 5, 125, d, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = Fn1695(m, b, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn1630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, j, k, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c != 0 {
		goto b
	}
	b = 0
c:
	h = *I(p.Add(a, u(l1)))
	e = Fn3238(m, l0, h, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto d
	}
	Fn1721(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	f = 0
d:
	return f
b:
	d = Fn1656(m, c, 135)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	b = d
	goto c
a:
	return 0
}
func Fn1653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, a i
	c = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 64, 4)))
	e = Fn3427(m, l0+8, l1, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		a = c
		goto b
	}
	if d < 1 {
		goto c
	}
	g = Fn3813(m, l1, l2, 294488, d)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		a = c
		goto b
	}
c:
	a = 1
b:
	return a
a:
	return 0
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, g, b, s, t, w, x, y, h, c, j, z, k, A, d, l i
	var n, o, e, f, B, C, q i
	Fn1421(m, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = -1
	b = Fn1423(m, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		c = g
		goto b
	}
	t = Fn1391(m, b, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		c = g
		goto b
	}
	x = Fn1434(m, l0, 0, b, l1, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	h = -1
f:
	c = h
b:
	if l3 == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if j == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l3))+36)) = j + -1
h:
	return c
a:
	return 0
e:
	h = l2
	goto f
c:
	goto h
g:
	z = *I(p.Add(a, v(u(l3))+24))
	k = z + -1
	*I(p.Add(a, v(u(l3))+24)) = k
	A = *I(p.Add(a, v(u(l3))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A+k<<2)), 0, 4)))
	l = *I(p.Add(a, v(u(l3))+32))
	if u(l) <= u(d) {
		goto d
	}
	n = *I(p.Add(a, v(u(l3))+12))
	o = d - l
	*I(p.Add(a, v(u(l3))+12)) = n + o
	e = o
	f = (n + -1) & 15
i:
	if e == 0 {
		goto d
	}
	if f != 0 {
		goto j
	}
	B = *I(p.Add(a, v(u(l3))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = C
	q = 15
k:
	e = e + 1
	f = q
	goto i
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = d
	goto c
j:
	q = f + -1
	goto k
}
func Fn1727(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, h, V, A, C, D, k, e, q, r, E, W, s, X, Y i
	var Z, F, G, aa, ab, ac, t, H, J, l, f, w, j, ad, K, L i
	var N, n, g, x, y, O, ae, z, af, ag, ah, P, Q, ai, aj, ak i
	var b, c, R, S, T, U i
	_, _ = W, ae
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = o + -1
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if V&4 == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(d))+8))
	C = 0
	if C < A {
		goto h
	}
	D = C
i:
	k = 0
	e = k
	q = k
	r = k
	E = k
j:
	if D == e {
		goto k
	}
	W = base.B2i32(h == e)
	if h == e {
		goto l
	}
	s = E
m:
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+q)), 0, 4)))
	Z = Fn1357(m, Y)
	a = m.M
	if h == e {
		goto n
	}
	F = 0
o:
	e = e + 1
	q = q + 4
	r = (s^-1)&32 + r + F
	E = s
	goto j
d:
	f = *I(p.Add(a, v(u(l0))+8))
	if f != 0 {
		goto p
	}
	return -1
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if H != 0 {
		goto q
	}
	J = -1
r:
	l = J
	goto d
b:
	l = t
	goto d
g:
	if o != 0 {
		goto s
	}
	t = 0
	goto b
h:
	D = A
	goto i
k:
	if o != 0 {
		goto t
	}
	G = 0
u:
	t = G
	goto b
l:
	s = -1
	goto m
n:
	F = Z
	goto o
t:
	G = r
	goto u
s:
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+h<<2)), 0, 4)))
	ac = Fn1357(m, ab)
	a = m.M
	t = ac + h<<5
	goto b
q:
	J = H
	goto r
p:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	j = w + -1
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if ad&4 == 0 {
		goto v
	}
	K = *I(p.Add(a, v(u(f))+8))
	L = 0
	if L < K {
		goto w
	}
	N = L
x:
	n = 0
	g = n
	x = n
	y = n
	O = n
y:
	if N == g {
		goto z
	}
	ae = base.B2i32(j == g)
	if j == g {
		goto A
	}
	z = O
B:
	af = *I(p.Add(a, u(f)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+x)), 0, 4)))
	ah = Fn1357(m, ag)
	a = m.M
	if j == g {
		goto C
	}
	P = 0
D:
	g = g + 1
	x = x + 4
	y = (z^-1)&32 + y + P
	O = z
	goto y
c:
	if b <= 15359 {
		goto E
	}
	c = 256
a:
	if l == -1 {
		T = c
		goto F
	}
	if l < 160 {
		goto e
	}
	R = i(u(l) >> 1)
	if u(R) < u(c) {
		goto G
	}
	S = c
H:
	T = S
F:
	U = T
I:
	return U
v:
	if w != 0 {
		goto J
	}
	b = 0
	goto c
w:
	N = K
	goto x
z:
	if w != 0 {
		goto K
	}
	Q = 0
L:
	b = Q
	goto c
A:
	z = -1
	goto B
C:
	P = ah
	goto D
K:
	Q = y
	goto L
J:
	ai = *I(p.Add(a, u(f)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+j<<2)), 0, 4)))
	ak = Fn1357(m, aj)
	a = m.M
	b = ak + j<<5
	goto c
e:
	U = 0
	goto I
E:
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
G:
	S = R
	goto H
}
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, j, k, l, e, f, g, n, b, o, q, r, s, t, h, w i
	var d i
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1|j == c {
		d = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l3|k == 0 {
		d = c
		goto b
	}
	Fn3413(m, l0+8, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if l0 == 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	f = *I(p.Add(a, v(u(l0))+8))
	if f == e {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+16))
	if g == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	b = Fn3401(m, f, n, g)
	a = m.M
	if b == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+12))
	if o != 0 {
		goto d
	}
	q = Fn3405(m, b)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = q
d:
	r = Fn3402(m, b)
	a = m.M
	*I(p.Add(a, v(u(l0))+36)) = r
	s = Fn3404(m, b)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = t + 1
a:
	h = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = w + h
	d = h
b:
	return d
c:
	return 0
}
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, e, h, j, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c != 0 {
		goto b
	}
	b = 0
c:
	e = Fn3238(m, l0, 116, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto d
	}
	Fn1783(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
e:
	f = 0
d:
	return f
b:
	d = Fn1778(m, c, 135)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	b = d
	goto c
a:
	return 0
}
func Fn1789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, h, d, j, c i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1|e == b {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l2|f == 0 {
		c = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l3|g == 0 {
		c = b
		goto a
	}
	Fn3413(m, l0+8, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, v(u(l0))+108)) = j + d
	c = d
a:
	return c
b:
	return 0
}
func Fn1831(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, 14758352, 40, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 531256, 325, 240639)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 37, 108, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = m.T0[b].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn1902(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, l, c, d, n, e, o, g, h, q, j, r i
	if l0 == 0 {
		return 1
	}
	b = -24
b:
	f = b + 8
	if f != 0 {
		goto c
	}
	return -1
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
	return r
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4)))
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
func Fn1903(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b i
	if l0 != 0 {
		goto b
	}
	a = 9400560
a:
	c = *I(p.Add(d, base.MemoryEA(m, v(u(a)), 4, 4)))
	b = c
c:
	return b
b:
	if l0 == 16384 {
		goto d
	}
	if l0 != 8192 {
		b = 0
		goto c
	}
	a = 9400568
	goto a
d:
	a = 9400576
	goto a
}
func Fn1905(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, l, c, d, n, e, o, g, h, q, j, r i
	if l0 == 0 {
		return 4
	}
	b = -32
b:
	f = b + 8
	if f != 0 {
		goto c
	}
	return -1
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[4]))), 0, 4)))
	return r
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[5]))), 0, 4)))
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
func Fn1947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, g, b, r, s, t, w, x, c, h, y, j, z, d, k, l i
	var n, e, f, A, B, o i
	Fn1421(m, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	b = Fn1423(m, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		c = g
		goto b
	}
	s = Fn1946(m, b, l2, l3, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = g
		goto b
	}
	w = Fn1945(m, l0, l1, b, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = base.B2i32(w != 0)
b:
	if l4 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if h == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l4))+36)) = h + -1
f:
	return c
a:
	return 0
c:
	goto f
e:
	y = *I(p.Add(a, v(u(l4))+24))
	j = y + -1
	*I(p.Add(a, v(u(l4))+24)) = j
	z = *I(p.Add(a, v(u(l4))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z+j<<2)), 0, 4)))
	k = *I(p.Add(a, v(u(l4))+32))
	if u(k) <= u(d) {
		goto d
	}
	l = *I(p.Add(a, v(u(l4))+12))
	n = d - k
	*I(p.Add(a, v(u(l4))+12)) = l + n
	e = n
	f = (l + -1) & 15
g:
	if e == 0 {
		goto d
	}
	if f != 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l4))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = B
	o = 15
i:
	e = e + 1
	f = o
	goto g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = d
	goto c
h:
	o = f + -1
	goto i
}
func Fn1973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, g, h, j, k, l, f i
	c = 1
	d = l1 + c
	b = l2
a:
	e = d + -1
	if e == 0 {
		f = c
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l0, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		d = e
		b = b + 4
		goto a
	}
	f = 0
b:
	return f
c:
	return 0
}
func Fn2034(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if c != 0 {
		e = c
		goto c
	}
	d = *I(p.Add(a, v(u(b))+48))
	if d == 0 {
		goto d
	}
	e = d
c:
	m.T0[e].(func(*base.Module, i))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
d:
	Fn3736(m, l0, 24, 531602, 774)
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
func Fn2058(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531602, 610, 427349)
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
	h = m.T0[b].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn2171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, b2, b3, aG, b4, b5, b6, b7, b8, b9, ca, cb, N, cc, cd, ce i
	var cf, cg, e, c, d, ch, ci, aH, cj, ck, cl, cm, cn, co, cp, cq i
	var O, cr, cs, ct, cu, f, cv, cw, aI, cx, cy, cz, cA, cB, cC, cD i
	var cE, P, cF, cG, cH, cI, g, cJ, cK, aJ, cL, cM, cN, cO, cP, cQ i
	var cR, cS, Q, cT, cU, cV, cW i
	var R, aK, h, k, aa, l, ai, aL, ay, n, aM, aN, bM, o, aj, aO j
	var ab, q, S, aP, aQ, aR, aS, az, aT, aU, aV, cX, ak, cY, al, cZ j
	var aW, c0, aX, c1, c2, aY, eH, bU, bN, c3, c4, c5, c6, c7, c8, c9 j
	var eI, bV, da, db, aZ, eJ, dc, dd, eK, de, df, dg, eL, dh, di, dj j
	var eM, eN, dk, dl, eO, dm, dn, eP, eQ, T, a0, r, s, ac, t, am j
	var a1, aA, w, a2, a3, bO, x, an, a4, ad, y, V, a5, a6, a7, a8 j
	var aB, a9, ba, bb, do, ao, dp, ap, dq, bc, dr, bd, ds, dt, be, eR j
	var bW, bP, du, dv, dw, dx, dy, dz, dA, eS, bX, dB, dC, bf, eT, dD j
	var dE, eU, dF, dG, dH, eV, dI, dJ, dK, eW, eX, dL, dM, eY, dN, dO j
	var eZ, e0, W, bg, z, A, ae, B, aq, bh, aC, C, bi, bj, bQ, D j
	var ar, bk, af, E, X, bl, bm, bn, bo, aD, bp, bq, br, dP, as, dQ j
	var at, dR, bs, dS, bt, dT, dU, bu, e1, bY, bR, dV, dW, dX, dY, dZ j
	var d0, d1, e2, bZ, d2, d3, bv, e3, d4, d5, e4, d6, d7, d8, e5, d9 j
	var ea, eb, e6, e7, ec, ed, e8, ee, ef, e9, fa, Y, bw, F, G, ag j
	var H, au, bx, aE, J, by, bz, bS, K, av, bA, ah, L, Z, bB, bC j
	var bD, bE, aF, bF, bG, bH, eg, aw, eh, ax, ei, bI, ej, bJ, ek, el j
	var bK, fb, b0, bT, em, en, eo, ep, eq, er, es, fc, b1, et, eu, bL j
	var fd, ev, ew, fe, ex, ey, ez, ff, eA, eB, eC, fg, fh, eD, eE, fi j
	var eF, eG, fj, fk j
	b = l1 + 120
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	R = base.I64_extend_i32_s(b2)
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	aG = 1
	aK = base.I64_extend_i32_s(b3 << (uint(aG) % 32))
	h = j(*I(p.Add(a, u(b))))
	k = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aa = base.I64_extend_i32_s(b4)
	l = j(*I(p.Add(a, v(u(l1))+16)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ai = base.I64_extend_i32_s(b5)
	b6 = *I(p.Add(a, v(u(l1))+12))
	aL = base.I64_extend_i32_s(b6 << (uint(aG) % 32))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	ay = base.I64_extend_i32_s(b7)
	n = j(*I(p.Add(a, v(u(l1))+8)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aM = base.I64_extend_i32_s(b8)
	b9 = *I(p.Add(a, v(u(l1))+4))
	aN = base.I64_extend_i32_s(b9 << (uint(aG) % 32))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	bM = base.I64_extend_i32_s(ca)
	o = j(*I(p.Add(a, u(l1))))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	N = 19
	aj = base.I64_extend_i32_s(cb * N)
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	aO = base.I64_extend_i32_s(cc << (uint(aG) % 32))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	ab = base.I64_extend_i32_s(cd * N)
	q = j(*I(p.Add(a, v(u(l1))+32)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	S = base.I64_extend_i32_s(ce * N)
	cf = *I(p.Add(a, v(u(l1))+28))
	aP = base.I64_extend_i32_s(cf << (uint(aG) % 32))
	aQ = base.I64_extend_i32_s(b3)
	aR = base.I64_extend_i32_s(b6)
	aS = base.I64_extend_i32_s(b9)
	az = base.I64_extend_i32_s(ca * N)
	aT = base.I64_extend_i32_s(cc)
	aU = base.I64_extend_i32_s(cf)
	aV = base.I64_extend_i32_s(b8 * N)
	cX = R*aL + h*l + aa*n + ai*aN + ay*o + aV*aO + az*q + aj*aP + ab*k + S*aK
	ak = 33554432
	cY = cX + ak
	al = 26
	cZ = R*l + h*aQ + aa*aR + ai*n + ay*aS + aM*o + az*aT + aj*q + ab*aU + S*k + cY>>(uint(al)%64)
	aW = 16777216
	c0 = cZ + aW
	aX = 25
	c1 = R*aK + h*k + aa*l + ai*aL + ay*n + aM*aN + bM*o + aj*aO + ab*q + S*aP + c0>>(uint(aX)%64)
	c2 = c1 + ak
	aY = 4227858432
	eH = c1 - c2&aY
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = u(eH)
	bU = base.I64_extend_i32_s(b5 * N)
	bN = base.I64_extend_i32_s(b7 * N)
	c3 = base.I64_extend_i32_s(b4 * N)
	c4 = base.I64_extend_i32_s(b2*N)*aO + h*o + c3*q + bU*aP + bN*k + aV*aK + az*l + aj*aL + ab*n + S*aN
	c5 = c4 + ak
	c6 = R*o + h*aS + c3*aT + bU*q + bN*aU + aV*k + az*aQ + aj*l + ab*aR + S*n + c5>>(uint(al)%64)
	c7 = c6 + aW
	c8 = R*aN + h*n + aa*o + bU*aO + q*bN + aV*aP + az*k + aj*aK + ab*l + S*aL + c7>>(uint(aX)%64)
	c9 = c8 + ak
	eI = c8 - c9&aY
	*U(p.Add(a, v(u(l0))+8)) = u(eI)
	bV = base.I64_extend_i32_s(cb)
	da = R*k + h*aU + aa*aQ + ai*l + ay*aR + aM*n + bM*aS + o*bV + ab*aT + S*q + c2>>(uint(al)%64)
	db = da + aW
	aZ = 4261412864
	eJ = da - db&aZ
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = u(eJ)
	dc = R*n + h*aR + aa*aS + ai*o + bN*aT + aV*q + az*aU + aj*k + ab*aQ + S*l + c9>>(uint(al)%64)
	dd = dc + aW
	eK = dc - dd&aZ
	*U(p.Add(a, v(u(l0))+12)) = u(eK)
	de = base.I64_extend_i32_s(cd)
	df = R*aP + h*q + aa*k + ai*aK + ay*l + aM*aL + bM*n + bV*aN + o*de + S*aO + db>>(uint(aX)%64)
	dg = df + ak
	eL = df - dg&aY
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = u(eL)
	dh = -67108864
	di = dd>>(uint(aX)%64) + (cX - cY&dh)
	dj = di + ak
	eM = cZ - c0&aZ + j(v(dj)>>(uint(al)%64))
	*U(p.Add(a, v(u(l0))+20)) = u(eM)
	eN = di - dj&aY
	*U(p.Add(a, v(u(l0))+16)) = u(eN)
	dk = R*q + h*aT + aa*aU + ai*k + ay*aQ + aM*l + bM*aR + bV*n + de*aS + o*base.I64_extend_i32_s(ce) + dg>>(uint(al)%64)
	dl = dk + aW
	eO = dk - dl&aZ
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = u(eO)
	dm = dl>>(uint(aX)%64)*19 + (c4 - c5&dh)
	dn = dm + ak
	eP = c6 - c7&aZ + j(v(dn)>>(uint(al)%64))
	*U(p.Add(a, v(u(l0))+4)) = u(eP)
	eQ = dm - dn&aY
	*U(p.Add(a, u(l0))) = u(eQ)
	cg = 40
	e = l0 + cg
	c = l1 + cg
	d = l1 + 80
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	T = base.I64_extend_i32_s(ch)
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	aH = 1
	a0 = base.I64_extend_i32_s(ci << (uint(aH) % 32))
	r = j(*I(p.Add(a, u(d))))
	s = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ac = base.I64_extend_i32_s(cj)
	t = j(*I(p.Add(a, v(u(c))+16)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	am = base.I64_extend_i32_s(ck)
	cl = *I(p.Add(a, v(u(c))+12))
	a1 = base.I64_extend_i32_s(cl << (uint(aH) % 32))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aA = base.I64_extend_i32_s(cm)
	w = j(*I(p.Add(a, v(u(c))+8)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	a2 = base.I64_extend_i32_s(cn)
	co = *I(p.Add(a, v(u(c))+4))
	a3 = base.I64_extend_i32_s(co << (uint(aH) % 32))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	bO = base.I64_extend_i32_s(cp)
	x = j(*I(p.Add(a, u(c))))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	O = 19
	an = base.I64_extend_i32_s(cq * O)
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	a4 = base.I64_extend_i32_s(cr << (uint(aH) % 32))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	ad = base.I64_extend_i32_s(cs * O)
	y = j(*I(p.Add(a, v(u(c))+32)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	V = base.I64_extend_i32_s(ct * O)
	cu = *I(p.Add(a, v(u(c))+28))
	a5 = base.I64_extend_i32_s(cu << (uint(aH) % 32))
	a6 = base.I64_extend_i32_s(ci)
	a7 = base.I64_extend_i32_s(cl)
	a8 = base.I64_extend_i32_s(co)
	aB = base.I64_extend_i32_s(cp * O)
	a9 = base.I64_extend_i32_s(cr)
	ba = base.I64_extend_i32_s(cu)
	bb = base.I64_extend_i32_s(cn * O)
	do = T*a1 + r*t + ac*w + am*a3 + aA*x + bb*a4 + aB*y + an*a5 + ad*s + V*a0
	ao = 33554432
	dp = do + ao
	ap = 26
	dq = T*t + r*a6 + ac*a7 + am*w + aA*a8 + a2*x + aB*a9 + an*y + ad*ba + V*s + dp>>(uint(ap)%64)
	bc = 16777216
	dr = dq + bc
	bd = 25
	ds = T*a0 + r*s + ac*t + am*a1 + aA*w + a2*a3 + bO*x + an*a4 + ad*y + V*a5 + dr>>(uint(bd)%64)
	dt = ds + ao
	be = 4227858432
	eR = ds - dt&be
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = u(eR)
	bW = base.I64_extend_i32_s(ck * O)
	bP = base.I64_extend_i32_s(cm * O)
	du = base.I64_extend_i32_s(cj * O)
	dv = base.I64_extend_i32_s(ch*O)*a4 + r*x + du*y + bW*a5 + bP*s + bb*a0 + aB*t + an*a1 + ad*w + V*a3
	dw = dv + ao
	dx = T*x + r*a8 + du*a9 + bW*y + bP*ba + bb*s + aB*a6 + an*t + ad*a7 + V*w + dw>>(uint(ap)%64)
	dy = dx + bc
	dz = T*a3 + r*w + ac*x + bW*a4 + y*bP + bb*a5 + aB*s + an*a0 + ad*t + V*a1 + dy>>(uint(bd)%64)
	dA = dz + ao
	eS = dz - dA&be
	*U(p.Add(a, v(u(e))+8)) = u(eS)
	bX = base.I64_extend_i32_s(cq)
	dB = T*s + r*ba + ac*a6 + am*t + aA*a7 + a2*w + bO*a8 + x*bX + ad*a9 + V*y + dt>>(uint(ap)%64)
	dC = dB + bc
	bf = 4261412864
	eT = dB - dC&bf
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = u(eT)
	dD = T*w + r*a7 + ac*a8 + am*x + bP*a9 + bb*y + aB*ba + an*s + ad*a6 + V*t + dA>>(uint(ap)%64)
	dE = dD + bc
	eU = dD - dE&bf
	*U(p.Add(a, v(u(e))+12)) = u(eU)
	dF = base.I64_extend_i32_s(cs)
	dG = T*a5 + r*y + ac*s + am*a0 + aA*t + a2*a1 + bO*w + bX*a3 + x*dF + V*a4 + dC>>(uint(bd)%64)
	dH = dG + ao
	eV = dG - dH&be
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = u(eV)
	dI = -67108864
	dJ = dE>>(uint(bd)%64) + (do - dp&dI)
	dK = dJ + ao
	eW = dq - dr&bf + j(v(dK)>>(uint(ap)%64))
	*U(p.Add(a, v(u(e))+20)) = u(eW)
	eX = dJ - dK&be
	*U(p.Add(a, v(u(e))+16)) = u(eX)
	dL = T*y + r*a9 + ac*ba + am*s + aA*a6 + a2*t + bO*a7 + bX*w + dF*a8 + x*base.I64_extend_i32_s(ct) + dH>>(uint(ap)%64)
	dM = dL + bc
	eY = dL - dM&bf
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = u(eY)
	dN = dM>>(uint(bd)%64)*19 + (dv - dw&dI)
	dO = dN + ao
	eZ = dx - dy&bf + j(v(dO)>>(uint(ap)%64))
	*U(p.Add(a, v(u(e))+4)) = u(eZ)
	e0 = dN - dO&be
	*U(p.Add(a, u(e))) = u(e0)
	f = l0 + 80
	cv = *I(p.Add(a, v(u(b))+4))
	W = base.I64_extend_i32_s(cv)
	cw = *I(p.Add(a, v(u(d))+20))
	aI = 1
	bg = base.I64_extend_i32_s(cw << (uint(aI) % 32))
	z = j(*I(p.Add(a, u(b))))
	A = j(*I(p.Add(a, v(u(d))+24)))
	cx = *I(p.Add(a, v(u(b))+8))
	ae = base.I64_extend_i32_s(cx)
	B = j(*I(p.Add(a, v(u(d))+16)))
	cy = *I(p.Add(a, v(u(b))+12))
	aq = base.I64_extend_i32_s(cy)
	cz = *I(p.Add(a, v(u(d))+12))
	bh = base.I64_extend_i32_s(cz << (uint(aI) % 32))
	cA = *I(p.Add(a, v(u(b))+16))
	aC = base.I64_extend_i32_s(cA)
	C = j(*I(p.Add(a, v(u(d))+8)))
	cB = *I(p.Add(a, v(u(b))+20))
	bi = base.I64_extend_i32_s(cB)
	cC = *I(p.Add(a, v(u(d))+4))
	bj = base.I64_extend_i32_s(cC << (uint(aI) % 32))
	cD = *I(p.Add(a, v(u(b))+24))
	bQ = base.I64_extend_i32_s(cD)
	D = j(*I(p.Add(a, u(d))))
	cE = *I(p.Add(a, v(u(b))+28))
	P = 19
	ar = base.I64_extend_i32_s(cE * P)
	cF = *I(p.Add(a, v(u(d))+36))
	bk = base.I64_extend_i32_s(cF << (uint(aI) % 32))
	cG = *I(p.Add(a, v(u(b))+32))
	af = base.I64_extend_i32_s(cG * P)
	E = j(*I(p.Add(a, v(u(d))+32)))
	cH = *I(p.Add(a, v(u(b))+36))
	X = base.I64_extend_i32_s(cH * P)
	cI = *I(p.Add(a, v(u(d))+28))
	bl = base.I64_extend_i32_s(cI << (uint(aI) % 32))
	bm = base.I64_extend_i32_s(cw)
	bn = base.I64_extend_i32_s(cz)
	bo = base.I64_extend_i32_s(cC)
	aD = base.I64_extend_i32_s(cD * P)
	bp = base.I64_extend_i32_s(cF)
	bq = base.I64_extend_i32_s(cI)
	br = base.I64_extend_i32_s(cB * P)
	dP = W*bh + z*B + ae*C + aq*bj + aC*D + br*bk + aD*E + ar*bl + af*A + X*bg
	as = 33554432
	dQ = dP + as
	at = 26
	dR = W*B + z*bm + ae*bn + aq*C + aC*bo + bi*D + aD*bp + ar*E + af*bq + X*A + dQ>>(uint(at)%64)
	bs = 16777216
	dS = dR + bs
	bt = 25
	dT = W*bg + z*A + ae*B + aq*bh + aC*C + bi*bj + bQ*D + ar*bk + af*E + X*bl + dS>>(uint(bt)%64)
	dU = dT + as
	bu = 4227858432
	e1 = dT - dU&bu
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = u(e1)
	bY = base.I64_extend_i32_s(cy * P)
	bR = base.I64_extend_i32_s(cA * P)
	dV = base.I64_extend_i32_s(cx * P)
	dW = base.I64_extend_i32_s(cv*P)*bk + z*D + dV*E + bY*bl + bR*A + br*bg + aD*B + ar*bh + af*C + X*bj
	dX = dW + as
	dY = W*D + z*bo + dV*bp + bY*E + bR*bq + br*A + aD*bm + ar*B + af*bn + X*C + dX>>(uint(at)%64)
	dZ = dY + bs
	d0 = W*bj + z*C + ae*D + bY*bk + E*bR + br*bl + aD*A + ar*bg + af*B + X*bh + dZ>>(uint(bt)%64)
	d1 = d0 + as
	e2 = d0 - d1&bu
	*U(p.Add(a, v(u(f))+8)) = u(e2)
	bZ = base.I64_extend_i32_s(cE)
	d2 = W*A + z*bq + ae*bm + aq*B + aC*bn + bi*C + bQ*bo + D*bZ + af*bp + X*E + dU>>(uint(at)%64)
	d3 = d2 + bs
	bv = 4261412864
	e3 = d2 - d3&bv
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = u(e3)
	d4 = W*C + z*bn + ae*bo + aq*D + bR*bp + br*E + aD*bq + ar*A + af*bm + X*B + d1>>(uint(at)%64)
	d5 = d4 + bs
	e4 = d4 - d5&bv
	*U(p.Add(a, v(u(f))+12)) = u(e4)
	d6 = base.I64_extend_i32_s(cG)
	d7 = W*bl + z*E + ae*A + aq*bg + aC*B + bi*bh + bQ*C + bZ*bj + D*d6 + X*bk + d3>>(uint(bt)%64)
	d8 = d7 + as
	e5 = d7 - d8&bu
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = u(e5)
	d9 = -67108864
	ea = d5>>(uint(bt)%64) + (dP - dQ&d9)
	eb = ea + as
	e6 = dR - dS&bv + j(v(eb)>>(uint(at)%64))
	*U(p.Add(a, v(u(f))+20)) = u(e6)
	e7 = ea - eb&bu
	*U(p.Add(a, v(u(f))+16)) = u(e7)
	ec = W*E + z*bp + ae*bq + aq*A + aC*bm + bi*B + bQ*bn + bZ*C + d6*bo + D*base.I64_extend_i32_s(cH) + d8>>(uint(at)%64)
	ed = ec + bs
	e8 = ec - ed&bv
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4))) = u(e8)
	ee = ed>>(uint(bt)%64)*19 + (dW - dX&d9)
	ef = ee + as
	e9 = dY - dZ&bv + j(v(ef)>>(uint(at)%64))
	*U(p.Add(a, v(u(f))+4)) = u(e9)
	fa = ee - ef&bu
	*U(p.Add(a, u(f))) = u(fa)
	g = l0 + 120
	cJ = *I(p.Add(a, v(u(c))+4))
	Y = base.I64_extend_i32_s(cJ)
	cK = *I(p.Add(a, v(u(l1))+20))
	aJ = 1
	bw = base.I64_extend_i32_s(cK << (uint(aJ) % 32))
	F = j(*I(p.Add(a, u(c))))
	G = j(*I(p.Add(a, v(u(l1))+24)))
	cL = *I(p.Add(a, v(u(c))+8))
	ag = base.I64_extend_i32_s(cL)
	H = j(*I(p.Add(a, v(u(l1))+16)))
	cM = *I(p.Add(a, v(u(c))+12))
	au = base.I64_extend_i32_s(cM)
	cN = *I(p.Add(a, v(u(l1))+12))
	bx = base.I64_extend_i32_s(cN << (uint(aJ) % 32))
	cO = *I(p.Add(a, v(u(c))+16))
	aE = base.I64_extend_i32_s(cO)
	J = j(*I(p.Add(a, v(u(l1))+8)))
	cP = *I(p.Add(a, v(u(c))+20))
	by = base.I64_extend_i32_s(cP)
	cQ = *I(p.Add(a, v(u(l1))+4))
	bz = base.I64_extend_i32_s(cQ << (uint(aJ) % 32))
	cR = *I(p.Add(a, v(u(c))+24))
	bS = base.I64_extend_i32_s(cR)
	K = j(*I(p.Add(a, u(l1))))
	cS = *I(p.Add(a, v(u(c))+28))
	Q = 19
	av = base.I64_extend_i32_s(cS * Q)
	cT = *I(p.Add(a, v(u(l1))+36))
	bA = base.I64_extend_i32_s(cT << (uint(aJ) % 32))
	cU = *I(p.Add(a, v(u(c))+32))
	ah = base.I64_extend_i32_s(cU * Q)
	L = j(*I(p.Add(a, v(u(l1))+32)))
	cV = *I(p.Add(a, v(u(c))+36))
	Z = base.I64_extend_i32_s(cV * Q)
	cW = *I(p.Add(a, v(u(l1))+28))
	bB = base.I64_extend_i32_s(cW << (uint(aJ) % 32))
	bC = base.I64_extend_i32_s(cK)
	bD = base.I64_extend_i32_s(cN)
	bE = base.I64_extend_i32_s(cQ)
	aF = base.I64_extend_i32_s(cR * Q)
	bF = base.I64_extend_i32_s(cT)
	bG = base.I64_extend_i32_s(cW)
	bH = base.I64_extend_i32_s(cP * Q)
	eg = Y*bx + F*H + ag*J + au*bz + aE*K + bH*bA + aF*L + av*bB + ah*G + Z*bw
	aw = 33554432
	eh = eg + aw
	ax = 26
	ei = Y*H + F*bC + ag*bD + au*J + aE*bE + by*K + aF*bF + av*L + ah*bG + Z*G + eh>>(uint(ax)%64)
	bI = 16777216
	ej = ei + bI
	bJ = 25
	ek = Y*bw + F*G + ag*H + au*bx + aE*J + by*bz + bS*K + av*bA + ah*L + Z*bB + ej>>(uint(bJ)%64)
	el = ek + aw
	bK = 4227858432
	fb = ek - el&bK
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = u(fb)
	b0 = base.I64_extend_i32_s(cM * Q)
	bT = base.I64_extend_i32_s(cO * Q)
	em = base.I64_extend_i32_s(cL * Q)
	en = base.I64_extend_i32_s(cJ*Q)*bA + F*K + em*L + b0*bB + bT*G + bH*bw + aF*H + av*bx + ah*J + Z*bz
	eo = en + aw
	ep = Y*K + F*bE + em*bF + b0*L + bT*bG + bH*G + aF*bC + av*H + ah*bD + Z*J + eo>>(uint(ax)%64)
	eq = ep + bI
	er = Y*bz + F*J + ag*K + b0*bA + L*bT + bH*bB + aF*G + av*bw + ah*H + Z*bx + eq>>(uint(bJ)%64)
	es = er + aw
	fc = er - es&bK
	*U(p.Add(a, v(u(g))+8)) = u(fc)
	b1 = base.I64_extend_i32_s(cS)
	et = Y*G + F*bG + ag*bC + au*H + aE*bD + by*J + bS*bE + K*b1 + ah*bF + Z*L + el>>(uint(ax)%64)
	eu = et + bI
	bL = 4261412864
	fd = et - eu&bL
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = u(fd)
	ev = Y*J + F*bD + ag*bE + au*K + bT*bF + bH*L + aF*bG + av*G + ah*bC + Z*H + es>>(uint(ax)%64)
	ew = ev + bI
	fe = ev - ew&bL
	*U(p.Add(a, v(u(g))+12)) = u(fe)
	ex = base.I64_extend_i32_s(cU)
	ey = Y*bB + F*L + ag*G + au*bw + aE*H + by*bx + bS*J + b1*bz + K*ex + Z*bA + eu>>(uint(bJ)%64)
	ez = ey + aw
	ff = ey - ez&bK
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = u(ff)
	eA = -67108864
	eB = ew>>(uint(bJ)%64) + (eg - eh&eA)
	eC = eB + aw
	fg = ei - ej&bL + j(v(eC)>>(uint(ax)%64))
	*U(p.Add(a, v(u(g))+20)) = u(fg)
	fh = eB - eC&bK
	*U(p.Add(a, v(u(g))+16)) = u(fh)
	eD = Y*L + F*bF + ag*bG + au*G + aE*bC + by*H + bS*bD + b1*J + ex*bE + K*base.I64_extend_i32_s(cV) + ez>>(uint(ax)%64)
	eE = eD + bI
	fi = eD - eE&bL
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))) = u(fi)
	eF = eE>>(uint(bJ)%64)*19 + (en - eo&eA)
	eG = eF + aw
	fj = ep - eq&bL + j(v(eG)>>(uint(ax)%64))
	*U(p.Add(a, v(u(g))+4)) = u(fj)
	fk = eF - eG&bK
	*U(p.Add(a, u(g))) = u(fk)
	return
}
func Fn2203(m *base.Module, l0 int32) int64 {
	a := m.M
	var H, b, e, o, q, c, r, d, s i
	var I, K, t, L, N, O, w, f, x, P, g, y, z, A, C, D j
	var h, E, Q, l, R, n, F, G, S j
	H = m.G0
	b = H - 64
	m.G0 = b
	base.MemoryCopy(m, b, l0, i(64))
	I = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	t = j(v(K) >> 56)
	*J(p.Add(a, v(u(b))+32)) = I + t
	e = 0
	for {
		if e == -56 {
			break
		}
		o = b + e
		q = o + 56
		L = j(*B(p.Add(a, base.MemoryEA(m, v(u(o+55)), 0, 1))))
		N = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		*J(p.Add(a, u(q))) = L + N&72057594037927935
		e = e + -8
		continue
		break
	}
	O = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = O&72057594037927935 + t
	w = 0
	f = w
	c = 0
	x = w
	for {
		if c == 64 {
			break
		}
		r = b + c
		P = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		g = f + P
		y = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[6]))), 0, 8)))
		z = g - y
		*J(p.Add(a, u(r))) = z & 72057594037927935
		A = 56
		C = x + base.I64_extend_i32_u(base.B2i32(v(g) < v(f))) - base.I64_extend_i32_u(base.B2i32(v(g) < v(y)))
		f = j(v(z)>>(uint(A)%64)) | C<<8
		c = c + 8
		x = C >> (uint(A) % 64)
		continue
		break
	}
	D = 0
	d = 0
	h = D
	E = D
	for {
		if d == 64 {
			break
		}
		s = b + d
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
		l = h + Q
		R = *J(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 8)))
		n = l + R&f
		*J(p.Add(a, u(s))) = n & 72057594037927935
		F = 56
		G = E + base.I64_extend_i32_u(base.B2i32(v(l) < v(h))) + base.I64_extend_i32_u(base.B2i32(v(n) < v(l)))
		d = d + 8
		h = j(v(n)>>(uint(F)%64)) | G<<8
		E = j(v(G) >> (uint(F) % 64))
		continue
		break
	}
	S = *J(p.Add(a, u(b)))
	m.G0 = b + 64
	return 0 - S&1
}
func Fn2286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, j, k, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c != 0 {
		goto b
	}
	b = 0
c:
	h = *I(p.Add(a, u(l1)))
	e = Fn3238(m, l0, h, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto d
	}
	Fn2255(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	f = 0
d:
	return f
b:
	d = Fn2262(m, c, 135)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	b = d
	goto c
a:
	return 0
}
func Fn2322(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	if l0 == 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn3734(m, d, 528659, 79)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+40))
	Fn3734(m, f, 528659, 80)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = 0
		*I(p.Add(a, v(u(l0))+28)) = b
		*I(p.Add(a, v(u(l0))+20)) = b
		*I(p.Add(a, v(u(l0))+40)) = b
		return 1
	}
a:
	return 0
}
func Fn2379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, j, f, k, l, b, n, g, o, q, h i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c < d {
		g = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto c
	}
	f = 0
d:
	k = Fn3537(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = Fn3536(m, k, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = b
	if b < 1 {
		h = c
		goto e
	}
	g = b
b:
	o = Fn2376(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = base.B2i32(o == g)
e:
	return h
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	f = j
	goto d
a:
	return 0
}
func Fn2392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, j, k, d, l, e, n, o, q, f i
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	h = Fn3537(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = Fn3547(m, h, 0, k, 58)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	e = Fn2365(m, d, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto e
	}
d:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))))
	q = o | 1
	*B(p.Add(a, v(u(l2))+20)) = b(q)
	f = 0
e:
	return f
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = g
	goto c
a:
	return 0
}
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	if l0 == 0 {
		goto a
	}
	Fn3461(m, l0, 765, 766, a+8)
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
func Fn2704(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, f, g, b i
	c = 0
	if l0 < 1 {
		b = c
		goto a
	}
	a = -664
b:
	d = a + 8
	if d == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(e, base.MemoryEA(m, v(u(a+i(k[7]))), 0, 4)))
	if f != l0 {
		a = d
		goto b
	}
	g = *I(p.Add(e, base.MemoryEA(m, v(u(a+i(k[8]))), 0, 4)))
	b = g
a:
	return b
}
func Fn2787(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, a, d, e, f, g i
	if l1 == 0 {
		return 0
	}
	b = Fn2796(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn2793(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if 17 <= u(a) {
		goto b
	}
	e = Fn2779(m, l1, b, a)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
b:
	Fn3552(m, 1412207, 531193, 75)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3126(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 6 {
		goto b
	}
	if b == 912 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520929, 43, 77577)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 127, c, c)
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
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	d = Fn3247(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 6 {
		goto b
	}
	f = *I(p.Add(a, v(u(l2))+24))
	g = Fn3247(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 912 {
		b = 0
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l2))+24))
	k = Fn3127(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	o = Fn3181(m, l0, l1, l2, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = o
c:
	return b
a:
	return 0
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	d = Fn3247(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 6 {
		goto b
	}
	f = *I(p.Add(a, v(u(l2))+24))
	g = Fn3247(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 912 {
		b = 0
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l2))+24))
	k = Fn3127(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	o = Fn3181(m, l0, l1, l2, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = o
c:
	return b
a:
	return 0
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	d = Fn3247(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 6 {
		goto b
	}
	f = *I(p.Add(a, v(u(l2))+24))
	g = Fn3247(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 912 {
		b = 0
		goto c
	}
b:
	j = *I(p.Add(a, v(u(l2))+24))
	k = Fn3127(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	o = Fn3181(m, l0, l1, l2, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = o
c:
	return b
a:
	return 0
}
func Fn3226(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, d, e, j, k, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if f == 0 {
		goto b
	}
	g = Fn2967(m, l0, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return base.B2i32(g == 0)
a:
	return c
b:
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 0 {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if e == 0 {
		c = b
		goto a
	}
	j = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto a
	}
c:
	return 0
}
func Fn3233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l i
	_, _ = c, k
	c = Fn2576(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = 0
	e = Fn9478(m, l0)
	a = m.M
	f = Fn3232(m, b, b, b, l0, e, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h != 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = l0
a:
	k = Fn2578(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
b:
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = l0
	goto a
}
func Fn3252(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 28 {
		goto b
	}
	if b == 920 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 531237, 996, 77556)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 128, c, c)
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
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c i
	if l0 == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d == 0 {
		goto b
	}
	e = Fn3269(m, l0, 28007, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
b:
	b = 0
	if l2 < b {
		c = b
		goto c
	}
	g = Fn3261(m, l0, 9, l2, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = base.B2i32(0 < g)
c:
	return c
a:
	return 0
}
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, c, G, A, h, ad, j, H, J, k, K, L, ae, N, af i
	var O, l, B, d, e, P, C, n, ag, o, Q, R, q, S, T, ah i
	var U, ai, V, r, D, f, g, W, E, s, aj, t, X, Y, w, Z i
	var aa, ak, ab, al, ac, x, F, y i
	z = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == z {
		goto k
	}
	if c != 0 {
		goto l
	}
k:
	if b != 0 {
		goto m
	}
	G = base.B2i32(c != 0)
n:
	B = G
f:
	if B != 0 {
		y = z
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == 0 {
		goto o
	}
	if e != 0 {
		goto p
	}
o:
	if d != 0 {
		goto q
	}
	P = base.B2i32(e != 0)
r:
	D = P
g:
	if D != 0 {
		y = z
		goto d
	}
	if l2 != 0 {
		y = 1
		goto d
	}
	f = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto s
	}
	if g != 0 {
		goto t
	}
s:
	if f != 0 {
		goto u
	}
	W = base.B2i32(g != 0)
v:
	F = W
h:
	y = base.B2i32(F == 0)
d:
	return y
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if A != 0 {
		goto w
	}
	h = 1
x:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if A != ad {
		l = h
		goto a
	}
	j = *I(p.Add(a, v(u(b))+4))
	H = *I(p.Add(a, v(u(c))+4))
	if H < j {
		l = h
		goto a
	}
	if A != 0 {
		goto y
	}
	J = -1
z:
	if j < H {
		goto i
	}
	k = j<<2 + -4
	K = j + 1
A:
	L = K + -1
	if 1 <= L {
		goto B
	}
	B = 0
	goto f
m:
	G = -1
	goto n
w:
	h = -1
	goto x
a:
	B = l
	goto f
y:
	J = 1
	goto z
i:
	l = J
	goto a
B:
	ae = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ae+k)), 0, 4)))
	af = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(af+k)), 0, 4)))
	if u(O) < u(N) {
		l = h
		goto a
	}
	if u(O) <= u(N) {
		k = k + -4
		K = L
		goto A
	}
	goto i
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if C != 0 {
		goto C
	}
	n = 1
D:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if C != ag {
		r = n
		goto b
	}
	o = *I(p.Add(a, v(u(d))+4))
	Q = *I(p.Add(a, v(u(e))+4))
	if Q < o {
		r = n
		goto b
	}
	if C != 0 {
		goto E
	}
	R = -1
F:
	if o < Q {
		goto j
	}
	q = o<<2 + -4
	S = o + 1
G:
	T = S + -1
	if 1 <= T {
		goto H
	}
	D = 0
	goto g
q:
	P = -1
	goto r
C:
	n = -1
	goto D
b:
	D = r
	goto g
E:
	R = 1
	goto F
j:
	r = R
	goto b
H:
	ah = *I(p.Add(a, u(d)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(ah+q)), 0, 4)))
	ai = *I(p.Add(a, u(e)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(ai+q)), 0, 4)))
	if u(V) < u(U) {
		r = n
		goto b
	}
	if u(V) <= u(U) {
		q = q + -4
		S = T
		goto G
	}
	goto j
t:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if E != 0 {
		goto I
	}
	s = 1
J:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if E != aj {
		x = s
		goto c
	}
	t = *I(p.Add(a, v(u(f))+4))
	X = *I(p.Add(a, v(u(g))+4))
	if X < t {
		x = s
		goto c
	}
	if E != 0 {
		goto K
	}
	Y = -1
L:
	if t < X {
		goto e
	}
	w = t<<2 + -4
	Z = t + 1
M:
	aa = Z + -1
	if 1 <= aa {
		goto N
	}
	F = 0
	goto h
u:
	W = -1
	goto v
I:
	s = -1
	goto J
c:
	F = x
	goto h
K:
	Y = 1
	goto L
e:
	x = Y
	goto c
N:
	ak = *I(p.Add(a, u(f)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(ak+w)), 0, 4)))
	al = *I(p.Add(a, u(g)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(al+w)), 0, 4)))
	if u(ac) < u(ab) {
		x = s
		goto c
	}
	if u(ac) <= u(ab) {
		w = w + -4
		Z = aa
		goto M
	}
	goto e
	goto e
}
func Fn3437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, O, y, k, e, P, z, A, C, h, c, l, n, D, Q, o i
	var R, S, T, E, F, U, V, W, q, f, r, g, X, G, H, J i
	var j, d, s, t, K, Y, w, Z, aa, ab, L, N, ac, ad, ae, x i
	var af, ag i
	_, _ = Q, Y
	if l1 == 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if O != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 2048
	return 0
d:
	y = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = k + -1
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if P&4 == y {
		goto e
	}
	z = *I(p.Add(a, v(u(b))+8))
	A = 0
	if A < z {
		goto f
	}
	C = A
g:
	h = 0
	c = h
	l = h
	n = h
	D = h
h:
	if C == c {
		goto i
	}
	Q = base.B2i32(e == c)
	if e == c {
		goto j
	}
	o = D
k:
	R = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+l)), 0, 4)))
	T = Fn1357(m, S)
	a = m.M
	if e == c {
		goto l
	}
	E = 0
m:
	c = c + 1
	l = l + 4
	n = (o^-1)&32 + n + E
	D = o
	goto h
a:
	f = *I(p.Add(a, v(u(l1))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = r + -1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if X&4 == 0 {
		goto n
	}
	G = *I(p.Add(a, v(u(f))+8))
	H = 0
	if H < G {
		goto o
	}
	J = H
p:
	j = 0
	d = j
	s = j
	t = j
	K = j
q:
	if J == d {
		goto r
	}
	Y = base.B2i32(g == d)
	if g == d {
		goto s
	}
	w = K
t:
	Z = *I(p.Add(a, u(f)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+s)), 0, 4)))
	ab = Fn1357(m, aa)
	a = m.M
	if g == d {
		goto u
	}
	L = 0
v:
	d = d + 1
	s = s + 4
	t = (w^-1)&32 + t + L
	K = w
	goto q
e:
	if k != 0 {
		goto w
	}
	q = 0
	goto a
f:
	C = z
	goto g
i:
	if k != 0 {
		goto x
	}
	F = 0
y:
	q = F
	goto a
j:
	o = -1
	goto k
l:
	E = T
	goto m
x:
	F = n
	goto y
w:
	U = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+e<<2)), 0, 4)))
	W = Fn1357(m, V)
	a = m.M
	q = W + e<<5
	goto a
b:
	af = Fn3432(m, l0, l1, y, l2, q, x, l3, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto z
	}
	return af
n:
	if r != 0 {
		goto A
	}
	x = 0
	goto b
o:
	J = G
	goto p
r:
	if r != 0 {
		goto B
	}
	N = 0
C:
	x = N
	goto b
s:
	w = -1
	goto t
u:
	L = ab
	goto v
B:
	N = t
	goto C
A:
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+g<<2)), 0, 4)))
	ae = Fn1357(m, ad)
	a = m.M
	x = ae + g<<5
	goto b
z:
	return 0
}
func Fn3507(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, g, c, h, f, j, k i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a != 0 {
		d = 58
		e = Fn9470(m, a, d)
		b = m.M
		g = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 1))))
		if g == d {
			c = e
		} else {
			c = 0
		}
		if c != 0 {
			f = c - a
		} else {
			h = Fn9478(m, a)
			b = m.M
			f = h
		}
		j = Fn3748(m, a, f, 525551, 197)
		b = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		return j
	}
	return 0
}
func Fn3532(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	if l0 == 0 {
		goto b
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if b&1 != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn4796(m, c, 1046)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	Fn3522(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	Fn4029(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 524769, 557)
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
func Fn3577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, d i
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == c {
		d = e
		goto a
	}
	if b != 0 {
		goto b
	}
	return 1
a:
	return d
b:
	if c == 0 {
		return -1
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if f == g {
		d = e
		goto a
	}
	if g < f {
		goto c
	}
	h = 1
d:
	d = h
	goto a
c:
	h = -1
	goto d
}
func Fn3584(m *base.Module) {
	c := m.M
	var h, j, d, a, l, e, n, f, b, o, g, q i
	_, _ = n, q
	h = 0
	j = i(*B(p.Add(c, base.MemoryEA(m, 0, 17637680, 1))))
	if j == h {
		goto b
	}
	d = 512
	a = 0
c:
	if d != a {
		goto d
	}
	e = 17638192
e:
	n = Fn3751(m, e, 1555618, d-a)
	c = m.M
b:
	f = 512
	b = 0
f:
	if f != b {
		goto g
	}
	g = 17638192
h:
	q = Fn3751(m, g, 499895, f-b)
	c = m.M
	*I(p.Add(c, k[9])) = 17637680
	return
i:
	e = 17637680 + a
	goto e
d:
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(a+i(k[10]))), 0, 1))))
	if l == 0 {
		goto i
	}
	a = a + 1
	goto c
a:
	g = 17637680 + b
	goto h
g:
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(b+i(k[10]))), 0, 1))))
	if o == 0 {
		goto a
	}
	b = b + 1
	goto f
	goto a
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.M
	var e, f, a, k, j, c, d, l, n, g i
	e = 0
	if l0 == e {
		g = e
		goto a
	}
	f = l1
	a = l0
b:
	if f == 0 {
		j = l0 + l1
		goto c
	}
	k = i(*B(p.Add(h, base.MemoryEA(m, v(u(a)), 0, 1))))
	if k != 0 {
		goto d
	}
	j = a
c:
	c = j - l0
	d = Fn3730(m, c+1, l2, l3)
	h = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if d == 0 {
		g = e
		goto a
	}
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, d, l0, c)
f:
	n = 0
	*B(p.Add(h, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(n)
	g = d
a:
	return g
d:
	f = f + -1
	a = a + 1
	goto b
e:
	return 0
}
func Fn3781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, d, g, h i
	if l1 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
		f = e & 254
		*B(p.Add(a, v(u(l0))+24)) = b(f)
		c = -1
		if u(l2+-4) < 4294967293 {
			d = c
		} else {
			d = l2 + i(j(c<<(uint(l2<<3)%32))^j(c))
		}
		*I(p.Add(a, v(u(l0))+16)) = d
		g = Fn3779(m, l0, l2)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return g
	}
	return 0
}
func Fn3789(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e != 0 {
		c = b
		goto a
	}
	f = Fn3776(m, l0, d, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	Fn3734(m, h, 523054, 360)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	c = 1
a:
	return c
b:
	return 0
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 523578, 1530, 207305)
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
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	f = Fn3868(m, l0, l1, 7, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
}
func Fn4008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, b, q, c, r, d, e, s, f, t, w, x, y, h, k i
	var g, l, z, A, B, C, D i
	var E, F, G, H, K, L, N, O j
	_ = C
	if l0 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 70176
	o = m.G0
	b = o - 32
	m.G0 = b
	q = *I(p.Add(a, v(u(l0))+12))
	if q != 0 {
		goto b
	}
	h = 0
c:
	Fn3875(m, b+12)
	a = m.M
	k = 20
	g = l0 + h*k
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = N
	l = 32
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+l)), 0, 4))) = z
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = O
	m.G0 = b + l
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	B = *I(p.Add(a, v(u(l0))+12))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, l0+16, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
a:
	return
b:
	c = b + 12
	r = *I(p.Add(a, u(l0)))
	d = 0
	Fn3862(m, c, 383724, r, d)
	a = m.M
	e = b + 28
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = s
	f = b + 20
	E = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = F
	t = *I(p.Add(a, v(u(l0))+4))
	Fn3862(m, c, 389974, t, d)
	a = m.M
	w = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = w
	G = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = G
	H = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = H
	x = *I(p.Add(a, v(u(l0))+8))
	Fn3862(m, c, 498058, x, d)
	a = m.M
	y = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 4))) = y
	K = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = K
	L = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = L
	h = 3
	goto c
d:
	return
}
func Fn4155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, t, h, w, j, x, y, c, d, e, l, n, o, q, r i
	var f, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = t * 24
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 9518092, 4)))
	j = b - w
	if j != 0 {
		s = j
		goto a
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return s
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[11]))), 16, 4)))
	c = 0
	if b == c {
		f = c
		goto b
	}
	d = x
	e = y
	l = b
d:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if n != o {
		goto e
	}
	q = 1
	r = l + -1
	if r != 0 {
		d = d + q
		e = e + q
		l = r
		goto d
	}
	f = c
b:
	s = f
	goto a
e:
	f = n - o
	goto b
}
func Fn4193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, h, aj, c, f, j, J, ak, k, K, L, g, N, al, l, w i
	var O, n, o, d, e, q, P, am, x, Q, an, y, R, T, ao, z i
	var U, ap, A, V, aq, W, ar, as, X, at, C, Y, au, D, Z, aa i
	var av, r, ab, aw, s, ac, ad, ae, af, ag, ah, ai, E, ax, ay, az i
	var t, F, G i
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h == H {
		G = 1
		goto b
	}
	if l0 == 0 {
		goto i
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if aj&2 != 0 {
		c = 9581840
		goto j
	}
i:
	c = 9581968
j:
	f = l0 + 8
	j = h
k:
	if j < 1 {
		k = h >> 31 & h
		goto c
	}
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if J < 0 {
		goto d
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+J)), 0, 1))))
	if ak != 224 {
		goto d
	}
	f = f + 1
	j = j + -1
	goto k
b:
	return G
e:
	if F < 0 {
		G = -1
		goto b
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, u(l2))) = F
	G = 1
	goto b
c:
	K = 3
	if k < K {
		goto l
	}
	L = K
m:
	g = k
n:
	if g < 4 {
		l = L
		goto f
	}
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+g+-1)), 0, 1))))
	if N < 0 {
		goto g
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 1))))
	if al&236 != 224 {
		goto g
	}
	g = g + -1
	goto n
o:
	k = j
	goto c
d:
	goto o
l:
	L = k
	goto m
f:
	w = -1
	if l&3 != 0 {
		t = w
		goto a
	}
	if l != 0 {
		goto p
	}
	F = 0
	goto e
q:
	l = g
	goto f
g:
	goto q
a:
	F = t
	goto e
p:
	O = 0
	n = O
	o = O
r:
	d = l1 + o
	e = f + n
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if l+-4 <= n {
		goto s
	}
	P = 255
	if q < 0 {
		x = P
		goto t
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 1))))
	x = am
t:
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	if Q < 0 {
		y = P
		goto u
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 1))))
	y = an
u:
	R = 255
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	if T < 0 {
		z = R
		goto v
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 1))))
	z = ao
v:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	if U < 0 {
		A = R
		goto w
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 1))))
	A = ap
w:
	if base.I32_extend8_s(y|x|z|A) < 0 {
		t = w
		goto a
	}
	V = z << 6
	aq = A | V
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(aq)
	W = y << 12
	ar = i(u(V&16320|W) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(ar)
	as = i(u(W&983040|x<<18) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(as)
	n = n + 4
	o = o + 3
	goto r
s:
	X = 255
	if q < 0 {
		C = X
		goto x
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 1))))
	C = at
x:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	if Y < 0 {
		D = X
		goto y
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+Y)), 0, 1))))
	D = au
y:
	Z = 255
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	if aa < 0 {
		r = Z
		goto z
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aa)), 0, 1))))
	r = av
z:
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	if ab < 0 {
		s = Z
		goto A
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+ab)), 0, 1))))
	s = aw
A:
	if base.I32_extend8_s(D|C|r|s) < 0 {
		t = w
		goto a
	}
	ac = 255
	ad = D&ac<<12 | C&ac<<18
	ae = r << 6 & 16320
	af = 255
	ag = 61
	ah = base.B2i32(s&af == ag) + base.B2i32(r&af == ag)
	ai = ae | ad
	E = i(u(ad) >> 16)
	switch ah {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	ay = s | ae
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(ay)
	az = i(u(ai) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(az)
h:
	t = o - ah + 3
	goto a
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	ax = i(u(ai) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(ax)
	goto h
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	goto h
}
func Fn4321(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, c, j, k, d, l, n, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = Fn4149(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 21 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		return h
	}
	c = 0
	j = Fn4320(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d == 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l != 4 {
		b = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	b = n
a:
	return b
b:
	return 0
}
func Fn4400(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	b = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	e = *I(p.Add(a, u(l2)))
	Fn3461(m, e, 1293, 1294, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4))) = d
	return
}
func Fn4548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, j, k, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c != 0 {
		goto b
	}
	b = 0
c:
	h = *I(p.Add(a, u(l1)))
	e = Fn3238(m, l0, h, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto d
	}
	Fn4602(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	f = 0
d:
	return f
b:
	d = Fn4568(m, c, 135)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	b = d
	goto c
a:
	return 0
}
func Fn4646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, d, g, h, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e != 0 {
		b = l1
		goto b
	}
	c = Fn1368(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		b = c
		goto b
	}
	return 0
b:
	d = Fn3368(m, l0, 6, 4, 4100, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+16))
	if h != 0 {
		goto c
	}
	if 0 < d {
		goto c
	}
	Fn1363(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	return d
a:
	return 0
}
func Fn4715(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, a, e, f, g, h, j, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	a = -64
b:
	e = a + 8
	if e == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[12]))), 0, 4)))
	g = Fn2816(m, l0, f)
	d = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		a = e
		goto b
	}
	j = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[13]))), 0, 4)))
	c = j
a:
	return c
c:
	return 0
}
func Fn4784(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, a, d, e, f i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 526813, 250, 367830)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 15, 786690, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	if 0 <= l1 {
		goto c
	}
	return 1
a:
	return 0
c:
	e = Fn4782(m, l0, l1, 1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
}
func Fn4829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g i
	c = m.G0
	a = c - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = 0
	*I(p.Add(b, v(u(a))+8)) = l0
	d = Fn4830(m, a+8, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(b, v(u(a))+24))
	Fn4831(m, f)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 32
		return d
	}
a:
	return 0
}
func Fn4885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c&2 == 0 {
		d = b
		e = c
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+20))
	d = 0
	e = j
a:
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+20)) = e & -3
	return d
b:
	return 0
}
func Fn4927(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn5659(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn5583(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn4925(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn3734(m, h, 524818, 35)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn3734(m, l0, 524818, 36)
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
func Fn4946(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, l, g, b, h, c, n, o, q, r, d, e, s, t, A i
	var w, j, x, C, y, z i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = 1409531
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if l != 0 {
		goto b
	}
	s = k
	t = 0
c:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t-A != 0 {
		z = 0
		goto d
	}
	w = f + 8
e:
	j = w + 1
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if 127 < u(x) {
		y = 0
		goto f
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(x<<1)), 9500240, 2))))
	y = base.B2i32(8&C != 0)
f:
	if y != 0 {
		w = j
		goto e
	}
	*I(p.Add(a, u(l0))) = j
	z = 1
d:
	return z
b:
	g = f + 1
	b = k
	h = 8
	c = l
g:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c&255 != n {
		d = b
		e = c
		goto a
	}
	if n == 0 {
		d = b
		e = c
		goto a
	}
	if h == 0 {
		d = b
		e = c
		goto a
	}
	o = 1
	q = b + o
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if r != 0 {
		g = g + o
		b = q
		h = h + -1
		c = r
		goto g
	}
	d = q
	e = 0
a:
	s = d
	t = e & 255
	goto c
}
func Fn5167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn5168(m, b, l2, l3, 462585)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == 0 {
		goto b
	}
	f = Fn1278(m, l2, 9359890)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn5168(m, h, l2, l3, 484774)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 1
	}
a:
	return 0
}
func Fn5269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, t, j, d, e, w, x, y, c, k, z, l, f, A i
	var n, o, q, r, B, s i
	g = 0
	b = g
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	j = -1
d:
	if j <= b {
		s = g
		goto e
	}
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
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if w <= b {
		c = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+b<<2)), 0, 4)))
	c = y
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = 256
	f = z & l
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == A&l {
		goto f
	}
	if f != 0 {
		goto g
	}
	n = 1
h:
	r = n
i:
	if r != 0 {
		b = b + 1
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	s = B
e:
	return s
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = t
	goto d
f:
	o = Fn1076(m, k, l1)
	a = m.M
	if f != 0 {
		goto j
	}
	q = o
k:
	r = q
	goto i
g:
	n = -1
	goto h
j:
	q = 0 - o
	goto k
}
func Fn5330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, q, h, j, b, d, r, s, t, c, k, e, w, l, x i
	var y, z, n, o i
	if l0 == 0 {
		goto b
	}
	f = -1
	if f < l2 {
		goto d
	}
	g = f
e:
	if l0 != 0 {
		goto f
	}
	h = -1
g:
	j = g
h:
	b = j + 1
	if h <= b {
		goto b
	}
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	if b < 0 {
		c = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r <= b {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+b<<2)), 0, 4)))
	c = t
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = e - w
	if l != 0 {
		n = l
		goto c
	}
	if e != 0 {
		goto i
	}
	o = 0
j:
	if o != 0 {
		j = b
		goto h
	}
	return b
b:
	return -1
d:
	g = l2
	goto e
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = q
	goto g
c:
	o = n
	goto j
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = Fn9463(m, x, y, e)
	a = m.M
	n = z
	goto c
}
func Fn5432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, q, h, j, b, d, r, s, t, c, k, e, w, l, x i
	var y, z, n, o i
	if l0 == 0 {
		goto b
	}
	f = -1
	if f < l2 {
		goto d
	}
	g = f
e:
	if l0 != 0 {
		goto f
	}
	h = -1
g:
	j = g
h:
	b = j + 1
	if h <= b {
		goto b
	}
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	if b < 0 {
		c = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r <= b {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+b<<2)), 0, 4)))
	c = t
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = e - w
	if l != 0 {
		n = l
		goto c
	}
	if e != 0 {
		goto i
	}
	o = 0
j:
	if o != 0 {
		j = b
		goto h
	}
	return b
b:
	return -1
d:
	g = l2
	goto e
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = q
	goto g
c:
	o = n
	goto j
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = Fn9463(m, x, y, e)
	a = m.M
	n = z
	goto c
}
func Fn5473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b, d, e, h, j, l, f i
	c = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if b < c {
		f = c
		goto a
	}
	if l1 != 0 {
		goto b
	}
	return 0
a:
	return f
b:
	d = 5
	if u(b) < u(d) {
		goto c
	}
	e = d
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2+i(k[14]))), 0, 4)))
	j = Fn3221(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	f = base.B2i32(h <= j)
	goto a
c:
	e = b
	goto d
e:
	return 0
}
func Fn5564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, k, l, e, f, g, h, n, c, o, q, r, s, t, j i
	b = l0 + 72
	d = l0 + 20
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = Fn4167(m, k, l)
	a = m.M
	if e != 0 {
		c = e
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if g|h == f {
		c = f
		goto a
	}
	n = Fn1096(m, g, h)
	a = m.M
	c = n
a:
	if c != 0 {
		j = 0
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	s = Fn5559(m, 9604184, b, l0+80, l0, o, l1, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	j = s
b:
	return j
c:
	return 0
}
func Fn5647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	if l0 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	}
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
		f = *I(p.Add(a, u(b)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	}
	if l3 == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = g
	}
	return 1
}
func Fn5676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a i
	*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	switch l1 + -20 {
	case 0:
		a = 9604880
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	if l1 == 5 {
		goto d
	}
	a = 0
a:
	return a
d:
	return 9607216
c:
	return 9607184
b:
	return 9606576
}
func Fn5704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, c, h, d, e, j, l, f i
	if l0 != 0 {
		goto a
	}
	b = 0
b:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17639740, 4)))
	if c != 0 {
		e = c
		goto c
	}
	h = 0
	d = *I(p.Add(a, k[15]))
	if d == h {
		f = 0
		goto d
	}
	e = d
c:
	j = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, b, l1, l2, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	f = j
d:
	return f
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = g
	goto b
e:
	return 0
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, c, h, d, e, j, l, f i
	if l0 != 0 {
		goto a
	}
	b = 0
b:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17639756, 4)))
	if c != 0 {
		e = c
		goto c
	}
	h = 0
	d = *I(p.Add(a, k[16]))
	if d == h {
		f = 0
		goto d
	}
	e = d
c:
	j = m.T0[e].(func(*base.Module, i, i, i, i, i, i) i)(m, b, l1, l2, l3, l4, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	f = j
d:
	return f
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = g
	goto b
e:
	return 0
}
func Fn5738(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 51)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632172
		*I(p.Add(c, v(u(a))+56)) = 1
		d = 0
		*I(p.Add(c, v(u(a))+64)) = d
		e = 32
		*I(p.Add(c, v(u(a))+60)) = e
		*I(p.Add(c, v(u(a))+68)) = 16
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&e | 1
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == d {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5742(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, g, h, k, e i
	a = Fn3731(m, 384, 523837, 53)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632172
		*I(p.Add(c, v(u(a))+56)) = 1
		d = 0
		*I(p.Add(c, v(u(a))+64)) = d
		*I(p.Add(c, v(u(a))+60)) = 24
		*I(p.Add(c, v(u(a))+68)) = 16
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | 1
		*B(p.Add(c, v(u(a))+80)) = b(h)
		if l0 == d {
		} else {
			k = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = k
		}
		e = a
	}
	return e
}
func Fn5744(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 55)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632172
		*I(p.Add(c, v(u(a))+56)) = 1
		d = 0
		*I(p.Add(c, v(u(a))+64)) = d
		e = 16
		*I(p.Add(c, v(u(a))+60)) = e
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | 1
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == d {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5746(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 57)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632160
		*I(p.Add(c, v(u(a))+56)) = 2
		d = 16
		*I(p.Add(c, v(u(a))+64)) = d
		e = 32
		*I(p.Add(c, v(u(a))+60)) = e
		*I(p.Add(c, v(u(a))+68)) = d
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&e | 1
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5748(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, g, h, k, e i
	a = Fn3731(m, 384, 523837, 59)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632160
		*I(p.Add(c, v(u(a))+56)) = 2
		d = 16
		*I(p.Add(c, v(u(a))+64)) = d
		*I(p.Add(c, v(u(a))+60)) = 24
		*I(p.Add(c, v(u(a))+68)) = d
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | 1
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
func Fn5750(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, g, h, k, e i
	a = Fn3731(m, 384, 523837, 61)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632160
		*I(p.Add(c, v(u(a))+56)) = 2
		d = 16
		*I(p.Add(c, v(u(a))+64)) = d
		*I(p.Add(c, v(u(a))+60)) = d
		*I(p.Add(c, v(u(a))+68)) = d
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | 1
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
func Fn5752(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 63)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632184
		*I(p.Add(c, v(u(a))+56)) = 4
		*I(p.Add(c, v(u(a))+64)) = 16
		d = 32
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&d | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5754(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, g, h, k, e i
	a = Fn3731(m, 384, 523837, 65)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632184
		*I(p.Add(c, v(u(a))+56)) = 4
		*I(p.Add(c, v(u(a))+64)) = 16
		*I(p.Add(c, v(u(a))+60)) = 24
		d = 1
		*I(p.Add(c, v(u(a))+68)) = d
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | d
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
func Fn5756(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 67)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632184
		*I(p.Add(c, v(u(a))+56)) = 4
		d = 16
		*I(p.Add(c, v(u(a))+64)) = d
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5758(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 69)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632196
		*I(p.Add(c, v(u(a))+56)) = 3
		*I(p.Add(c, v(u(a))+64)) = 16
		d = 32
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&d | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5760(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, g, h, k, e i
	a = Fn3731(m, 384, 523837, 71)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632196
		*I(p.Add(c, v(u(a))+56)) = 3
		*I(p.Add(c, v(u(a))+64)) = 16
		*I(p.Add(c, v(u(a))+60)) = 24
		d = 1
		*I(p.Add(c, v(u(a))+68)) = d
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | d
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
func Fn5762(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 73)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632196
		*I(p.Add(c, v(u(a))+56)) = 3
		d = 16
		*I(p.Add(c, v(u(a))+64)) = d
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5764(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 75)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632208
		*I(p.Add(c, v(u(a))+56)) = 3
		*I(p.Add(c, v(u(a))+64)) = 16
		d = 32
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&d | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5766(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, g, h, k, e i
	a = Fn3731(m, 384, 523837, 77)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632208
		*I(p.Add(c, v(u(a))+56)) = 3
		*I(p.Add(c, v(u(a))+64)) = 16
		*I(p.Add(c, v(u(a))+60)) = 24
		d = 1
		*I(p.Add(c, v(u(a))+68)) = d
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | d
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
func Fn5768(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 79)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632208
		*I(p.Add(c, v(u(a))+56)) = 3
		d = 16
		*I(p.Add(c, v(u(a))+64)) = d
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5770(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 81)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632220
		*I(p.Add(c, v(u(a))+56)) = 3
		*I(p.Add(c, v(u(a))+64)) = 16
		d = 32
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&d | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5772(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, g, h, k, e i
	a = Fn3731(m, 384, 523837, 83)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632220
		*I(p.Add(c, v(u(a))+56)) = 3
		*I(p.Add(c, v(u(a))+64)) = 16
		*I(p.Add(c, v(u(a))+60)) = 24
		d = 1
		*I(p.Add(c, v(u(a))+68)) = d
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | d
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
func Fn5774(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 85)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632220
		*I(p.Add(c, v(u(a))+56)) = 3
		d = 16
		*I(p.Add(c, v(u(a))+64)) = d
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5776(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 87)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632232
		*I(p.Add(c, v(u(a))+56)) = 5
		*I(p.Add(c, v(u(a))+64)) = 16
		d = 32
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&d | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5778(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, g, h, k, e i
	a = Fn3731(m, 384, 523837, 89)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632232
		*I(p.Add(c, v(u(a))+56)) = 5
		*I(p.Add(c, v(u(a))+64)) = 16
		*I(p.Add(c, v(u(a))+60)) = 24
		d = 1
		*I(p.Add(c, v(u(a))+68)) = d
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | d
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
func Fn5780(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, l, f i
	a = Fn3731(m, 384, 523837, 91)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632232
		*I(p.Add(c, v(u(a))+56)) = 5
		d = 16
		*I(p.Add(c, v(u(a))+64)) = d
		*I(p.Add(c, v(u(a))+60)) = d
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(0)))>>3)&32 | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		if l0 == 0 {
		} else {
			l = Fn7853(m, l0)
			c = m.M
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = l
		}
		f = a
	}
	return f
}
func Fn5866(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 776, 4)))
	switch d {
	case 0, 3:
		b = c
		goto a
	case 1:
		goto b
	default:
	}
c:
	b = 1
a:
	return b
b:
	e = *I(p.Add(a, v(u(l0))+64))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 4)))
	g = Fn4096(m, l0+624, l0+32, e, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if g != 1 {
		b = c
		goto a
	}
	*I(p.Add(a, v(u(l0))+776)) = 2
	goto c
d:
	return 0
}
func Fn5956(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, d, e, h, k, f i
	a = Fn3731(m, 648, 523201, 131)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a == 0 {
		f = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9635116
		*I(p.Add(c, v(u(a))+56)) = 65537
		d = 3
		*I(p.Add(c, v(u(a))+64)) = 16
		*I(p.Add(c, v(u(a))+60)) = i(u(l0) >> (uint(d) % 32))
		e = 1
		*I(p.Add(c, v(u(a))+68)) = e
		h = i(*B(p.Add(c, v(u(a))+80)))
		k = h | i(u(base.I32_wrap_i64(j(2)))>>(uint(d)%32))&32 | e
		*B(p.Add(c, v(u(a))+80)) = b(k)
		f = a
	}
	return f
}
func Fn6199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if b == 0 {
		d = 0
		goto a
	}
	if l3 != 0 {
		goto b
	}
	c = 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	d = c
a:
	return d
b:
	e = m.T0[b].(func(*base.Module, i, i, i) i)(m, l0, l1, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = e
		goto c
	}
	return 0
}
func Fn6220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, j, k, b, f, l, c, n, g, h, o, q, d i
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	b = k
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto c
	}
	if f != 42 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	c = l
e:
	if l2 != 4 {
		d = e
		goto a
	}
	if c == 0 {
		d = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if g != 0 {
		goto f
	}
	h = 135
g:
	o = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, n, h, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	d = o
a:
	return d
c:
	c = 0
	goto e
d:
	b = b + 8
	goto b
f:
	h = g
	goto g
h:
	return 0
}
func Fn6330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, j, k, b, f, l, c, n, g, h, o, q, d i
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	b = k
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto c
	}
	if f != 42 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	c = l
e:
	if l2 != 4 {
		d = e
		goto a
	}
	if c == 0 {
		d = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g != 0 {
		goto f
	}
	h = 135
g:
	o = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, n, h, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	d = o
a:
	return d
c:
	c = 0
	goto e
d:
	b = b + 8
	goto b
f:
	h = g
	goto g
h:
	return 0
}
func Fn6344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, j, k, b, f, l, c, n, g, h, o, q, d i
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	b = k
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto c
	}
	if f != 42 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	c = l
e:
	if l2 != 4 {
		d = e
		goto a
	}
	if c == 0 {
		d = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if g != 0 {
		goto f
	}
	h = 135
g:
	o = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, n, h, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	d = o
a:
	return d
c:
	c = 0
	goto e
d:
	b = b + 8
	goto b
f:
	h = g
	goto g
h:
	return 0
}
func Fn6760(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	if l1 == 0 {
		return 1
	}
	a = -1
	b = 9652328
b:
	if a != 2 {
		goto c
	}
	return 0
a:
	return base.B2i32(u(a) < 2)
c:
	c = *I(p.Add(d, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c&l1 != 0 {
		goto a
	}
	a = a + 1
	b = b + 4
	goto b
	goto a
}
func Fn6771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 523594, 229, 432942)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6772(m, l0, l2, l4, l1, 2685, l5, l6)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 523594, 230, 433083)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6776(m, l0, l2, l4, l1, 2685)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 523594, 233, 432927)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6772(m, l0, l2, l4, l1, 2686, l5, l6)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 523594, 234, 433065)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6776(m, l0, l2, l4, l1, 2686)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 699, 429604)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2704)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 700, 429569)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2704)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 703, 429650)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2705)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 706, 429619)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2706)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 711, 429685)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2707)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 712, 429722)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2707)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 713, 429666)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2707)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 714, 429705)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2707)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 722, 429634)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2708)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, c, a, d, e, f i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn2573(m, 521937, 723, 429585)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return 0
b:
	e = Fn6789(m, l0, l2, l4, l1, 2708)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn6839(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d i
	a = Fn3731(m, 36, 527889, 90)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a == 0 {
		d = 0
	} else {
		if l0 != 0 {
			f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
			c = f
		} else {
			c = 0
		}
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = 4294967295
		*I(p.Add(b, u(a))) = c
		d = a
	}
	return d
}
func Fn6845(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn1987(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1987(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn2603(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3736(m, h, j, 527889, 182)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, l0, 527889, 184)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn6882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, a i
	c = 1
	if l1 == 0 {
		a = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == 0 {
		a = c
		goto a
	}
	e = Fn6886(m, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	return 0
a:
	return a
c:
	g = Fn3873(m, l1, 256168, l0+60, l0+64, 32768)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		a = base.B2i32(g != 0)
		goto a
	}
b:
	return 0
}
func Fn6905(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn3731(m, 60, 528911, 121)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a == 0 {
		c = 0
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 4))) = 1
		*I(p.Add(b, v(u(a))+12)) = 32
		*I(p.Add(b, u(a))) = l0
		*J(p.Add(b, v(u(a))+48)) = 1
		c = a
	}
	return c
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var f, a, b, d, e, g, h i
	var k j
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = f
	b = 0
	for {
		if a == 0 {
			break
		}
		*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = a & 255
		a = i(u(a) >> 8)
		b = b + 1
		continue
		break
	}
	k = j(*U(p.Add(c, u(l1))))
	d = 1
	if u(d) < u(b) {
		e = b
	} else {
		e = d
	}
	g = Fn3788(m, l0, k, e)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn7052(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, h, o, c, e, q, f, r, j, l, s, n, t, g i
	d = 0
	if l0 == d {
		g = d
		goto a
	}
	b = -16
b:
	h = b + 8
	if h == 0 {
		g = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[17]))), 0, 4)))
	c = l0
	e = o
c:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = Fn3556(m, q)
	a = m.M
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	j = Fn3556(m, r)
	a = m.M
	if f != j {
		n = j
		goto d
	}
	l = 1
	s = i(*B(p.Add(a, u(c))))
	if s != 0 {
		c = c + l
		e = e + l
		goto c
	}
	n = f
d:
	if f-n != 0 {
		b = h
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[18]))), 0, 4)))
	g = t
a:
	return g
}
func Fn7264(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn2710(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn3737(m, l0+68, 32)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3737(m, l0+4, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn3737(m, l0+36, 32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3737(m, l0+100, 32)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = -1
		return
	}
a:
	return
}
func Fn7276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, f, g, h, a, j, k, c i
	d = Fn7277(m, l0, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		c = 0
		goto b
	}
	if l1 == 0 {
		goto c
	}
	f = Fn7278(m, l0, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	return c
a:
	return 0
c:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = 0
	j = Fn7270(m, h, a, a, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn7288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, f, g, h, a, j, k, c i
	d = Fn7289(m, l0, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		c = 0
		goto b
	}
	if l1 == 0 {
		goto c
	}
	f = Fn7290(m, l0, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	return c
a:
	return 0
c:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = 0
	j = Fn2735(m, h, a, a, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn7299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, f, g, h, a, j, k, c i
	d = Fn7300(m, l0, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		c = 0
		goto b
	}
	if l1 == 0 {
		goto c
	}
	f = Fn7301(m, l0, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	return c
a:
	return 0
c:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = 0
	j = Fn3440(m, h, a, a, a, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn7354(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	Fn3737(m, b+28, 32)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn3737(m, b+60, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3737(m, b+76, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn3737(m, b+96, 48)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = c
		*I(p.Add(a, v(u(l0))+136)) = c
		return 1
	}
a:
	return 0
}
func Fn7396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, c, d, e, f, b i
	a = 0
	c = Fn7397(m, l0, a, l1, l2, l3, l4, l5, l6)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		b = a
		goto b
	}
	if l4|l2|l6 != 0 {
		goto c
	}
	return 1
b:
	return b
a:
	return 0
c:
	e = Fn7397(m, l0, 1, l1, l2, l3, l4, l5, l6)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = e
	goto b
}
func Fn7431(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3734(m, b, 528096, 75)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3734(m, d, 528096, 76)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn4029(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, l0, 528096, 78)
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
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, e, l, n, d i
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if f&1 != 0 {
		d = c
		goto a
	}
	g = Fn7465(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	e = 0
d:
	l = i(*B(p.Add(a, v(u(l0))+16)))
	n = l | 2
	*B(p.Add(a, v(u(l0))+16)) = b(n)
	d = e
a:
	return d
c:
	j = Fn7466(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = j
		goto d
	}
b:
	return 0
}
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, g, h, j, e, k, l, n, o, c i
	d = 0
	f = Fn7598(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	if j != 2 {
		c = d
		goto b
	}
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = e
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	l = k&224 | e
	*B(p.Add(a, v(u(l0))+272)) = b(l)
	n = Fn7599(m, l0, l2)
	a = m.M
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
func Fn7605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, c i
	d = 0
	e = Fn7598(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	if h != 2 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	k = j&224 | 2
	*B(p.Add(a, v(u(l0))+272)) = b(k)
	l = Fn7599(m, l0, l2)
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
func Fn7609(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, e, k, b, f, g, h, l, n, j i
	if l0 == 0 {
		return 0
	}
	d = 0
	if l1 == d {
		b = d
		goto a
	}
	a = l1
b:
	e = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	if e == 0 {
		b = d
		goto a
	}
	k = Fn9471(m, 459334, e)
	c = m.M
	if k != 0 {
		goto c
	}
	b = a
a:
	if b == 0 {
		goto d
	}
	f = 0
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if g != 0 {
		goto e
	}
	h = f
f:
	l = Fn3861(m, b, h, g)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	if l == 0 {
		j = f
		goto h
	}
d:
	j = 1
h:
	return j
c:
	a = a + 20
	goto b
e:
	h = l0 + 8
	goto f
g:
	return 0
}
func Fn7617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, c i
	d = 0
	e = Fn7598(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	if h != 3 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = 4
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	k = j&228 | 1
	*B(p.Add(a, v(u(l0))+272)) = b(k)
	l = Fn7599(m, l0, l2)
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
func Fn7622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, c i
	d = 0
	e = Fn7598(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	if h != 3 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = 4
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	k = j&228 | 2
	*B(p.Add(a, v(u(l0))+272)) = b(k)
	l = Fn7599(m, l0, l2)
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
func Fn7666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, e, l, n, d i
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if f&1 != 0 {
		d = c
		goto a
	}
	g = Fn7654(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto c
	}
	e = 0
d:
	l = i(*B(p.Add(a, v(u(l0))+16)))
	n = l | 2
	*B(p.Add(a, v(u(l0))+16)) = b(n)
	d = e
a:
	return d
c:
	j = Fn7655(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = j
		goto d
	}
b:
	return 0
}
func Fn7748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	b = Fn7746(m, 0, l1, l2)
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
	Fn2573(m, 529383, 159, 304077)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524345, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	return b
a:
	return 0
}
func Fn7869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c i
	b = l0 + 208
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if d&1 == 0 {
		goto b
	}
	Fn4091(m, b, l1, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = 16
c:
	c = 1
d:
	return c
b:
	f = *I(p.Add(a, v(u(l0))+12))
	g = Fn4090(m, b, l1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = 0
		goto d
	}
	goto c
a:
	return 0
}
func Fn7952(m *base.Module, l0 int32, l1 int32) {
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
	Fn16155(m, l0, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	return
b:
	Fn9654(m)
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
func Fn8182(m *base.Module, l0 int32) {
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
		Fn9018(m, b, 192)
		a = m.M
		return
	}
a:
	return
}
func Fn8185(m *base.Module, l0 int32) {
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
		Fn9018(m, b, 188)
		a = m.M
		return
	}
a:
	return
}
func Fn8295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var d, b, a, e, f i
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = 5991258982297782309
	e = Fn8293(m, l0, l1, l2, l3, l4, l5, a+8, a+b)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, b, e, j, f, g, c, h i
	if l1 == l2 {
		h = l1
	} else {
		a = l1
		b = l3
		for {
			e = *I(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 4)))
			if 127 < u(e) {
				f = 0
			} else {
				j = *I(p.Add(d, base.MemoryEA(m, v(u(e<<2)), 9688336, 4)))
				f = j
			}
			*I(p.Add(d, base.MemoryEA(m, v(u(b)), 0, 4))) = f
			g = 4
			c = a + g
			if c != l2 {
				a = c
				b = b + g
				continue
			}
			break
			break
		}
		h = c
	}
	return h
}
func Fn8522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	var e, f j
	b = Fn9012(m, 24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = -9223372011084972028
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	e = *J(p.Add(a, base.MemoryEA(m, 0, 9689488, 8)))
	*J(p.Add(a, u(b))) = e
	f = *J(p.Add(a, base.MemoryEA(m, 0, 9689496, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	return
}
func Fn8528(m *base.Module, l0 int32) {
	b := m.M
	var a, d, e, f, c i
	a = 168
	for {
		d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+i(k[19]))), 0, 1))))
		if -1 < d {
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[20]))), 0, 4)))
			f = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[21]))), 0, 4)))
			Fn9018(m, e, f&2147483647)
			b = m.M
		}
		c = a + -12
		if c != 0 {
			a = c
			continue
		}
		break
		break
	}
	return
}
func Fn8534(m *base.Module, l0 int32) {
	b := m.M
	var a, d, e, f, c i
	a = 288
	for {
		d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+i(k[22]))), 0, 1))))
		if -1 < d {
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[23]))), 0, 4)))
			f = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[24]))), 0, 4)))
			Fn9018(m, e, f&2147483647)
			b = m.M
		}
		c = a + -12
		if c != 0 {
			a = c
			continue
		}
		break
		break
	}
	return
}
func Fn9285(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var I, e, l, K, h, B i
	var a, n, C, D, f, E, t, w, F, x, g, G, o d
	var k, H, y, c, z, A, L, N, q, r, s, O, P j
	I = m.G0
	e = I - 16
	m.G0 = e
	a = Fn9604(m, l1, l2)
	b = m.M
	k = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < k {
		goto f
	}
	if v(k) < 13830554455654793216 {
		goto g
	}
	if base.F64_eq(a, d(-1)) != 0 {
		G = math.Float64frombits(v(0xfff0000000000000))
		goto c
	}
	o = base.F64_div(base.F64_sub(a, a), d(0))
a:
	K = m.G0
	h = K - 16
	m.G0 = h
	y = base.I64_reinterpret_f64(o)
	c = y & 4503599627370495
	z = j(v(y)>>52) & 2047
	if z == 0 {
		goto h
	}
	if z == 2047 {
		goto i
	}
	q = c << 60
	r = z + 15360
	s = j(v(c) >> 4)
b:
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 8))) = q
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 8))) = r<<48 | y&j(-9223372036854775807-1) | s
	m.G0 = h + 16
	O = *J(p.Add(b, v(u(e))+8))
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = O
	P = *J(p.Add(b, u(e)))
	*J(p.Add(b, u(l0))) = P
	m.G0 = e + 16
	return
c:
	o = G
	goto a
d:
	w = base.F64_div(f, base.F64_add(f, d(2)))
	F = base.F64_mul(f, base.F64_mul(f, d(0.5)))
	x = base.F64_mul(w, w)
	g = base.F64_mul(x, x)
	G = base.F64_add(base.F64_mul(t, d(0.6931471803691238)), base.F64_add(f, base.F64_sub(base.F64_add(base.F64_mul(w, base.F64_add(F, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.15313837699209373)), d(0.22222198432149784))), d(0.3999999999940942))), base.F64_mul(x, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.14798198605116586)), d(0.1818357216161805))), d(0.2857142874366239))), d(0.6666666666666735)))))), base.F64_add(base.F64_mul(t, d(1.9082149292705877e-10)), E)), F)))
	goto c
e:
	n = base.F64_add(a, d(1))
	H = base.I64_reinterpret_f64(n)
	l = base.I32_wrap_i64(j(v(H)>>32)) + 614242
	if 1129316351 < u(l) {
		D = d(0)
		goto j
	}
	if 1074790399 < u(l) {
		goto k
	}
	C = base.F64_sub(a, base.F64_add(n, d(-1)))
l:
	D = base.F64_div(C, n)
j:
	f = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(l&1048575+1072079006)<<32|H&4294967295), d(-1))
	E = D
	t = base.F64_convert_i32_s(i(u(l)>>20) + -1023)
	goto d
f:
	if v(k) <= 9218868437227405311 {
		goto e
	}
	o = a
	goto a
g:
	if !(2034237440 <= u(base.I32_wrap_i64(j(v(k)>>31)))) {
		o = a
		goto a
	}
	if 13822319959671308288 <= v(k) {
		goto e
	}
	f = a
	E = d(0)
	t = d(0)
	goto d
k:
	C = base.F64_add(base.F64_sub(a, n), d(1))
	goto l
h:
	if base.B2i32(c == 0) == 0 {
		goto m
	}
	A = 0
	q = A
	r = A
	s = A
	goto b
i:
	q = c << 60
	r = 32767
	s = j(v(c) >> 4)
	goto b
m:
	B = base.I32_wrap_i64(base.I64_clz(c))
	Fn9606(m, h, c, 0, B+49)
	b = m.M
	L = *J(p.Add(b, base.MemoryEA(m, v(u(h)), 8, 8)))
	N = *J(p.Add(b, u(h)))
	q = N
	r = base.I64_extend_i32_u(15372 - B)
	s = L ^ 281474976710656
	goto b
}
func Fn9403(m *base.Module, l0 int32) {
	a := m.M
	var d, c, b, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if d == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = c
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = b
	return
a:
	return
c:
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+376)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4))) = b
	goto a
}
func Fn9480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var n, f, d, g, a, h, j, k, l, e, o i
	n = Fn9478(m, l0)
	c = m.M
	f = l0 + n
	if l2 == 0 {
		e = f
		goto a
	}
	d = l1
	g = l2
	a = f
b:
	h = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h == 0 {
		e = a
		goto a
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))) = b(h)
	j = 1
	k = a + j
	l = g + -1
	if l != 0 {
		d = d + j
		g = l
		a = k
		goto b
	}
	e = k
a:
	o = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
	return l0
}
func Fn9617(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, e, h, f, d, j, c, k, r, l, s, n, t, g, o, w i
	var x, y i
	q = m.G0
	e = q - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9722328
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 524
	h = e + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		if d == j {
			g = d
			o = f
		} else {
			c = j + -20
			for {
				k = c + 16
				r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
				if r != 1 {
				} else {
					l = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = l
					*B(p.Add(a, u(k))) = b(l)
					s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					Fn9058(m, s)
					a = m.M
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
				}
				if c+-12 != d {
					c = c + -32
					continue
				}
				break
				break
			}
			n = *I(p.Add(a, u(h)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			g = t
			o = n
		}
		*I(p.Add(a, v(u(f))+4)) = d
		w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
		Fn9018(m, g, w-g)
		a = m.M
	}
	x = Fn44761(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		return 0
	}
	m.G0 = e + 16
	return x
}
func Fn9635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, J, q, b, r, s, e, t, ae, af, K, L, N, O, f i
	var g, ag, ah, ai, P, Q, R, w, c, x, y, h, z, aj, ak, S i
	var T, U, V, j, k, al, am, an, W, X, Y, A, d, C, D, l i
	var E, ao, ap, Z, aa, ab, ac, n, o, aq, ar, as, ad, F i
	G = 1
	H = 1410103
	if l1 != 0 {
		goto e
	}
	P = 0
f:
	if P == 0 {
		F = G
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 14842680, 4)))
	if l1 != 0 {
		goto g
	}
	W = 0
h:
	if W == 0 {
		F = G
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 14842684, 4)))
	if l1 != 0 {
		goto i
	}
	ad = 0
j:
	F = base.B2i32(ad == 0)
d:
	return F
e:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if J == 0 {
		O = H
		goto k
	}
	q = l0 + 1
	b = H
	r = l1 + -1
	s = J
l:
	e = s & 255
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if t == 0 {
		f = b
		g = e
		goto a
	}
	if r == 0 {
		f = b
		g = e
		goto a
	}
	if s&255 == t {
		goto m
	}
	ae = Fn9245(m, e)
	a = m.M
	af = Fn9245(m, t)
	a = m.M
	if ae != af {
		f = b
		g = e
		goto a
	}
m:
	K = 1
	L = b + K
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if N != 0 {
		q = q + K
		b = L
		r = r + -1
		s = N
		goto l
	}
	O = L
k:
	f = O
	g = 0
a:
	ag = Fn9245(m, g)
	a = m.M
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ai = Fn9245(m, ah)
	a = m.M
	P = ag - ai
	goto f
g:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if R == 0 {
		V = Q
		goto n
	}
	w = l0 + 1
	c = Q
	x = l1 + -1
	y = R
o:
	h = y & 255
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if z == 0 {
		j = c
		k = h
		goto b
	}
	if x == 0 {
		j = c
		k = h
		goto b
	}
	if y&255 == z {
		goto p
	}
	aj = Fn9245(m, h)
	a = m.M
	ak = Fn9245(m, z)
	a = m.M
	if aj != ak {
		j = c
		k = h
		goto b
	}
p:
	S = 1
	T = c + S
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if U != 0 {
		w = w + S
		c = T
		x = x + -1
		y = U
		goto o
	}
	V = T
n:
	j = V
	k = 0
b:
	al = Fn9245(m, k)
	a = m.M
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	an = Fn9245(m, am)
	a = m.M
	W = al - an
	goto h
i:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if Y == 0 {
		ac = X
		goto q
	}
	A = l0 + 1
	d = X
	C = l1 + -1
	D = Y
r:
	l = D & 255
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if E == 0 {
		n = d
		o = l
		goto c
	}
	if C == 0 {
		n = d
		o = l
		goto c
	}
	if D&255 == E {
		goto s
	}
	ao = Fn9245(m, l)
	a = m.M
	ap = Fn9245(m, E)
	a = m.M
	if ao != ap {
		n = d
		o = l
		goto c
	}
s:
	Z = 1
	aa = d + Z
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if ab != 0 {
		A = A + Z
		d = aa
		C = C + -1
		D = ab
		goto r
	}
	ac = aa
q:
	n = ac
	o = 0
c:
	aq = Fn9245(m, o)
	a = m.M
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	as = Fn9245(m, ar)
	a = m.M
	ad = aq - as
	goto j
}
func Fn9703(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		d = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn9802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, c, q, d, l, g, n, k i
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
		l = 1
		*I(p.Add(a, v(u(c))+80)) = l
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
		*B(p.Add(a, v(u(c))+216)) = b(l)
		n = *I(p.Add(a, v(u(c))+116))
		*I(p.Add(a, v(u(c))+168)) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
		*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
		*I(p.Add(a, v(u(c))+172)) = n + 4
		k = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = k
		*I(p.Add(a, v(u(c))+136)) = k
		*B(p.Add(a, v(u(c))+132)) = b(k)
		*I(p.Add(a, u(c))) = 9737608
	}
	return f
}
func Fn9926(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, k, c, l, n, o i
	var q, r j
	Fn12015(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 192, 4)))
	q = m.T0[g].(func(*base.Module, i) j)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 192, 4)))
	r = m.T0[n].(func(*base.Module, i) j)(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = q & r
		return
	}
a:
	return
}
func Fn10118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, o, h, q, j, f, g, c, r, s, t, k, l, d i
	e = 0
	if l2 != 7 {
		d = e
		goto a
	}
	n = Fn10083(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		d = e
		goto a
	}
	h = Fn9798(m, 184)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h == 0 {
		d = e
		goto a
	}
	j = 164
	f = l0 + j
	g = 0
	c = Fn10072(m, h)
	a = m.M
	r = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(r)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(g)
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9762024
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(g)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(c))+172)) = k
	if k != 0 {
		goto c
	}
	l = c + j
d:
	*I(p.Add(a, v(u(c))+168)) = l
	*I(p.Add(a, u(c))) = 9760504
	d = c
a:
	return d
b:
	return 0
c:
	l = t
	goto d
}
func Fn10185(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, c, j, d, e, k, f i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 84, 4)))
	c = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 19 < u(b) {
		goto b
	}
	if i(1)<<(uint(b)%32)&949376 != 0 {
		goto c
	}
b:
	d = 1
	if u(d) < u(c) {
		goto d
	}
	e = d
e:
	return e
a:
	return 0
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if k != 0 {
		goto f
	}
	f = 2
g:
	return f
d:
	e = c
	goto e
f:
	f = 4
	goto g
}
func Fn10206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn10207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn10342(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, k, c, l, n, o, q, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 244, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = 1
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 244, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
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
func Fn10673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, H, d, e, n, o, q, K, g, r, h, s, t, f, w i
	var x, y, z, j, A, C, D, L, E, N, F, O, G i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	c = i(*B(p.Add(a, v(u(l0))+145)))
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(H)
	d = l - c
	*I(p.Add(a, u(l1))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if l == c {
		f = e
	} else {
		n = 9
		o = base.I32_div_s(d, n)
		q = d - o*n
		if q == 0 {
			g = e
		} else {
			K = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2+i(k[25]))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = K + -1
			g = e + 4
		}
		if u(d+8) < 17 {
			f = g
		} else {
			r = o
			h = g
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 999999999
				s = h + 4
				t = r + -1
				if t != 0 {
					r = t
					h = s
					continue
				}
				break
				break
			}
			f = s
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = c
	if c == 0 {
	} else {
		w = 9
		x = base.I32_div_s(c, w)
		y = c - x*w
		if u(c+8) < 17 {
			D = f
		} else {
			z = x
			j = f
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 999999999
				A = j + 4
				C = z + -1
				if C != 0 {
					z = C
					j = A
					continue
				}
				break
				break
			}
			D = A
		}
		if y == 0 {
		} else {
			L = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2+i(k[26]))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = L
		}
	}
	if l2 == 0 {
	} else {
		E = 1
		N = i(*B(p.Add(a, v(u(l0))+144)))
		if N != E {
			G = E
		} else {
			F = 0
			O = *I(p.Add(a, v(u(l1))+16))
			*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = F
			*J(p.Add(a, u(l1))) = 1
			G = F
		}
		*B(p.Add(a, v(u(l1))+12)) = b(G)
	}
	return
}
func Fn10699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, a, e, f, g i
	var h j
	d = m.G0
	a = d - 16
	m.G0 = a
	e = Fn10627(m, l0, l3, l1, l2, a+8, 255, -128, 127)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8)))
	*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))) = b(h)
	m.G0 = a + 16
	return e
}
func Fn10710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	var g j
	c = m.G0
	a = c - 16
	m.G0 = a
	d = Fn10627(m, l0, l3, l1, l2, a+8, 65535, -32768, 32767)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	*H(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 2))) = h(g)
	m.G0 = a + 16
	return d
}
func Fn10770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, j, k i
	var l d
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	e = Fn52025(m, l1, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	j = m.T0[h].(func(*base.Module, i, d) i)(m, l0, l)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		return j
	}
a:
	return 0
}
func Fn10868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h i
	var b j
	_, _ = e, g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if b != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	e = Fn28762(m, l1, d, 48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15078284
	return l1
a:
	g = Fn28766(m, l1, b+1900)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
b:
	return 0
}
func Fn10908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, d, b i
	c = 0
	e = Fn10909(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = c
		goto b
	}
	g = Fn16373(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 348, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != l {
		b = c
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if o == q {
		goto c
	}
	d = 2
d:
	b = d
b:
	return b
a:
	return 0
c:
	d = 1
	goto d
}
func Fn11024(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, q, r, h, s, b, t, w, x, y, z, A, j, d, k i
	var C, c, D, E, F, G, J, K, l, e, n, L, N, o i
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	r = *I(p.Add(a, v(u(g))+56))
	h = q - r
	s = *I(p.Add(a, v(u(l0))+4))
	b = s + h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch t + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		j = f
	}
g:
	d = j
a:
	k = 0
	C = *I(p.Add(a, v(u(l0))+4))
	c = C + k
	D = *I(p.Add(a, v(u(l0))+156))
	switch D + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
		l = k
	}
l:
	e = l
b:
	if d != e {
		o = f
		goto m
	}
	n = *I(p.Add(a, v(u(l0))+4))
	L = Fn10973(m, l0, n, n+h, -1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	o = base.B2i32(L == 0)
m:
	return o
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = A
	goto g
e:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	d = y | z<<16
	goto a
d:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	d = x
	goto a
c:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = w
	goto a
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = K
	goto l
j:
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	e = G | J<<16
	goto b
i:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	e = F
	goto b
h:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e = E
	goto b
n:
	return 0
}
func Fn11114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, k i
	var l j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 248, 4)))
	c = m.T0[h].(func(*base.Module, i, i, i, i, i, i) i)(m, b, l1, l2, l3, e, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 3
		l = *J(p.Add(a, v(u(l0))+64))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = l
	}
	return c
}
func Fn11545(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, n, o, c, d, e, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if k != 1 {
		f = 0
	} else {
		n = *I(p.Add(a, v(u(l0))+116))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 98, 1))))
		if c == 12 {
			d = 2
		} else {
			d = 0
		}
		if c == 10 {
			e = 4
		} else {
			e = d
		}
		f = e
	}
	return f
}
func Fn11596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, h, k, l, n, o, q, r, s, t i
	var w, d, e j
	_ = f
	c = l2
	base.MemoryCopy(m, l0, l1, i(40))
	f = Fn28349(m, l3, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+8))
	w = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	d = base.I64_extend_i32_u(h<<6|k<<12|l)<<24 | base.I64_extend_i32_u((n*13+o)<<5|q)<<41 + w
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if r != 0 {
		goto b
	}
	e = d
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(c)
	*J(p.Add(a, v(u(l0))+40)) = e
	s = Fn65686(m, l0, l0+48, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*I(p.Add(a, v(u(l0))+84)) = s
		return
	}
a:
	return
b:
	e = 0 - d
	goto c
}
func Fn11705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn11706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn11767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn11768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn12126(m *base.Module, l0 int32) float64 {
	a := m.M
	var q, l, r, s, t, w, x, n, y, e, k, z i
	var f, A, g, h, C, E, F, G, c, o d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4)))
	f = m.T0[s].(func(*base.Module, i) d)(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return d(0)
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	y = m.G0
	e = y - 16
	m.G0 = e
	k = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(k) {
		if u(k) < 2146435072 {
			z = Fn11984(m, f, e)
			a = m.M
			g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			h = *D(p.Add(a, u(e)))
			switch z & 3 {
			default:
				C = Fn11982(m, h, g)
				a = m.M
				c = C
			case 1:
				E = Fn11985(m, h, g, 1)
				a = m.M
				c = base.F64_neg(E)
			case 2:
				F = Fn11982(m, h, g)
				a = m.M
				c = base.F64_neg(F)
			case 3:
				G = Fn11985(m, h, g, 1)
				a = m.M
				c = G
			}
		} else {
			c = base.F64_sub(f, f)
		}
	} else {
		if u(k) < 1044816030 {
			c = d(1)
		} else {
			A = Fn11982(m, f, d(0))
			a = m.M
			c = A
		}
	}
	m.G0 = e + 16
	if n != 0 {
		o = d(0)
	} else {
		o = c
	}
	return o
}
func Fn12127(m *base.Module, l0 int32) float64 {
	a := m.M
	var q, l, r, s, t, w, x, n, y, f, k, z i
	var e, A, g, h, C, E, F, G, c, o d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4)))
	e = m.T0[s].(func(*base.Module, i) d)(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return d(0)
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	y = m.G0
	f = y - 16
	m.G0 = f
	k = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(k) {
		if u(k) < 2146435072 {
			z = Fn11984(m, e, f)
			a = m.M
			g = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			h = *D(p.Add(a, u(f)))
			switch z & 3 {
			default:
				C = Fn11985(m, h, g, 1)
				a = m.M
				c = C
			case 1:
				E = Fn11982(m, h, g)
				a = m.M
				c = E
			case 2:
				F = Fn11985(m, h, g, 1)
				a = m.M
				c = base.F64_neg(F)
			case 3:
				G = Fn11982(m, h, g)
				a = m.M
				c = base.F64_neg(G)
			}
		} else {
			c = base.F64_sub(e, e)
		}
	} else {
		if u(k) < 1045430272 {
			c = e
		} else {
			A = Fn11985(m, e, d(0), 0)
			a = m.M
			c = A
		}
	}
	m.G0 = f + 16
	if n != 0 {
		o = d(0)
	} else {
		o = c
	}
	return o
}
func Fn12239(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, l, n, f, o, q, g, h, j, r, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4388, 4)))
	if d == 0 {
		goto b
	}
	c = d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15025(m, l0+776, 2, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	Fn9058(m, e)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f != 0 {
		c = f
		goto c
	}
b:
	b = l0 + i(k[27])
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if o == 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(b))+12))
	Fn12964(m, l0+4376, q)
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
e:
	return
d:
	return
}
func Fn12293(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 220, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+56))
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = c
		return
	}
c:
	return
a:
	g = i(*B(p.Add(a, v(u(l0))+98)))
	Fn13221(m, l0, l1, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
b:
	return
}
func Fn12340(m *base.Module, l0 int32) {
	a := m.M
	var c, h, k, d, e, f, g, l i
	var n, o j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 340, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 2))))
	e = k + i(u(d)>>3)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	g = i(1) << (uint(d&7) % 32)
	l = i(j(f) | j(g))
	*B(p.Add(a, u(e))) = b(l)
	if f&g != 0 {
	} else {
		n = *J(p.Add(a, v(u(c))+104))
		o = *J(p.Add(a, v(u(l0))+64))
		*J(p.Add(a, v(u(c))+104)) = n & o
	}
	return
}
func Fn12358(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+172))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4))) = 0
a:
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+84)) = c
	*I(p.Add(a, v(u(l0))+168)) = c
	return
b:
	return
}
func Fn12362(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, g, h, c, k, l, n i
	var o, d j
	e = Fn12363(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(g)
		return 0
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if h != 0 {
		d = 0
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	o = m.T0[l].(func(*base.Module, i) j)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = o
b:
	return d
a:
	return 0
}
func Fn12365(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e i
	var f j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if c == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
		if d == 0 {
		} else {
			b = d
			for {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
				Fn9018(m, b, 32)
				a = m.M
				if e != 0 {
					b = e
					continue
				}
				break
				break
			}
		}
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = f
	return
}
func Fn12442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, j i
	var k d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	k = m.T0[e].(func(*base.Module, i) d)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if g != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	h = Fn27283(m, k, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
}
func Fn12443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h i
	var j d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	j = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	g = Fn27289(m, j, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn12662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, j i
	var k d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	k = m.T0[e].(func(*base.Module, i) d)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if g != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	h = Fn27283(m, k, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
}
func Fn12663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h i
	var j d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	j = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	g = Fn27289(m, j, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn12668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn12669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn13234(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, n, d, e, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *I(p.Add(a, v(u(l0))+160))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 1))))
	q = d | o
	*B(p.Add(a, v(u(e))+212)) = b(q)
	return j
}
func Fn13258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, k, l, n, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 11 {
		c = 0
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 212, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 80, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, b, h, l2)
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
func Fn13370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, k, l, n, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 14 {
		c = 0
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 212, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 80, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, b, h, l2)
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
func Fn13425(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, g, h, j, k i
	var l, b, c d
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 672, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = d(0)
		goto c
	}
a:
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	k = i(*B(p.Add(a, v(u(l0))+106)))
	if k != 0 {
		goto d
	}
	b = l
e:
	c = b
c:
	return c
b:
	return d(0)
d:
	b = d(0)
	goto e
}
func Fn13440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	b = Fn13441(m, d+4, l1<<2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+144)) = b
	return base.B2i32(b == 0)
}
func Fn13518(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, j, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 472, 1))))
	if f == 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4)))
		if b != 0 {
			c = 1
			g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 1))))
			if g != c {
				d = c
			} else {
				h = *I(p.Add(a, v(u(b))+56))
				if h != 0 {
					d = c
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4)))
					d = base.B2i32(j != 0)
				}
			}
			return d
		}
		return 0
	}
	return 1
}
func Fn13544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn13545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn13563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, j i
	var k d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	k = m.T0[e].(func(*base.Module, i) d)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if g != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	h = Fn27283(m, k, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
}
func Fn13564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h i
	var j d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	j = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	g = Fn27289(m, j, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn13684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn13685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn13689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, j i
	var k d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	k = m.T0[e].(func(*base.Module, i) d)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if g != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	h = Fn27283(m, k, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
}
func Fn13690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h i
	var j d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	j = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	g = Fn27289(m, j, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn13807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if c != 0 {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
		h = f & (g ^ -1)
		*B(p.Add(a, u(c))) = b(h)
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
		if d == 0 {
		} else {
			e = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(e)
		}
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[j].(func(*base.Module, i, i, i))(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	return
}
func Fn13973(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn18628(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn13997(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn18616(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14009(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn18619(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14021(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn18620(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14033(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19259(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14045(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19262(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14057(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19272(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14117(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19314(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14129(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn18633(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14141(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22512(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14153(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22583(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14165(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn22512(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14238(m *base.Module, l0 int32) int32 {
	a := m.M
	var d j
	var e, b, f, g, h, k, c, l i
	d = Fn7923(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if b != 0 {
		goto b
	}
	c = -1
c:
	Fn13975(m, l0+8, d, base.B2i32(c == 0))
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return c
	}
a:
	return 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = h
	goto c
}
func Fn14351(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19309(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14364(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn19332(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14389(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn14618(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14401(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn16458(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14430(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn16470(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14490(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn16475(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14557(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f j
	var g, h, k, l, n i
	c = Fn7923(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn25141(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(n)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = d - c + e
		f = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return h
	}
a:
	return 0
}
func Fn14641(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, h, f, g, j i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = d
	if e == d {
		f = c
	} else {
		Fn9058(m, e)
		a = m.M
		h = *I(p.Add(a, v(u(l0))+12))
		f = h
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(g)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if j == g {
	} else {
		*I(p.Add(a, v(u(l0))+32)) = 0
	}
	return l0
}
func Fn14647(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, h, f, g, j i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = d
	if e == d {
		f = c
	} else {
		Fn9058(m, e)
		a = m.M
		h = *I(p.Add(a, v(u(l0))+12))
		f = h
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(g)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if j == g {
	} else {
		*I(p.Add(a, v(u(l0))+32)) = 0
	}
	return l0
}
func Fn14699(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, c, j i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1784, 4)))
	*I(p.Add(a, v(u(l0))+1784)) = d
	if e == d {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	b = l0 + 1724
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
	} else {
		g = 0
		*I(p.Add(a, u(b))) = g
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
		h = 18399584
		*I(p.Add(a, v(u(b))+8)) = h
		*I(p.Add(a, v(u(b))+4)) = h
		k = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = k
		c = f
		for {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if j != 0 {
				c = j
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn14735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, f, g, c, a i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 116, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, l1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f == 0 {
		c = l1 + -146
		if u(c) <= 12 {
			a = i(base.Ui32(i(4086)) >> (uint(c&65535) % 32))
		} else {
			a = 1
		}
	} else {
		a = 0
	}
	return a & 1
}
func Fn14769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, f, e, g, h, j, k, b i
	d = 155
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f != 0 {
		b = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4)))
	if e == 0 {
		b = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = m.T0[e].(func(*base.Module, i, i, i, i) i)(m, c, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = j
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = b
	return base.B2i32(b == 156)
b:
	return 0
}
func Fn14798(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var c, e, f i
	var b, g, h, j d
	if l1 == 0 {
		goto a
	}
	Fn14800(m, l0, l1, 0, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	b = base.F64_convert_i64_u(l1)
	g = Fn11974(m, b)
	a = m.M
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1812, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, v(u(l2))+8)) = base.F64_add(h, base.F64_mul(base.F64_mul(g, b), base.F64_div(j, d(10))))
a:
	return
b:
	return
}
func Fn15035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if c == 0 {
		goto b
	}
	b = c
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	Fn15025(m, l0, 2, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	if d != 0 {
		b = d
		goto c
	}
b:
	return
a:
	return
}
func Fn15075(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, k, l, e, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+8))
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
		e = 0
		*I(p.Add(a, v(u(l0))+8)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	return
}
func Fn15077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+16))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	Fn9018(m, l1, 24)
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
func Fn15089(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, f, e, a, g, h, d i
	c = Fn15494(m, l1, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	d = 0
b:
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	*I(p.Add(b, u(l0))) = c
	return
c:
	e = c
d:
	a = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if a == 0 {
		d = a
		goto b
	}
	g = Fn15110(m, a+8, l2)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		e = a
		goto d
	}
	d = a
	goto b
a:
	return
}
func Fn15115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l, n i
	var o j
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn15329(m, l0, d, l1+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15122(m, l0, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn15122(m, l0, h)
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
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn15124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, f, e, a, g, h, d i
	c = Fn15378(m, l1, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	d = 0
b:
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	*I(p.Add(b, u(l0))) = c
	return
c:
	e = c
d:
	a = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if a == 0 {
		d = a
		goto b
	}
	g = Fn15110(m, a+8, l2)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		e = a
		goto d
	}
	d = a
	goto b
a:
	return
}
func Fn15293(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, f, g, h, j, k i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 855, 1))))
	if d != 1 {
		goto b
	}
	e = i(*B(p.Add(a, v(u(l1))+854)))
	if e != 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 856, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, v(u(l1))+854)) = b(h)
c:
	j = Fn15630(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9018(m, j, 876)
	a = m.M
b:
	return
a:
	return
}
func Fn15314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, c, J, h, K, r, L, j, N, s, O, d, P, e, t i
	var w, x, k, y, Q, l, R, z, T, n, U, A, V, f, W, g i
	var C, D, E, o, F, G, H i
	_, _, _, _ = K, N, R, U
	q = 24
	b = l0 + q
	c = l1 + q
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	K = base.B2i32(h < 0)
	if h < 0 {
		r = J
	} else {
		r = b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	N = base.B2i32(j < 0)
	if j < 0 {
		s = L
	} else {
		s = c
	}
	O = *I(p.Add(a, v(u(c))+4))
	if j < 0 {
		d = O
	} else {
		d = j
	}
	P = *I(p.Add(a, v(u(b))+4))
	if h < 0 {
		e = P
	} else {
		e = h
	}
	if u(d) < u(e) {
		t = d
	} else {
		t = e
	}
	w = Fn9463(m, r, s, t)
	a = m.M
	if w != 0 {
		k = w
	} else {
		if e == d {
			k = 0
		} else {
			if u(e) < u(d) {
				x = -1
			} else {
				x = 1
			}
			k = x
		}
	}
	y = 0
	if 0 <= base.I32_extend8_s(base.B2i32(y < k)-base.B2i32(k < y)) {
		Q = *I(p.Add(a, u(c)))
		l = i(*S(p.Add(a, v(u(c))+11)))
		R = base.B2i32(l < 0)
		if l < 0 {
			z = Q
		} else {
			z = c
		}
		T = *I(p.Add(a, u(b)))
		n = i(*S(p.Add(a, v(u(b))+11)))
		U = base.B2i32(n < 0)
		if n < 0 {
			A = T
		} else {
			A = b
		}
		V = *I(p.Add(a, v(u(b))+4))
		if n < 0 {
			f = V
		} else {
			f = n
		}
		W = *I(p.Add(a, v(u(c))+4))
		if l < 0 {
			g = W
		} else {
			g = l
		}
		if u(f) < u(g) {
			C = f
		} else {
			C = g
		}
		D = Fn9463(m, z, A, C)
		a = m.M
		if D != 0 {
			o = D
		} else {
			if g == f {
				o = 0
			} else {
				if u(g) < u(f) {
					E = -1
				} else {
					E = 1
				}
				o = E
			}
		}
		F = 0
		if 0 <= base.I32_extend8_s(base.B2i32(F < o)-base.B2i32(o < F)) {
			G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
			H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
			return base.B2i32(u(H) < u(G)) - base.B2i32(u(G) < u(H))
		}
		return 1
	}
	return 255
}
func Fn15333(m *base.Module, l0 int32, l1 int32) {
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
	Fn9018(m, l1, 32)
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
func Fn15336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, r, j, b, c, k, s, e, f, t, g, l, w, n, x, o i
	var y, q, h i
	d = Fn15337(m, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	h = 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	*I(p.Add(a, u(l0))) = d
	return
c:
	j = d
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if b == 0 {
		h = b
		goto a
	}
	c = b + 8
	k = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if e < k {
		goto e
	}
	f = e
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if g < 0 {
		goto g
	}
	l = g
h:
	if f != l {
		q = k
		goto i
	}
	w = *I(p.Add(a, u(c)))
	if e < 0 {
		goto j
	}
	n = c
k:
	x = *I(p.Add(a, u(l2)))
	if g < 0 {
		goto l
	}
	o = l2
m:
	y = Fn9463(m, n, o, f)
	a = m.M
	q = base.B2i32(y == 0)
i:
	if q != 0 {
		j = b
		goto d
	}
	h = b
	goto a
b:
	return
e:
	f = s
	goto f
g:
	l = t
	goto h
j:
	n = w
	goto k
l:
	o = x
	goto m
}
func Fn15407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+16))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	Fn9018(m, l1, 20)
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
func Fn15409(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, e, f i
	if l1 == 0 {
	} else {
		a = l1
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9018(m, a, 20)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn15502(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		d = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn15732(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+16))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	Fn9018(m, l1, 24)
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
func Fn15795(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		if c == 0 {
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
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				j = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, j, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn15814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, f i
	var c, h, k, l, n j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = l0 + 4
	g = m.G0
	b = g - 32
	d = b + 8
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = c
	e = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c
	f = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	h = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = h
	k = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = k
	l = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = l
	n = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = n
	return l0
}
func Fn15989(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, a, f, b i
	if l0 == 0 {
		goto a
	}
	d = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 36 {
		goto a
	}
	e = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if e != 53 {
		goto a
	}
	a = 0
	if l1 == a {
		b = a
		goto b
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if base.B2i32(u(l1) < 80)&base.B2i32(f == 36) != 0 {
		b = a
		goto b
	}
c:
	return 1
b:
	return b
a:
	if l1 != 0 {
		goto c
	}
	b = 0
	goto b
}
func Fn16007(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, k, l, e, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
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
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn16036(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, f, q, l, r, d, n, e, s, o, t i
	var g, h j
	_, _ = q, s
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9970172
	c = l0 + 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 741, 1))) = b(k)
	*I(p.Add(a, v(u(c))+32)) = k
	*I(p.Add(a, u(c))) = 2
	base.MemoryFill(m, l0+752, i(0), i(56))
	base.MemoryFill(m, l0+832, i(0), i(52))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 920, 4))) = f
	*B(p.Add(a, v(u(c))+884)) = b(f)
	*J(p.Add(a, v(u(c))+876)) = 4294967295
	g = 0
	*J(p.Add(a, v(u(c))+888)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+904)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+912)), 0, 1))) = b(f)
	*J(p.Add(a, v(u(c))+908)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+924)), 0, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 928, 1))) = b(f)
	*I(p.Add(a, v(u(c))+28)) = f
	q = Fn9545(m, l0+12, f)
	a = m.M
	switch i(1) {
	case 0:
		goto c
	case 1:
		l = 17704260
		goto a
	default:
	}
d:
	d = l0 + 944
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 741, 1))) = b(n)
	*I(p.Add(a, v(u(d))+32)) = n
	*I(p.Add(a, u(d))) = 1
	base.MemoryFill(m, l0+1688, i(0), i(56))
	base.MemoryFill(m, l0+1768, i(0), i(52))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 920, 4))) = e
	*B(p.Add(a, v(u(d))+884)) = b(e)
	*J(p.Add(a, v(u(d))+876)) = 4294967295
	h = 0
	*J(p.Add(a, v(u(d))+888)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1840)), 0, 8))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1848)), 0, 1))) = b(e)
	*J(p.Add(a, v(u(d))+908)) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1860)), 0, 1))) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 928, 1))) = b(e)
	*I(p.Add(a, v(u(d))+28)) = e
	s = Fn9545(m, l0+948, e)
	a = m.M
	switch e {
	case 0:
		goto e
	case 1:
		o = 17704260
		goto b
	default:
	}
f:
	return l0
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 932, 4))) = r
	goto d
c:
	l = 17704264
	goto a
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 932, 4))) = t
	goto f
e:
	o = 17704264
	goto b
}
func Fn16060(m *base.Module) int32 {
	a := m.M
	var h, k, c, e, f, l, g, n, o i
	var d, q, r, s j
	h = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17823472, 4))) = h
	k = m.G0
	c = k - 32
	e = c + 16
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = d
	f = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = d
	q = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, 17823448, 0, 8))) = q
	r = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, 17823456, 0, 8))) = r
	s = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, 17823464, 0, 8))) = s
	l = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17823476, 1))) = b(l)
	g = Fn64588(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if -1 < g {
		goto b
	}
	Fn16061(m, 353438, 40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return i(u(g) >> 31)
a:
	return 0
}
func Fn16074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var a, d, e, f i
	a = 0
a:
	d = l0 + 8 + a
	if a == 511 {
		goto b
	}
	e = i(*B(p.Add(c, base.MemoryEA(m, v(u(l5+a)), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	if e != 0 {
		a = a + 1
		goto a
	}
c:
	return 1
b:
	f = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(f)
	goto c
}
func Fn16084(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, h, j, f, k, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		return 0
	}
	b = c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	f = m.T0[j].(func(*base.Module, i) i)(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = b + 4
	if g != d {
		b = g
		goto a
	}
c:
	return f
b:
	return 0
}
func Fn16085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, h, j, f, k, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == d {
		return 0
	}
	b = c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	f = m.T0[j].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = b + 4
	if g != d {
		b = g
		goto a
	}
c:
	return f
b:
	return 0
}
func Fn16089(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, l, n, o, q, h, j, k i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
		k = c
		goto a
	}
	f = c
	b = d
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	h = f | o
	j = b + 4
	if j != e {
		f = h
		b = j
		goto b
	}
	k = h
a:
	return k & 1
c:
	return 0
}
func Fn16097(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		d = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn16303(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, g, h, j i
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(e)
	c = Fn2607(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = c
	if c == 0 {
		goto b
	}
	d = Fn2614(m, c, 9491072, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+40)) = b(base.B2i32(d != 0))
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+36))
	Fn2608(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
b:
	return
a:
	return
}
func Fn16304(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9975208
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if c == 0 {
		goto a
	}
	Fn2608(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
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
func Fn16667(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, j, c, d, k i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	f = e | 4
	*B(p.Add(a, v(u(l0))+111)) = b(f)
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 76, 4)))
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 1))) = b(d)
	k = *I(p.Add(a, v(u(c))+424))
	*I(p.Add(a, v(u(c))+424)) = k + d
	return
}
func Fn16685(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, c i
	_ = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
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
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 210, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+208)) = b(c)
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+84)) = c
	return
b:
	return
}
func Fn16743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if e != 0 {
		d = l0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = Fn9693(m, 264, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return d
c:
	c = Fn16744(m, b, l1, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9989496
		d = c
		goto a
	}
b:
	return 0
}
func Fn16756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, j, c, k, l, n, o, q, r i
	_, _ = h, q
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	d = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 664, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, b, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	k = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 664, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, c, l)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn16771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, l, n, o, c, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if e != 0 {
		d = l0
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 820, 4)))
	b = m.T0[g].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return d
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	n = Fn16707(m, b, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto d
	}
	c = b
e:
	d = c
	goto a
b:
	return 0
d:
	c = 0
	goto e
}
func Fn16783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if e != 0 {
		d = l0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = Fn9693(m, 296, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return d
c:
	c = Fn16784(m, b, l1, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9993792
		d = c
		goto a
	}
b:
	return 0
}
func Fn16785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if e != 0 {
		d = l0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = Fn9693(m, 296, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return d
c:
	c = Fn16784(m, b, l1, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9995504
		d = c
		goto a
	}
b:
	return 0
}
func Fn16786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if e != 0 {
		d = l0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = Fn9693(m, 296, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	return 0
a:
	return d
c:
	c = Fn16784(m, b, l1, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9994648
		d = c
		goto a
	}
b:
	return 0
}
func Fn16873(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, b d
	var e, f, g, h i
	var k, l j
	c = d(1)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if f == 0 {
		b = c
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 300, 4)))
		if g == 0 {
			b = c
		} else {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 525, 1))))
			if h != 1 {
				b = c
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 8)))
				l = *J(p.Add(a, v(u(e))+240))
				b = base.F64_div(base.F64_convert_i64_s(k), base.F64_convert_i64_s(l))
			}
		}
	}
	return b
}
func Fn16987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j, k, l, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d+e<<2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	k = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, v(u(l0))+216))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<2)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	return h
}
func Fn17042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn17043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn17095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, g, h, j, k, l, n, c i
	e = Fn16660(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = 1
		goto b
	}
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))) = b(d)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	h = *I(p.Add(a, v(u(l0))+116))
	j = Fn12209(m, l0+216, l1, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
	l = Fn16661(m, l0, l1, l2)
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
func Fn17103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, j i
	var k d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	k = m.T0[e].(func(*base.Module, i) d)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if g != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	h = Fn27283(m, k, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
}
func Fn17104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h i
	var j d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	j = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	g = Fn27289(m, j, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn17109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn17110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn17196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, k, l i
	var n j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	*B(p.Add(a, v(u(l0))+98)) = b(f)
	n = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(l0))+44)) = n
	d = 52
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = g
	h = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(l0))+80)) = h
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	*B(p.Add(a, v(u(l0))+104)) = b(k)
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(l)
	return 0
}
func Fn17291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	d = m.G0
	a = d - 16
	m.G0 = a
	c = Fn17287(m, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l2
	*I(p.Add(b, u(a))) = l1
	Fn52178(m, 3146, 0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return c ^ 1
a:
	return 0
}
func Fn17314(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = b
	*I(p.Add(a, v(u(l0))+84)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 892, 4)))
	if c < 1 {
	} else {
		d = c << 3
		if d == 0 {
		} else {
			e = *I(p.Add(a, v(u(l0))+888))
			base.MemoryFill(m, e, i(0), d)
		}
	}
	Fn17276(m, l0+204)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+180)) = 4
	return
}
func Fn17371(m *base.Module, l0 int32) {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4))) = 4
	return
}
func Fn17512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, e, h, j, k, l, d i
	c = 1
	f = Fn12006(m, l0, l1, 0, -1, c, 245)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = c
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if e == 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+116))
	j = Fn12008(m, l1, e, h, 15)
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
	l = 1
	*B(p.Add(a, v(u(l0))+105)) = b(l)
	d = 0
b:
	return d
a:
	return 0
}
func Fn17594(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, f, g, c, h, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, v(u(l0))+12))
	if 0 < e-d {
		c = d
		goto a
	}
	Fn17613(m, l0, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+12))
	c = g
a:
	*I(p.Add(a, v(u(l0))+12)) = c + 1
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(h)
	j = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = j + -1
	k = *I(p.Add(a, v(u(l0))+8))
	return k
b:
	return 0
}
func Fn17596(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17826024))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17826024)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17826016, 8))) = 6
	*I(p.Add(a, k[28])) = 10041750
	Fn8949(m, 17826024)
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
func Fn17636(m *base.Module, l0 int32) int32 {
	b := m.M
	var s, c, j, e, k, l, t, f, n, a, d, g, w, o, x, q i
	var y, h, r i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	j = 4
	e = c + 12
	k = j
	l = j
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 1540483477
	n = t * f
	a = (i(u(n)>>24)^n)*f ^ l*f
	d = e + 4
	g = k + -4
	if 3 < u(g) {
		e = d
		k = g
		l = a
		goto c
	}
	switch g {
	default:
		h = a
	case 1:
		q = a
		goto a
	case 2:
		o = a
		goto b
	case 3:
		goto d
	}
e:
	r = (i(u(h)>>13) ^ h) * 1540483477
	m.G0 = c + 16
	return i(u(r)>>15) ^ r
a:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = (q ^ y) * 1540483477
	goto e
b:
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = x<<8 ^ o
	goto a
d:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	o = w<<16 ^ a
	goto b
}
func Fn17774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if d&2 != 0 {
		goto a
	}
	b = Fn9012(m, 12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, u(b))) = 10039044
	*I(p.Add(a, v(u(l0))+36)) = b
	*I(p.Add(a, v(u(c))+4)) = b
a:
	return
b:
	return
}
func Fn17796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = base.I32_div_s(d-c, i(12))
	if u(l1) <= u(b) {
		if u(b) <= u(l1) {
		} else {
			*I(p.Add(a, v(u(l0))+4)) = c + l1*12
		}
		return
	}
	Fn17809(m, l0, l1-b, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn17903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, c, d, f, a i
	if l1 == l2 {
		a = l1
		goto a
	}
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 1))))
	c = base.I32_extend8_s(b)
	d = l1 + 1
	if d != l2 {
		goto b
	}
	if c == 36 {
		a = l1
		goto a
	}
b:
	if u(b+-91) < 2 {
		a = l1
		goto a
	}
	if b == 46 {
		a = l1
		goto a
	}
	Fn17829(m, l0, c)
	e = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	a = d
a:
	return a
c:
	return 0
}
func Fn17907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if b == d {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e == 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = -995
	*I(p.Add(a, v(u(l1))+8)) = b + 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = c
	return
a:
	*I(p.Add(a, u(l1))) = -993
	c = 0
	goto b
}
func Fn17935(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var e j
	var b, c, f, g, d i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(l1) <= v(e) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = base.I32_wrap_i64(l1) * 48
	if c != 0 {
		goto b
	}
	Fn9058(m, b)
	a = m.M
	d = 0
c:
	*J(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+16)) = d
a:
	return
b:
	f = Fn9061(m, b, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = f
		goto c
	}
	return
}
func Fn17955(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, g, e, b, h i
	var f j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d != 0 {
		e = d
		goto a
	}
	c = Fn9012(m, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	e = c
a:
	b = Fn9055(m, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = f
		*I(p.Add(a, u(b))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 256
		*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = f
		return b
	}
b:
	return 0
}
func Fn17975(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825832))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825832)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825824, 8))) = 6
	*I(p.Add(a, k[29])) = 10041672
	Fn8949(m, 17825832)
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
func Fn17978(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825952))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825952)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825944, 8))) = 10
	*I(p.Add(a, k[30])) = 10041720
	Fn8949(m, 17825952)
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
func Fn17988(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17826000))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17826000)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825992, 8))) = 7
	*I(p.Add(a, k[31])) = 10041742
	Fn8949(m, 17826000)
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
func Fn18005(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17825856))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17825856)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17825848, 8))) = 8
	*I(p.Add(a, k[32])) = 10041679
	Fn8949(m, 17825856)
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
func Fn18081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, k, c, l, n i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if d&1 != 0 {
		goto b
	}
	e = Fn17702(m)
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
		goto c
	}
	c = j
d:
	*I(p.Add(a, v(u(l1))+20)) = c
	return 0
b:
	l = Fn18087(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
c:
	c = b
	goto d
}
func Fn18092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, j, k, l, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	c = e & 2
	if c != 0 {
		goto b
	}
	f = Fn17715(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn18086(m, l0, l1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 20
	b = Fn17657(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	if l&4096 != 0 {
		goto c
	}
	d = k
d:
	*I(p.Add(a, v(u(l1))+20)) = d
b:
	return base.B2i32(c != 0)
a:
	return 0
c:
	d = b
	goto d
}
func Fn18689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, e, g, h, j, k, l, n, o, b i
	var q d
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == c {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		b = c
		goto a
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	j = m.T0[h].(func(*base.Module, i, d) i)(m, e, q)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = 1
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8964, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	b = base.B2i32(o == 3)
a:
	return b
b:
	return 0
}
func Fn18693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, l, n, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == c {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, d, l1, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		b = 1
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8964, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	b = base.B2i32(n == 3)
a:
	return b
b:
	return 0
}
func Fn18694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, l, n, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == c {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		b = 1
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8964, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	b = base.B2i32(n == 3)
a:
	return b
b:
	return 0
}
func Fn18760(m *base.Module, l0 int32, l1 int32) {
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
func Fn18798(m *base.Module, l0 int32, l1 int32) {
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
func Fn18941(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, j, a, d, e, k, f, g, h i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c != 0 {
		j = *I(p.Add(b, v(u(l0))+76))
		a = j + 24
		d = 0
		e = c << 5
		for {
			k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			f = d + k
			g = e + -32
			if g != 0 {
				a = a + 32
				d = f
				e = g
				continue
			}
			break
			break
		}
		h = f
	} else {
		h = 0
	}
	return h
}
func Fn18957(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, j, a, d, e, k, f, g, h i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c != 0 {
		j = *I(p.Add(b, v(u(l0))+76))
		a = j + 48
		d = 0
		e = c * 56
		for {
			k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			f = d + k
			g = e + -56
			if g != 0 {
				a = a + 56
				d = f
				e = g
				continue
			}
			break
			break
		}
		h = f
	} else {
		h = 0
	}
	return h
}
func Fn18971(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, j, a, d, e, k, f, g, h i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c != 0 {
		j = *I(p.Add(b, v(u(l0))+76))
		a = j + 24
		d = 0
		e = c << 5
		for {
			k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			f = d + k
			g = e + -32
			if g != 0 {
				a = a + 32
				d = f
				e = g
				continue
			}
			break
			break
		}
		h = f
	} else {
		h = 0
	}
	return h
}
func Fn18985(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, j, a, d, e, k, f, g, h i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c != 0 {
		j = *I(p.Add(b, v(u(l0))+76))
		a = j + 24
		d = 0
		e = c << 5
		for {
			k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			f = d + k
			g = e + -32
			if g != 0 {
				a = a + 32
				d = f
				e = g
				continue
			}
			break
			break
		}
		h = f
	} else {
		h = 0
	}
	return h
}
func Fn19015(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, j, a, d, e, k, f, g, h i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c != 0 {
		j = *I(p.Add(b, v(u(l0))+76))
		a = j + 120
		d = 0
		e = c << 7
		for {
			k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			f = d + k
			g = e + -128
			if g != 0 {
				a = a + 128
				d = f
				e = g
				continue
			}
			break
			break
		}
		h = f
	} else {
		h = 0
	}
	return h
}
func Fn19111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, c, f, g i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 120, 4)))
	c = Fn27419(m, e)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l1 == c {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l1
	Fn52178(m, 1241, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return base.B2i32(l1 != c)
a:
	return 0
}
func Fn19112(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, b, c, g, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if d == 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	b = f
	c = d + -1
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	if e != 0 {
		goto b
	}
	if c != 0 {
		b = b + 4
		c = c + -1
		goto a
	}
b:
	return e
}
func Fn19142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, A, C, l, n, o, c, d, e, D, f, q, r, s i
	var E, F, t i
	var g, h, G, k, w, H j
	_ = E
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 156, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if C != 0 {
		t = 0
		goto b
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(l)
	g = base.I64_extend_i32_u(z)
	if base.B2i32(g == 0) == l {
		goto c
	}
	c = 1
d:
	*I(p.Add(a, v(u(l1))+4)) = 0
	d = *I(p.Add(a, v(u(l1))+8))
	if c < d {
		goto e
	}
	e = d
f:
	*I(p.Add(a, u(l1))) = e * 9
	if d == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	k = g
	f = e<<2 + D + -4
	q = e
h:
	w = base.I64_div_u_s(k, j(1000000000))
	H = w*3294967296 + k
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(H)
	r = q + -1
	if r != 0 {
		k = w
		f = f + -4
		q = r
		goto h
	}
g:
	if d < c {
		goto i
	}
	s = 0
j:
	E = Fn28811(m, l1, 30, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = l1
b:
	return t
a:
	return 0
c:
	n = 0
	h = g
k:
	o = n + 1
	G = base.I64_div_u_s(h, j(1000000000))
	if 999999999 < v(h) {
		n = o
		h = G
		goto k
	}
	c = o
	goto d
e:
	e = c
	goto f
i:
	s = 2
	goto j
}
func Fn19166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h, j, k i
	_, _ = j, k
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	b = f + 3268
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 26
	k = Fn9550(m, b)
	a = m.M
	return 0
}
func Fn19206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn19207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn19350(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, j, k, l, e, n, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	d = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn13860(m, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 1))) = b(e)
	*H(p.Add(a, v(u(l0))+32)) = h(e)
	n = *I(p.Add(a, v(u(l0))+20))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 560, 4)))
	*I(p.Add(a, v(u(l0))+24)) = o
b:
	return d
a:
	return 0
}
func Fn20139(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+16))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	Fn9018(m, l1, 24)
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
func Fn20146(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, f, g, h, j, e i
	_ = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = 0
	*I(p.Add(a, u(b))) = d
	if c == d {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = 0
	*I(p.Add(a, v(u(l0))+112)) = e
	*I(p.Add(a, v(u(l0))+84)) = e
	return
b:
	return
}
func Fn20167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn20168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn20177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h i
	var k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	k = m.T0[d].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	b = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = b
	return b
a:
	return 0
b:
	g = Fn27284(m, k, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn20178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	h = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if e != 1 {
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
b:
	f = Fn27290(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn20326(m *base.Module, l0 int32) int32 {
	var b, c, d, e, f, g, h, j, k, l, n, a i
	b = 1
	c = Fn20225(m, l0, 105)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 0 {
		a = b
		goto b
	}
	e = Fn20225(m, l0, 67)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		a = b
		goto b
	}
	g = Fn20225(m, l0, 68)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		a = b
		goto b
	}
	j = Fn20225(m, l0, 70)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		a = b
		goto b
	}
	l = Fn20225(m, l0, 69)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	a = l
b:
	return a
a:
	return 0
}
func Fn20447(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		d = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn20459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn15659(m, a+14, l0, l1, l2)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		m.ExcPending = 0
		m.G0 = a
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
		f = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 1))))
		m.G0 = a + 16
		return f
	}
}
func Fn20650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q i
	_ = b
	b = Fn28764(m, l2, 1015363, 1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn26873(m, l1, l2, h, o)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn20680(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, f, d, k, g, e, l i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if j != 0 {
	} else {
		f = 1
		*B(p.Add(a, v(u(c))+8)) = b(f)
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		*I(p.Add(a, v(u(d))+4)) = k + f
		g = *I(p.Add(a, u(d)))
		if g == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			if e == 0 {
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				*I(p.Add(a, v(u(e))+4)) = l + 1
			}
		}
	}
	return
}
func Fn20692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	if l1 == 0 {
		goto a
	}
	Fn16182(m, l1+12, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn9018(m, b, d-b)
	a = m.M
c:
	Fn9018(m, l1, 24)
	a = m.M
a:
	return
b:
	return
}
func Fn20728(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, r, s, d, e, h, t, f, w, j, k, l, x, n i
	var o, q, y i
	b = l0 + 16
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if c == g {
		goto a
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	d = c
	e = c * 40
b:
	h = base.I32_div_u_s(d, i(25))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s<<2+h<<2)), 0, 4)))
	f = t + (e - h*1000)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	j = 1
	k = i(u(w) >> (uint(j) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = k
	l = d + j
	if g != l {
		d = l
		e = e + 40
		goto b
	}
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	n = i(u(x) >> 1)
	*I(p.Add(a, v(u(b))+8)) = n
	*I(p.Add(a, v(u(b))+4)) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = 0
	*I(p.Add(a, u(l0))) = q
	if o == q {
		goto c
	}
	Fn20692(m, l0, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
c:
	return l0
d:
	return 0
}
func Fn20819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, j, e, k, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	h = Fn26899(m, l1, d, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if h != 0 {
		f = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
		k = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 1))) = b(k)
		*I(p.Add(a, v(u(e))+160)) = 0
		f = l0 + 24
	}
	return f
}
func Fn20826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, j, e, k, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	h = Fn26899(m, l1, d, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if h != 0 {
		f = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
		k = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 1))) = b(k)
		*I(p.Add(a, v(u(e))+160)) = 0
		f = l0 + 24
	}
	return f
}
func Fn20828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, j, k, d i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = g
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906840, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 57, 1))) = b(c)
	if c != 1 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(l0))+56)))
	j = Fn26961(m, l0+4, l1, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		d = e
		goto c
	}
a:
	d = l0 + 24
c:
	return d
b:
	return 0
}
func Fn20948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k, l i
	d = Fn20944(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if d != 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1029, 1))) = b(g)
		h = *I(p.Add(a, v(u(c))+512))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, v(u(c))+512)) = h | j
		k = *I(p.Add(a, v(u(c))+516))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		*I(p.Add(a, v(u(c))+516)) = k | l
	}
	return d
}
func Fn21053(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222932
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 148
	Fn20794(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	Fn9018(m, l0, 264)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21067(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222932
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 148
	Fn20794(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	Fn9018(m, l0, 456)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21197(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222932
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 148
	Fn20794(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	Fn9018(m, l0, 448)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21198(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222932
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 148
	Fn20794(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	Fn9018(m, l0, 448)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21199(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222932
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 148
	Fn20794(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	Fn9018(m, l0, 232)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21200(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222932
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 148
	Fn20794(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	Fn9018(m, l0, 248)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21201(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222932
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 148
	Fn20794(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	Fn9018(m, l0, 232)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21202(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222932
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 148
	Fn20794(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	Fn9018(m, l0, 224)
	b = m.M
	m.G0 = a + 16
	return
}
func Fn21240(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, d, b, e, j, k, f, l, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c == d {
		return 0
	}
	b = c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	f = m.T0[k].(func(*base.Module, i) i)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, u(b)))
	if g != d {
		b = g
		goto a
	}
c:
	return f
b:
	return 0
}
func Fn21710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-24)), 0, 4)))
	c = l0 + h
	d = c + 4
	if l1 == 0 {
	} else {
		j = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(j)
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 4)))
	e = d + l
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if n != 0 {
		f = 0
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		f = o
	}
	return f
}
func Fn21858(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, j, k, l, n, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-28)), 0, 4)))
	b = l0 + f
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 1))))
	if g != 1 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(b))+297)))
	d = h
b:
	return d & 1
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto b
	}
	return 0
}
func Fn21859(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, j, k, l, n, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-32)), 0, 4)))
	b = l0 + f
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 1))))
	if g != 1 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(b))+296)))
	d = h
b:
	return d & 1
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto b
	}
	return 0
}
func Fn21901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-24)), 0, 4)))
	c = l0 + h
	d = c + 4
	if l1 == 0 {
	} else {
		j = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(j)
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 4)))
	e = d + l
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if n != 0 {
		f = 0
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		f = o
	}
	return f
}
func Fn21973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, d, n, b i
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
	k = *I(p.Add(a, v(u(l0))+112))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = Fn21966(m, l1, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	b = base.B2i32(d == 0)
b:
	return b
a:
	return 0
}
func Fn22166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+16))
	Fn9018(m, d, e&2147483647)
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
func Fn22177(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	if c == b {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return
}
func Fn22199(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, k, l, n, c i
	var o j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1048, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	if o&589824 != 65536 {
		c = 0
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = Fn22117(m, k, b+148)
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
func Fn22225(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, j, k, l, n i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 73, 1))))
	e = *I(p.Add(a, v(u(l0))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	c = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 1 {
		goto b
	}
	j = Fn22219(m, l0, b, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
b:
	l = Fn22218(m, l0, b, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
}
func Fn22288(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		d = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn22307(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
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
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				j = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, j, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn22382(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, k i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = 1
	*I(p.Add(a, v(u(l0))+40)) = f + d
	g = 251
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(g)
	h = *I(p.Add(a, v(u(l0))+16))
	j = Fn10168(m, h, c+15, d, 1024)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = c + 16
	return j
}
func Fn22500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, e, k, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = -1
	h = *I(p.Add(a, v(u(l1))+4))
	if l2&8 != 0 {
		goto c
	}
	e = 7
d:
	k = Fn14719(m, c, b, g, i(j(d<<(uint(h)%32))^j(d)), e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
b:
	n = Fn14723(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
c:
	e = 4
	goto d
a:
	return 0
}
func Fn22517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, j, k, b i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if e&2 != 0 {
		b = 0
		goto a
	}
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	g = *I(p.Add(a, v(u(l1))+4))
	h = i(*H(p.Add(a, v(u(l1))+10)))
	d = Fn16217(m, f, g, h, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if d < 0 {
		b = c
		goto a
	}
	if d != 0 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(l1))+12)))
	if k&8 == 0 {
		b = c
		goto a
	}
c:
	b = 1
a:
	return b
b:
	return 0
}
func Fn22518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, j, k, b i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if e&1 != 0 {
		b = 0
		goto a
	}
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	g = *I(p.Add(a, u(l1)))
	h = i(*H(p.Add(a, v(u(l1))+8)))
	d = Fn16217(m, f, g, h, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if 0 < d {
		b = c
		goto a
	}
	if d != 0 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(l1))+12)))
	if k&4 == 0 {
		b = c
		goto a
	}
c:
	b = 1
a:
	return b
b:
	return 0
}
func Fn22787(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u(d-b) < 48 {
		e = Fn52150(m, l0, 48)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			m.ExcPending = 0
			m.G0 = c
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
			return e
		}
	} else {
		*I(p.Add(a, v(u(l0))+4)) = b + 48
		return b
	}
}
func Fn22830(m *base.Module, l0 int32) {
	a := m.M
	var o, g, c, q, r, s, t, w, d, x, f, j, y, k, e, l i
	var z, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = o
	g = l0 + 20
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn22824(m, g, q)
		a = m.M
		r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn22824(m, g, r)
		a = m.M
		s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < s {
		} else {
			t = *I(p.Add(a, v(u(c))+16))
			w = *I(p.Add(a, v(u(c))+24))
			Fn9018(m, t, w&2147483647)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	d = l0 + 32
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if x == 0 {
	} else {
		*I(p.Add(a, v(u(d))+8)) = 0
		f = *I(p.Add(a, v(u(d))+4))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		y = *I(p.Add(a, u(d)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = j
		if f == d {
		} else {
			e = f
			for {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
				Fn22824(m, e+8, z)
				a = m.M
				Fn9018(m, e, 20)
				a = m.M
				if l != d {
					e = l
					continue
				}
				break
				break
			}
		}
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 46, 1))) = b(n)
	*H(p.Add(a, v(u(l0))+16)) = h(n)
	return
}
func Fn22848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l, n i
	var o j
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn22849(m, l0, d, l1+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn22824(m, l0, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn22824(m, l0, h)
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
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn22871(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	if c == b {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return
}
func Fn22898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, k, d, e i
	var l j
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn22867(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		l = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		c = 0
		*I(p.Add(a, u(l0))) = c
		if b == c {
		} else {
			if b == 0 {
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
				Fn22864(m, b, k)
				a = m.M
				d = *I(p.Add(a, u(b)))
				e = 0
				*I(p.Add(a, u(b))) = e
				if d == e {
				} else {
					Fn9058(m, d)
					a = m.M
				}
				Fn9018(m, b, 44)
				a = m.M
			}
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(l)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn22921(m *base.Module, l0 int32) {
	b := m.M
	var e, a, c, f, g, h i
	var d j
	e = m.G0
	a = e - 16
	m.G0 = a
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = d
	c = l0 + -8
	f = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 24, 4)))
	*J(p.Add(b, u(a))) = d
	m.T0[g].(func(*base.Module, i, i, i))(m, c, 0, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn22949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, f, g, h, d i
	e = 0
	c = *I(p.Add(b, base.MemoryEA(m, 0, 17902200, 4)))
	if c == e {
		goto b
	}
	a = c
c:
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4)))
	if f == -1 {
		goto a
	}
	g = *I(p.Add(b, v(u(a))+32))
	if g&l1 == 0 {
		goto a
	}
	Fn9651(m, l0, a+40)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
a:
	d = *I(p.Add(b, v(u(a))+4))
	if d != 0 {
		a = d
		goto c
	}
b:
	return 0
d:
	return 0
}
func Fn23048(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var c, d, e, a, g i
	c = l0 + 689
	if c != l1 {
		d = Fn9478(m, l1)
		f = m.M
		e = 255
		if u(d) < u(e) {
			a = d
		} else {
			a = e
		}
		if a == 0 {
		} else {
			base.MemoryCopy(m, c, l1, a)
		}
		g = 0
		*B(p.Add(f, base.MemoryEA(m, v(u(c+a)), 0, 1))) = b(g)
		return base.B2i32(255 < u(d))
	}
	return 0
}
func Fn23072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+16))
	Fn9018(m, d, e&2147483647)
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
func Fn23107(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+16))
	Fn9018(m, d, e&2147483647)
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
func Fn23137(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, g, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if d == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		c = e
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = 0
			f = c + 4
			if u(f) < u(e+d<<2) {
				c = f
				continue
			}
			break
			break
		}
	}
	Fn9058(m, b)
	a = m.M
	*I(p.Add(a, u(l0))) = 0
	return
}
func Fn23168(m *base.Module, l0 int32) {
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
		return
	}
	Fn9018(m, l0, 52)
	a = m.M
	return
}
func Fn23191(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+12))
	Fn23180(m, l0, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = 0
	*I(p.Add(a, v(u(l0))+12)) = b
	c = *I(p.Add(a, v(u(l0))+4))
	if c == b {
		goto a
	}
	d = c << 2
	if d == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, h, i(0), d)
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
b:
	return
c:
	return
}
func Fn23511(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, d i
	var k j
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = Fn16390(m, f, 20000, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	b = -1
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if k&549755813376 == 8192 {
		c = 16
	} else {
		c = b
	}
	if g != 0 {
		d = b
	} else {
		d = c
	}
	return d
}
func Fn23625(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	c = m.G0
	Fn23724(m, l0)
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
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, b, f-b)
			a = m.M
		}
		return l0
	}
}
func Fn23626(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	c = m.G0
	Fn23729(m, l0)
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
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, b, f-b)
			a = m.M
		}
		return l0
	}
}
func Fn23628(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	c = m.G0
	Fn23732(m, l0)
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
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, b, f-b)
			a = m.M
		}
		return l0
	}
}
func Fn23629(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	c = m.G0
	Fn23721(m, l0)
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
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, b, f-b)
			a = m.M
		}
		return l0
	}
}
func Fn23753(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	_, _ = e, h
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = Fn28317(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	h = Fn28314(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	Fn23920(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return l0
a:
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
func Fn23831(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6588, 4)))
	if b&1 == 0 {
		goto a
	}
	c = b | 2
b:
	*I(p.Add(a, v(u(l0))+v(k[35]))) = c
	return
a:
	*J(p.Add(a, v(u(l0))+v(k[33]))) = 0
	*I(p.Add(a, v(u(l0))+v(k[34]))) = 0
	Fn65744(m, l0+6560)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		e = *I(p.Add(a, v(u(l0))+v(k[35])))
		c = e & -33
		goto b
	}
	return
}
func Fn23846(m *base.Module, l0 int32) int32 {
	b := m.M
	var s, c, j, e, k, l, t, f, n, a, d, g, w, o, x, q i
	var y, h, r i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	j = 4
	e = c + 12
	k = j
	l = j
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 1540483477
	n = t * f
	a = (i(u(n)>>24)^n)*f ^ l*f
	d = e + 4
	g = k + -4
	if 3 < u(g) {
		e = d
		k = g
		l = a
		goto c
	}
	switch g {
	default:
		h = a
	case 1:
		q = a
		goto a
	case 2:
		o = a
		goto b
	case 3:
		goto d
	}
e:
	r = (i(u(h)>>13) ^ h) * 1540483477
	m.G0 = c + 16
	return i(u(r)>>15) ^ r
a:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = (q ^ y) * 1540483477
	goto e
b:
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = x<<8 ^ o
	goto a
d:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	o = w<<16 ^ a
	goto b
}
func Fn23995(m *base.Module, l0 int32) int32 {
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
	*I(p.Add(a, v(u(l0))+12)) = 0
	return l0
}
func Fn24089(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+12))
	Fn24113(m, l0, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = 0
	*I(p.Add(a, v(u(l0))+12)) = b
	c = *I(p.Add(a, v(u(l0))+4))
	if c == b {
		goto a
	}
	d = c << 2
	if d == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, h, i(0), d)
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
b:
	return
c:
	return
}
func Fn24121(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, k, l, e, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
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
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn24122(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+12))
	Fn24139(m, l0, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = 0
	*I(p.Add(a, v(u(l0))+12)) = b
	c = *I(p.Add(a, v(u(l0))+4))
	if c == b {
		goto a
	}
	d = c << 2
	if d == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, h, i(0), d)
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
b:
	return
c:
	return
}
func Fn24142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+16))
	Fn9018(m, d, e&2147483647)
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
func Fn24152(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	var l j
	c = m.G0
	b = Fn9012(m, 672)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5848, 4)))
	f = Fn24064(m, b, l0, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*I(p.Add(a, v(u(l0))+v(k[36]))) = f
		return
	}
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, b, 672)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn24161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, q, r, d, c, f, e, s, g, t, h, j, w i
	var x i
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6384, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	q = *I(p.Add(a, v(u(l0))+1756))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	d = 0
	c = -40
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[37]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[38]))), 0, 4)))
	if l1 < e {
		goto a
	}
	if f+e <= l1 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	g = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+(l1-e)<<(uint(g)%32)+d<<(uint(g)%32))), 0, 4)))
	j = t
c:
	w = *I(p.Add(a, v(u(b))+12))
	Fn24160(m, l0, o, j, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	m.G0 = b + 16
	return
e:
	j = 433701
	goto c
a:
	h = c + 4
	if h != 0 {
		d = f + d
		c = h
		goto b
	}
	goto e
d:
	return
}
func Fn24229(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	if c == b {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return
}
func Fn24335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, n, c, d, e, o, f, g, q, r i
	var h, s, k j
	l = Fn9896(m, l1, l2, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	h = 0
	c = Fn12992(m, l0, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	e = 0
	*I(p.Add(a, v(u(c))+112)) = e
	*I(p.Add(a, v(u(c))+120)) = l
	o = 8
	*B(p.Add(a, v(u(c))+98)) = b(o)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	s = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	k = s * 21
	if base.I32_wrap_i64(j(v(k)>>32)) != 0 {
		f = -1
	} else {
		f = base.I32_wrap_i64(k)
	}
	*I(p.Add(a, v(u(c))+80)) = f
	*I(p.Add(a, u(c))) = 9744688
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = g
	*I(p.Add(a, v(u(c))+136)) = g
	q = *I(p.Add(a, v(u(c))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+160)) = r
	return c
}
func Fn24878(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, g, e, b, h i
	var f j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d != 0 {
		e = d
		goto a
	}
	c = Fn9012(m, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	e = c
a:
	b = Fn9055(m, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = f
		*I(p.Add(a, u(b))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 256
		*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = f
		return b
	}
b:
	return 0
}
func Fn24899(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17903352))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17903352)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903344, 8))) = 6
	*I(p.Add(a, k[39])) = 10738640
	Fn8949(m, 17903352)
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
func Fn24902(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17903472))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17903472)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903464, 8))) = 10
	*I(p.Add(a, k[40])) = 10738688
	Fn8949(m, 17903472)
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
func Fn24911(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17903520))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17903520)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903512, 8))) = 7
	*I(p.Add(a, k[41])) = 10738710
	Fn8949(m, 17903520)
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
func Fn24924(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17903544))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17903544)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903536, 8))) = 6
	*I(p.Add(a, k[42])) = 10738718
	Fn8949(m, 17903544)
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
func Fn24929(m *base.Module) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = base.AtomicLoad32_8u(m, i(0), i(17903376))
	if b&1 != 0 {
		goto a
	}
	c = Fn8947(m, 17903376)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17903368, 8))) = 8
	*I(p.Add(a, k[43])) = 10738647
	Fn8949(m, 17903376)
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
func Fn25064(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	if c == b {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return
}
func Fn25096(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, r, s, d, j, k, l, f, n, t, c, o, w, e, x, y i
	var g, q i
	_ = r
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if h == 0 {
		goto a
	}
	r = Fn25090(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 10820988
	d = l0 + 24
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if j == 0 {
		goto c
	}
	k = 0
	l = j
	f = k
	n = k
d:
	t = *I(p.Add(a, v(u(d))+4))
	c = t + f
	o = c + 16
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if w != 1 {
		g = l
		goto e
	}
	e = 0
	*B(p.Add(a, u(o))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = e
	*I(p.Add(a, u(c))) = e
	y = *I(p.Add(a, v(u(d))+8))
	g = y
e:
	q = n + 1
	if u(q) < u(g) {
		l = g
		f = f + 36
		n = q
		goto d
	}
	*I(p.Add(a, v(u(d))+8)) = 0
c:
	return l0
b:
	return 0
}
func Fn25166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, c, g, h, j, k, l, e i
	if l2 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = l1
	d = l2 << 2
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = i(*B(p.Add(a, v(u(c))+3)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+j*20)), 6, 2))))
	Fn25165(m, g, h, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = d + -4
	if e != 0 {
		b = b + 4
		d = e
		goto b
	}
a:
	return
c:
	return
}
func Fn25193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, h, j, k, l, n, o, q, e, c i
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 13 {
		c = d
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 664, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		c = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(e)
	c = e
b:
	return c
a:
	return 0
}
func Fn25221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f i
	var g j
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	if l3 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if c == 0 {
		goto b
	}
	b = c
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4)))
	e = Fn25215(m, l2, l1, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if d != 0 {
		b = d
		goto c
	}
b:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 648, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 648, 8))) = g
a:
	return
d:
	return
}
func Fn25368(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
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
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				j = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, j, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn25764(m *base.Module, l0 int32) int32 {
	b := m.M
	var s, c, j, e, k, l, t, f, n, a, d, g, w, o, x, q i
	var y, h, r i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	j = 4
	e = c + 12
	k = j
	l = j
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 1540483477
	n = t * f
	a = (i(u(n)>>24)^n)*f ^ l*f
	d = e + 4
	g = k + -4
	if 3 < u(g) {
		e = d
		k = g
		l = a
		goto c
	}
	switch g {
	default:
		h = a
	case 1:
		q = a
		goto a
	case 2:
		o = a
		goto b
	case 3:
		goto d
	}
e:
	r = (i(u(h)>>13) ^ h) * 1540483477
	m.G0 = c + 16
	return i(u(r)>>15) ^ r
a:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = (q ^ y) * 1540483477
	goto e
b:
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = x<<8 ^ o
	goto a
d:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	o = w<<16 ^ a
	goto b
}
func Fn25781(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.M
	var s, c, e, f, k, l, t, g, n, a, d, h, w, o, x, q i
	var y, j, r i
	s = m.G0
	c = s - 16
	m.G0 = c
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 8))) = l1
	e = 8
	f = c + e
	k = e
	l = e
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = 1540483477
	n = t * g
	a = (i(u(n)>>24)^n)*g ^ l*g
	d = f + 4
	h = k + -4
	if 3 < u(h) {
		f = d
		k = h
		l = a
		goto c
	}
	switch h {
	default:
		j = a
	case 1:
		q = a
		goto a
	case 2:
		o = a
		goto b
	case 3:
		goto d
	}
e:
	r = (i(u(j)>>13) ^ j) * 1540483477
	m.G0 = c + 16
	return i(u(r)>>15) ^ r
a:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = (q ^ y) * 1540483477
	goto e
b:
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = x<<8 ^ o
	goto a
d:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	o = w<<16 ^ a
	goto b
}
func Fn25876(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 100 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn25876(m, d, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn25876(m, f, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	if h != 1 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn25880(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 344, 1))) = b(o)
a:
	return
b:
	return
}
func Fn25877(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 100 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn25877(m, d, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn25877(m, f, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	if h != 1 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn25880(m, j, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 344, 1))) = b(o)
a:
	return
b:
	return
}
func Fn26098(m *base.Module, l0 int32) {
	b := m.M
	var a, d, e, f, c i
	a = 420
	for {
		d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+i(k[44]))), 0, 1))))
		if -1 < d {
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[45]))), 0, 4)))
			f = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[46]))), 0, 4)))
			Fn9018(m, e, f&2147483647)
			b = m.M
		}
		c = a + -12
		if c != 0 {
			a = c
			continue
		}
		break
		break
	}
	return
}
func Fn26222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f i
	var c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 1440, 8)))
	*J(p.Add(a, v(u(b))+1440)) = c & -2049
	e = Fn26226(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*J(p.Add(a, v(u(b))+1440)) = c
	return e
}
func Fn26248(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, d, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(c) < u(e) {
		*I(p.Add(a, v(u(l0))+12)) = c + 1
		return c
	}
	f = i(*B(p.Add(a, v(u(l0))+4)))
	if f != 1 {
		g = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+12)) = g
		h = i(*B(p.Add(a, v(u(l0))+5)))
		*B(p.Add(a, v(u(l0))+4)) = b(h)
		return -1
	}
	d = 0
	*B(p.Add(a, v(u(l0))+4)) = b(d)
	return d
}
func Fn26350(m *base.Module, l0 int32, l1 int32) int32 {
	var c, d, a, e, f, g, h, j, k, b, l i
	_, _ = c, j
	if l1 == 0 {
		goto c
	}
	c = Fn28317(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	j = Fn28314(m, l0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 1
d:
	Fn23920(m, l0)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return b
c:
	a = 0
	e = Fn28316(m, l0, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	g = Fn28312(m, l0, 0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		b = a
		goto d
	}
	goto b
a:
	return 0
}
func Fn26398(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = e & 383
	switch c + -6 {
	case 0:
		goto b
	case 1:
		goto a
	default:
	}
	switch c + -262 {
	case 0:
		goto a
	case 1:
		goto c
	default:
		d = 0
	}
d:
	return d
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	d = h
	goto d
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	return g
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	return f
}
func Fn26465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e j
	var f, g, h, c, l, n i
	_, _ = e, l
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2352, 8)))
	b = 1
	*J(p.Add(a, v(u(l0))+2352)) = d + b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	e = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, f&63*1680, i(17711232), 8))), base.Ui64(b)))
	Fn24149(m, l0+3304, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+v(k[47])))
	c = 0
	l = Fn16042(m, 17823484, l0, h, c, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
}
func Fn26542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = Fn26541(m, h, k, l, o, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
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
func Fn26612(m *base.Module, l0 int32) int32 {
	b := m.M
	var s, c, j, e, k, l, t, f, n, a, d, g, w, o, x, q i
	var y, h, r i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	j = 4
	e = c + 12
	k = j
	l = j
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 1540483477
	n = t * f
	a = (i(u(n)>>24)^n)*f ^ l*f
	d = e + 4
	g = k + -4
	if 3 < u(g) {
		e = d
		k = g
		l = a
		goto c
	}
	switch g {
	default:
		h = a
	case 1:
		q = a
		goto a
	case 2:
		o = a
		goto b
	case 3:
		goto d
	}
e:
	r = (i(u(h)>>13) ^ h) * 1540483477
	m.G0 = c + 16
	return i(u(r)>>15) ^ r
a:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = (q ^ y) * 1540483477
	goto e
b:
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = x<<8 ^ o
	goto a
d:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	o = w<<16 ^ a
	goto b
}
func Fn26634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _, _ = c, f, h
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if b != 1 {
		goto b
	}
	c = Fn28764(m, l1, 780654, 32)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return
b:
	e = *I(p.Add(a, v(u(l0))+172))
	f = Fn26625(m, l1, 0, 882155, 24, e, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn28764(m, l1, 758770, 4)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn26635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	_, _ = d, h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
	d = Fn28764(m, l1, 1530130, 12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 1))))
	if g&2 == 0 {
		goto b
	}
	h = Fn28764(m, l1, 1529816, 14)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	Fn26624(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 1
	}
a:
	return 0
}
func Fn26768(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, k, l, n, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 1 {
		d = 499100
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+12))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 184, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	return d
a:
	return 0
}
func Fn26791(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, k, l, e, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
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
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn26863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	if l1 == 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 341148
	*I(p.Add(b, u(a))) = 948638
	Fn52178(m, 1289, 0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return base.B2i32(l1 != 0)
b:
	return 0
}
func Fn26901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 100, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*I(p.Add(b, v(u(a))+8)) = 15116
	e = Fn26360(m, l0, a+8, 1, -2, d)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn26905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 100, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	*I(p.Add(b, v(u(a))+8)) = 15117
	e = Fn26360(m, l0, a+8, -1, -2, d)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn26978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, e, g, h, b, j i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))))
	if f&1 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1728, 4)))
	if c != 0 {
		b = c
		goto a
	}
	e = 17710120
c:
	g = Fn26320(m, l0, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	b = g
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	return j
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1724, 4)))
	if d != 0 {
		b = d
		goto a
	}
	e = 17710116
	goto c
d:
	return 0
}
func Fn27070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, f, g, q, r, c, d, b, h, e, s, j, t, l, n, w i
	var x i
	_ = w
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if o&32 == 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+28))
	if u(f+-4) < 2 {
		goto c
	}
	if f != 246 {
		goto a
	}
c:
	g = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	c = 3859
	d = g
	b = -40
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[37]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[38]))), 0, 4)))
	if c < e {
		goto b
	}
	if h+e <= c {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	j = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+(c-e)<<(uint(j)%32)+d<<(uint(j)%32))), 0, 4)))
	n = t
e:
	w = Fn24115(m, l0, 1681, g, 1, n, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
a:
	return
g:
	n = 433701
	goto e
b:
	l = b + 4
	if l != 0 {
		d = h + d
		b = l
		goto d
	}
	goto g
f:
	return
}
func Fn27261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, d, b, e, f, g i
	if l0 != 0 {
		b = l0
	} else {
		c = m.G1
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
		b = d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	m.T0[f].(func(*base.Module, i, i, i, i, i, i, i, i))(m, b, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn27363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
		goto b
	}
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, v(u(l1))+16))
	Fn9018(m, d, e&2147483647)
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
func Fn27502(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k j
	c = m.G0
	b = Fn9012(m, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17907324, 4)))
	f = Fn27503(m, b, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
		return 1
	}
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, b, 16)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn27509(m *base.Module, l0 int32) {
	a := m.M
	var n, c, o, g, d, b, h, j, e, k, q, f, l, r i
	n = m.G0
	c = n - 16
	m.G0 = c
	if l0 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = o
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
		g = c + 12
		d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if b == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			if b == h {
				f = b
				l = d
			} else {
				j = h
				for {
					e = j + -36
					Fn27515(m, e)
					a = m.M
					if e != b {
						j = e
						continue
					}
					break
					break
				}
				k = *I(p.Add(a, u(g)))
				q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				f = q
				l = k
			}
			*I(p.Add(a, v(u(d))+4)) = b
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
			Fn9018(m, f, r-f)
			a = m.M
		}
		Fn9018(m, l0, 16)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn27516(m *base.Module, l0 int32) {
	b := m.M
	var a, d, e, f, c i
	a = 348
	for {
		d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+i(k[48]))), 0, 1))))
		if -1 < d {
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[49]))), 0, 4)))
			f = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[50]))), 0, 4)))
			Fn9018(m, e, f&2147483647)
			b = m.M
		}
		c = a + -12
		if c != 0 {
			a = c
			continue
		}
		break
		break
	}
	return
}
func Fn27523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, d, h, j, k, l i
	_ = k
	c = Fn1259(m, 9376944)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = Fn1047(m, c, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	d = Fn1271(m, c, l1, 1023)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 1 {
		goto b
	}
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))) = b(j)
b:
	k = Fn1260(m, c)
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
func Fn27622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, c, f, g i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 4)))
	c = e + -2
	if 2 < u(c) {
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = f
	Fn52178(m, 1228, 0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return base.B2i32(u(c) < 3)
b:
	return 0
}
func Fn27635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c i
	d = 1
	e = Fn27632(m, l2, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = d
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	c = base.B2i32(1 < u(n))
b:
	return c
a:
	return 0
}
func Fn27637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, j, k, l, n, c i
	d = 1
	e = Fn27620(m, l2, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = d
		goto b
	}
	g = Fn27632(m, l2, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = d
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b != 0 {
		goto c
	}
	return 0
b:
	return c
a:
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 244, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
	goto b
}
func Fn28071(m *base.Module, l0 int32) {
	a := m.M
	var k, c, b, d, e, f, g, h, j, l i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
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
		g = 0
		*I(p.Add(a, v(u(l0))+12)) = g
		h = *I(p.Add(a, v(u(l0))+4))
		if h == g {
		} else {
			j = h << 2
			if j == 0 {
			} else {
				l = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, l, i(0), j)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn28072(m *base.Module, l0 int32) int32 {
	b := m.M
	var s, c, j, e, k, l, t, f, n, a, d, g, w, o, x, q i
	var y, h, r i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	j = 4
	e = c + 12
	k = j
	l = j
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 1540483477
	n = t * f
	a = (i(u(n)>>24)^n)*f ^ l*f
	d = e + 4
	g = k + -4
	if 3 < u(g) {
		e = d
		k = g
		l = a
		goto c
	}
	switch g {
	default:
		h = a
	case 1:
		q = a
		goto a
	case 2:
		o = a
		goto b
	case 3:
		goto d
	}
e:
	r = (i(u(h)>>13) ^ h) * 1540483477
	m.G0 = c + 16
	return i(u(r)>>15) ^ r
a:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = (q ^ y) * 1540483477
	goto e
b:
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = x<<8 ^ o
	goto a
d:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	o = w<<16 ^ a
	goto b
}
func Fn28173(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, k, c i
	var l j
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if d == b {
		c = b
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 8)))
	if l == 1 {
		c = b
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+148))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if u(f) < 2 {
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
	if g&2 != 0 {
		c = b
		goto a
	}
b:
	h = Fn25546(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = h
a:
	return c
c:
	return 0
}
func Fn28187(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, g, n, o, c, d, k i
	var e, q j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = *I(p.Add(a, v(u(f))+4))
	if u(l-g) < 144 {
		goto a
	}
	*I(p.Add(a, v(u(f))+4)) = g + 144
	c = g
b:
	if c != 0 {
		d = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 2))) = h(d)
		e = 0
		*J(p.Add(a, u(c))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = d
		k = 1
		*B(p.Add(a, v(u(c))+40)) = b(k)
		*B(p.Add(a, v(u(c))+30)) = b(k)
		*I(p.Add(a, v(u(c))+60)) = d
		*I(p.Add(a, v(u(c))+52)) = d
		*I(p.Add(a, v(u(c))+44)) = d
		*J(p.Add(a, v(u(c))+32)) = e
		*B(p.Add(a, v(u(c))+64)) = b(d)
		*B(p.Add(a, v(u(c))+56)) = b(d)
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(c+23)), 0, 4))) = d
		q = *J(p.Add(a, base.MemoryEA(m, 0, 9912664, 8)))
		*J(p.Add(a, v(u(c))+72)) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = e
		*I(p.Add(a, v(u(c))+112)) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 4))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = d
		*I(p.Add(a, v(u(c))+128)) = 14814388
		*I(p.Add(a, v(u(c))+132)) = c + 128
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(d)
	}
	return c
a:
	n = Fn52150(m, f, 144)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto b
	}
	return 0
}
func Fn28192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, c, e, h, j, f, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1828, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g+c<<2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if h == 0 {
	} else {
		*I(p.Add(a, v(u(e))+8)) = 0
	}
	j = *I(p.Add(a, u(d)))
	f = j + i(u(c)>>3)
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	l = k & base.I32_rotl(i(-2), c&7)
	*B(p.Add(a, u(f))) = b(l)
	return
}
func Fn28326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, j, k, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	e = Fn28764(m, l1, 1534354, 7)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		d = 1
		goto b
	}
	Fn26877(m, l0, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1156, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1160, 4)))
	j = Fn28764(m, l1, c, h-c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
b:
	return d
a:
	return 0
}
func Fn28382(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, k, l, e, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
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
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn28419(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		goto a
	}
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	f = *I(p.Add(a, u(l0)))
	b = Fn27326(m, e, f, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	if b == 0 {
		return 1
	}
a:
	return 0
b:
	return 0
}
func Fn28420(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, b, h, j, k, l, n, o, q, r, s i
	_, _ = e, l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = Fn13846(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn14698(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 572, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	Fn27324(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	Fn27325(m, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn28423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, w, h, x, j, y, k, l, d, e, f, n, o, q, r i
	var s, g, b i
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t != w {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != x {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if j != y {
		b = c
		goto a
	}
	k = 12
	l = j + h
	d = 0
	if l == d {
		g = d
		goto b
	}
	e = l1 + k
	f = l0 + k
	n = l
c:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if o != q {
		goto d
	}
	r = 1
	s = n + -1
	if s != 0 {
		e = e + r
		f = f + r
		n = s
		goto c
	}
	g = d
b:
	b = base.B2i32(g == 0)
a:
	return b
d:
	g = o - q
	goto b
}
func Fn28531(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10834024
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn28508(m, l0+56, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	b = *I(p.Add(a, v(u(l0))+56))
	c = 0
	*I(p.Add(a, v(u(l0))+56)) = c
	if b == c {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	Fn9018(m, l0, 84)
	a = m.M
	return
}
func Fn28600(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var s, c, j, e, k, l, t, f, n, a, d, g, w, o, x, q i
	var y, h, r i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	j = 4
	e = c + 12
	k = j
	l = j
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 1540483477
	n = t * f
	a = (i(u(n)>>24)^n)*f ^ l*f
	d = e + 4
	g = k + -4
	if 3 < u(g) {
		e = d
		k = g
		l = a
		goto c
	}
	switch g {
	default:
		h = a
	case 1:
		q = a
		goto a
	case 2:
		o = a
		goto b
	case 3:
		goto d
	}
e:
	r = (i(u(h)>>13) ^ h) * 1540483477
	m.G0 = c + 16
	return i(u(r)>>15) ^ r
a:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = (q ^ y) * 1540483477
	goto e
b:
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = x<<8 ^ o
	goto a
d:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	o = w<<16 ^ a
	goto b
}
func Fn28826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = m.G0
	b = Fn17280(m, l0, l1)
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
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
		*I(p.Add(a, v(u(l1))+88)) = 0
		g = *I(p.Add(a, v(u(l1))+84))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = g
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = f
		return b
	}
}
func Fn28858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, l, d, n, o, e, q, g, x, b, r, s, h, j, y i
	var k, t, w, z, A, B, C i
	c = l0 + 8
	f = l0 + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l == 0 {
		goto a
	}
	d = l
	n = f
b:
	o = Fn28863(m, d, d+16, l1)
	a = m.M
	if o != 0 {
		goto c
	}
	e = d
d:
	if o != 0 {
		goto e
	}
	q = 0
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 4)))
	if g != 0 {
		d = g
		n = e
		goto b
	}
	if e == f {
		goto a
	}
	x = Fn28863(m, g, l1, e+16)
	a = m.M
	if x == 0 {
		b = e
		goto g
	}
a:
	b = f
g:
	r = l0 + 12
	if b == r {
		goto h
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if s != 0 {
		goto i
	}
	h = b
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != y {
		h = j
		goto j
	}
	w = j
k:
	z = *I(p.Add(a, u(c)))
	if z != b {
		goto l
	}
	*I(p.Add(a, u(c))) = w
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = A + -1
	B = *I(p.Add(a, v(u(c))+4))
	Fn15374(m, B, b)
	a = m.M
	Fn15729(m, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
	Fn9058(m, b)
	a = m.M
h:
	return base.B2i32(b != r)
c:
	e = n
	goto d
e:
	q = 4
	goto f
i:
	k = s
n:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if t != 0 {
		k = t
		goto n
	}
	w = k
	goto k
m:
	return 0
}
func Fn29024(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		d = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn29286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, e, q, f, g, r, c, s, t, h, j i
	var w, x d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if u(n) < 2 {
		j = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		f = q + -24
		g = 0
		r = m.G0
		c = r - 16
		m.G0 = c
		w = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
		x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
		*D(p.Add(a, u(c))) = x
		s = Fn29370(m, c+8, c)
		a = m.M
		if s == g {
			h = g
		} else {
			t = Fn29440(m, e, f)
			a = m.M
			h = t
		}
		m.G0 = c + 16
		j = h ^ 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*B(p.Add(a, u(l0))) = b(j)
	return l0
}
func Fn29298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, k, l, n, o, d, c, e, q, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if u(j) < 2 {
		f = 0
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		o = m.G0
		d = 32
		c = o - d
		m.G0 = c
		e = c + 16
		Fn29839(m, l, e)
		a = m.M
		Fn29839(m, n+-24, c)
		a = m.M
		q = Fn29840(m, e, c)
		a = m.M
		m.G0 = c + d
		f = q ^ 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*B(p.Add(a, u(l0))) = b(f)
	return l0
}
func Fn29405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	d = Fn30426(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn29413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, c, h, d i
	var k j
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = k
	c = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = h
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))) = b(d)
	*B(p.Add(a, u(l1))) = b(d)
	return
}
func Fn29615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f j
	var g, d, k, b i
	c = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	g = 109
	*H(p.Add(a, u(l0))) = h(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = c
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+20)) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = f
	d = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if k == d {
		b = d
	} else {
		b = -1
	}
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, v(u(l0))+12)) = b
	return
}
func Fn29670(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b + 24
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != d {
	} else {
		e = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, u(l0))) = e
		if l1 == 0 {
		} else {
			f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
			if f&1 == 0 {
			} else {
				Fn29670(m, l0, 0)
				a = m.M
			}
		}
	}
	return
}
func Fn29671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != c {
	} else {
		d = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, u(l0))) = d
		if l1 == 0 {
		} else {
			e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
			if e&1 == 0 {
			} else {
				f = *I(p.Add(a, u(l0)))
				*I(p.Add(a, u(l0))) = f + 24
				Fn29671(m, l0, 0)
				a = m.M
			}
		}
	}
	return
}
func Fn29684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != e {
		b = c
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		if f != g {
			b = c
		} else {
			h = *I(p.Add(a, v(u(l0))+8))
			j = *I(p.Add(a, v(u(l1))+8))
			if h != j {
				b = c
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				if k != l {
					b = c
				} else {
					n = *I(p.Add(a, v(u(l0))+4))
					o = *I(p.Add(a, v(u(l1))+4))
					b = base.B2i32(n == o)
				}
			}
		}
	}
	return b
}
func Fn29771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, x, h, b, U, c, y, z, A, k, f, B, C, D, E, F i
	var l, G, V, H, n, o, e, q, r, s, I, K, L, t, g, N i
	var O, P, Q, R, w, S, W, T i
	var X, Y, Z, aa, ab, ac j
	d = (l1 - l0) >> 4
	if d < 2 {
		goto b
	}
	x = i(u(d+-2) >> 1)
	h = x
	b = l0 + x<<4
c:
	if h < 0 {
		goto b
	}
	U = m.G0
	c = U - 16
	m.G0 = c
	if d < 2 {
		goto a
	}
	y = i(u(d+-2) >> 1)
	z = b - l0
	if y < z>>4 {
		goto a
	}
	A = z >> 3
	k = A + 1
	f = l0 + k<<4
	B = A + 2
	if d <= B {
		l = f
		G = k
		goto d
	}
	C = f + 16
	D = Fn29759(m, f, C)
	a = m.M
	if D != 0 {
		goto e
	}
	E = f
f:
	if D != 0 {
		goto g
	}
	F = k
h:
	l = E
	G = F
d:
	V = Fn29759(m, l, b)
	a = m.M
	if V != 0 {
		goto a
	}
	H = 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
	o = b
	q = l
	s = G
	n = o
	e = q
	r = s
i:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = Z
	I = 8
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(e+I)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+I)), 0, 8))) = aa
	if y < r {
		goto j
	}
	K = 1
	L = r << (uint(K) % 32)
	t = L | K
	g = l0 + t<<4
	N = L + 2
	if d <= N {
		w = g
		S = t
		goto k
	}
	O = g + 16
	P = Fn29759(m, g, O)
	a = m.M
	if P != 0 {
		goto l
	}
	Q = g
m:
	if P != 0 {
		goto n
	}
	R = t
o:
	w = Q
	S = R
k:
	W = Fn29759(m, w, c)
	a = m.M
	if W == 0 {
		o = e
		q = w
		s = S
		n = o
		e = q
		r = s
		goto i
	}
j:
	ab = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = ab
	T = 8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 8))) = ac
a:
	m.G0 = c + 16
	h = h + -1
	b = b + -16
	goto c
b:
	return
e:
	E = C
	goto f
g:
	F = B
	goto h
l:
	Q = O
	goto m
n:
	R = N
	goto o
}
func Fn29937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, y, k, d, W, e, z, A, C, D, l, g, E, F, G, H i
	var K, n, L, X, o, q, f, r, s, t, Y, N, Z, O, P, w i
	var h, Q, R, S, T, U, x, V, aa, ab, ac i
	var ad j
	c = (l1 - l0) >> 3
	if c < 2 {
		goto b
	}
	y = i(u(c+-2) >> 1)
	k = y
	d = l0 + y<<3
c:
	if k < 0 {
		goto b
	}
	W = m.G0
	e = W - 16
	m.G0 = e
	if c < 2 {
		goto a
	}
	z = i(u(c+-2) >> 1)
	A = d - l0
	if z < A>>3 {
		goto a
	}
	C = 2
	D = A >> (uint(C) % 32)
	l = D | 1
	g = l0 + l<<3
	E = D + C
	if c <= E {
		n = g
		L = l
		goto d
	}
	F = g + 8
	G = Fn29946(m, F, g)
	a = m.M
	if G != 0 {
		goto e
	}
	H = g
f:
	if G != 0 {
		goto g
	}
	K = l
h:
	n = H
	L = K
d:
	X = Fn29946(m, d, n)
	a = m.M
	if X != 0 {
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ad
	q = d
	r = n
	t = L
	o = q
	f = r
	s = t
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = Y
	N = 4
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+N)), 0, 1))) = b(Z)
	if z < s {
		goto j
	}
	O = 1
	P = s << (uint(O) % 32)
	w = P | O
	h = l0 + w<<3
	Q = P + 2
	if c <= Q {
		x = h
		V = w
		goto k
	}
	R = h + 8
	S = Fn29946(m, R, h)
	a = m.M
	if S != 0 {
		goto l
	}
	T = h
m:
	if S != 0 {
		goto n
	}
	U = w
o:
	x = T
	V = U
k:
	aa = Fn29946(m, e+8, x)
	a = m.M
	if aa == 0 {
		q = f
		r = x
		t = V
		o = q
		f = r
		s = t
		goto i
	}
j:
	ab = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, u(f))) = ab
	ac = i(*B(p.Add(a, v(u(e))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 1))) = b(ac)
a:
	m.G0 = e + 16
	k = k + -1
	d = d + -8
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
	T = R
	goto m
n:
	U = Q
	goto o
}
func Fn30113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b + 24
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != d {
	} else {
		e = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, u(l0))) = e
		if l1 == 0 {
		} else {
			f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
			if f&1 == 0 {
			} else {
				Fn30113(m, l0, 0)
				a = m.M
			}
		}
	}
	return
}
func Fn30114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != c {
	} else {
		d = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, u(l0))) = d
		if l1 == 0 {
		} else {
			e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
			if e&1 == 0 {
			} else {
				f = *I(p.Add(a, u(l0)))
				*I(p.Add(a, u(l0))) = f + 24
				Fn30114(m, l0, 0)
				a = m.M
			}
		}
	}
	return
}
func Fn30211(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_abs(j)
	*J(p.Add(b, u(a))) = 4614256656552045848
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	m.G0 = a + 16
	return h
}
func Fn30213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, d, b, c, e i
	a = (l1 - l0) >> 4
	if a < 2 {
		goto a
	}
	d = i(u(a+-2) >> 1)
	b = d
	c = l0 + d<<4
b:
	if b < 0 {
		goto a
	}
	Fn30214(m, l0, l2, a, c)
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	b = b + -1
	c = c + -16
	goto b
a:
	return
c:
	return
}
func Fn30283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b + -24
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != d {
	} else {
		e = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, u(l0))) = e
		if l1 == 0 {
		} else {
			f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
			if f&1 == 0 {
			} else {
				Fn30283(m, l0, 0)
				a = m.M
			}
		}
	}
	return
}
func Fn30284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != c {
	} else {
		d = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, u(l0))) = d
		if l1 == 0 {
		} else {
			e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
			if e&1 == 0 {
			} else {
				f = *I(p.Add(a, u(l0)))
				*I(p.Add(a, u(l0))) = f + -24
				Fn30284(m, l0, 0)
				a = m.M
			}
		}
	}
	return
}
func Fn30547(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var r, o, c, s, e, q i
	var t, w d
	var k, b, l, n, x, y, f, g, h, z, A j
	r = m.G0
	o = 16
	c = r - o
	m.G0 = c
	t = Fn9604(m, l1, l2)
	a = m.M
	w = Fn9283(m, t)
	a = m.M
	s = m.G0
	e = s - o
	m.G0 = e
	k = base.I64_reinterpret_f64(w)
	b = k & 4503599627370495
	l = j(v(k)>>52) & 2047
	if l == 0 {
		if base.B2i32(b == 0) == 0 {
			q = base.I32_wrap_i64(base.I64_clz(b))
			Fn9606(m, e, b, 0, q+49)
			a = m.M
			x = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			y = *J(p.Add(a, u(e)))
			f = y
			g = base.I64_extend_i32_u(15372 - q)
			h = x ^ 281474976710656
		} else {
			n = 0
			f = n
			g = n
			h = n
		}
	} else {
		if l == 2047 {
			f = b << 60
			g = 32767
			h = j(v(b) >> 4)
		} else {
			f = b << 60
			g = l + 15360
			h = j(v(b) >> 4)
		}
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g<<48 | k&j(-9223372036854775807-1) | h
	m.G0 = e + 16
	z = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = z
	A = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = A
	m.G0 = c + 16
	return
}
func Fn30594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	d = Fn34174(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn30744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f i
	var g, h j
	b = l1
	c = l3
	for {
		if b == l2 {
			break
		}
		d = 16
		g = *J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = g
		e = 8
		h = *J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = h
		f = 24
		b = b + f
		c = c + f
		continue
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = l2
	return
}
func Fn30746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 178956971 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(24))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 89478485 {
			e = d
		} else {
			e = 178956970
		}
		return e
	}
	Fn30466(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn30904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+40)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+104)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn30981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b + -24
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != d {
	} else {
		e = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, u(l0))) = e
		if l1 == 0 {
		} else {
			f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
			if f&1 == 0 {
			} else {
				Fn30981(m, l0, 0)
				a = m.M
			}
		}
	}
	return
}
func Fn30982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != c {
	} else {
		d = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, u(l0))) = d
		if l1 == 0 {
		} else {
			e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
			if e&1 == 0 {
			} else {
				f = *I(p.Add(a, u(l0)))
				*I(p.Add(a, u(l0))) = f + -24
				Fn30982(m, l0, 0)
				a = m.M
			}
		}
	}
	return
}
func Fn31193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, w, g, x, y, z, h, j, A i
	var n, o, C, q, E, F, G, H, k, r, s, J, t, K, L, N d
	var O, l d
	_, _ = w, A
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = d(0)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = *D(p.Add(a, v(u(f))+8))
	if base.F64_ne(C, q) != 0 {
		goto c
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, o) != 0 {
		k = n
		goto a
	}
c:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_ne(F, q) != 0 {
		goto d
	}
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(G, o) != 0 {
		k = n
		goto a
	}
d:
	H = Fn30740(m, c, e, f)
	a = m.M
	k = H
a:
	g = *I(p.Add(a, v(u(l2))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l2))+12))
	Fn31171(m, l2, y, l2+16)
	a = m.M
	z = 1
	*B(p.Add(a, v(u(l2))+32)) = b(z)
e:
	h = *I(p.Add(a, v(u(l2))+16))
	j = *I(p.Add(a, v(u(l1))+8))
	A = *I(p.Add(a, u(l0)))
	r = d(0)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	t = *D(p.Add(a, v(u(j))+8))
	if base.F64_ne(J, t) != 0 {
		goto f
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_eq(K, s) != 0 {
		l = r
		goto b
	}
f:
	L = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_ne(L, t) != 0 {
		goto g
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(N, s) != 0 {
		l = r
		goto b
	}
g:
	O = Fn30740(m, g, h, j)
	a = m.M
	l = O
b:
	return base.F64_gt(k, d(0)) & base.F64_gt(l, d(0))
}
func Fn31194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, w, g, x, y, z, A, h, j, C i
	var n, o, E, q, F, G, H, J, k, r, s, K, t, L, N, O d
	var P, l d
	_, _ = w, C
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = d(0)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = *D(p.Add(a, v(u(f))+8))
	if base.F64_ne(E, q) != 0 {
		goto c
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(F, o) != 0 {
		k = n
		goto a
	}
c:
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_ne(G, q) != 0 {
		goto d
	}
	H = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(H, o) != 0 {
		k = n
		goto a
	}
d:
	J = Fn30740(m, c, e, f)
	a = m.M
	k = J
a:
	g = *I(p.Add(a, v(u(l2))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l2))+12))
	Fn30937(m, l2, y, l2+16)
	a = m.M
	z = 1
	*B(p.Add(a, v(u(l2))+32)) = b(z)
e:
	A = *I(p.Add(a, v(u(l2))+16))
	h = A + -24
	j = *I(p.Add(a, v(u(l1))+8))
	C = *I(p.Add(a, u(l0)))
	r = d(0)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	t = *D(p.Add(a, v(u(j))+8))
	if base.F64_ne(K, t) != 0 {
		goto f
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_eq(L, s) != 0 {
		l = r
		goto b
	}
f:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_ne(N, t) != 0 {
		goto g
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(O, s) != 0 {
		l = r
		goto b
	}
g:
	P = Fn30740(m, g, h, j)
	a = m.M
	l = P
b:
	return base.F64_gt(k, d(0)) & base.F64_gt(l, d(0))
}
func Fn31246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, w, g, x, y, z, A, h, j, C i
	var n, o, E, q, F, G, H, J, k, r, s, K, t, L, N, O d
	var P, l d
	_, _ = w, C
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = d(0)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = *D(p.Add(a, v(u(f))+8))
	if base.F64_ne(E, q) != 0 {
		goto c
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(F, o) != 0 {
		k = n
		goto a
	}
c:
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_ne(G, q) != 0 {
		goto d
	}
	H = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(H, o) != 0 {
		k = n
		goto a
	}
d:
	J = Fn30740(m, c, e, f)
	a = m.M
	k = J
a:
	g = *I(p.Add(a, v(u(l2))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l2))+12))
	Fn30937(m, l2, y, l2+16)
	a = m.M
	z = 1
	*B(p.Add(a, v(u(l2))+32)) = b(z)
e:
	A = *I(p.Add(a, v(u(l2))+16))
	h = A + -24
	j = *I(p.Add(a, v(u(l1))+8))
	C = *I(p.Add(a, u(l0)))
	r = d(0)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	t = *D(p.Add(a, v(u(j))+8))
	if base.F64_ne(K, t) != 0 {
		goto f
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_eq(L, s) != 0 {
		l = r
		goto b
	}
f:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_ne(N, t) != 0 {
		goto g
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(O, s) != 0 {
		l = r
		goto b
	}
g:
	P = Fn30740(m, g, h, j)
	a = m.M
	l = P
b:
	return base.F64_gt(k, d(0)) & base.F64_gt(l, d(0))
}
func Fn31295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, w, g, x, y, z, h, j, A i
	var n, o, C, q, E, F, G, H, k, r, s, J, t, K, L, N d
	var O, l d
	_, _ = w, A
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = d(0)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = *D(p.Add(a, v(u(f))+8))
	if base.F64_ne(C, q) != 0 {
		goto c
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, o) != 0 {
		k = n
		goto a
	}
c:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_ne(F, q) != 0 {
		goto d
	}
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(G, o) != 0 {
		k = n
		goto a
	}
d:
	H = Fn30740(m, c, e, f)
	a = m.M
	k = H
a:
	g = *I(p.Add(a, v(u(l2))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l2))+12))
	Fn31171(m, l2, y, l2+16)
	a = m.M
	z = 1
	*B(p.Add(a, v(u(l2))+32)) = b(z)
e:
	h = *I(p.Add(a, v(u(l2))+16))
	j = *I(p.Add(a, v(u(l1))+8))
	A = *I(p.Add(a, u(l0)))
	r = d(0)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	t = *D(p.Add(a, v(u(j))+8))
	if base.F64_ne(J, t) != 0 {
		goto f
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_eq(K, s) != 0 {
		l = r
		goto b
	}
f:
	L = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_ne(L, t) != 0 {
		goto g
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(N, s) != 0 {
		l = r
		goto b
	}
g:
	O = Fn30740(m, g, h, j)
	a = m.M
	l = O
b:
	return base.F64_gt(k, d(0)) & base.F64_gt(l, d(0))
}
func Fn31312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, W, G, H, ay, q, f, b, r, s, g, X, Y, J, K, t i
	var L, h, Z, j, c, az, w, aA, aB, aC, aa, x, N, ab, ac, ad i
	var y, aD, aE, ae, aF, af, O, ag, ah, ai, P, Q, aG, z, k, d i
	var A, B, l, aj, ak, R, S, C, T, n, al, o, e, aH, D, aI i
	var aJ, aK, am, E, U, an, ao, ap, F, aL, aq, aM, ar, aN, as, V i
	var at, au, av, aw i
	ax = m.G0
	W = ax - 16
	m.G0 = W
	if l1 != 1 {
		P = 0
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		z = base.I32_div_s(aG-Q, i(80))
		k = P
		d = Q + 48
		A = z + 1
		B = P
		l = P
		for {
			if z != B {
				F = *I(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 4)))
				aL = *I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4)))
				if aL != 1 {
					V = A
				} else {
					aq = 1
					aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					if u(aq) < u(aM) {
						ar = F + aq
					} else {
						ar = A
					}
					aN = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
					if u(aN) < 2 {
						as = ar
					} else {
						as = A
					}
					V = as
				}
				if l < F {
					at = F
				} else {
					at = l
				}
				if k != 0 {
					au = k
				} else {
					au = B
				}
				if F == V {
					av = au
				} else {
					av = k
				}
				k = av
				d = d + 80
				A = V
				B = B + 1
				l = at
				continue
			}
			break
			break
		}
		aj = 0
		ak = l + 1
		R = k
		S = z
		C = aj
		T = aj
		n = ak
		for {
			if S == 0 {
				break
			}
			al = R + 1
			o = Q + R*80
			e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
			if e == T {
				U = C
				an = T
				ao = n
			} else {
				aH = base.B2i32(e == n)
				if e == n {
					D = ak
				} else {
					D = n
				}
				aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
				if aI != 1 {
					E = D
				} else {
					aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
					if 1 < u(aJ) {
						E = D
					} else {
						aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
						if u(aK) < 2 {
							E = D
						} else {
							if e < l {
								am = e + 1
							} else {
								am = 0
							}
							E = am
						}
					}
				}
				U = C + aH
				an = e
				ao = E
			}
			if al == z {
				ap = 0
			} else {
				ap = al
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4))) = U
			R = ap
			S = S + -1
			C = U
			T = an
			n = ao
			continue
			break
		}
		aw = C
	} else {
		G = 0
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		q = base.I32_div_s(ay-H, i(80))
		f = G
		b = H + 48
		r = q + 1
		s = G
		g = G
		for {
			if q != s {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				if aD != 1 {
					O = r
				} else {
					aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					if aE != 0 {
						ae = y + 1
					} else {
						ae = r
					}
					aF = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
					if aF != 0 {
						af = r
					} else {
						af = ae
					}
					O = af
				}
				if g < y {
					ag = y
				} else {
					ag = g
				}
				if f != 0 {
					ah = f
				} else {
					ah = s
				}
				if y == O {
					ai = ah
				} else {
					ai = f
				}
				f = ai
				b = b + 80
				r = O
				s = s + 1
				g = ag
				continue
			}
			break
			break
		}
		X = 0
		Y = g + 1
		J = f
		K = q
		t = X
		L = X
		h = Y
		for {
			if K == 0 {
				break
			}
			Z = J + 1
			j = H + J*80
			c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
			if c == L {
				N = t
				ab = L
				ac = h
			} else {
				az = base.B2i32(c == h)
				if c == h {
					w = Y
				} else {
					w = h
				}
				aA = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
				if aA != 1 {
					x = w
				} else {
					aB = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
					if aB != 0 {
						x = w
					} else {
						aC = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
						if aC == 0 {
							x = w
						} else {
							if c < g {
								aa = c + 1
							} else {
								aa = 0
							}
							x = aa
						}
					}
				}
				N = t + az
				ab = c
				ac = x
			}
			if Z == q {
				ad = 0
			} else {
				ad = Z
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4))) = N
			J = ad
			K = K + -1
			t = N
			L = ab
			h = ac
			continue
			break
		}
		aw = t
	}
	m.G0 = W + 16
	return aw
}
func Fn31313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, q, r, s, G, H, h, d, b, e, t, J, K, w, L, x i
	var y, j, k, z, A, N, O, l, f, c, g, B, P, Q, R, C i
	var D, n, o, E i
	F = m.G0
	q = F - 16
	m.G0 = q
	if l1 != 1 {
		z = 0
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		O = base.I32_div_s(N-A, i(80))
		l = O
		f = z
		c = A + 48
		g = z
		for {
			if l == 0 {
				break
			}
			B = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
			if B <= f {
				n = f
				o = g
			} else {
				P = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
				if P != 1 {
					n = f
					o = g
				} else {
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
					R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					C = base.B2i32(u(Q) < 2) & base.B2i32(1 < u(R))
					if C != 0 {
						D = B
					} else {
						D = f
					}
					n = D
					o = g + C
				}
			}
			l = l + -1
			f = n
			c = c + 80
			g = o
			continue
			break
		}
		E = g
	} else {
		r = 0
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		H = base.I32_div_s(G-s, i(80))
		h = H
		d = r
		b = s + 48
		e = r
		for {
			if h == 0 {
				break
			}
			t = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			if t <= d {
				j = d
				k = e
			} else {
				J = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				if J != 1 {
					j = d
					k = e
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
					w = 0
					L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					x = base.B2i32(K == w) & base.B2i32(L != w)
					if x != 0 {
						y = t
					} else {
						y = d
					}
					j = y
					k = e + x
				}
			}
			h = h + -1
			d = j
			b = b + 80
			e = k
			continue
			break
		}
		E = e
	}
	m.G0 = q + 16
	return E
}
func Fn31320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, j, k, e, l, n, b i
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
	e = l2
c:
	l = Fn31338(m, e, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	b = base.B2i32(l < 2)
a:
	return b
b:
	e = l3
	goto c
d:
	return 0
}
func Fn31385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, y, k, c, z, A, B, l, f, C, E, F, G, n, H, T i
	var g, o, b, q, r, s, U, K, L, N, t, h, O, P, Q, R i
	var w, S i
	var V, W, X, x, Y, Z, aa d
	var ab, ac, ad j
	e = (l1 - l0) >> 5
	if e < 2 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y<<5
c:
	if k < 0 {
		goto b
	}
	if e < 2 {
		goto a
	}
	z = i(u(e+-2) >> 1)
	A = c - l0
	if z < A>>5 {
		goto a
	}
	B = A >> 4
	l = B + 1
	f = l0 + l<<5
	C = B + 2
	if e <= C {
		n = f
		H = l
		goto d
	}
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	E = base.F64_gt(V, W)
	if E != 0 {
		goto e
	}
	F = l
f:
	if E != 0 {
		goto g
	}
	G = 0
h:
	n = f + G
	H = F
d:
	X = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if base.F64_gt(X, x) != 0 {
		goto a
	}
	ab = *J(p.Add(a, v(u(c))+16))
	T = *I(p.Add(a, u(c)))
	o = c
	q = n
	s = H
	g = o
	b = q
	r = s
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = U
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = ac
	K = 24
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = ad
	if z < r {
		goto j
	}
	L = 1
	N = r << (uint(L) % 32)
	t = N | L
	h = l0 + t<<5
	O = N + 2
	if e <= O {
		w = h
		S = t
		goto k
	}
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	P = base.F64_gt(Y, Z)
	if P != 0 {
		goto l
	}
	Q = t
m:
	if P != 0 {
		goto n
	}
	R = 0
o:
	w = h + R
	S = Q
k:
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	if base.F64_gt(aa, x) == 0 {
		o = b
		q = w
		s = S
		g = o
		b = q
		r = s
		goto i
	}
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = x
	*J(p.Add(a, v(u(b))+16)) = ab
	*I(p.Add(a, u(b))) = T
a:
	k = k + -1
	c = c + -32
	goto c
b:
	return
e:
	F = C
	goto f
g:
	G = 32
	goto h
l:
	Q = O
	goto m
n:
	R = 32
	goto o
}
func Fn31427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, f, g i
	c = Fn9012(m, 36)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(e)
	*I(p.Add(a, v(u(c))+20)) = c + 24
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 0
	return
}
func Fn31435(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, h, j, f, b, d, g, k, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn31411(m, e, h)
		a = m.M
		j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn31411(m, e, j)
		a = m.M
		Fn9018(m, c, 20)
		a = m.M
	}
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
	} else {
		b = f
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			if d == 0 {
				break
			}
			*I(p.Add(a, v(u(l0))+4)) = d
			b = d
			continue
			break
		}
		g = *I(p.Add(a, u(l0)))
		if b == 0 {
		} else {
			k = *I(p.Add(a, u(b)))
			Fn31411(m, g, k)
			a = m.M
			l = *I(p.Add(a, v(u(b))+4))
			Fn31411(m, g, l)
			a = m.M
			Fn9018(m, b, 20)
			a = m.M
		}
	}
	return l0
}
func Fn31470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 214748365 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(20))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 107374182 {
			e = d
		} else {
			e = 214748364
		}
		return e
	}
	Fn31474(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn31643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, C, n, E, c, e, j, s, F, G, t, J, K, w, o, x i
	var L, y, N, q, r, z, f, k, g, O, P, Q, l i
	var R, S d
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if A != 4 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if C != 4 {
		goto c
	}
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(n)
	*H(p.Add(a, v(u(c))+12)) = h(n)
	e = n
	j = l1 + 100
h:
	if e != 2 {
		goto i
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	F = i(*B(p.Add(a, v(u(c))+13)))
	if s != F {
		goto j
	}
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G == 0 {
		goto k
	}
	*I(p.Add(a, u(l5))) = 0
	t = 1
	J = i(*B(p.Add(a, v(u(c))+15)))
	if J != t {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	S = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(R, S) != 0 {
		q = t
		goto a
	}
	r = 1
e:
	m.G0 = c + 16
	if r != 0 {
		goto f
	}
l:
	return 0
f:
	return 1
c:
	z = 0
	f = l1 + 136
	k = z
	g = z
m:
	if k == 2 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+-96)), 0, 4)))
	if O != 2 {
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if P&-2 == 2 {
		l = g
		goto b
	}
	if g&1 == 0 {
		goto n
	}
	Q = Fn31676(m, l0, l1, f+-92, l4)
	a = m.M
	if Q == 0 {
		l = 1
		goto b
	}
n:
	*I(p.Add(a, u(l5))) = k
	l = 1
b:
	f = f + 104
	k = k + 1
	g = l
	goto m
d:
	r = 1
	goto e
a:
	*I(p.Add(a, u(l5))) = q
	goto d
k:
	y = 1
	N = i(*B(p.Add(a, v(u(c))+15)))
	if N != y {
		r = 0
		goto e
	}
	q = y
	goto a
j:
	q = s ^ 1
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	if w == -1 {
		goto o
	}
	o = w
p:
	x = Fn31675(m, l0, o)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(x)
	L = x & base.B2i32(o == l3)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(L)
	e = e + 1
	j = j + 104
	goto h
o:
	o = K
	goto p
g:
	if g&1 == 0 {
		goto l
	}
	goto f
	goto g
}
func Fn31769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, w, g, x, y, z, h, j, A i
	var n, o, C, q, E, F, G, H, k, r, s, J, t, K, L, N d
	var O, l d
	_, _ = w, A
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = d(0)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = *D(p.Add(a, v(u(f))+8))
	if base.F64_ne(C, q) != 0 {
		goto c
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, o) != 0 {
		k = n
		goto a
	}
c:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_ne(F, q) != 0 {
		goto d
	}
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(G, o) != 0 {
		k = n
		goto a
	}
d:
	H = Fn30740(m, c, e, f)
	a = m.M
	k = H
a:
	g = *I(p.Add(a, v(u(l2))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l2))+12))
	Fn31171(m, l2, y, l2+16)
	a = m.M
	z = 1
	*B(p.Add(a, v(u(l2))+32)) = b(z)
e:
	h = *I(p.Add(a, v(u(l2))+16))
	j = *I(p.Add(a, v(u(l1))+8))
	A = *I(p.Add(a, u(l0)))
	r = d(0)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	t = *D(p.Add(a, v(u(j))+8))
	if base.F64_ne(J, t) != 0 {
		goto f
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_eq(K, s) != 0 {
		l = r
		goto b
	}
f:
	L = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_ne(L, t) != 0 {
		goto g
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(N, s) != 0 {
		l = r
		goto b
	}
g:
	O = Fn30740(m, g, h, j)
	a = m.M
	l = O
b:
	return base.F64_gt(k, d(0)) & base.F64_gt(l, d(0))
}
func Fn31787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, d, k, l, b i
	e = Fn31622(m, l0)
	a = m.M
	f = base.I32_div_u_s(e, i(170))
	if 1 < u(f) {
		goto b
	}
	c = 0
	if l1 != 0 {
		b = c
		goto a
	}
	g = Fn31622(m, l0)
	a = m.M
	h = base.I32_div_u_s(g, i(170))
	if h == 0 {
		b = c
		goto a
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = -4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+d)), 0, 4)))
	Fn9018(m, k, 4080)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+8))
	Fn31791(m, l0, l+d)
	a = m.M
	b = 1
a:
	return b
}
func Fn31808(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = e
c:
	if b == f {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if c != g {
		goto b
	}
	d = b + 24
	*I(p.Add(a, u(l0))) = d
	b = d
	goto c
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	goto a
	goto b
}
func Fn31820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 357913942 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(12))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 178956970 {
			e = d
		} else {
			e = 357913941
		}
		return e
	}
	Fn31814(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn31900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 178956971 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(24))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 89478485 {
			e = d
		} else {
			e = 178956970
		}
		return e
	}
	Fn30479(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, C, n, E, c, e, j, s, F, G, t, J, K, w, o, x i
	var L, y, N, q, r, z, f, k, g, O, P, Q, l i
	var R, S d
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if A != 4 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if C != 4 {
		goto c
	}
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(n)
	*H(p.Add(a, v(u(c))+12)) = h(n)
	e = n
	j = l1 + 100
h:
	if e != 2 {
		goto i
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	F = i(*B(p.Add(a, v(u(c))+13)))
	if s != F {
		goto j
	}
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G == 0 {
		goto k
	}
	*I(p.Add(a, u(l5))) = 0
	t = 1
	J = i(*B(p.Add(a, v(u(c))+15)))
	if J != t {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	S = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(R, S) != 0 {
		q = t
		goto a
	}
	r = 1
e:
	m.G0 = c + 16
	if r != 0 {
		goto f
	}
l:
	return 0
f:
	return 1
c:
	z = 0
	f = l1 + 136
	k = z
	g = z
m:
	if k == 2 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+-96)), 0, 4)))
	if O != 2 {
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if P&-2 == 2 {
		l = g
		goto b
	}
	if g&1 == 0 {
		goto n
	}
	Q = Fn32085(m, l0, l1, f+-92, l4)
	a = m.M
	if Q == 0 {
		l = 1
		goto b
	}
n:
	*I(p.Add(a, u(l5))) = k
	l = 1
b:
	f = f + 104
	k = k + 1
	g = l
	goto m
d:
	r = 1
	goto e
a:
	*I(p.Add(a, u(l5))) = q
	goto d
k:
	y = 1
	N = i(*B(p.Add(a, v(u(c))+15)))
	if N != y {
		r = 0
		goto e
	}
	q = y
	goto a
j:
	q = s ^ 1
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	if w == -1 {
		goto o
	}
	o = w
p:
	x = Fn32084(m, l0, o)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(x)
	L = x & base.B2i32(o == l3)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(L)
	e = e + 1
	j = j + 104
	goto h
o:
	o = K
	goto p
g:
	if g&1 == 0 {
		goto l
	}
	goto f
	goto g
}
func Fn32137(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h i
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn32143(m, a+8, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn32144(m, a, l0)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
		g = *I(p.Add(b, u(a)))
		m.G0 = a + 16
		h = base.I32_div_u_s(g-f, i(24))
		return h
	}
a:
	return 0
}
func Fn32203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 178956971 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(24))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 89478485 {
			e = d
		} else {
			e = 178956970
		}
		return e
	}
	Fn29807(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, w, g, x, y, z, A, h, j, C i
	var n, o, E, q, F, G, H, J, k, r, s, K, t, L, N, O d
	var P, l d
	_, _ = w, C
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = d(0)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = *D(p.Add(a, v(u(f))+8))
	if base.F64_ne(E, q) != 0 {
		goto c
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(F, o) != 0 {
		k = n
		goto a
	}
c:
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_ne(G, q) != 0 {
		goto d
	}
	H = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(H, o) != 0 {
		k = n
		goto a
	}
d:
	J = Fn30740(m, c, e, f)
	a = m.M
	k = J
a:
	g = *I(p.Add(a, v(u(l2))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l2))+12))
	Fn30937(m, l2, y, l2+16)
	a = m.M
	z = 1
	*B(p.Add(a, v(u(l2))+32)) = b(z)
e:
	A = *I(p.Add(a, v(u(l2))+16))
	h = A + -24
	j = *I(p.Add(a, v(u(l1))+8))
	C = *I(p.Add(a, u(l0)))
	r = d(0)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	t = *D(p.Add(a, v(u(j))+8))
	if base.F64_ne(K, t) != 0 {
		goto f
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_eq(L, s) != 0 {
		l = r
		goto b
	}
f:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_ne(N, t) != 0 {
		goto g
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(O, s) != 0 {
		l = r
		goto b
	}
g:
	P = Fn30740(m, g, h, j)
	a = m.M
	l = P
b:
	return base.F64_gt(k, d(0)) & base.F64_gt(l, d(0))
}
func Fn32451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, w, g, x, y, z, h, j, A i
	var n, o, C, q, E, F, G, H, k, r, s, J, t, K, L, N d
	var O, l d
	_, _ = w, A
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = d(0)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = *D(p.Add(a, v(u(f))+8))
	if base.F64_ne(C, q) != 0 {
		goto c
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, o) != 0 {
		k = n
		goto a
	}
c:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_ne(F, q) != 0 {
		goto d
	}
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(G, o) != 0 {
		k = n
		goto a
	}
d:
	H = Fn30740(m, c, e, f)
	a = m.M
	k = H
a:
	g = *I(p.Add(a, v(u(l2))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l2))+12))
	Fn31171(m, l2, y, l2+16)
	a = m.M
	z = 1
	*B(p.Add(a, v(u(l2))+32)) = b(z)
e:
	h = *I(p.Add(a, v(u(l2))+16))
	j = *I(p.Add(a, v(u(l1))+8))
	A = *I(p.Add(a, u(l0)))
	r = d(0)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	t = *D(p.Add(a, v(u(j))+8))
	if base.F64_ne(J, t) != 0 {
		goto f
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_eq(K, s) != 0 {
		l = r
		goto b
	}
f:
	L = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_ne(L, t) != 0 {
		goto g
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(N, s) != 0 {
		l = r
		goto b
	}
g:
	O = Fn30740(m, g, h, j)
	a = m.M
	l = O
b:
	return base.F64_gt(k, d(0)) & base.F64_gt(l, d(0))
}
func Fn32565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, C, n, E, c, e, j, s, F, G, t, J, K, w, o, x i
	var L, y, N, q, r, z, f, k, g, O, P, Q, l i
	var R, S d
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if A != 4 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if C != 4 {
		goto c
	}
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(n)
	*H(p.Add(a, v(u(c))+12)) = h(n)
	e = n
	j = l1 + 100
h:
	if e != 2 {
		goto i
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	F = i(*B(p.Add(a, v(u(c))+13)))
	if s != F {
		goto j
	}
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G == 0 {
		goto k
	}
	*I(p.Add(a, u(l5))) = 0
	t = 1
	J = i(*B(p.Add(a, v(u(c))+15)))
	if J != t {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	S = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(R, S) != 0 {
		q = t
		goto a
	}
	r = 1
e:
	m.G0 = c + 16
	if r != 0 {
		goto f
	}
l:
	return 0
f:
	return 1
c:
	z = 0
	f = l1 + 136
	k = z
	g = z
m:
	if k == 2 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+-96)), 0, 4)))
	if O != 2 {
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if P&-2 == 2 {
		l = g
		goto b
	}
	if g&1 == 0 {
		goto n
	}
	Q = Fn32575(m, l0, l1, f+-92, l4)
	a = m.M
	if Q == 0 {
		l = 1
		goto b
	}
n:
	*I(p.Add(a, u(l5))) = k
	l = 1
b:
	f = f + 104
	k = k + 1
	g = l
	goto m
d:
	r = 1
	goto e
a:
	*I(p.Add(a, u(l5))) = q
	goto d
k:
	y = 1
	N = i(*B(p.Add(a, v(u(c))+15)))
	if N != y {
		r = 0
		goto e
	}
	q = y
	goto a
j:
	q = s ^ 1
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	if w == -1 {
		goto o
	}
	o = w
p:
	x = Fn32574(m, l0, o)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(x)
	L = x & base.B2i32(o == l3)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(L)
	e = e + 1
	j = j + 104
	goto h
o:
	o = K
	goto p
g:
	if g&1 == 0 {
		goto l
	}
	goto f
	goto g
}
func Fn32622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, j, k, e, l, n, b i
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
	e = l2
c:
	l = Fn31982(m, e, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	b = base.B2i32(l < 2)
a:
	return b
b:
	e = l3
	goto c
d:
	return 0
}
func Fn32710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, C, n, E, c, e, j, s, F, G, t, J, K, w, o, x i
	var L, y, N, q, r, z, f, k, g, O, P, Q, l i
	var R, S d
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if A != 4 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if C != 4 {
		goto c
	}
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(n)
	*H(p.Add(a, v(u(c))+12)) = h(n)
	e = n
	j = l1 + 100
h:
	if e != 2 {
		goto i
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	F = i(*B(p.Add(a, v(u(c))+13)))
	if s != F {
		goto j
	}
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G == 0 {
		goto k
	}
	*I(p.Add(a, u(l5))) = 0
	t = 1
	J = i(*B(p.Add(a, v(u(c))+15)))
	if J != t {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	S = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(R, S) != 0 {
		q = t
		goto a
	}
	r = 1
e:
	m.G0 = c + 16
	if r != 0 {
		goto f
	}
l:
	return 0
f:
	return 1
c:
	z = 0
	f = l1 + 136
	k = z
	g = z
m:
	if k == 2 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+-96)), 0, 4)))
	if O != 2 {
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if P&-2 == 2 {
		l = g
		goto b
	}
	if g&1 == 0 {
		goto n
	}
	Q = Fn32720(m, l0, l1, f+-92, l4)
	a = m.M
	if Q == 0 {
		l = 1
		goto b
	}
n:
	*I(p.Add(a, u(l5))) = k
	l = 1
b:
	f = f + 104
	k = k + 1
	g = l
	goto m
d:
	r = 1
	goto e
a:
	*I(p.Add(a, u(l5))) = q
	goto d
k:
	y = 1
	N = i(*B(p.Add(a, v(u(c))+15)))
	if N != y {
		r = 0
		goto e
	}
	q = y
	goto a
j:
	q = s ^ 1
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	if w == -1 {
		goto o
	}
	o = w
p:
	x = Fn32719(m, l0, o)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(x)
	L = x & base.B2i32(o == l3)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(L)
	e = e + 1
	j = j + 104
	goto h
o:
	o = K
	goto p
g:
	if g&1 == 0 {
		goto l
	}
	goto f
	goto g
}
func Fn32781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f i
	var g, h j
	b = l1
	c = l3
	for {
		if b == l2 {
			break
		}
		d = 16
		g = *J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = g
		e = 8
		h = *J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = h
		f = 24
		b = b + f
		c = c + f
		continue
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = l2
	return
}
func Fn32783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 178956971 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(24))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 89478485 {
			e = d
		} else {
			e = 178956970
		}
		return e
	}
	Fn30519(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn32954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+40)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+104)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn33329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, W, G, H, ay, q, f, b, r, s, g, X, Y, J, K, t i
	var L, h, Z, j, c, az, w, aA, aB, aC, aa, x, N, ab, ac, ad i
	var y, aD, aE, ae, aF, af, O, ag, ah, ai, P, Q, aG, z, k, d i
	var A, B, l, aj, ak, R, S, C, T, n, al, o, e, aH, D, aI i
	var aJ, aK, am, E, U, an, ao, ap, F, aL, aq, aM, ar, aN, as, V i
	var at, au, av, aw i
	ax = m.G0
	W = ax - 16
	m.G0 = W
	if l1 != 1 {
		P = 0
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		z = base.I32_div_s(aG-Q, i(80))
		k = P
		d = Q + 48
		A = z + 1
		B = P
		l = P
		for {
			if z != B {
				F = *I(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 4)))
				aL = *I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4)))
				if aL != 1 {
					V = A
				} else {
					aq = 1
					aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					if u(aq) < u(aM) {
						ar = F + aq
					} else {
						ar = A
					}
					aN = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
					if u(aN) < 2 {
						as = ar
					} else {
						as = A
					}
					V = as
				}
				if l < F {
					at = F
				} else {
					at = l
				}
				if k != 0 {
					au = k
				} else {
					au = B
				}
				if F == V {
					av = au
				} else {
					av = k
				}
				k = av
				d = d + 80
				A = V
				B = B + 1
				l = at
				continue
			}
			break
			break
		}
		aj = 0
		ak = l + 1
		R = k
		S = z
		C = aj
		T = aj
		n = ak
		for {
			if S == 0 {
				break
			}
			al = R + 1
			o = Q + R*80
			e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
			if e == T {
				U = C
				an = T
				ao = n
			} else {
				aH = base.B2i32(e == n)
				if e == n {
					D = ak
				} else {
					D = n
				}
				aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
				if aI != 1 {
					E = D
				} else {
					aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
					if 1 < u(aJ) {
						E = D
					} else {
						aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
						if u(aK) < 2 {
							E = D
						} else {
							if e < l {
								am = e + 1
							} else {
								am = 0
							}
							E = am
						}
					}
				}
				U = C + aH
				an = e
				ao = E
			}
			if al == z {
				ap = 0
			} else {
				ap = al
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4))) = U
			R = ap
			S = S + -1
			C = U
			T = an
			n = ao
			continue
			break
		}
		aw = C
	} else {
		G = 0
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		q = base.I32_div_s(ay-H, i(80))
		f = G
		b = H + 48
		r = q + 1
		s = G
		g = G
		for {
			if q != s {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				if aD != 1 {
					O = r
				} else {
					aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					if aE != 0 {
						ae = y + 1
					} else {
						ae = r
					}
					aF = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
					if aF != 0 {
						af = r
					} else {
						af = ae
					}
					O = af
				}
				if g < y {
					ag = y
				} else {
					ag = g
				}
				if f != 0 {
					ah = f
				} else {
					ah = s
				}
				if y == O {
					ai = ah
				} else {
					ai = f
				}
				f = ai
				b = b + 80
				r = O
				s = s + 1
				g = ag
				continue
			}
			break
			break
		}
		X = 0
		Y = g + 1
		J = f
		K = q
		t = X
		L = X
		h = Y
		for {
			if K == 0 {
				break
			}
			Z = J + 1
			j = H + J*80
			c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
			if c == L {
				N = t
				ab = L
				ac = h
			} else {
				az = base.B2i32(c == h)
				if c == h {
					w = Y
				} else {
					w = h
				}
				aA = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
				if aA != 1 {
					x = w
				} else {
					aB = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
					if aB != 0 {
						x = w
					} else {
						aC = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
						if aC == 0 {
							x = w
						} else {
							if c < g {
								aa = c + 1
							} else {
								aa = 0
							}
							x = aa
						}
					}
				}
				N = t + az
				ab = c
				ac = x
			}
			if Z == q {
				ad = 0
			} else {
				ad = Z
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4))) = N
			J = ad
			K = K + -1
			t = N
			L = ab
			h = ac
			continue
			break
		}
		aw = t
	}
	m.G0 = W + 16
	return aw
}
func Fn33330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, q, r, s, G, H, h, d, b, e, t, J, K, w, L, x i
	var y, j, k, z, A, N, O, l, f, c, g, B, P, Q, R, C i
	var D, n, o, E i
	F = m.G0
	q = F - 16
	m.G0 = q
	if l1 != 1 {
		z = 0
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		O = base.I32_div_s(N-A, i(80))
		l = O
		f = z
		c = A + 48
		g = z
		for {
			if l == 0 {
				break
			}
			B = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
			if B <= f {
				n = f
				o = g
			} else {
				P = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
				if P != 1 {
					n = f
					o = g
				} else {
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
					R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					C = base.B2i32(u(Q) < 2) & base.B2i32(1 < u(R))
					if C != 0 {
						D = B
					} else {
						D = f
					}
					n = D
					o = g + C
				}
			}
			l = l + -1
			f = n
			c = c + 80
			g = o
			continue
			break
		}
		E = g
	} else {
		r = 0
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		H = base.I32_div_s(G-s, i(80))
		h = H
		d = r
		b = s + 48
		e = r
		for {
			if h == 0 {
				break
			}
			t = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			if t <= d {
				j = d
				k = e
			} else {
				J = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				if J != 1 {
					j = d
					k = e
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
					w = 0
					L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					x = base.B2i32(K == w) & base.B2i32(L != w)
					if x != 0 {
						y = t
					} else {
						y = d
					}
					j = y
					k = e + x
				}
			}
			h = h + -1
			d = j
			b = b + 80
			e = k
			continue
			break
		}
		E = e
	}
	m.G0 = q + 16
	return E
}
func Fn33335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, j, k, e, l, n, b i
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
	e = l2
c:
	l = Fn33336(m, e, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	b = base.B2i32(l < 2)
a:
	return b
b:
	e = l3
	goto c
d:
	return 0
}
func Fn33370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, y, k, c, z, A, B, l, f, C, E, F, G, n, H, T i
	var g, o, b, q, r, s, U, K, L, N, t, h, O, P, Q, R i
	var w, S i
	var V, W, X, x, Y, Z, aa d
	var ab, ac, ad j
	e = (l1 - l0) >> 5
	if e < 2 {
		goto b
	}
	y = i(u(e+-2) >> 1)
	k = y
	c = l0 + y<<5
c:
	if k < 0 {
		goto b
	}
	if e < 2 {
		goto a
	}
	z = i(u(e+-2) >> 1)
	A = c - l0
	if z < A>>5 {
		goto a
	}
	B = A >> 4
	l = B + 1
	f = l0 + l<<5
	C = B + 2
	if e <= C {
		n = f
		H = l
		goto d
	}
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	E = base.F64_gt(V, W)
	if E != 0 {
		goto e
	}
	F = l
f:
	if E != 0 {
		goto g
	}
	G = 0
h:
	n = f + G
	H = F
d:
	X = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if base.F64_gt(X, x) != 0 {
		goto a
	}
	ab = *J(p.Add(a, v(u(c))+16))
	T = *I(p.Add(a, u(c)))
	o = c
	q = n
	s = H
	g = o
	b = q
	r = s
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = U
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = ac
	K = 24
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 8))) = ad
	if z < r {
		goto j
	}
	L = 1
	N = r << (uint(L) % 32)
	t = N | L
	h = l0 + t<<5
	O = N + 2
	if e <= O {
		w = h
		S = t
		goto k
	}
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	P = base.F64_gt(Y, Z)
	if P != 0 {
		goto l
	}
	Q = t
m:
	if P != 0 {
		goto n
	}
	R = 0
o:
	w = h + R
	S = Q
k:
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	if base.F64_gt(aa, x) == 0 {
		o = b
		q = w
		s = S
		g = o
		b = q
		r = s
		goto i
	}
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = x
	*J(p.Add(a, v(u(b))+16)) = ab
	*I(p.Add(a, u(b))) = T
a:
	k = k + -1
	c = c + -32
	goto c
b:
	return
e:
	F = C
	goto f
g:
	G = 32
	goto h
l:
	Q = O
	goto m
n:
	R = 32
	goto o
}
func Fn33411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 214748365 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(20))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 107374182 {
			e = d
		} else {
			e = 214748364
		}
		return e
	}
	Fn33415(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn33578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, C, n, E, c, e, j, s, F, G, t, J, K, w, o, x i
	var L, y, N, q, r, z, f, k, g, O, P, Q, l i
	var R, S d
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if A != 4 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if C != 4 {
		goto c
	}
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(n)
	*H(p.Add(a, v(u(c))+12)) = h(n)
	e = n
	j = l1 + 100
h:
	if e != 2 {
		goto i
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	F = i(*B(p.Add(a, v(u(c))+13)))
	if s != F {
		goto j
	}
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G == 0 {
		goto k
	}
	*I(p.Add(a, u(l5))) = 0
	t = 1
	J = i(*B(p.Add(a, v(u(c))+15)))
	if J != t {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	S = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(R, S) != 0 {
		q = t
		goto a
	}
	r = 1
e:
	m.G0 = c + 16
	if r != 0 {
		goto f
	}
l:
	return 0
f:
	return 1
c:
	z = 0
	f = l1 + 136
	k = z
	g = z
m:
	if k == 2 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+-96)), 0, 4)))
	if O != 2 {
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if P&-2 == 2 {
		l = g
		goto b
	}
	if g&1 == 0 {
		goto n
	}
	Q = Fn33611(m, l0, l1, f+-92, l4)
	a = m.M
	if Q == 0 {
		l = 1
		goto b
	}
n:
	*I(p.Add(a, u(l5))) = k
	l = 1
b:
	f = f + 104
	k = k + 1
	g = l
	goto m
d:
	r = 1
	goto e
a:
	*I(p.Add(a, u(l5))) = q
	goto d
k:
	y = 1
	N = i(*B(p.Add(a, v(u(c))+15)))
	if N != y {
		r = 0
		goto e
	}
	q = y
	goto a
j:
	q = s ^ 1
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	if w == -1 {
		goto o
	}
	o = w
p:
	x = Fn33610(m, l0, o)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(x)
	L = x & base.B2i32(o == l3)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(L)
	e = e + 1
	j = j + 104
	goto h
o:
	o = K
	goto p
g:
	if g&1 == 0 {
		goto l
	}
	goto f
	goto g
}
func Fn33702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, d, k, l, b i
	e = Fn33557(m, l0)
	a = m.M
	f = base.I32_div_u_s(e, i(170))
	if 1 < u(f) {
		goto b
	}
	c = 0
	if l1 != 0 {
		b = c
		goto a
	}
	g = Fn33557(m, l0)
	a = m.M
	h = base.I32_div_u_s(g, i(170))
	if h == 0 {
		b = c
		goto a
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = -4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+d)), 0, 4)))
	Fn9018(m, k, 4080)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+8))
	Fn33706(m, l0, l+d)
	a = m.M
	b = 1
a:
	return b
}
func Fn33719(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = e
c:
	if b == f {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if c != g {
		goto b
	}
	d = b + 24
	*I(p.Add(a, u(l0))) = d
	b = d
	goto c
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	goto a
	goto b
}
func Fn33735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, d, j, b, k, e, l, f, n, c, o, q i
	_, _ = k, o
	g = Fn9478(m, l1)
	a = m.M
	h = Fn9478(m, l2)
	a = m.M
	d = 0
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	k = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	e = l0
c:
	l = *I(p.Add(a, v(u(l0))+4))
	if b < 0 {
		goto d
	}
	f = b
e:
	n = Fn9478(m, l1)
	a = m.M
	c = Fn33742(m, e, f, l1, d, n)
	a = m.M
	if c == -1 {
		goto f
	}
	o = Fn7945(m, l0, c, g, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	d = c + h
	goto a
f:
	return
b:
	e = j
	goto c
d:
	f = l
	goto e
g:
	return
}
func Fn33861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 178956971 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(24))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 89478485 {
			e = d
		} else {
			e = 178956970
		}
		return e
	}
	Fn30532(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, C, n, E, c, e, j, s, F, G, t, J, K, w, o, x i
	var L, y, N, q, r, z, f, k, g, O, P, Q, l i
	var R, S d
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if A != 4 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if C != 4 {
		goto c
	}
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(n)
	*H(p.Add(a, v(u(c))+12)) = h(n)
	e = n
	j = l1 + 100
h:
	if e != 2 {
		goto i
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	F = i(*B(p.Add(a, v(u(c))+13)))
	if s != F {
		goto j
	}
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G == 0 {
		goto k
	}
	*I(p.Add(a, u(l5))) = 0
	t = 1
	J = i(*B(p.Add(a, v(u(c))+15)))
	if J != t {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	S = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(R, S) != 0 {
		q = t
		goto a
	}
	r = 1
e:
	m.G0 = c + 16
	if r != 0 {
		goto f
	}
l:
	return 0
f:
	return 1
c:
	z = 0
	f = l1 + 136
	k = z
	g = z
m:
	if k == 2 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+-96)), 0, 4)))
	if O != 2 {
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if P&-2 == 2 {
		l = g
		goto b
	}
	if g&1 == 0 {
		goto n
	}
	Q = Fn34035(m, l0, l1, f+-92, l4)
	a = m.M
	if Q == 0 {
		l = 1
		goto b
	}
n:
	*I(p.Add(a, u(l5))) = k
	l = 1
b:
	f = f + 104
	k = k + 1
	g = l
	goto m
d:
	r = 1
	goto e
a:
	*I(p.Add(a, u(l5))) = q
	goto d
k:
	y = 1
	N = i(*B(p.Add(a, v(u(c))+15)))
	if N != y {
		r = 0
		goto e
	}
	q = y
	goto a
j:
	q = s ^ 1
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	if w == -1 {
		goto o
	}
	o = w
p:
	x = Fn34034(m, l0, o)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(x)
	L = x & base.B2i32(o == l3)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(L)
	e = e + 1
	j = j + 104
	goto h
o:
	o = K
	goto p
g:
	if g&1 == 0 {
		goto l
	}
	goto f
	goto g
}
func Fn34087(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h i
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn34093(m, a+8, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn34094(m, a, l0)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
		g = *I(p.Add(b, u(a)))
		m.G0 = a + 16
		h = base.I32_div_u_s(g-f, i(24))
		return h
	}
a:
	return 0
}
func Fn34162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 178956971 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(24))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 89478485 {
			e = d
		} else {
			e = 178956970
		}
		return e
	}
	Fn30386(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, C, n, E, c, e, j, s, F, G, t, J, K, w, o, x i
	var L, y, N, q, r, z, f, k, g, O, P, Q, l i
	var R, S d
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if A != 4 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if C != 4 {
		goto c
	}
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(n)
	*H(p.Add(a, v(u(c))+12)) = h(n)
	e = n
	j = l1 + 100
h:
	if e != 2 {
		goto i
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	F = i(*B(p.Add(a, v(u(c))+13)))
	if s != F {
		goto j
	}
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G == 0 {
		goto k
	}
	*I(p.Add(a, u(l5))) = 0
	t = 1
	J = i(*B(p.Add(a, v(u(c))+15)))
	if J != t {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	S = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(R, S) != 0 {
		q = t
		goto a
	}
	r = 1
e:
	m.G0 = c + 16
	if r != 0 {
		goto f
	}
l:
	return 0
f:
	return 1
c:
	z = 0
	f = l1 + 136
	k = z
	g = z
m:
	if k == 2 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+-96)), 0, 4)))
	if O != 2 {
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if P&-2 == 2 {
		l = g
		goto b
	}
	if g&1 == 0 {
		goto n
	}
	Q = Fn34559(m, l0, l1, f+-92, l4)
	a = m.M
	if Q == 0 {
		l = 1
		goto b
	}
n:
	*I(p.Add(a, u(l5))) = k
	l = 1
b:
	f = f + 104
	k = k + 1
	g = l
	goto m
d:
	r = 1
	goto e
a:
	*I(p.Add(a, u(l5))) = q
	goto d
k:
	y = 1
	N = i(*B(p.Add(a, v(u(c))+15)))
	if N != y {
		r = 0
		goto e
	}
	q = y
	goto a
j:
	q = s ^ 1
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	if w == -1 {
		goto o
	}
	o = w
p:
	x = Fn34558(m, l0, o)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(x)
	L = x & base.B2i32(o == l3)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(L)
	e = e + 1
	j = j + 104
	goto h
o:
	o = K
	goto p
g:
	if g&1 == 0 {
		goto l
	}
	goto f
	goto g
}
func Fn34606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, j, k, e, l, n, b i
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
	e = l2
c:
	l = Fn33932(m, e, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	b = base.B2i32(l < 2)
a:
	return b
b:
	e = l3
	goto c
d:
	return 0
}
func Fn34694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, C, n, E, c, e, j, s, F, G, t, J, K, w, o, x i
	var L, y, N, q, r, z, f, k, g, O, P, Q, l i
	var R, S d
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if A != 4 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if C != 4 {
		goto c
	}
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(n)
	*H(p.Add(a, v(u(c))+12)) = h(n)
	e = n
	j = l1 + 100
h:
	if e != 2 {
		goto i
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	F = i(*B(p.Add(a, v(u(c))+13)))
	if s != F {
		goto j
	}
	G = i(*B(p.Add(a, v(u(c))+14)))
	if G == 0 {
		goto k
	}
	*I(p.Add(a, u(l5))) = 0
	t = 1
	J = i(*B(p.Add(a, v(u(c))+15)))
	if J != t {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	S = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(R, S) != 0 {
		q = t
		goto a
	}
	r = 1
e:
	m.G0 = c + 16
	if r != 0 {
		goto f
	}
l:
	return 0
f:
	return 1
c:
	z = 0
	f = l1 + 136
	k = z
	g = z
m:
	if k == 2 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f+-96)), 0, 4)))
	if O != 2 {
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if P&-2 == 2 {
		l = g
		goto b
	}
	if g&1 == 0 {
		goto n
	}
	Q = Fn34704(m, l0, l1, f+-92, l4)
	a = m.M
	if Q == 0 {
		l = 1
		goto b
	}
n:
	*I(p.Add(a, u(l5))) = k
	l = 1
b:
	f = f + 104
	k = k + 1
	g = l
	goto m
d:
	r = 1
	goto e
a:
	*I(p.Add(a, u(l5))) = q
	goto d
k:
	y = 1
	N = i(*B(p.Add(a, v(u(c))+15)))
	if N != y {
		r = 0
		goto e
	}
	q = y
	goto a
j:
	q = s ^ 1
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4)))
	if w == -1 {
		goto o
	}
	o = w
p:
	x = Fn34703(m, l0, o)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(x)
	L = x & base.B2i32(o == l3)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(L)
	e = e + 1
	j = j + 104
	goto h
o:
	o = K
	goto p
g:
	if g&1 == 0 {
		goto l
	}
	goto f
	goto g
}
func Fn34809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 214748365 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(20))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 107374182 {
			e = d
		} else {
			e = 214748364
		}
		return e
	}
	Fn32334(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn34819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 214748365 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(20))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 107374182 {
			e = d
		} else {
			e = 214748364
		}
		return e
	}
	Fn34322(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn35134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f i
	var g, h j
	b = l1
	c = l3
	for {
		if b == l2 {
			break
		}
		d = 16
		g = *J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = g
		e = 8
		h = *J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = h
		f = 24
		b = b + f
		c = c + f
		continue
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = l2
	return
}
func Fn35136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f i
	var g, h j
	b = l1
	c = l3
	for {
		if b == l2 {
			break
		}
		d = 16
		g = *J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = g
		e = 8
		h = *J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = h
		f = 24
		b = b + f
		c = c + f
		continue
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = l2
	return
}
func Fn35167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e i
	var f, g, h, k j
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if d != 1 {
		Fn35163(m, l1)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return
		}
		return
	}
	f = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = f
	b = 24
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8))) = g
	h = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = h
	c = 48
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = k
	return
}
func Fn35274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, c, f, b, g, h, j i
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 4708583521799411664
	*J(p.Add(a, u(c))) = 4708606483430899712
	f = m.G0
	b = f - d
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = l0
	j = Fn35722(m, h, g, b, b+15)
	a = m.M
	m.G0 = b + d
	m.G0 = c + 16
	return j
}
func Fn35288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, c, f, b, g, h, j i
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 4708583521799411664
	*J(p.Add(a, u(c))) = 4708606483430899712
	f = m.G0
	b = f - d
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = l1
	j = Fn35722(m, h, g, b, b+15)
	a = m.M
	m.G0 = b + d
	m.G0 = c + 16
	return j
}
func Fn35290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	d = Fn35983(m, l0, l1, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn35425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn35467(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h i
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn35471(m, a+8, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn35472(m, a, l0)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
		g = *I(p.Add(b, u(a)))
		m.G0 = a + 16
		h = base.I32_div_u_s(g-f, i(24))
		return h
	}
a:
	return 0
}
func Fn35599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, w, g, x, y, z, A, h, j, C i
	var n, o, E, q, F, G, H, J, k, r, s, K, t, L, N, O d
	var P, l d
	_, _ = w, C
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = d(0)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = *D(p.Add(a, v(u(f))+8))
	if base.F64_ne(E, q) != 0 {
		goto c
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(F, o) != 0 {
		k = n
		goto a
	}
c:
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_ne(G, q) != 0 {
		goto d
	}
	H = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(H, o) != 0 {
		k = n
		goto a
	}
d:
	J = Fn30740(m, c, e, f)
	a = m.M
	k = J
a:
	g = *I(p.Add(a, v(u(l2))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l2))+12))
	Fn35446(m, l2, y, l2+16)
	a = m.M
	z = 1
	*B(p.Add(a, v(u(l2))+32)) = b(z)
e:
	A = *I(p.Add(a, v(u(l2))+16))
	h = A + -24
	j = *I(p.Add(a, v(u(l1))+8))
	C = *I(p.Add(a, u(l0)))
	r = d(0)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	t = *D(p.Add(a, v(u(j))+8))
	if base.F64_ne(K, t) != 0 {
		goto f
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_eq(L, s) != 0 {
		l = r
		goto b
	}
f:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_ne(N, t) != 0 {
		goto g
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(O, s) != 0 {
		l = r
		goto b
	}
g:
	P = Fn30740(m, g, h, j)
	a = m.M
	l = P
b:
	return base.F64_gt(k, d(0)) & base.F64_gt(l, d(0))
}
func Fn35818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn35841(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h i
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn35845(m, a+8, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn35846(m, a, l0)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
		g = *I(p.Add(b, u(a)))
		m.G0 = a + 16
		h = base.I32_div_u_s(g-f, i(24))
		return h
	}
a:
	return 0
}
func Fn36083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	Fn36356(m, l0, l1, l2, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn36084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	Fn36358(m, l0, l1, l2, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn36095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, W, G, H, ay, q, f, b, r, s, g, X, Y, J, K, t i
	var L, h, Z, j, c, az, w, aA, aB, aC, aa, x, N, ab, ac, ad i
	var y, aD, aE, ae, aF, af, O, ag, ah, ai, P, Q, aG, z, k, d i
	var A, B, l, aj, ak, R, S, C, T, n, al, o, e, aH, D, aI i
	var aJ, aK, am, E, U, an, ao, ap, F, aL, aq, aM, ar, aN, as, V i
	var at, au, av, aw i
	ax = m.G0
	W = ax - 16
	m.G0 = W
	if l1 != 1 {
		P = 0
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		z = base.I32_div_s(aG-Q, i(80))
		k = P
		d = Q + 48
		A = z + 1
		B = P
		l = P
		for {
			if z != B {
				F = *I(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 4)))
				aL = *I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4)))
				if aL != 1 {
					V = A
				} else {
					aq = 1
					aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					if u(aq) < u(aM) {
						ar = F + aq
					} else {
						ar = A
					}
					aN = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
					if u(aN) < 2 {
						as = ar
					} else {
						as = A
					}
					V = as
				}
				if l < F {
					at = F
				} else {
					at = l
				}
				if k != 0 {
					au = k
				} else {
					au = B
				}
				if F == V {
					av = au
				} else {
					av = k
				}
				k = av
				d = d + 80
				A = V
				B = B + 1
				l = at
				continue
			}
			break
			break
		}
		aj = 0
		ak = l + 1
		R = k
		S = z
		C = aj
		T = aj
		n = ak
		for {
			if S == 0 {
				break
			}
			al = R + 1
			o = Q + R*80
			e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
			if e == T {
				U = C
				an = T
				ao = n
			} else {
				aH = base.B2i32(e == n)
				if e == n {
					D = ak
				} else {
					D = n
				}
				aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
				if aI != 1 {
					E = D
				} else {
					aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
					if 1 < u(aJ) {
						E = D
					} else {
						aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
						if u(aK) < 2 {
							E = D
						} else {
							if e < l {
								am = e + 1
							} else {
								am = 0
							}
							E = am
						}
					}
				}
				U = C + aH
				an = e
				ao = E
			}
			if al == z {
				ap = 0
			} else {
				ap = al
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4))) = U
			R = ap
			S = S + -1
			C = U
			T = an
			n = ao
			continue
			break
		}
		aw = C
	} else {
		G = 0
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		q = base.I32_div_s(ay-H, i(80))
		f = G
		b = H + 48
		r = q + 1
		s = G
		g = G
		for {
			if q != s {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				if aD != 1 {
					O = r
				} else {
					aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					if aE != 0 {
						ae = y + 1
					} else {
						ae = r
					}
					aF = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
					if aF != 0 {
						af = r
					} else {
						af = ae
					}
					O = af
				}
				if g < y {
					ag = y
				} else {
					ag = g
				}
				if f != 0 {
					ah = f
				} else {
					ah = s
				}
				if y == O {
					ai = ah
				} else {
					ai = f
				}
				f = ai
				b = b + 80
				r = O
				s = s + 1
				g = ag
				continue
			}
			break
			break
		}
		X = 0
		Y = g + 1
		J = f
		K = q
		t = X
		L = X
		h = Y
		for {
			if K == 0 {
				break
			}
			Z = J + 1
			j = H + J*80
			c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
			if c == L {
				N = t
				ab = L
				ac = h
			} else {
				az = base.B2i32(c == h)
				if c == h {
					w = Y
				} else {
					w = h
				}
				aA = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
				if aA != 1 {
					x = w
				} else {
					aB = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
					if aB != 0 {
						x = w
					} else {
						aC = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
						if aC == 0 {
							x = w
						} else {
							if c < g {
								aa = c + 1
							} else {
								aa = 0
							}
							x = aa
						}
					}
				}
				N = t + az
				ab = c
				ac = x
			}
			if Z == q {
				ad = 0
			} else {
				ad = Z
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4))) = N
			J = ad
			K = K + -1
			t = N
			L = ab
			h = ac
			continue
			break
		}
		aw = t
	}
	m.G0 = W + 16
	return aw
}
func Fn36096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, q, r, s, G, H, h, d, b, e, t, J, K, w, L, x i
	var y, j, k, z, A, N, O, l, f, c, g, B, P, Q, R, C i
	var D, n, o, E i
	F = m.G0
	q = F - 16
	m.G0 = q
	if l1 != 1 {
		z = 0
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		O = base.I32_div_s(N-A, i(80))
		l = O
		f = z
		c = A + 48
		g = z
		for {
			if l == 0 {
				break
			}
			B = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
			if B <= f {
				n = f
				o = g
			} else {
				P = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
				if P != 1 {
					n = f
					o = g
				} else {
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
					R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					C = base.B2i32(u(Q) < 2) & base.B2i32(1 < u(R))
					if C != 0 {
						D = B
					} else {
						D = f
					}
					n = D
					o = g + C
				}
			}
			l = l + -1
			f = n
			c = c + 80
			g = o
			continue
			break
		}
		E = g
	} else {
		r = 0
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		H = base.I32_div_s(G-s, i(80))
		h = H
		d = r
		b = s + 48
		e = r
		for {
			if h == 0 {
				break
			}
			t = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			if t <= d {
				j = d
				k = e
			} else {
				J = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				if J != 1 {
					j = d
					k = e
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
					w = 0
					L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					x = base.B2i32(K == w) & base.B2i32(L != w)
					if x != 0 {
						y = t
					} else {
						y = d
					}
					j = y
					k = e + x
				}
			}
			h = h + -1
			d = j
			b = b + 80
			e = k
			continue
			break
		}
		E = e
	}
	m.G0 = q + 16
	return E
}
func Fn36105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	Fn36489(m, l0, l1, l2, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn36142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, W, G, H, ay, q, f, b, r, s, g, X, Y, J, K, t i
	var L, h, Z, j, c, az, w, aA, aB, aC, aa, x, N, ab, ac, ad i
	var y, aD, aE, ae, aF, af, O, ag, ah, ai, P, Q, aG, z, k, d i
	var A, B, l, aj, ak, R, S, C, T, n, al, o, e, aH, D, aI i
	var aJ, aK, am, E, U, an, ao, ap, F, aL, aq, aM, ar, aN, as, V i
	var at, au, av, aw i
	ax = m.G0
	W = ax - 16
	m.G0 = W
	if l1 != 1 {
		P = 0
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		z = base.I32_div_s(aG-Q, i(80))
		k = P
		d = Q + 48
		A = z + 1
		B = P
		l = P
		for {
			if z != B {
				F = *I(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 4)))
				aL = *I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4)))
				if aL != 1 {
					V = A
				} else {
					aq = 1
					aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					if u(aq) < u(aM) {
						ar = F + aq
					} else {
						ar = A
					}
					aN = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
					if u(aN) < 2 {
						as = ar
					} else {
						as = A
					}
					V = as
				}
				if l < F {
					at = F
				} else {
					at = l
				}
				if k != 0 {
					au = k
				} else {
					au = B
				}
				if F == V {
					av = au
				} else {
					av = k
				}
				k = av
				d = d + 80
				A = V
				B = B + 1
				l = at
				continue
			}
			break
			break
		}
		aj = 0
		ak = l + 1
		R = k
		S = z
		C = aj
		T = aj
		n = ak
		for {
			if S == 0 {
				break
			}
			al = R + 1
			o = Q + R*80
			e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
			if e == T {
				U = C
				an = T
				ao = n
			} else {
				aH = base.B2i32(e == n)
				if e == n {
					D = ak
				} else {
					D = n
				}
				aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
				if aI != 1 {
					E = D
				} else {
					aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
					if 1 < u(aJ) {
						E = D
					} else {
						aK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
						if u(aK) < 2 {
							E = D
						} else {
							if e < l {
								am = e + 1
							} else {
								am = 0
							}
							E = am
						}
					}
				}
				U = C + aH
				an = e
				ao = E
			}
			if al == z {
				ap = 0
			} else {
				ap = al
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4))) = U
			R = ap
			S = S + -1
			C = U
			T = an
			n = ao
			continue
			break
		}
		aw = C
	} else {
		G = 0
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		q = base.I32_div_s(ay-H, i(80))
		f = G
		b = H + 48
		r = q + 1
		s = G
		g = G
		for {
			if q != s {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				if aD != 1 {
					O = r
				} else {
					aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					if aE != 0 {
						ae = y + 1
					} else {
						ae = r
					}
					aF = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
					if aF != 0 {
						af = r
					} else {
						af = ae
					}
					O = af
				}
				if g < y {
					ag = y
				} else {
					ag = g
				}
				if f != 0 {
					ah = f
				} else {
					ah = s
				}
				if y == O {
					ai = ah
				} else {
					ai = f
				}
				f = ai
				b = b + 80
				r = O
				s = s + 1
				g = ag
				continue
			}
			break
			break
		}
		X = 0
		Y = g + 1
		J = f
		K = q
		t = X
		L = X
		h = Y
		for {
			if K == 0 {
				break
			}
			Z = J + 1
			j = H + J*80
			c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
			if c == L {
				N = t
				ab = L
				ac = h
			} else {
				az = base.B2i32(c == h)
				if c == h {
					w = Y
				} else {
					w = h
				}
				aA = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
				if aA != 1 {
					x = w
				} else {
					aB = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
					if aB != 0 {
						x = w
					} else {
						aC = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
						if aC == 0 {
							x = w
						} else {
							if c < g {
								aa = c + 1
							} else {
								aa = 0
							}
							x = aa
						}
					}
				}
				N = t + az
				ab = c
				ac = x
			}
			if Z == q {
				ad = 0
			} else {
				ad = Z
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4))) = N
			J = ad
			K = K + -1
			t = N
			L = ab
			h = ac
			continue
			break
		}
		aw = t
	}
	m.G0 = W + 16
	return aw
}
func Fn36143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, q, r, s, G, H, h, d, b, e, t, J, K, w, L, x i
	var y, j, k, z, A, N, O, l, f, c, g, B, P, Q, R, C i
	var D, n, o, E i
	F = m.G0
	q = F - 16
	m.G0 = q
	if l1 != 1 {
		z = 0
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		O = base.I32_div_s(N-A, i(80))
		l = O
		f = z
		c = A + 48
		g = z
		for {
			if l == 0 {
				break
			}
			B = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
			if B <= f {
				n = f
				o = g
			} else {
				P = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
				if P != 1 {
					n = f
					o = g
				} else {
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
					R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					C = base.B2i32(u(Q) < 2) & base.B2i32(1 < u(R))
					if C != 0 {
						D = B
					} else {
						D = f
					}
					n = D
					o = g + C
				}
			}
			l = l + -1
			f = n
			c = c + 80
			g = o
			continue
			break
		}
		E = g
	} else {
		r = 0
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		H = base.I32_div_s(G-s, i(80))
		h = H
		d = r
		b = s + 48
		e = r
		for {
			if h == 0 {
				break
			}
			t = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			if t <= d {
				j = d
				k = e
			} else {
				J = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				if J != 1 {
					j = d
					k = e
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
					w = 0
					L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					x = base.B2i32(K == w) & base.B2i32(L != w)
					if x != 0 {
						y = t
					} else {
						y = d
					}
					j = y
					k = e + x
				}
			}
			h = h + -1
			d = j
			b = b + 80
			e = k
			continue
			break
		}
		E = e
	}
	m.G0 = q + 16
	return E
}
func Fn36693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, g, h, j i
	d = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(d)
	e = *I(p.Add(a, v(u(l0))+44))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	c = f * l1
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			j = 251
			*B(p.Add(a, v(u(l0))+98)) = b(j)
			return
		}
		h = 250
		*B(p.Add(a, v(u(l0))+98)) = b(h)
		return
	}
	g = 15
	*B(p.Add(a, v(u(l0))+98)) = b(g)
	return
}
func Fn37015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l, n, o, q, r, s, t, w j
	var f, b, c, g, d, e i
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = k
	l = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l0))+8)) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = n
	f = 32
	b = l0 + f
	c = l1 + f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	r = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(b))+8)) = r
	g = 56
	d = l0 + g
	e = l1 + g
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = t
	w = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, v(u(d))+8)) = w
	return l0
}
func Fn37020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l3
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	Fn37021(m, l0+4, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn37022(m, l0+16, a+8)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn37027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l3
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	Fn37021(m, l0+4, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn37022(m, l0+16, a+8)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn37030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l3
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	Fn37021(m, l0+4, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn37022(m, l0+16, a+8)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn37591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, n, e, c, j, k, o, b, q, r, l, g i
	var s, t d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	n = base.I32_div_s(f-h, i(24))
	if u(n) < 2 {
		g = 0
		goto a
	}
	e = h
b:
	c = e + 24
	j = base.B2i32(c != f)
	if c == f {
		g = j
		goto a
	}
	k = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, u(b))) = t
	q = Fn29370(m, b+8, b)
	a = m.M
	if q == k {
		l = k
		goto c
	}
	r = Fn37154(m, e, c)
	a = m.M
	l = r
c:
	m.G0 = b + 16
	if l == 0 {
		e = c
		goto b
	}
	g = j
a:
	return g
}
func Fn37618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, w, g, x, y, z, h, j, A i
	var n, o, C, q, E, F, G, H, k, r, s, J, t, K, L, N d
	var O, l d
	_, _ = w, A
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = d(0)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = *D(p.Add(a, v(u(f))+8))
	if base.F64_ne(C, q) != 0 {
		goto c
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_eq(E, o) != 0 {
		k = n
		goto a
	}
c:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_ne(F, q) != 0 {
		goto d
	}
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_eq(G, o) != 0 {
		k = n
		goto a
	}
d:
	H = Fn30740(m, c, e, f)
	a = m.M
	k = H
a:
	g = *I(p.Add(a, v(u(l2))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l2))+12))
	Fn30936(m, l2, y, l2+16)
	a = m.M
	z = 1
	*B(p.Add(a, v(u(l2))+32)) = b(z)
e:
	h = *I(p.Add(a, v(u(l2))+16))
	j = *I(p.Add(a, v(u(l1))+8))
	A = *I(p.Add(a, u(l0)))
	r = d(0)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	t = *D(p.Add(a, v(u(j))+8))
	if base.F64_ne(J, t) != 0 {
		goto f
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_eq(K, s) != 0 {
		l = r
		goto b
	}
f:
	L = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_ne(L, t) != 0 {
		goto g
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(N, s) != 0 {
		l = r
		goto b
	}
g:
	O = Fn30740(m, g, h, j)
	a = m.M
	l = O
b:
	return base.F64_gt(k, d(0)) & base.F64_gt(l, d(0))
}
func Fn37623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, f, l, n, c, g, o, d, b, h, q, e, j i
	k = m.G0
	f = k - 16
	m.G0 = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l != n {
		goto b
	}
	j = 0
c:
	m.G0 = f + 16
	return j
b:
	c = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, v(u(l0))+4))
	o = base.I32_div_s(c-g, i(24))
	if u(o) < 2 {
		e = 0
		goto a
	}
	d = g
d:
	b = d + 24
	h = base.B2i32(b != c)
	if b == c {
		e = h
		goto a
	}
	q = Fn37152(m, d, b)
	a = m.M
	if q == 0 {
		d = b
		goto d
	}
	e = h
a:
	j = e ^ 1
	goto c
}
func Fn37625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, n, e, c, j, k, o, b, q, r, l, g i
	var s, t d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	n = base.I32_div_s(f-h, i(24))
	if u(n) < 2 {
		g = 0
		goto a
	}
	e = h
b:
	c = e + 24
	j = base.B2i32(c != f)
	if c == f {
		g = j
		goto a
	}
	k = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, u(b))) = t
	q = Fn29370(m, b+8, b)
	a = m.M
	if q == k {
		l = k
		goto c
	}
	r = Fn37154(m, e, c)
	a = m.M
	l = r
c:
	m.G0 = b + 16
	if l == 0 {
		e = c
		goto b
	}
	g = j
a:
	return g
}
func Fn37631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, n, e, c, j, k, o, b, q, r, l, g i
	var s, t d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	n = base.I32_div_s(f-h, i(24))
	if u(n) < 2 {
		g = 0
		goto a
	}
	e = h
b:
	c = e + 24
	j = base.B2i32(c != f)
	if c == f {
		g = j
		goto a
	}
	k = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, u(b))) = t
	q = Fn29370(m, b+8, b)
	a = m.M
	if q == k {
		l = k
		goto c
	}
	r = Fn37154(m, e, c)
	a = m.M
	l = r
c:
	m.G0 = b + 16
	if l == 0 {
		e = c
		goto b
	}
	g = j
a:
	return g
}
func Fn37666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, f, h, c, a, g, j, k, d i
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(e, v(u(l0))+4))
	h = base.I32_div_s(b-f, i(24))
	if u(h) < 2 {
		d = 0
		goto a
	}
	c = f
b:
	a = c + 24
	g = base.B2i32(a != b)
	if a == b {
		d = g
		goto a
	}
	j = Fn37373(m, c, a)
	e = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		c = a
		goto b
	}
	d = g
a:
	return d
c:
	return 0
}
func Fn37697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != f {
		goto a
	}
	c = 0
b:
	m.G0 = a + 16
	return c
a:
	g = Fn37699(m, l0, a+15, l1)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = g ^ 1
		goto b
	}
	return 0
}
func Fn37699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, f, h, c, a, g, j, k, d i
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(e, v(u(l0))+4))
	h = base.I32_div_s(b-f, i(24))
	if u(h) < 2 {
		d = 0
		goto a
	}
	c = f
b:
	a = c + 24
	g = base.B2i32(a != b)
	if a == b {
		d = g
		goto a
	}
	j = Fn37373(m, c, a)
	e = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		c = a
		goto b
	}
	d = g
a:
	return d
c:
	return 0
}
func Fn37705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, f, h, c, a, g, j, k, d i
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(e, v(u(l0))+4))
	h = base.I32_div_s(b-f, i(24))
	if u(h) < 2 {
		d = 0
		goto a
	}
	c = f
b:
	a = c + 24
	g = base.B2i32(a != b)
	if a == b {
		d = g
		goto a
	}
	j = Fn37373(m, c, a)
	e = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		c = a
		goto b
	}
	d = g
a:
	return d
c:
	return 0
}
func Fn37986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 6, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 6, 1))))
				return base.B2i32(u((d+-58)&255) < 247)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 6, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn37987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 7, 1))))
				return base.B2i32(u((d+-58)&255) < 246)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 7, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn37993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 6, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 6, 1))))
				return base.B2i32(u((d+-58)&255) < 248)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 6, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn37994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 7, 1))))
				return base.B2i32(u((d+-58)&255) < 247)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 7, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn37999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn38029(m, c, l1)
	a = m.M
	if d != 0 {
	} else {
		e = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = e | 1
	}
	b = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = Fn38030(m, f, b)
	a = m.M
	if g != 0 {
	} else {
		h = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = h | 2
	}
	return l0
}
func Fn38001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn37986(m, c, l1)
	a = m.M
	if d != 0 {
	} else {
		e = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = e | 1
	}
	b = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = Fn37987(m, f, b)
	a = m.M
	if g != 0 {
	} else {
		h = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = h | 2
	}
	return l0
}
func Fn38029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 2, 1))))
				return base.B2i32(u((d+-58)&255) < 247)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 2, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 5, 1))))
				return base.B2i32(u((d+-58)&255) < 246)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 5, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38036(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
				return base.B2i32(u((d+-58)&255) < 247)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38037(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 1, 1))))
				return base.B2i32(u((d+-58)&255) < 246)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 1, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 3, 1))))
				return base.B2i32(u((d+-58)&255) < 246)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 3, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38039(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 1))))
				return base.B2i32(u((d+-58)&255) < 246)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38104(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn38228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 2, 1))))
				return base.B2i32(u((d+-58)&255) < 248)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 2, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 5, 1))))
				return base.B2i32(u((d+-58)&255) < 247)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 5, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
				return base.B2i32(u((d+-58)&255) < 248)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 3, 1))))
				return base.B2i32(u((d+-58)&255) < 247)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 3, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 1, 1))))
				return base.B2i32(u((d+-58)&255) < 247)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 1, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn38029(m, c, l1)
	a = m.M
	if d != 0 {
	} else {
		e = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = e | 1
	}
	b = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = Fn38030(m, f, b)
	a = m.M
	if g != 0 {
	} else {
		h = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = h | 2
	}
	return l0
}
func Fn38326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn37986(m, c, l1)
	a = m.M
	if d != 0 {
	} else {
		e = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = e | 1
	}
	b = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = Fn37987(m, f, b)
	a = m.M
	if g != 0 {
	} else {
		h = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = h | 2
	}
	return l0
}
func Fn38411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn38623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn38029(m, c, l1)
	a = m.M
	if d != 0 {
	} else {
		e = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = e | 1
	}
	b = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = Fn38030(m, f, b)
	a = m.M
	if g != 0 {
	} else {
		h = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = h | 2
	}
	return l0
}
func Fn38698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn38810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn38858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
				return base.B2i32(u((d+-58)&255) < 246)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 2, 1))))
				return base.B2i32(u((d+-58)&255) < 246)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 2, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 6, 1))))
	if a != 70 {
		if a != 84 {
			if u((a+-48)&255) <= 9 {
				d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 6, 1))))
				return base.B2i32(u((d+-58)&255) < 246)
			}
			return 0
		}
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 6, 1))))
		return base.B2i32(c == 70)
	}
	return 1
}
func Fn38866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn38029(m, c, l1)
	a = m.M
	if d != 0 {
	} else {
		e = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = e | 1
	}
	b = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = Fn38030(m, f, b)
	a = m.M
	if g != 0 {
	} else {
		h = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = h | 2
	}
	return l0
}
func Fn38941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn39060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	f = base.B2i32(c != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 1))) = b(f)
	if c != 3 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+32)) = 4
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		d = 4
		goto a
	default:
	}
d:
	return
a:
	*I(p.Add(a, v(u(l1))+96)) = d
	goto d
c:
	d = 1
	goto a
}
func Fn39113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	Fn39114(m, l0, l1, l2, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn39251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn32743(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return base.B2i32(0 < e)
}
func Fn39254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn32747(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return base.B2i32(0 < e)
}
func Fn39255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	var g, h j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = h
	e = Fn32750(m, l0, l1, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return base.B2i32(0 < e)
}
func Fn39352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, k, l, n, o, d, c, e, q, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if u(j) < 2 {
		f = 0
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		o = m.G0
		d = 32
		c = o - d
		m.G0 = c
		e = c + 16
		Fn29839(m, l, e)
		a = m.M
		Fn29839(m, n+-24, c)
		a = m.M
		q = Fn29840(m, e, c)
		a = m.M
		m.G0 = c + d
		f = q ^ 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*B(p.Add(a, u(l0))) = b(f)
	return l0
}
func Fn39901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h i
	_ = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	d = Fn39908(m, l0, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	b = c + 24
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == f {
		goto d
	}
	g = Fn39908(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = g
		b = b + 24
		goto c
	}
b:
	return
d:
	return
}
func Fn39954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, g, c, h, j, k, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if d == b {
		return 1
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = g + d*240
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if h == b {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if j != b {
		return 0
	}
a:
	k = *I(p.Add(a, u(c)))
	e = -3
	return base.B2i32((k+e)&e == 0)
}
func Fn40149(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	a := m.M
	var g, b, c, o, h, i, q, e, r, j, k, s, f, t, l, n d
	var w d
	if base.F64_lt(base.F64_add(l0, l1), d(0)) != 0 {
		g = d(-2)
	} else {
		g = d(2)
	}
	b = d(1.5707963267948966)
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	h = base.F64_div(base.F64_sub(c, o), c)
	i = base.F64_div(h, base.F64_sub(d(2), h))
	q = Fn11987(m, base.F64_add(b, b))
	a = m.M
	e = *D(p.Add(a, u(l2)))
	r = *D(p.Add(a, v(u(l2))+8))
	j = base.F64_div(base.F64_sub(e, r), e)
	k = base.F64_div(j, base.F64_sub(d(2), j))
	s = Fn11987(m, base.F64_add(l0, l0))
	a = m.M
	f = *D(p.Add(a, u(l2)))
	t = *D(p.Add(a, v(u(l2))+8))
	l = base.F64_div(base.F64_sub(f, t), f)
	n = base.F64_div(l, base.F64_sub(d(2), l))
	w = Fn11987(m, base.F64_add(l1, l1))
	a = m.M
	return base.F64_abs(base.F64_sub(base.F64_sub(base.F64_mul(g, base.F64_mul(base.F64_div(c, base.F64_add(i, d(1))), base.F64_add(b, base.F64_mul(q, base.F64_mul(i, d(-1.5)))))), base.F64_mul(base.F64_div(e, base.F64_add(k, d(1))), base.F64_add(l0, base.F64_mul(s, base.F64_mul(k, d(-1.5)))))), base.F64_mul(base.F64_div(f, base.F64_add(n, d(1))), base.F64_add(l1, base.F64_mul(w, base.F64_mul(n, d(-1.5)))))))
}
func Fn40155(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var h, o, l, n, c, q, f, g, r, s, t, w, b d
	var x, e, k, y i
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	l = base.F64_div(base.F64_sub(h, o), h)
	n = base.F64_div(l, base.F64_sub(d(2), l))
	c = base.F64_add(l0, l0)
	x = m.G0
	e = x - 16
	m.G0 = e
	k = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(k) {
		if u(k) < 2146435072 {
			y = Fn11984(m, c, e)
			a = m.M
			f = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			g = *D(p.Add(a, u(e)))
			switch y & 3 {
			default:
				r = Fn11985(m, g, f, 1)
				a = m.M
				b = r
			case 1:
				s = Fn11982(m, g, f)
				a = m.M
				b = s
			case 2:
				t = Fn11985(m, g, f, 1)
				a = m.M
				b = base.F64_neg(t)
			case 3:
				w = Fn11982(m, g, f)
				a = m.M
				b = base.F64_neg(w)
			}
		} else {
			b = base.F64_sub(c, c)
		}
	} else {
		if u(k) < 1045430272 {
			b = c
		} else {
			q = Fn11985(m, c, d(0), 0)
			a = m.M
			b = q
		}
	}
	m.G0 = e + 16
	return base.F64_mul(base.F64_div(h, base.F64_add(n, d(1))), base.F64_add(l0, base.F64_mul(b, base.F64_mul(n, d(-1.5)))))
}
func Fn40205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, g, c, h, j, k, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if d == b {
		return 1
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = g + d*240
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if h == b {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if j != b {
		return 0
	}
a:
	k = *I(p.Add(a, u(c)))
	e = -3
	return base.B2i32((k+e)&e == 0)
}
func Fn41272(m *base.Module, l0 int32) {
	a := m.M
	var q, f, g, d, h, r, s, j, t, w, c, e, k, l, n, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = 24
	g = q + f
	*I(p.Add(a, v(u(l0))+8)) = g
	d = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = *I(p.Add(a, u(d)))
	s = base.I32_div_s(h-r, f)
	if u(s) < 2 {
		goto c
	}
	j = -24
d:
	if g != h+j {
		goto a
	}
	*I(p.Add(a, u(l0))) = d + 8
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	c = w
e:
	if c == t {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	l = base.I32_div_s(k-e, i(24))
	if u(l) < 2 {
		goto f
	}
	n = -24
g:
	if e != k+n {
		goto h
	}
	o = c + 8
	*I(p.Add(a, u(l0))) = o
	c = o
	goto e
a:
	return
c:
	j = 0
	goto d
b:
	goto a
h:
	*I(p.Add(a, v(u(l0))+8)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(base.B2i32(u(l) < 2))
	goto b
f:
	n = 0
	goto g
}
func Fn41352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e i
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	d = Fn34176(m, l0, l1, l2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41479(m *base.Module, l0 int32) {
	a := m.M
	var q, f, g, d, h, r, s, j, t, w, c, e, k, l, n, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = 24
	g = q + f
	*I(p.Add(a, v(u(l0))+8)) = g
	d = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = *I(p.Add(a, u(d)))
	s = base.I32_div_s(h-r, f)
	if u(s) < 2 {
		goto c
	}
	j = -24
d:
	if g != h+j {
		goto a
	}
	*I(p.Add(a, u(l0))) = d + 8
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	c = w
e:
	if c == t {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	l = base.I32_div_s(k-e, i(24))
	if u(l) < 2 {
		goto f
	}
	n = -24
g:
	if e != k+n {
		goto h
	}
	o = c + 8
	*I(p.Add(a, u(l0))) = o
	c = o
	goto e
a:
	return
c:
	j = 0
	goto d
b:
	goto a
h:
	*I(p.Add(a, v(u(l0))+8)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(base.B2i32(u(l) < 2))
	goto b
f:
	n = 0
	goto g
}
func Fn41574(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	Fn41581(m, l0, l1, l2, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d i
	c = m.G0
	a = c - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	Fn41584(m, l0, l1, l2, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41862(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, c, e, f, g i
	_ = f
	d = m.G0
	a = d - 16
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn9478(m, c)
	b = m.M
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c + e
	f = Fn41881(m, l0, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn41887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e i
	if u(l1) < 357913942 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = *I(p.Add(a, u(l0)))
		b = base.I32_div_s(g-h, i(12))
		c = b << 1
		if u(l1) < u(c) {
			d = c
		} else {
			d = l1
		}
		if u(b) < 178956970 {
			e = d
		} else {
			e = 357913941
		}
		return e
	}
	Fn14965(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn41948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if b != 1 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if c != 0 {
		goto c
	}
	Fn41945(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	return
c:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 25, 1))))
	if e != 0 {
		goto d
	}
	Fn41946(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
d:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))))
	if g != 0 {
		goto a
	}
	Fn41947(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn42229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, f, t, k, l, w, x, y, z, b, A, B, C, c, E, F d
	var n, o, G, H, I, J, e d
	var K, g, q, L, N, h, r, O i
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	K = m.G0
	g = K - 16
	m.G0 = g
	q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(q) {
		if u(q) < 2146435072 {
			L = Fn11984(m, f, g)
			a = m.M
			k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			l = *D(p.Add(a, u(g)))
			switch L & 3 {
			default:
				w = Fn11982(m, l, k)
				a = m.M
				b = w
			case 1:
				x = Fn11985(m, l, k, 1)
				a = m.M
				b = base.F64_neg(x)
			case 2:
				y = Fn11982(m, l, k)
				a = m.M
				b = base.F64_neg(y)
			case 3:
				z = Fn11985(m, l, k, 1)
				a = m.M
				b = z
			}
		} else {
			b = base.F64_sub(f, f)
		}
	} else {
		if u(q) < 1044816030 {
			b = d(1)
		} else {
			t = Fn11982(m, f, d(0))
			a = m.M
			b = t
		}
	}
	m.G0 = g + 16
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	B = *D(p.Add(a, v(u(l0))+296))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(s, b), base.F64_add(base.F64_mul(b, A), B))
	C = *D(p.Add(a, v(u(l0))+296))
	c = *D(p.Add(a, u(l3)))
	E = *D(p.Add(a, v(u(l0))+304))
	N = m.G0
	h = N - 16
	m.G0 = h
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			O = Fn11984(m, c, h)
			a = m.M
			n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			o = *D(p.Add(a, u(h)))
			switch O & 3 {
			default:
				G = Fn11985(m, o, n, 1)
				a = m.M
				e = G
			case 1:
				H = Fn11982(m, o, n)
				a = m.M
				e = H
			case 2:
				I = Fn11985(m, o, n, 1)
				a = m.M
				e = base.F64_neg(I)
			case 3:
				J = Fn11982(m, o, n)
				a = m.M
				e = base.F64_neg(J)
			}
		} else {
			e = base.F64_sub(c, c)
		}
	} else {
		if u(r) < 1045430272 {
			e = c
		} else {
			F = Fn11985(m, c, d(0), 0)
			a = m.M
			e = F
		}
	}
	m.G0 = h + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_mul(C, c), base.F64_mul(E, e))
	return
}
func Fn42395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var V, c, f, b, s, t i
	var e, W, l, X, w, Y, Z, aa, ab, ac, ad, x, g, n, y, z d
	var A, h, ae, B, af, C, ag, E, ah, ai, F, G, H, K, aj, L d
	var ak, al, o, j, N, O, k, P, q, Q, R, am, S, r, T, U d
	var an, ao d
	V = m.G0
	c = V - 32
	m.G0 = c
	f = c + 8
	b = l0 + 296
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_ne(e, d(0)) != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, u(f))) = W
b:
	an = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ao
	m.G0 = c + 32
	return
a:
	l = Fn11987(m, e)
	a = m.M
	X = Fn11986(m, e)
	a = m.M
	w = Fn41999(m, l3, l, X, l0+392)
	a = m.M
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	Z = *D(p.Add(a, v(u(b))+8))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ab = Fn11989(m, e)
	a = m.M
	ac = *D(p.Add(a, v(u(b))+16))
	ad = *D(p.Add(a, u(b)))
	x = d(1)
	g = base.F64_div(x, base.F64_mul(ab, base.F64_sqrt(base.F64_sub(x, base.F64_mul(l, base.F64_mul(aa, l))))))
	n = base.F64_mul(g, g)
	y = base.F64_add(Z, base.F64_mul(Y, w))
	z = base.F64_sqrt(base.F64_sub(n, base.F64_mul(y, y)))
	if base.F64_lt(e, d(0)) != 0 {
		goto c
	}
	A = z
d:
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	if s != -1 {
		goto e
	}
	ae = *D(p.Add(a, v(u(b))+64))
	G = ae
	H = h
f:
	K = *D(p.Add(a, v(u(b))+32))
	aj = *D(p.Add(a, v(u(b))+48))
	L = base.F64_mul(h, aj)
	ak = Fn11987(m, L)
	a = m.M
	al = Fn11986(m, L)
	a = m.M
	o = base.F64_mul(K, ak)
	j = base.F64_mul(K, base.F64_sub(d(1), al))
	N = G
	O = H
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = j
	k = base.F64_div(base.F64_sub(O, o), base.F64_sub(N, j))
	P = base.F64_add(g, base.F64_add(base.F64_sub(base.F64_add(base.F64_mul(w, ac), ad), g), A))
	q = base.F64_add(base.F64_mul(k, base.F64_sub(P, j)), o)
	Q = base.F64_add(base.F64_mul(k, k), d(1))
	R = base.F64_mul(k, base.F64_sqrt(base.F64_sub(base.F64_mul(n, Q), base.F64_mul(q, q))))
	am = *D(p.Add(a, u(l3)))
	t = base.F64_gt(am, d(0))
	if t != 0 {
		goto h
	}
	S = R
i:
	r = base.F64_div(base.F64_add(q, S), Q)
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = r
	T = base.F64_sqrt(base.F64_sub(n, base.F64_mul(r, r)))
	if t != 0 {
		goto j
	}
	U = T
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_add(P, U)
	goto b
c:
	A = base.F64_neg(z)
	goto d
e:
	B = *D(p.Add(a, v(u(b))+40))
	af = *D(p.Add(a, v(u(b))+56))
	C = base.F64_mul(h, af)
	ag = Fn11987(m, C)
	a = m.M
	E = base.F64_mul(B, ag)
	ah = Fn11986(m, C)
	a = m.M
	ai = *D(p.Add(a, v(u(b))+64))
	F = base.F64_add(base.F64_mul(B, base.F64_sub(d(1), ah)), ai)
	if s == 1 {
		o = h
		j = d(0)
		N = F
		O = E
		goto g
	}
	G = F
	H = E
	goto f
h:
	S = base.F64_neg(R)
	goto i
j:
	U = base.F64_neg(T)
	goto k
}
func Fn43600(m *base.Module, l0 int32) {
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
	Fn9018(m, b, 224)
	a = m.M
	return
}
func Fn43621(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	var l, n, o, q j
	_, _ = c, f
	c = 0
	l = j(*U(p.Add(a, base.MemoryEA(m, 0, 17708568, 4))))
	n = *J(p.Add(a, base.MemoryEA(m, 0, 17708576, 8)))
	d = Fn43968(m, l0+56, l, n)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		b = 1
		goto b
	}
	f = 0
	o = j(*U(p.Add(a, k[51])))
	q = *J(p.Add(a, k[52]))
	g = Fn43968(m, l0+320, o, q)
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
func Fn43660(m *base.Module, l0 int32, l1 int32, l2 int64) {
	var J u
	a := m.M
	var r, K j
	var b, L, s, N, O, c, d, t, w, x, e, f, y, z, g, A i
	var C, D, h, k, E, F, l, G, H, P, n, Q, R, S, o, q i
	var T, W, X i
	_, _, _, _ = O, R, W, X
	r = l2
	b = l0 + 956
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if L&15 != 0 {
		goto b
	}
	s = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if N == s {
		goto c
	}
b:
	O = Fn9547(m, b, 0)
	a = m.M
c:
	c = l0 + 36
	d = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if t == d {
		g = d
		goto d
	}
	w = 0
	x = t
	e = c
e:
	if x&255 == 47 {
		goto f
	}
	f = w
g:
	y = e + 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if z != 0 {
		w = f
		x = z
		e = y
		goto e
	}
	g = f
d:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if A == 0 {
		l = d
		goto h
	}
	C = 0
	D = A
	h = l1
i:
	if D&255 == 47 {
		goto j
	}
	k = C
k:
	E = h + 1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if F != 0 {
		C = k
		D = F
		h = E
		goto i
	}
	l = k
h:
	if g != 0 {
		goto l
	}
	G = 0
m:
	if l != 0 {
		goto n
	}
	H = 0
o:
	P = Fn9471(m, c+G, l1+H)
	a = m.M
	if P != 0 {
		goto a
	}
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8)))))
	if v(r) <= v(K) {
		goto a
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8))), v(r))
a:
	n = l0 + 1012
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if Q != 0 {
		goto p
	}
	R = Fn9521(m, n, -1)
	a = m.M
q:
	X = Fn9550(m, b)
	a = m.M
	return
f:
	f = e
	goto g
j:
	k = h
	goto k
l:
	G = g - c + 1
	goto m
n:
	H = l - l1 + 1
	goto o
p:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if S == 0 {
		goto r
	}
	o = l0 + 1020
s:
	J++
	if J&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(q), base.Ui32(q+1)))
	if q != T {
		goto s
	}
	W = Fn9368(m, o, 2147483647)
	a = m.M
r:
	goto q
}
func Fn43662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 263, 1))))
	if c != 1 {
		goto d
	}
	d = Fn28283(m, l0, l1, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6280, 4))) = 4
	goto a
d:
	f = *I(p.Add(a, v(u(l0))+1024))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g != 110 {
		goto a
	}
	h = Fn28284(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	goto c
b:
	return
}
func Fn43668(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, c, n, o, q, b, r, s, t, w, x, y, z, A, B i
	var C, D, E, F, G, K, d, e i
	var L, f, N, g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	l = *I(p.Add(a, v(u(l0))+v(k[53])))
	if l < 0 {
		goto b
	}
	c = l0 + 4604
c:
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+q*36)), 0, 4)))
	if b == n {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 4)))
	if r != 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(b))+432))
	if s != 2 {
		goto f
	}
	t = *I(p.Add(a, v(u(b))+384))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, v(u(b))+336))
	y = *I(p.Add(a, v(u(b))+364))
	f = base.I64_extend_i32_s(w + x - y)
g:
	if f == 0 {
		goto h
	}
e:
	z = i(*H(p.Add(a, v(u(b))+312)))
	if z&448 != 192 {
		goto a
	}
h:
	A = *I(p.Add(a, v(u(b))+264))
	if A != 0 {
		goto i
	}
	B = *I(p.Add(a, v(u(b))+168))
	if B != 2 {
		goto j
	}
	C = *I(p.Add(a, v(u(b))+120))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = *I(p.Add(a, v(u(b))+72))
	F = *I(p.Add(a, v(u(b))+100))
	g = base.I64_extend_i32_s(D + E - F)
k:
	if g == 0 {
		goto l
	}
i:
	G = i(*H(p.Add(a, v(u(b))+48)))
	if G&448 != 192 {
		goto a
	}
l:
	K = Fn43653(m, b)
	a = m.M
	d = K ^ 1
m:
	if d != 0 {
		e = 1
		goto n
	}
d:
	e = 0
n:
	return e
b:
	c = h
	goto c
a:
	d = 0
	goto m
f:
	L = *J(p.Add(a, v(u(b))+344))
	f = L
	goto g
j:
	N = *J(p.Add(a, v(u(b))+80))
	g = N
	goto k
}
func Fn43701(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		Fn9018(m, c, d<<3)
		a = m.M
	}
	b = *I(p.Add(a, u(l0)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = b
		e = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, b, e-b)
		a = m.M
	}
	return l0
}
func Fn43732(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f, g, h, j, k i
	_, _, _ = f, h, k
	b = l0 + 984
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
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3236), 4)))))
	if g < 1 {
		goto c
	}
d:
	h = Fn9520(m, l0+3184, b, 0)
	a = m.M
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3236), 4)))))
	if 0 < j {
		goto d
	}
c:
	k = Fn9550(m, b)
	a = m.M
	return
}
func Fn43801(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g i
	_ = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		if e != 1 {
		} else {
			f = Fn9550(m, c+4)
			a = m.M
			g = 0
			*B(p.Add(a, v(u(l0))+4)) = b(g)
		}
	}
	return l0
}
func Fn43819(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11000608
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 68
	Fn43817(m, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn43818(m, l0)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 16
		return e
	}
a:
	return 0
}
func Fn44283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	e = *I(p.Add(a, v(u(l0))+64))
	Fn28164(m, d, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+136))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	j = Fn14822(m, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = *I(p.Add(a, v(u(l0))+136))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = b + 260
		*I(p.Add(a, v(u(b))+340)) = b + 244
		return j
	}
a:
	return 0
}
func Fn44284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, s, t, e, f, w, x, g, h, c, j, k, y, z, A, l i
	var n, B, C, d, D, o, q, E, F, r, G i
	_ = A
	b = l0 + 204
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 108, 4)))
	if u(e) < 129 {
		f = l0 + 252
	} else {
		f = 0
	}
	w = Fn52159(m, b, f, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return
	}
	if l1 == 0 {
	} else {
		if w != 0 {
		} else {
			g = -1
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if u(g) < u(h) {
				c = g
			} else {
				c = h
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if u(c) < u(j) {
				l = i(u(c) >> 5)
				n = l << 2
				if n == 0 {
				} else {
					B = *I(p.Add(a, u(b)))
					C = *I(p.Add(a, u(l1)))
					base.MemoryCopy(m, B, C, n)
				}
				d = c & 31
				if d == 0 {
				} else {
					D = *I(p.Add(a, u(b)))
					o = l << 2
					q = D + o
					E = *I(p.Add(a, u(l1)))
					F = *I(p.Add(a, base.MemoryEA(m, v(u(E+o)), 0, 4)))
					r = -1
					G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
					*I(p.Add(a, u(q))) = F&i(u(r)>>(uint(32-d)%32)) | G&(r<<(uint(d)%32))
				}
			} else {
				k = i(u(j+31)>>3) & 536870908
				if k == 0 {
				} else {
					y = *I(p.Add(a, u(b)))
					z = *I(p.Add(a, u(l1)))
					base.MemoryCopy(m, y, z, k)
				}
				A = *I(p.Add(a, v(u(b))+4))
			}
		}
	}
	return
}
func Fn44317(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	b = l0 + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11011844
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		if f != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	return b
}
func Fn44532(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	b = l0 + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11011844
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		if f != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	return b
}
func Fn44552(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	b = l0 + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11011844
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		if f != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	return b
}
func Fn44740(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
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
	return h
a:
	return 0
}
func Fn44788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 482, 1))))
	if c != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+196))
		if d < 0 {
			*I(p.Add(a, v(u(l0))+204)) = 0
		} else {
			*I(p.Add(a, v(u(l0))+196)) = 0
		}
		e = 1
		*B(p.Add(a, v(u(l0))+482)) = b(e)
	}
	f = 1
	*B(p.Add(a, v(u(l0))+176)) = b(f)
	g = Fn44789(m, l0, l0+192, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn44790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 483, 1))))
	if c != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+268))
		if d < 0 {
			*I(p.Add(a, v(u(l0))+276)) = 0
		} else {
			*I(p.Add(a, v(u(l0))+268)) = 0
		}
		e = 1
		*B(p.Add(a, v(u(l0))+483)) = b(e)
	}
	f = 1
	*B(p.Add(a, v(u(l0))+176)) = b(f)
	g = Fn44789(m, l0, l0+264, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn44791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 1))))
	if c != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+340))
		if d < 0 {
			*I(p.Add(a, v(u(l0))+348)) = 0
		} else {
			*I(p.Add(a, v(u(l0))+340)) = 0
		}
		e = 1
		*B(p.Add(a, v(u(l0))+484)) = b(e)
	}
	f = 1
	*B(p.Add(a, v(u(l0))+176)) = b(f)
	g = Fn44789(m, l0, l0+336, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn44792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 485, 1))))
	if c != 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+412))
		if d < 0 {
			*I(p.Add(a, v(u(l0))+420)) = 0
		} else {
			*I(p.Add(a, v(u(l0))+412)) = 0
		}
		e = 1
		*B(p.Add(a, v(u(l0))+485)) = b(e)
	}
	f = 1
	*B(p.Add(a, v(u(l0))+176)) = b(f)
	g = Fn44789(m, l0, l0+408, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn44797(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	if c == b {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return
}
func Fn44880(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.M
	var s, c, e, f, k, l, t, g, n, a, d, h, w, o, x, q i
	var y, j, r i
	s = m.G0
	c = s - 16
	m.G0 = c
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 8))) = l1
	e = 8
	f = c + e
	k = e
	l = e
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = 1540483477
	n = t * g
	a = (i(u(n)>>24)^n)*g ^ l*g
	d = f + 4
	h = k + -4
	if 3 < u(h) {
		f = d
		k = h
		l = a
		goto c
	}
	switch h {
	default:
		j = a
	case 1:
		q = a
		goto a
	case 2:
		o = a
		goto b
	case 3:
		goto d
	}
e:
	r = (i(u(j)>>13) ^ j) * 1540483477
	m.G0 = c + 16
	return i(u(r)>>15) ^ r
a:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = (q ^ y) * 1540483477
	goto e
b:
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = x<<8 ^ o
	goto a
d:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	o = w<<16 ^ a
	goto b
}
func Fn44949(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, k, l, e, f, g, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		if c == 0 {
		} else {
			b = c
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, v(u(b))+24))
					l = *I(p.Add(a, v(u(b))+32))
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
		e = 0
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn45208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, h, b, e, j, k, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	g = Fn44910(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn9018(m, g, 96)
	a = m.M
a:
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		goto c
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	Fn44942(m, b+48, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+32))
	Fn44947(m, b+20, k)
	a = m.M
	f = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = e
	if f == e {
		goto d
	}
	Fn9058(m, f)
	a = m.M
d:
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = c
	Fn9058(m, c)
	a = m.M
e:
	Fn9018(m, b, 64)
	a = m.M
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	return
b:
	return
}
func Fn45500(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, c, g, j, k, e i
	f = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	if d != 0 {
		e = d
		goto a
	}
	c = Fn45047(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	j = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5172, 2))) = h(j)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6224, 4))) = 32
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	e = c
a:
	return e
b:
	return 0
}
func Fn45509(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var o, q, r, s, g, t, w, b, d, x, e, f, y, h, z, j i
	var k, l, n, A i
	_, _, _ = q, s, z
	o = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11017148
	q = Fn45510(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		m.ExcPending = 0
		m.G0 = o
		Fn8954(m)
		a = m.M
		A = m.ExcPending
		if A != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4)))
		g = l0 + 44
		t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		if t == 0 {
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
			if w == 0 {
			} else {
				b = l0 + 56
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(d|-2147483648)))
					if d != x {
						continue
					}
					break
					break
				}
				e = l0 + 52
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
					if f != y {
						continue
					}
					break
					break
				}
				h = 2147483647
				z = Fn9368(m, e, h)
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
		return l0
	}
}
func Fn45682(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11017488
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	Fn15025(m, d+776, 2, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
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
func Fn45718(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+12))
	Fn45630(m, l0, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = 0
	*I(p.Add(a, v(u(l0))+12)) = b
	c = *I(p.Add(a, v(u(l0))+4))
	if c == b {
		goto a
	}
	d = c << 2
	if d == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, h, i(0), d)
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
b:
	return
c:
	return
}
func Fn45926(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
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
	return h
a:
	return 0
}
func Fn45958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, k, l, n, c i
	var o j
	_, _ = e, k
	b = 0
	d = m.G0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 2))) = h(b)
	e = Fn7951(m, l0+8, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = b
c:
	return c
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	if g == 0 {
		goto d
	}
	m.ExcPending = 1
a:
	return 0
d:
	m.G0 = d
	k = Fn9042(m, i(o))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 1037
	goto c
}
func Fn46465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = h
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn46465(m, l0, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn46465(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9058(m, l1)
	a = m.M
b:
	return
a:
	return
}
func Fn46466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = h
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn46466(m, l0, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn46466(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9058(m, l1)
	a = m.M
b:
	return
a:
	return
}
func Fn46472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = h
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn46472(m, l0, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn46472(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9058(m, l1)
	a = m.M
b:
	return
a:
	return
}
func Fn46498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = h
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn46498(m, l0, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn46498(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9058(m, l1)
	a = m.M
b:
	return
a:
	return
}
func Fn46515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = h
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn46515(m, l0, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn46515(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9058(m, l1)
	a = m.M
b:
	return
a:
	return
}
func Fn46516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = h
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn46516(m, l0, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn46516(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9058(m, l1)
	a = m.M
b:
	return
a:
	return
}
func Fn46572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46572(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46572(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, g)
				a = m.M
			}
			Fn9018(m, b, 28)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46572(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46572(m, l0, j)
			a = m.M
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+16))
				Fn9058(m, l)
				a = m.M
			}
			Fn9018(m, c, 28)
			a = m.M
		}
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+16))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, l1, 28)
		a = m.M
	}
	return
}
func Fn46648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, e)
				a = m.M
			}
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	return
}
func Fn46650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(a, v(u(b))+20))
				Fn9058(m, e)
				a = m.M
			}
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	return
}
func Fn46651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46651(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46651(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+20))
				Fn9058(m, g)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46651(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46651(m, l0, j)
			a = m.M
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+20))
				Fn9058(m, l)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+20))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, l1, 32)
		a = m.M
	}
	return
}
func Fn46652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46652(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46652(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, g)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn46652(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn46652(m, l0, j)
			a = m.M
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+16))
				Fn9058(m, l)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+16))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, l1, 32)
		a = m.M
	}
	return
}
func Fn46829(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, l, n i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5848, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+v(k[36]))) = d
	h = Fn27222(m, l0+28)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = Fn47142(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
}
func Fn47143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h, j, k, l, n, o i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn47143(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn47143(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, g)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn47143(m, l0, h)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn47143(m, l0, j)
			a = m.M
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(c))+16))
				Fn9058(m, l)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l1))+16))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, l1, 32)
		a = m.M
	}
	return
}
func Fn47154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, e)
				a = m.M
			}
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	return
}
func Fn47767(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if d != 1 {
		} else {
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, v(u(b))+24))
				Fn9058(m, f)
				a = m.M
			}
		}
		Fn9018(m, b, 40)
		a = m.M
	}
	return
}
func Fn47967(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 40)
	a = m.M
	return
}
func Fn47973(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 40)
	a = m.M
	return
}
func Fn48406(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if d != 1 {
		} else {
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, f)
				a = m.M
			}
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	return
}
func Fn48417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, d, e, c, f, r, g, b, h, s, j, k, l, t, w i
	var x, n i
	_ = t
	o = Fn48408(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		n = 1
		goto d
	}
	d = l0 + 320
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+316)), 4, 4)))
	if e == 0 {
		goto b
	}
	c = e
	f = d
e:
	r = Fn25398(m, c+16, l2)
	a = m.M
	g = base.I32_extend8_s(r)
	if g < 0 {
		goto f
	}
	b = c
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>29)&4)), 0, 4)))
	if h != 0 {
		c = h
		f = b
		goto e
	}
	if b == d {
		goto b
	}
	s = Fn25398(m, l2, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(s) {
		j = b
		goto h
	}
b:
	j = d
h:
	if j == l0+320 {
		goto c
	}
	k = l0 + 316
	l = Fn46569(m, k, l2)
	a = m.M
	if l == l0+320 {
		goto c
	}
	t = Fn46570(m, k, l)
	a = m.M
c:
	w = Fn48409(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = w
d:
	return n
a:
	return 0
f:
	b = f
	goto g
}
func Fn48479(m *base.Module, l0 int32) {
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
	Fn9018(m, b, 320)
	a = m.M
	return
}
func Fn48540(m *base.Module, l0 int32) {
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
	Fn9018(m, b, 320)
	a = m.M
	return
}
func Fn48792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l i
	var n j
	c = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn48846(m, l0, d, l1+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn46572(m, l0, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn46572(m, l0, h)
			a = m.M
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < k {
			} else {
				l = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, l)
				a = m.M
			}
			Fn9018(m, b, 28)
			a = m.M
		}
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(n)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn48850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if c != 1 {
		} else {
			d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, e)
				a = m.M
			}
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn49260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _ = b, g
	b = Fn46689(m, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn48910(m, l1, l2, l0+8, 406314, 4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn48765(m, l2, l0+20, 37170, 5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = f + -8
	g = Fn48911(m, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn50628(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var e, f, g, h, j, k, l, n, o, q i
	var r, s, b, c d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 4)))
	r = m.T0[f].(func(*base.Module, i) d)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 4)))
	s = m.T0[j].(func(*base.Module, i) d)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = base.F64_sub(base.F64_div(l1, r), s)
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 172, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	c = base.F64_neg(b)
c:
	return c
a:
	return d(0)
b:
	c = b
	goto c
}
func Fn51135(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, j, k, l, c, g, n, o, q, d, h, r, s, t i
	if l0 == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if e == 0 {
		} else {
			Fn9018(m, e, 1)
			a = m.M
		}
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if b == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if f == 0 {
			} else {
				Fn9018(m, f, 1)
				a = m.M
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			Fn51135(m, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			Fn51135(m, k)
			a = m.M
			l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			Fn51135(m, l)
			a = m.M
			Fn9018(m, b, 20)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if c == 0 {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if g == 0 {
			} else {
				Fn9018(m, g, 1)
				a = m.M
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			Fn51135(m, n)
			a = m.M
			o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
			Fn51135(m, o)
			a = m.M
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
			Fn51135(m, q)
			a = m.M
			Fn9018(m, c, 20)
			a = m.M
		}
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if d == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			if h == 0 {
			} else {
				Fn9018(m, h, 1)
				a = m.M
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
			Fn51135(m, r)
			a = m.M
			s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
			Fn51135(m, s)
			a = m.M
			t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			Fn51135(m, t)
			a = m.M
			Fn9018(m, d, 20)
			a = m.M
		}
		Fn9018(m, l0, 20)
		a = m.M
	}
	return
}
func Fn51173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, c, j, g, d, k, l, n, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	for {
		c = 11089750
		j = Fn51155(m, h, b, f, c, c, c)
		a = m.M
		if j != 0 {
			continue
		}
		break
		break
	}
	g = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == k {
		e = g
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		if l != n {
			e = g
		} else {
			*I(p.Add(a, u(b))) = d + 1
			e = 0
		}
	}
	return e
}
func Fn51180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, c, j, g, d, k, l, n, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	for {
		c = 11089750
		j = Fn51155(m, h, b, f, c, c, c)
		a = m.M
		if j != 0 {
			continue
		}
		break
		break
	}
	g = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == k {
		e = g
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		if l != n {
			e = g
		} else {
			*I(p.Add(a, u(b))) = d + 1
			e = 0
		}
	}
	return e
}
func Fn51187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, c, j, g, d, k, l, n, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	for {
		c = 11089750
		j = Fn51155(m, h, b, f, c, c, c)
		a = m.M
		if j != 0 {
			continue
		}
		break
		break
	}
	g = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == k {
		e = g
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		if l != n {
			e = g
		} else {
			*I(p.Add(a, u(b))) = d + 1
			e = 0
		}
	}
	return e
}
func Fn51192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, c, j, g, d, k, l, n, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	for {
		c = 11089750
		j = Fn51155(m, h, b, f, c, c, c)
		a = m.M
		if j != 0 {
			continue
		}
		break
		break
	}
	g = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == k {
		e = g
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		if l != n {
			e = g
		} else {
			*I(p.Add(a, u(b))) = d + 1
			e = 0
		}
	}
	return e
}
func Fn51196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, c, j, g, d, k, l, n, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	for {
		c = 11089750
		j = Fn51155(m, h, b, f, c, c, c)
		a = m.M
		if j != 0 {
			continue
		}
		break
		break
	}
	g = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == k {
		e = g
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		if l != n {
			e = g
		} else {
			*I(p.Add(a, u(b))) = d + 1
			e = 0
		}
	}
	return e
}
func Fn51207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, c, j, g, d, k, l, n, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	for {
		c = 11089750
		j = Fn51155(m, h, b, f, c, c, c)
		a = m.M
		if j != 0 {
			continue
		}
		break
		break
	}
	g = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == k {
		e = g
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		if l != n {
			e = g
		} else {
			*I(p.Add(a, u(b))) = d + 1
			e = 0
		}
	}
	return e
}
func Fn51213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, c, j, g, d, k, l, n, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	for {
		c = 11089750
		j = Fn51155(m, h, b, f, c, c, c)
		a = m.M
		if j != 0 {
			continue
		}
		break
		break
	}
	g = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == k {
		e = g
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		if l != n {
			e = g
		} else {
			*I(p.Add(a, u(b))) = d + 1
			e = 0
		}
	}
	return e
}
func Fn51234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, c, j, g, d, k, l, n, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	for {
		c = 11089750
		j = Fn51155(m, h, b, f, c, c, c)
		a = m.M
		if j != 0 {
			continue
		}
		break
		break
	}
	g = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == k {
		e = g
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		if l != n {
			e = g
		} else {
			*I(p.Add(a, u(b))) = d + 1
			e = 0
		}
	}
	return e
}
func Fn51275(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, q, r, g, s, t, h, w, d, j, c, k, x, l, b i
	var n, y, e, z i
	f = Fn48356(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-60)), 0, 4)))
	g = f + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	h = m.T0[t].(func(*base.Module, i) i)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = l0 + 16
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 4, 4)))
	if j == 0 {
		goto b
	}
	c = j
	k = d
c:
	x = Fn25398(m, c+16, h)
	a = m.M
	l = base.I32_extend8_s(x)
	if l < 0 {
		goto d
	}
	b = c
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l)>>29)&4)), 0, 4)))
	if n != 0 {
		c = n
		k = b
		goto c
	}
	if b == d {
		goto b
	}
	y = Fn25398(m, h, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(y) {
		e = b
		goto f
	}
b:
	e = d
f:
	if e == l0+16 {
		return 0
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	return z
a:
	return 0
d:
	b = k
	goto e
}
func Fn51926(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = c
	if b == c {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if d != 1 {
		} else {
			e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < e {
			} else {
				f = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, f)
				a = m.M
			}
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	return
}
func Fn52088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, d, g, h, j, k i
	_ = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	b = Fn52218(m, e, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == -1 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if c == 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	d = l2
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i, i) i)(m, c, l1, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return b
a:
	return 0
c:
	d = b
	goto d
}
func Fn52122(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, e, f, g, j i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		if c == 0 {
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
		*I(p.Add(a, v(u(l0))+12)) = e
		f = *I(p.Add(a, v(u(l0))+4))
		if f == e {
		} else {
			g = f << 2
			if g == 0 {
			} else {
				j = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, j, i(0), g)
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return
}
func Fn52128(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	if c == b {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return
}
func Fn52293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, c, e, f, g, k, a, d, l, h, n i
	_ = n
	j = m.G0
	c = j - 528
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	e = 16
	f = c + e
	g = Fn52292(m, f, 512, l0, l1)
	b = m.M
	k = m.G0
	a = k - e
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = g
	*I(p.Add(b, v(u(a))+8)) = f
	d = Fn9133(m, 2, a+8, 1, a+4)
	b = m.M
	if d == 0 {
		n = *I(p.Add(b, v(u(a))+4))
	} else {
		l = m.G1
		if d == 76 {
			h = 8
		} else {
			h = d
		}
		*I(p.Add(b, base.MemoryEA(m, v(u(l+28)), 0, 4))) = h
	}
	m.G0 = a + 16
	m.G0 = c + 528
	return g
}
func Fn52323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, W, E, F, G, r, H, J, s, f, t, g, c, d, w, K i
	var X, L, Y, N, O, x, P, h, j, Z, y, Q, z, k, aa, l i
	var n, R, S, A, T, C, ab, o, D, e, U, V, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if W != 0 {
		goto g
	}
	D = 0
e:
	if b == l2 {
		q = b
		goto a
	}
	e = b
h:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if U == 44 {
		q = e
		goto a
	}
	if U == 61 {
		q = e
		goto a
	}
	V = e + 1
	if V != l2 {
		e = V
		goto h
	}
	q = l2
a:
	*I(p.Add(a, u(l1))) = q
	return D
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F != 0 {
		goto i
	}
	G = 0
	A = G
	T = G
j:
	C = 0
	if A == C {
		o = C
		goto b
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ab == 0 {
		o = C
		goto b
	}
	if A != 1 {
		o = -1
		goto b
	}
	o = T + 1
b:
	D = o
	goto e
i:
	r = 0
	H = *I(p.Add(a, base.MemoryEA(m, 44, 15078284, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	s = F
	f = r
	t = r
	g = r
k:
	if J&255 != 0 {
		goto l
	}
	h = b
	j = s
c:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	y = h
	Q = Z
m:
	if Q&255 != 0 {
		goto n
	}
	z = y
o:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if k == 32 {
		goto p
	}
	if k == 0 {
		goto f
	}
	if k == 61 {
		goto f
	}
	if k != 44 {
		l = f
		n = t
		goto d
	}
f:
	D = g + 1
	goto e
q:
	A = l
	T = n
	goto j
l:
	c = b
	d = s
	w = J
r:
	K = w & 255
	if K == 44 {
		h = c
		j = d
		goto c
	}
	if K == 61 {
		h = c
		j = d
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+w&255)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+L)), 0, 1))))
	if X != Y {
		y = c
		Q = L
		goto m
	}
	N = 1
	O = d + N
	x = c + N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if P != 0 {
		c = x
		d = O
		w = P
		goto r
	}
	h = x
	j = O
	goto c
d:
	R = g + 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(E+R<<2)), 0, 4)))
	if S != 0 {
		s = S
		f = l
		t = n
		g = R
		goto k
	}
	goto q
n:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aa != 0 {
		l = f
		n = t
		goto d
	}
	l = f + 1
	n = g
	goto d
p:
	z = z + 1
	goto o
}
func Fn52354(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		d = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn52388(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, d i
	if l0 < 1 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18402640, 4)))
	if e != 0 {
		goto a
	}
	b = 0
	c = Fn3899(m, b, 123789)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, k[54])) = c
	if c == 0 {
		d = b
		goto c
	}
a:
	g = Fn2763(m, 0, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = g
c:
	return d
b:
	return 0
}
func Fn52718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c i
	b = Fn52719(m, l0+64, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		c = 1
		goto b
	}
	e = Fn52720(m, l0, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		c = 0
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, l0+80, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 1
b:
	return c
a:
	return 0
}
func Fn52882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = Fn9055(m, 56)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		base.MemoryFill(m, b, i(0), i(56))
		return b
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
a:
	return 0
}
func Fn52932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, h i
	var k, c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b&8 == 0 {
		c = 4294967295
	} else {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
		c = k
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 296, 8))) = c
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i, i) i)(m, l0, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn53024(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn52818(m, b, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 420, 4)))
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+420)) = 0
b:
	Fn52819(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
a:
	return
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
}
func Fn53165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, h, c, d, e, f, j, k, g, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = 1
	e = h + c>>(uint(d)%32)
	f = *I(p.Add(a, u(b)))
	if c&d == 0 {
		g = f
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j+f)), 0, 4)))
		g = k
	}
	m.T0[g].(func(*base.Module, i, i, i, i))(m, e, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	return
}
func Fn53182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, e, b, f, c, j, k, g i
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < d {
		goto a
	}
	b = e
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0<<2)), 14853712, 4)))
	c = Fn9478(m, f)
	a = m.M
	if u(b) < u(c) {
		g = d
		goto c
	}
	j = Fn7963(m, l1, b-c, c, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	g = base.B2i32(j == 0)
c:
	return g
a:
	b = h
	goto b
d:
	return 0
}
func Fn53264(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = d
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == c {
		goto b
	}
	a = c + -12
c:
	d = Fn53173(m, a+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8033(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l1 != f {
		a = a + -12
		goto c
	}
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
a:
	return
}
func Fn53366(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14870656, 4)))
	d = *I(p.Add(a, k[55]))
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+376)), 0, 4)))
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), base.Ui32(b), base.Ui32(f)))
	if g == 0 {
		goto a
	}
	Fn52849(m, l0+88, d, c, 512239, l1)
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
func Fn53423(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, h, f, j, g i
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == e {
		goto a
	}
	b = d
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = Fn53422(m, h, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if f != 10 {
		goto d
	}
	g = b + 4
	if g != e {
		b = g
		goto b
	}
a:
	return 10
d:
	return f
c:
	return 0
}
func Fn53586(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, y, z, h, j, k, A, c, B, C, l, n, o, D i
	var d, E, q, e, r, s, t, w, F, x, G i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
	} else {
		b = f
		for {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			if y == 0 {
			} else {
				z = *I(p.Add(a, v(u(b))+8))
				Fn53617(m, b, z)
				a = m.M
				h = 0
				*I(p.Add(a, v(u(b))+8)) = h
				j = *I(p.Add(a, v(u(b))+4))
				if j == h {
				} else {
					k = j << 2
					if k == 0 {
					} else {
						A = *I(p.Add(a, u(b)))
						base.MemoryFill(m, A, i(0), k)
					}
				}
				*I(p.Add(a, v(u(b))+12)) = 0
			}
			c = b + 20
			B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
			if B == 0 {
			} else {
				C = *I(p.Add(a, v(u(c))+8))
				Fn53617(m, c, C)
				a = m.M
				l = 0
				*I(p.Add(a, v(u(c))+8)) = l
				n = *I(p.Add(a, v(u(c))+4))
				if n == l {
				} else {
					o = n << 2
					if o == 0 {
					} else {
						D = *I(p.Add(a, u(c)))
						base.MemoryFill(m, D, i(0), o)
					}
				}
				*I(p.Add(a, v(u(c))+12)) = 0
			}
			d = b + 40
			E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
			if E == 0 {
			} else {
				q = *I(p.Add(a, v(u(d))+8))
				if q == 0 {
				} else {
					e = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						Fn9018(m, e, 16)
						a = m.M
						if r != 0 {
							e = r
							continue
						}
						break
						break
					}
				}
				s = 0
				*I(p.Add(a, v(u(d))+8)) = s
				t = *I(p.Add(a, v(u(d))+4))
				if t == s {
				} else {
					w = t << 2
					if w == 0 {
					} else {
						F = *I(p.Add(a, u(d)))
						base.MemoryFill(m, F, i(0), w)
					}
				}
				*I(p.Add(a, v(u(d))+12)) = 0
			}
			x = b + 84
			if x != g {
				b = x
				continue
			}
			break
			break
		}
	}
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(G))
	return
}
func Fn53616(m *base.Module, l0 int32) {
	a := m.M
	var k, d, l, b, c, e, f, g, h, j, n i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k == 0 {
	} else {
		d = *I(p.Add(a, v(u(l0))+8))
		l = m.G0
		b = l - 16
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
		g = 0
		*I(p.Add(a, v(u(l0))+8)) = g
		h = *I(p.Add(a, v(u(l0))+4))
		if h == g {
		} else {
			j = h << 2
			if j == 0 {
			} else {
				n = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, n, i(0), j)
			}
		}
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	return
}
func Fn53701(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, j, d, e, l, n i
	_ = f
	if l0 != 0 {
		d = l0
	} else {
		f = 0
		c = *I(p.Add(a, base.MemoryEA(m, 0, 18406524, 4)))
		*I(p.Add(a, k[56])) = c + 1
		g = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
		j = base.I32_rem_u_s(c, h)
		d = g + j*9120
	}
	e = Fn53650(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))) = b(n)
	return e
}
func Fn53755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, k, g, b, h, j, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	e = d + l1
	if u(e) < 513 {
		b = c
		h = d
		j = e
		goto a
	}
	f = Fn53450(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 520, 4)))
	b = f
	h = g
	j = g + l1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4))) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = l + l1
	return b + h
b:
	return 0
}
func Fn53872(m *base.Module) int64 {
	b := m.M
	var f, d, a, g, c, h, k, l i
	var n, o, e, q, r j
	_ = h
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	g = m.G0
	c = g - d
	m.G0 = c
	if a == 0 {
	} else {
		h = Fn9092(m, 0, c)
		b = m.M
		n = *J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = n
		k = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 4)))
		l = base.I32_div_s(k, i(1000))
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.I64_extend_i32_s(l)
	}
	m.G0 = c + 16
	o = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	e = 1000
	q = base.I64_div_u_s(o, e)
	r = *J(p.Add(b, u(a)))
	m.G0 = a + 16
	return q + r*e
}
func Fn54027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g, h i
	Fn54028(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l1
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18515232, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+l1<<2)), 0, 4)))
	b = l0 + 24
	Fn53124(m, e+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, k[57]))
	Fn58617(m, g, b, l2, l3&65535)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn54064(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11153484
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	*I(p.Add(a, v(u(l0))+16)) = 0
a:
	Fn54065(m, l0+12, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	Fn54065(m, l0+8, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return l0
	}
b:
	return 0
}
func Fn54104(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, d, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if b != 0 {
		d = b
		goto a
	}
	e = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	if c == 0 {
		goto b
	}
	d = c
a:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6324, 1))))
	if f == 0 {
		g = *I(p.Add(a, v(u(l0))+36))
		return base.B2i32(-1 < g)
	}
b:
	return 0
}
func Fn54134(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, c, g, h, j, k i
	_, _ = g, j
	d = m.G0
	a = d - 528
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < 0 {
		goto b
	}
	c = l0
c:
	g = Fn26989(m, c, a, 512, l1, 0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn7951(m, l0, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = a + 528
	return
b:
	c = e
	goto c
a:
	return
}
func Fn54297(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	if 65536 <= u(l0) {
		goto b
	}
	if !(32768 <= u(l1)) {
		return l1<<16 | l0
	}
	Fn58989(m, 863113, 514785, 135)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1045420, 514785, 134)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn54481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, k, g, b, h, j, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	e = d + l1
	if u(e) < 513 {
		b = c
		h = d
		j = e
		goto a
	}
	f = Fn53450(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 520, 4)))
	b = f
	h = g
	j = g + l1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4))) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = l + l1
	return b + h
b:
	return 0
}
func Fn54521(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var b j
	var d, e, f, g, c i
	b = l1 + -4294967293
	if 2 < v(b) {
		goto a
	}
	switch base.I32_wrap_i64(b) {
	default:
		c = 0
	case 1:
		goto a
	case 2:
		goto b
	}
c:
	return c
a:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 1))))
	e = *I(p.Add(a, v(u(l4))+4))
	f = Fn54512(m, l0, d, e, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	c = f
	goto c
b:
	return base.B2i32(l3 == 4294967295)
d:
	return 0
}
func Fn54534(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = d, h
	b = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+376)), 0, 4)))
	d = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(c)))
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
	if e|268435456 != -1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn57688(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[58])) = j + 1
a:
	return
b:
	return
}
func Fn54730(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, d, j, c, e, k i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	g = Fn54734(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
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
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+320)) = 0
	return
a:
	return
}
func Fn54734(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	c = m.G0
	Fn53150(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if b == 0 {
		goto b
	}
	Fn54728(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+44))
	Fn54714(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = 0
b:
	return l0
a:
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
func Fn54792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, d, e, h, j, k, l, b i
	c = 10
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if f&32 != 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if d == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if h&4 != 0 {
		b = c
		goto a
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4)))
	k = Fn54783(m, j, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	b = k
a:
	return b
c:
	return 0
}
func Fn54847(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, b, c, j, k i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = h
a:
	if b == f {
		goto b
	}
	c = b + -224
	Fn54857(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = c
	goto a
b:
	return
c:
	m.ExcPending = 0
	m.G0 = d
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
	return
}
func Fn54875(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, h, f, j, g, k i
	d = l0 + 4
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == e {
		g = b
		goto a
	}
	c = b
b:
	Fn54857(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	f = c + 224
	if f != e {
		c = f
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = j
a:
	Fn53188(m, d, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = -1
		return
	}
c:
	return
}
func Fn55115(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var d, e i
	var b, c j
	Fn55125(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.B2i32(v(l1) < v(b))|base.B2i32(v(c) <= v(l1)) != 1 {
		goto b
	}
	if l1 == c {
		goto b
	}
	Fn58989(m, 260864, 338546, 527)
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
b:
	return l1 - b + 2048
}
func Fn55156(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4)))
	if b != 0 {
		return b
	}
	Fn58989(m, 207007, 503434, 141)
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
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn55495(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c i
	_ = d
	d = *I(p.Add(a, base.MemoryEA(m, 17902492, 0, 4)))
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	if b == e {
		goto a
	}
	f = Fn55533(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn9058(m, f)
	a = m.M
	h = 0
	*I(p.Add(a, k[59])) = h
a:
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18409552), 4))), u(c))
	return
b:
	return
}
func Fn55642(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn55705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, k, l, n, o, q, r, c i
	d = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if e != 1 {
		c = d
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if u(h) < u(g) {
		c = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = Fn55708(m, j, l, l1+24, 0, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
a:
	return c
b:
	return 0
}
func Fn55741(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, d, e i
	var g, h, k, l j
	b = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	c = 24
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = g
	d = 16
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = h
	e = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	return b
}
func Fn55834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+8))
	if c != 0 {
		*I(p.Add(a, v(u(l0))+12)) = l1
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l1
		return
	}
	if b != 0 {
		Fn58989(m, 310181, 504523, 70)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*I(p.Add(a, v(u(l0))+8)) = l1
		*I(p.Add(a, v(u(l0))+12)) = l1
		return
	}
}
func Fn55958(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, c, d, k, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
	if f&64 == 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
		if j&4 != 0 {
			c = 20
		} else {
			c = 10
		}
		d = i(u(h) >> (uint(c) % 32))
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
		d = i(u(g) >> 13)
	}
	k = Fn55933(m, b, d&1023)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn55977(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+15)&-16
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn56113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, q, r, s, f, t, c, w, x, g, y i
	var d, z, h i
	_ = z
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 239, 1))))
	if l != 1 {
		goto c
	}
	n = Fn22187(m, l0+552, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return n
c:
	e = Fn52814(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e != 0 {
		h = e
		goto d
	}
	r = Fn22187(m, l0+552, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+504))
	t = Fn58133(m, f)
	a = m.M
	if t != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 239, 1))))
	if w != 1 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4)))
	if x != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	if g == 0 {
		goto e
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6321, 1))))
	if y != 0 {
		goto a
	}
e:
	d = 0
	*B(p.Add(a, v(u(c))+239)) = b(d)
	*I(p.Add(a, v(u(c))+240)) = d
	z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(18426988), 4))), base.Ui32(i(1))))
a:
	h = r
d:
	return h
b:
	return 0
}
func Fn56433(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, c, h, k, d, e i
	var l j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	l = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+16) <= v(l) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, 12)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 16
	return d + e
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = k
	goto a
b:
	return 0
}
func Fn56591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c, f i
	if l2 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 4)))
	d = 1280
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 2))) = h(d)
	e = *I(p.Add(a, v(u(l2))+8))
	c = i(u(e<<2&524284+7) >> 3)
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, b+94, i(0), c)
b:
	Fn57536(m, b, 27, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	return l0
c:
	return 0
}
func Fn57052(m *base.Module, l0 int32) {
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
		return
	}
	Fn9018(m, l0, 52)
	a = m.M
	return
}
func Fn57144(m *base.Module, l0 int32) int32 {
	b := m.M
	var s, c, j, e, k, l, t, f, n, a, d, g, w, o, x, q i
	var y, h, r i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	j = 4
	e = c + 12
	k = j
	l = j
c:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = 1540483477
	n = t * f
	a = (i(u(n)>>24)^n)*f ^ l*f
	d = e + 4
	g = k + -4
	if 3 < u(g) {
		e = d
		k = g
		l = a
		goto c
	}
	switch g {
	default:
		h = a
	case 1:
		q = a
		goto a
	case 2:
		o = a
		goto b
	case 3:
		goto d
	}
e:
	r = (i(u(h)>>13) ^ h) * 1540483477
	m.G0 = c + 16
	return i(u(r)>>15) ^ r
a:
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = (q ^ y) * 1540483477
	goto e
b:
	x = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = x<<8 ^ o
	goto a
d:
	w = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 2, 1))))
	o = w<<16 ^ a
	goto b
}
func Fn57168(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn57543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(b) <= u(l2) {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0, l1, l2)
c:
	if l3 == 0 {
		goto d
	}
	Fn57544(m, l0, l2, l3)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
d:
	return
b:
	Fn58989(m, 909753, 513326, 336)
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
func Fn57594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d j
	var o, q, e, x, y, b, z, r, f, A, C, s, g, D, E, h i
	var F, c, G, t, k, H, K, w, l, L, N, n i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	o = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if x&1 == 0 {
		F = m.G0
		c = F - 48
		m.G0 = c
		if -1 < d {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = o
			*I(p.Add(a, v(u(c))+40)) = q
			k = Fn9127(m, e, c+40, 1, d, c+36)
			a = m.M
			if k == 0 {
				N = *I(p.Add(a, v(u(c))+36))
				n = N
			} else {
				if k != 76 {
					l = k
				} else {
					H = Fn9120(m, e, c+8)
					a = m.M
					if H != 0 {
						l = 76
					} else {
						K = i(*B(p.Add(a, v(u(c))+16)))
						if K&64 != 0 {
							w = 70
						} else {
							w = 8
						}
						l = w
					}
				}
				L = m.G1
				*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = l
				n = -1
			}
		} else {
			G = m.G1
			t = 28
			*I(p.Add(a, base.MemoryEA(m, v(u(G+t)), 0, 4))) = t
			n = -1
		}
		m.G0 = c + 48
		return n
	}
	y = m.G0
	b = y - 48
	m.G0 = b
	if -1 < d {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = o
		*I(p.Add(a, v(u(b))+40)) = q
		f = Fn9124(m, e, b+40, 1, d, b+36)
		a = m.M
		if f == 0 {
			E = *I(p.Add(a, v(u(b))+36))
			h = E
		} else {
			if f != 76 {
				g = f
			} else {
				A = Fn9120(m, e, b+8)
				a = m.M
				if A != 0 {
					g = 76
				} else {
					C = i(*B(p.Add(a, v(u(b))+16)))
					if C&2 != 0 {
						s = 70
					} else {
						s = 8
					}
					g = s
				}
			}
			D = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(D+28)), 0, 4))) = g
			h = -1
		}
	} else {
		z = m.G1
		r = 28
		*I(p.Add(a, base.MemoryEA(m, v(u(z+r)), 0, 4))) = r
		h = -1
	}
	m.G0 = b + 48
	return h
}
func Fn57627(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
		Fn9058(m, c-d)
		a = m.M
	}
	b = *I(p.Add(a, v(u(l0))+36))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+40)) = b
		e = *I(p.Add(a, v(u(l0))+44))
		Fn9018(m, b, e-b)
		a = m.M
	}
	return l0
}
func Fn57640(m *base.Module) {
	a := m.M
	var f, g, c, b, d, h, j, l, e, n i
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14862272, 4)))
	if g == f {
		goto a
	}
	c = 0
	b = c
	d = c
b:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18424764, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	Fn57688(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = d + 1
	n = *I(p.Add(a, k[60]))
	if u(e) < u(n) {
		b = b + 4
		d = e
		goto b
	}
a:
	return
c:
	return
}
func Fn57651(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
c:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if c != 9 {
		goto a
	}
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18514596, 4)))
	if b == d {
		goto d
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if e&-2 == 2 {
		goto a
	}
d:
	f = Fn57632(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
a:
	Fn53489(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto c
e:
	return
b:
	return
}
func Fn57982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, h, a, f, j, k, g, d i
	c = 0
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if e == c {
		d = c
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 88, 4)))
	a = h
	f = e
b:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4)))
	k = Fn9471(m, j, l1)
	b = m.M
	if k == 0 {
		goto c
	}
	g = f + -1
	if g == 0 {
		d = c
		goto a
	}
	a = a + 72
	f = g
	goto b
a:
	return d
c:
	d = a
	goto a
}
func Fn58019(m *base.Module, l0 int32) int32 {
	var b, c, d, a i
	b = 0
	if 255 < u(l0) {
		a = b
		goto a
	}
	c = i(u(l0)>>1) & 15
	if l0&32 == 0 {
		goto c
	}
	if l0&1 == 0 {
		a = b
		goto a
	}
	if u(c) < 6 {
		goto b
	}
	a = b
a:
	return a
b:
	d = 192
	a = base.B2i32(l0&d != d)
	goto a
c:
	if c != 0 {
		a = b
		goto a
	}
	goto b
	goto b
}
func Fn58139(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, d, e i
	var h, k, l j
	b = Fn9012(m, 28)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	c = 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = g
	d = 16
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = h
	e = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	return b
}
func Fn58182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(b) < u(l1) {
		goto b
	}
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18426144), 4))), base.Ui32(l1)))
	if !(u(c) < u(l1)) {
		return
	}
	Fn58989(m, 165435, 340653, 306)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 165717, 340653, 383)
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
func Fn58226(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	_ = d
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == c {
		goto b
	}
	a = c + -12
c:
	d = Fn53173(m, a+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8033(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l1 != f {
		a = a + -12
		goto c
	}
b:
	*I(p.Add(b, v(u(l0))+4)) = l1
	return
a:
	return
}
func Fn58272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, j, k i
	_, _, _ = c, e, g
	c = Fn58273(m, l0+36, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn58274(m, l0+4, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn58275(m, l0+20, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = b
	j = Fn58222(m, l0+112, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn58361(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = d, h
	b = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+376)), 0, 4)))
	d = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(c)))
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
	if e|268435456 != -1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn57688(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[58])) = j + 1
a:
	return
b:
	return
}
func Fn58382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, d, k, l i
	var n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	n = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(e)+336) <= v(n) {
		c = b
		d = e
		goto a
	}
	f = Fn59052(m, l2, 336)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	c = f
	d = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d + 336
	k = Fn58380(m, c+d, l0, l1, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
b:
	return 0
}
func Fn58545(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b i
	var f j
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*J(p.Add(a, u(l0))) = 0
	Fn58718(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		e = i(m.ExcTag)
		f = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
			Fn9058(m, b)
			a = m.M
		}
		{
			m.ExcTag = u(e)
			m.ExcVals[0] = v(f)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn58698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, d, f, g i
	_ = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	e = Fn9478(m, l1)
	a = m.M
	c = e + 1
	d = Fn9055(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+12)) = d
	g = Fn9466(m, d, l1, c)
	a = m.M
	return
}
func Fn58723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, c, e, g, h, q, f, j, r, k, l, n, s, t i
	var w i
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == e {
		goto a
	}
	g = d + -1
	if u((e-c)>>2) <= u(g) {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+g<<2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if q == d {
		l = h
		goto b
	}
f:
	f = c
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if r == d {
		l = j
		goto b
	}
	k = f + 4
	if k == e {
		goto a
	}
	f = k
	goto g
c:
	m.G0 = b + 16
	return
d:
	if n != 0 {
		goto c
	}
	s = Fn58724(m, 0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = s
	Fn58725(m, l0, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	goto c
a:
	n = 0
	goto d
b:
	n = l
	goto d
e:
	return
}
func Fn58752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, c, d, a, e, h i
	f = 0
	g = *I(p.Add(b, base.MemoryEA(m, 0, 14870640, 4)))
	c = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 42, 2))))
	d = 8
	a = (c<<(uint(d)%32) | i(u(c)>>(uint(d)%32))) & 65535
	e = g - a + -8
	if e == f {
	} else {
		base.MemoryFill(m, l0+a, i(255), e)
	}
	Fn57536(m, l0, 21, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return base.B2i32(a != 56)
}
func Fn59004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c != l0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = l1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = b
	return
c:
	Fn58989(m, 0, 505753, 415)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if d != l0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = l1
	goto b
d:
	return
}
func Fn59043(m *base.Module, l0 int32) {
	b := m.M
	var a, d, e, f, c i
	a = 48
	for {
		d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a+i(k[61]))), 0, 1))))
		if -1 < d {
		} else {
			e = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[62]))), 0, 4)))
			f = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[63]))), 0, 4)))
			Fn9018(m, e, f&2147483647)
			b = m.M
		}
		c = a + -12
		if c != 0 {
			a = c
			continue
		}
		break
		break
	}
	return
}
func Fn59127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < c {
		b = -1
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if d != 0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = 66306
	return -1
a:
	return b
b:
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if !(-1 < g) {
		*I(p.Add(a, u(l1))) = 8
		return -1
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	b = h
	goto a
}
func Fn59130(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var c, d, e, f, g i
	var h, b j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < c {
		b = -1
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if d != 0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = 66306
	return -1
a:
	return b
b:
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if !(-1 < g) {
		*I(p.Add(a, u(l1))) = 8
		return -1
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	b = h
	goto a
}
func Fn59250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, j, c, d, e, f, k, l i
	_ = k
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if b&1 == 0 {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		c = base.I32_extend16_s(b)
		if c < 0 {
			d = j
		} else {
			d = c >> 5
		}
		e = d
	} else {
		g = 2
		*H(p.Add(a, v(u(l0))+4)) = h(g)
		e = 0
	}
	f = 0
	k = Fn60381(m, l0, f, e, l1, f, -1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	return
}
func Fn59325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, j, k i
	_ = j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = 0
	b = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, b, d, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+24))
	if c == 0 {
		goto b
	}
	j = Fn60589(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+24)) = g
	return
a:
	return
}
func Fn59482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, c, d, h, j, f, k, l i
	_ = k
	e = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e < g {
		goto a
	}
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525680, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = c
	h = *I(p.Add(a, u(d)))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(c)
	if l0 == c {
		f = e
		goto b
	}
	j = Fn9478(m, l0)
	a = m.M
	f = j
b:
	k = Fn59301(m, d, l0, f, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
a:
	return
c:
	return
}
func Fn59506(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c i
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	Fn59529(m, e, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	h = *I(p.Add(a, v(u(l0))+136))
	m.G0 = b + 16
	if g != 0 {
		c = -1
	} else {
		c = h
	}
	return c
}
func Fn59516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, h, j, c, k, d, e i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b < f {
		e = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 1
	return 0
a:
	return e
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	c = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
	d = 7
e:
	*I(p.Add(a, u(l3))) = d
	e = c
	goto a
c:
	return 0
d:
	d = -126
	goto e
}
func Fn59731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, l, b, n, o, q, r, s, t, w, d, x, g, h, y i
	var z, j, k, A, e i
	f = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))))
	if l1 < l {
		e = f
	} else {
		if l1&-1024 == 55296 {
			g = 1
		} else {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if 65535 < u(l1) {
				if 1114111 < u(l1) {
					w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
					d = w + -1
				} else {
					r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
					if l1 < r {
						t = Fn60021(m, b, l1)
						a = m.M
						d = t
					} else {
						s = *I(p.Add(a, v(u(b))+12))
						d = s + -2
					}
				}
			} else {
				o = *I(p.Add(a, u(b)))
				q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+i(u(l1)>>5)&134217726)), 0, 2))))
				d = l1&63 + q
			}
			x = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+d<<1)), 0, 2))))
			g = x
		}
		h = g & 65535
		y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 2))))
		if u(h) < u(y) {
			e = f
		} else {
			z = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))))
			j = 65535
			k = h & j
			A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 26, 2))))
			e = base.B2i32(u(z) <= u(k)) & base.B2i32(u(k) < u(A&j))
		}
	}
	return e
}
func Fn59801(m *base.Module, l0 int32) {
	a := m.M
	var d, c, b, e, f, g, h, j, k i
	_ = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = d + -1
	*I(p.Add(a, u(l0))) = c
	if c != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if b == 0 {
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
	h = Fn60353(m, l0+4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn60393(m, l0)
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
func Fn59813(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto c
	}
	Fn60054(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
c:
	Fn60393(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+80)) = 0
	return
d:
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
	return
}
func Fn59895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, h, j, e, k, l, n, c, o, f, g i
	if l0 == 0 {
		return 0
	}
	d = l2
b:
	a = m.T0[l0].(func(*base.Module, i, i) i)(m, l1, base.I32_extend8_s(d))
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if a < 0 {
		g = 0
		goto d
	}
	if 55295 < u(a) {
		goto e
	}
	j = i(*H(p.Add(b, base.MemoryEA(m, v(u(i(u(a)>>4)&268435454)), 11302144, 2))))
	c = j<<2 + a&31
a:
	o = i(*H(p.Add(b, base.MemoryEA(m, v(u(c<<1)), 11302144, 2))))
	f = o & 7
	if 3 < u(f) {
		d = 0
		goto b
	}
	g = base.B2i32(f != 0)
d:
	return g
c:
	return 0
e:
	if 65535 < u(a) {
		goto f
	}
	if u(a) < 56320 {
		goto g
	}
	e = 0
h:
	k = i(*H(p.Add(b, base.MemoryEA(m, v(u(e+i(u(a)>>4)&268435454)), 11302144, 2))))
	c = k<<2 + a&31
	goto a
f:
	if u(a) <= 1114111 {
		goto i
	}
	c = 3596
	goto a
g:
	e = 640
	goto h
i:
	if !(u(a) <= 919551) {
		c = 13368
		goto a
	}
	l = i(*H(p.Add(b, base.MemoryEA(m, v(u(i(u(a)>>10)&4194302)), 11306304, 2))))
	n = i(*H(p.Add(b, base.MemoryEA(m, v(u(i(u(a)>>4)&126+l<<1)), 11302144, 2))))
	c = n<<2 + a&31
	goto a
}
func Fn59989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, z, n, o, q, r, A, g, c, h, d, j, B, s i
	var t, w, x, C, k, e, y i
	if l1 < 65536 {
		h = l1
		goto e
	}
	l = (i(u(l1)>>10) + 55232) & 65535
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto f
	}
	c = 0
a:
	if c&1 == 0 {
		y = 0
		goto g
	}
	h = l1&1023 | 56320
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != 0 {
		goto h
	}
	e = 0
b:
	y = e
g:
	return y
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f < 0 {
		goto i
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if l != z {
		goto j
	}
	n = b + 2
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l0))+12)) = f + -1
	o = 1
	if f != 0 {
		g = o
		goto c
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if u(q) < 64 {
		g = o
		goto c
	}
	c = i(u(q)>>15) ^ 3
	goto a
c:
	c = g
	goto a
i:
	A = Fn59988(m, l0, b, l)
	a = m.M
	g = A
	goto c
j:
	r = 0
	*I(p.Add(a, v(u(l0))+8)) = r
	c = r
	goto a
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if j < 0 {
		goto k
	}
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if h != B {
		goto l
	}
	s = d + 2
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+12)) = j + -1
	t = 1
	if j != 0 {
		k = t
		goto d
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if u(w) < 64 {
		k = t
		goto d
	}
	e = i(u(w)>>15) ^ 3
	goto b
d:
	e = k
	goto b
k:
	C = Fn59988(m, l0, d, h)
	a = m.M
	k = C
	goto d
l:
	x = 0
	*I(p.Add(a, v(u(l0))+8)) = x
	e = x
	goto b
}
func Fn60034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, d i
	if l3 == 0 {
		return 0
	}
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b < e {
		d = b
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if f != 0 {
		goto c
	}
b:
	*I(p.Add(a, u(l3))) = 1
	return 0
a:
	return d
c:
	c = 0
	g = Fn60035(m, l0, l1, l2, c, c, l3)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = g
		goto a
	}
	return 0
}
func Fn60178(m *base.Module) int32 {
	a := m.M
	var d, b, e, f, g, h, j, c i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18526392, 4)))
	if b == d {
		goto a
	}
	Fn60048(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = 0
	*I(p.Add(a, k[65])) = f
a:
	g = 0
	h = *I(p.Add(a, k[64]))
	if h == g {
		goto c
	}
	j = 0
	*I(p.Add(a, k[64])) = j
c:
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18526384), 4))), u(c))
	return 1
b:
	return 0
}
func Fn60426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var a, c, d, g, h, e, b i
	a = 11516768
	c = -2
c:
	d = 0
	g = *I(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l1 < g {
		b = d
		goto a
	}
	h = *I(p.Add(f, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	if l1 < h {
		goto b
	}
	e = c + 2
	if 15 < u(e) {
		b = d
		goto a
	}
	a = a + 8
	c = e
	goto c
a:
	return b
b:
	b = 1
	goto a
	goto b
}
func Fn60434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch c {
	case 0:
		a = 20687
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	if c == 12 {
		goto d
	}
b:
	a = 0
a:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	return i(u(d&a) >> (uint(e) % 32))
d:
	a = 338
	goto a
c:
	a = 49764913
	goto a
}
func Fn60542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, l0, b+12, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = Fn60543(m, l0, f, h, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		return j
	}
a:
	return 0
}
func Fn60631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn60626(m, l0, c+1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		b = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = b + 1
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(f+b<<2)), 0, 4))) = l1
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	m.T0[g].(func(*base.Module, i))(m, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn60632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, b, h, j, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn60626(m, l0, c+1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	if d == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = *I(p.Add(a, v(u(l0))+4))
		b = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(f+g<<(uint(b)%32))), 0, 4))) = 0
		h = *I(p.Add(a, v(u(l0))+12))
		j = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(h+j<<(uint(b)%32))), 0, 4))) = l1
		k = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = k + 1
	}
	return
}
func Fn60672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, g, d, h, k, e, l i
	var n, o j
	_, _ = k, l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 1))))
	if f != 1 {
		goto a
	}
	c = b + 536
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
	k = Fn9547(m, c, 0)
	a = m.M
c:
	e = *I(p.Add(a, v(u(l0))+508))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8))) = n
	l = Fn9550(m, e+536)
	a = m.M
	return
a:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8))) = o
	return
}
func Fn60716(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d, e, f i
	if l0 == 0 {
	} else {
		a = l0
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
			d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
			if -1 < d {
			} else {
				e = *I(p.Add(b, v(u(a))+8))
				f = *I(p.Add(b, v(u(a))+16))
				Fn9018(m, e, f&2147483647)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if c != 0 {
				a = c
				continue
			}
			break
			break
		}
	}
	return
}
func Fn60720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, d, g, h, k i
	var e, l j
	_ = l
	b = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	*I(p.Add(a, u(l0))) = l1
	l = Fn52220(m, l1, e, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = Fn52218(m, c, d, g, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+16)) = base.I64_extend_i32_u(h)
b:
	return
a:
	return
}
func Fn60802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, c, g, h, j, d, k, l i
	_, _ = h, l
	if l1 == 0 {
		goto b
	}
	Fn60780(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	b = 18400760
	f = i(*B(p.Add(a, base.MemoryEA(m, 18400760, 0, 1))))
	if f&15 != 0 {
		goto c
	}
	c = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if g == c {
		goto d
	}
c:
	h = Fn9547(m, b, 0)
	a = m.M
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = j + -1
	*I(p.Add(a, v(u(l0))+156)) = d
	if d != 0 {
		goto e
	}
	Fn60780(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	l = Fn9550(m, 18400760)
	a = m.M
	return
a:
	return
}
func Fn60823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = 1
	d = *I(p.Add(a, v(u(l0))+140))
	*I(p.Add(a, v(u(l0))+140)) = d | 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	Fn60821(m, l0, 350334, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn60874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h i
	var k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if b != 0 {
		d = *I(p.Add(a, v(u(l0))+8))
		if d == 0 {
		} else {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
			if c == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2080, 8)))
				*J(p.Add(a, v(u(c))+2080)) = k + 1
			}
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		g = m.T0[f].(func(*base.Module, i, i) i)(m, b, l1)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return g
	}
	return -1
}
func Fn60887(m *base.Module, l0 int32, l1 int32) int32 {
	var d u
	a := m.M
	var r, s, h, t, b, w, x, y, c, e, z, f, g, A, j, B i
	var l, n, o, q i
	_ = B
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4604, 4)))
	s = *I(p.Add(a, v(u(l1))+v(k[53])))
	if s < 0 {
		goto b
	}
	h = l1 + 4604
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h+t*36)), 0, 4)))
	if b == 0 {
		goto d
	}
	Fn27270(m, l1, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if y == 0 {
		goto a
	}
	c = b + 12
f:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(e), base.Ui32(e|-2147483648)))
	if e != z {
		goto f
	}
	f = b + 8
g:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(g), base.Ui32(g+1)))
	if g != A {
		goto g
	}
	j = 2147483647
	B = Fn9368(m, f, j)
	a = m.M
	l = *I(p.Add(a, u(c)))
	if l&j == 0 {
		goto a
	}
	n = l
h:
	o = 0
	Fn9503(m, c, o, n, o)
	a = m.M
	q = *I(p.Add(a, u(c)))
	if q&2147483647 != 0 {
		n = q
		goto h
	}
a:
	Fn9058(m, b)
	a = m.M
d:
	return 0
b:
	h = r
	goto c
e:
	return 0
}
func Fn61033(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, d, g, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 4)))
	d = Fn7885(m, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if d != 0 {
	} else {
		b = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 512, 4))) = 25253
		*I(p.Add(a, v(u(b))+508)) = 25254
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 8))) = 0
		*I(p.Add(a, v(u(b))+460)) = 0
	}
	return d
}
func Fn61085(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, b, d, e, j, k, l, f, g i
	h = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18527624, 4)))
	if c == h {
		goto a
	}
	b = c
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 448, 4)))
	k = Fn9471(m, j, l0)
	a = m.M
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4)))
	if l != 0 {
		g = d
		goto d
	}
c:
	f = *I(p.Add(a, v(u(b))+4))
	if f != 0 {
		b = f
		goto b
	}
a:
	g = 0
d:
	return g
}
func Fn61199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+g*68)), 32, 4)))
	j = Fn55796(m, h, l1, l2, 2224, 4, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = b + 16
	return j
}
func Fn61408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, d, g, e, h, j, a i
	if l0 == 0 {
		return 0
	}
	c = 0
	f = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, c, i(18701352), 4)))))
	if u(f) < u(l0) {
		a = c
		goto a
	}
	d = 0
	g = *I(p.Add(b, base.MemoryEA(m, 0, 18699164, 4)))
	e = g + l0<<8 + -256
	if e == d {
		a = d
		goto a
	}
	h = Fn61808(m, e, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	a = h
a:
	return a
b:
	return 0
}
func Fn61410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, d, g, e, h, j, a i
	if l0 == 0 {
		return 0
	}
	c = 0
	f = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, c, i(18701360), 4)))))
	if u(f) < u(l0) {
		a = c
		goto a
	}
	d = 0
	g = *I(p.Add(b, base.MemoryEA(m, 0, 18699168, 4)))
	e = g + l0<<8 + -256
	if e == d {
		a = d
		goto a
	}
	h = Fn61811(m, e, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	a = h
a:
	return a
b:
	return 0
}
func Fn61412(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, d, g, e, h, j, a i
	if l0 == 0 {
		return 0
	}
	c = 0
	f = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, c, i(18701368), 4)))))
	if u(f) < u(l0) {
		a = c
		goto a
	}
	d = 0
	g = *I(p.Add(b, base.MemoryEA(m, 0, 18699172, 4)))
	e = g + l0<<8 + -256
	if e == d {
		a = d
		goto a
	}
	h = Fn61815(m, e, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	a = h
a:
	return a
b:
	return 0
}
func Fn61439(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, c, g, h, j i
	_ = e
	d = m.G1
	a = *I(p.Add(b, base.MemoryEA(m, v(u(d+544)), 0, 4)))
	if a == 0 {
		goto a
	}
	e = 2200
	f = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, a, i(2200), 4)))))
	c = f & -4
	g = c | 1
	atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(2200), 4))), u(g))
	Fn61976(m, a+1772, l0, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = c + 6
	atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(2200), 4))), u(j))
a:
	return
b:
	return
}
func Fn61459(m *base.Module) {
	a := m.M
	var s, h, b, c, d, e, k, l, n, o, q, r, t, w i
	var f, g, x, y, z, A, B, C, D, E, F j
	s = m.G1
	h = s + 544
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if b == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 3768, 4)))
	d = *I(p.Add(a, v(u(b))+3764))
	e = *I(p.Add(a, v(u(b))+3760))
	Fn61880(m, b, c, d, e)
	a = m.M
	Fn61878(m, b, c, d, e)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 3872, 4)))
	l = *I(p.Add(a, v(u(b))+3864))
	if u(l) < u(k) {
		goto e
	}
	n = l
f:
	f = base.I64_extend_i32_u(n)
	o = *I(p.Add(a, v(u(b))+3856))
	q = *I(p.Add(a, v(u(b))+3848))
	if u(q) < u(o) {
		goto g
	}
	r = q
h:
	g = base.I64_extend_i32_u(r)
	if c == 0 {
		goto i
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 816, 8)))
	*J(p.Add(a, v(u(c))+816)) = x + 1
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 824, 8)))
	if v(g) <= v(y) {
		goto j
	}
	*J(p.Add(a, v(u(c))+824)) = g
j:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 832, 8)))
	if v(f) <= v(z) {
		goto a
	}
	*J(p.Add(a, v(u(c))+832)) = f
k:
	*I(p.Add(a, u(h))) = 0
	Fn62419(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn61835(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
d:
	return
e:
	n = k
	goto f
g:
	r = o
	goto h
a:
	goto k
i:
	if d == 0 {
		goto c
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8)))
	*J(p.Add(a, v(u(d))+544)) = A + 1
	B = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 552, 8)))
	if v(g) <= v(B) {
		goto l
	}
	*J(p.Add(a, v(u(d))+552)) = g
l:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 560, 8)))
	if v(f) <= v(C) {
		goto c
	}
	*J(p.Add(a, v(u(d))+560)) = f
c:
	if e == 0 {
		goto a
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 704, 8)))
	*J(p.Add(a, v(u(e))+704)) = D + 1
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 712, 8)))
	if v(g) <= v(E) {
		goto m
	}
	*J(p.Add(a, v(u(e))+712)) = g
m:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 720, 8)))
	if v(f) <= v(F) {
		goto a
	}
	*J(p.Add(a, v(u(e))+720)) = f
	goto a
b:
	return
}
func Fn61542(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, c, j, d i
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	g = f & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(g))
	h = base.AtomicLoad32_8u(m, b, e)
	if h != 1 {
	} else {
		c = 0
		base.AtomicStore32_8(m, b, c, c)
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18536681))
	if j != 1 {
	} else {
		d = 0
		base.AtomicStore32_8(m, d, i(18536681), d)
	}
	return
}
func Fn61559(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, c, j, d i
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	g = f & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(g))
	h = base.AtomicLoad32_8u(m, b, e)
	if h != 1 {
	} else {
		c = 0
		base.AtomicStore32_8(m, b, c, c)
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18570569))
	if j != 1 {
	} else {
		d = 0
		base.AtomicStore32_8(m, d, i(18570569), d)
	}
	return
}
func Fn61671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var b, c, a, d, e i
	if l3 == 0 {
		if l1&140654654 != 0 {
			c = 1
		} else {
			c = 2
		}
		a = c
	} else {
		b = l1 & 1025
		if b != 0 {
			*I(p.Add(f, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
			a = 2
		} else {
			a = 1
		}
	}
	if a != 2 {
		d = a
	} else {
		d = 0
	}
	if l1&1 != 0 {
		e = d
	} else {
		e = a
	}
	return e
}
func Fn62529(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11549372
	d = Fn62530(m, l0+24)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 8
	Fn62531(m, a+12)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 16
		return l0
	}
a:
	return 0
}
func Fn62531(m *base.Module, l0 int32) {
	a := m.M
	var d, c, b, g, e, f, h, j, k, l, n, o, q, r i
	_, _, _, _, _ = h, j, k, l, o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		g = *I(p.Add(a, v(u(d))+8))
		e = g - c
		if c == 0 {
		} else {
			Fn9058(m, c)
			a = m.M
			f = 1
			base.AtomicStore32_8(m, b, i(192), f)
			h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(f)))
			j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(f)))
			k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
			l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
			n = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(f)))
			if n != 0 {
			} else {
				o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
			}
			q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
			if u(e) <= u(q) {
			} else {
				r = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(r))
			}
		}
	}
	return
}
func Fn62547(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+12))
	Fn62562(m, l0, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = 0
	*I(p.Add(a, v(u(l0))+12)) = b
	c = *I(p.Add(a, v(u(l0))+4))
	if c == b {
		goto a
	}
	d = c << 2
	if d == 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, h, i(0), d)
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
b:
	return
c:
	return
}
func Fn62548(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f i
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11549424
	d = Fn62530(m, l0+24)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + 8
	Fn62549(m, a+12)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 16
		return l0
	}
a:
	return 0
}
func Fn62549(m *base.Module, l0 int32) {
	a := m.M
	var d, c, b, g, e, f, h, j, k, l, n, o, q, r i
	_, _, _, _, _ = h, j, k, l, o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
		b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		g = *I(p.Add(a, v(u(d))+8))
		e = g - c
		if c == 0 {
		} else {
			Fn9058(m, c)
			a = m.M
			f = 1
			base.AtomicStore32_8(m, b, i(192), f)
			h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(f)))
			j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(f)))
			k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
			l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
			n = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(f)))
			if n != 0 {
			} else {
				o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
			}
			q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
			if u(e) <= u(q) {
			} else {
				r = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(r))
			}
		}
	}
	return
}
func Fn62631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, d, l, e, n, o, f, q, g, a, h, c, j i
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(k) < 2 {
		goto c
	}
	d = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l1<<2)), 18667152, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l*24)), 14892660, 4)))
	n = base.B2i32(e == d)
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 76, 1))))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	q = *I(p.Add(b, v(u(l0))+72))
	if o == d {
		goto d
	}
	a = n ^ 1
b:
	switch q {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
		h = 0
	}
j:
	c = h
a:
	if c == 0 {
		j = d
		goto k
	}
c:
	j = 1
k:
	return j
d:
	g = -1
	if e == d {
		a = g
		goto b
	}
	if e < f {
		a = g
		goto b
	}
	a = base.B2i32(f < e)
	goto b
h:
	h = base.B2i32(0 < a)
	goto j
i:
	c = i(u(a) >> 31)
	goto a
g:
	c = base.B2i32(a < 1)
	goto a
f:
	c = base.B2i32(-1 < a)
	goto a
e:
	c = base.B2i32(a == 0)
	goto a
}
func Fn62665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, d, l, e, n, o, f, q, g, a, h, c, j i
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == 0 {
		goto c
	}
	d = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l1<<2)), 18667152, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l*24)), 14892660, 4)))
	n = base.B2i32(e == d)
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 48, 1))))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 52, 4)))
	q = *I(p.Add(b, v(u(l0))+44))
	if o == d {
		goto d
	}
	a = n ^ 1
b:
	switch q {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
		h = 0
	}
j:
	c = h
a:
	if c == 0 {
		j = d
		goto k
	}
c:
	j = 1
k:
	return j
d:
	g = -1
	if e == d {
		a = g
		goto b
	}
	if e < f {
		a = g
		goto b
	}
	a = base.B2i32(f < e)
	goto b
h:
	h = base.B2i32(0 < a)
	goto j
i:
	c = i(u(a) >> 31)
	goto a
g:
	c = base.B2i32(a < 1)
	goto a
f:
	c = base.B2i32(-1 < a)
	goto a
e:
	c = base.B2i32(a == 0)
	goto a
}
func Fn62711(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541032), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62728(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18542416), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62744(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if f == 256 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + g + -256
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62758(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541724), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62821(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541032), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62852(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18542416), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62882(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if f == 256 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + g + -256
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62896(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541724), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62927(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541032), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701452, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62943(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18542416), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701452, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62959(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if f == 256 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + g + -256
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701452, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn62973(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541724), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701452, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63008(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn9012(m, 192)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = 0
	*I(p.Add(b, v(u(a))+4)) = 15045428
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = 0
	*I(p.Add(b, u(a))) = 11556296
	*I(p.Add(b, v(u(a))+8)) = a + 184
	return a
}
func Fn63037(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if f == 256 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + g + -256
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18695440, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63041(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, h, d, e, f i
	var g j
	a = Fn9012(m, 1050368)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+8)) = a + 1050360
	*I(p.Add(c, v(u(a))+4)) = 15045812
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 384, 4))) = d
	*B(p.Add(c, v(u(a))+188)) = b(d)
	*I(p.Add(c, v(u(a))+184)) = d
	e = 15060140
	*I(p.Add(c, v(u(a))+180)) = e
	g = 0
	*J(p.Add(c, v(u(a))+172)) = g
	*I(p.Add(c, u(a))) = 11556612
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 672, 4))) = d
	*B(p.Add(c, v(u(a))+476)) = b(d)
	*I(p.Add(c, v(u(a))+472)) = d
	*I(p.Add(c, v(u(a))+468)) = e
	*I(p.Add(c, v(u(a))+464)) = d
	*J(p.Add(c, v(u(a))+456)) = g
	*B(p.Add(c, v(u(a))+192)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 872, 4))) = d
	*B(p.Add(c, v(u(a))+480)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 1068, 4))) = d
	*B(p.Add(c, v(u(a))+680)) = b(d)
	*B(p.Add(c, v(u(a))+876)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	f = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 1050360, 4))) = f
	*I(p.Add(c, u(a))) = 11556840
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 1050364, 4))) = f
	return a
}
func Fn63172(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541032), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63188(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18542416), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63204(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if f == 256 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + g + -256
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63220(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541724), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63421(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+32)) = b
	e = *I(p.Add(a, v(u(l0))+24))
	if u(b) < u(e) {
		*I(p.Add(a, v(u(l0))+36)) = b + 1
		f = *I(p.Add(a, v(u(l0))+20))
		c = 0
		d = f + b*544
	} else {
		c = 137
		d = 0
	}
	*I(p.Add(a, v(u(l0))+28)) = d
	return c
}
func Fn63475(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	*I(p.Add(a, v(u(l0))+160)) = e
	if e != 0 {
		d = 137
		goto a
	}
b:
	b = Fn63476(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+160))
	c = g + 1
	*I(p.Add(a, v(u(l0))+164)) = c
	*I(p.Add(a, v(u(l0))+160)) = c
	if b == 0 {
		d = b
		goto a
	}
	if c == 0 {
		goto b
	}
	d = b
a:
	return d
c:
	return 0
}
func Fn63504(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541032), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63519(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18542416), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63534(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if f == 256 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + g + -256
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63547(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541724), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
			c = e + g + -128
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63794(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 696)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15051188
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 688, 8))) = c
	*I(p.Add(b, u(a))) = 11568204
	*I(p.Add(b, v(u(a))+552)) = 0
	*I(p.Add(b, v(u(a))+8)) = a + 688
	return a
}
func Fn63799(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, j, k, l, b i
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
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	*I(p.Add(a, v(u(l0))+688)) = d
	g = Fn23817(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(g) <= u(d) {
		b = c
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+688))
	Fn63800(m, l0, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+688))
	*I(p.Add(a, v(u(l0))+692)) = l + 1
	b = 0
b:
	return b
a:
	return 0
}
func Fn63821(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, e, k, b i
	c = 137
	f = Fn23808(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1308, 4)))
	*I(p.Add(a, v(u(l0))+1304)) = d
	h = Fn23817(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if u(h) <= u(d) {
		b = c
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+1304))
	*I(p.Add(a, v(u(l0))+1308)) = e + 1
	Fn63822(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn63836(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h i
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if f == 256 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + g + -256
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18695420, 4)))
	return base.I64_extend_i32_u(h * c)
}
func Fn63841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, e, j, k, l, g, h, n, o, s, t, b, f, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(r) < 2 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	j = base.B2i32(e == d)
	k = l1 + 4
	l = l0 + 77
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	h = i(*B(p.Add(a, v(u(l0))+76)))
	n = *I(p.Add(a, v(u(l0))+72))
	if n != 0 {
		goto e
	}
	o = j & h
	if e == d {
		f = o
		goto b
	}
	if h != 0 {
		f = o
		goto b
	}
	if g == e {
		goto f
	}
	c = 0
a:
	if c == 0 {
		q = d
		goto g
	}
d:
	q = 1
g:
	return q
b:
	c = f
	goto a
e:
	if h == 0 {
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
		f = 0
		goto b
	}
f:
	s = Fn9479(m, k, l, g)
	a = m.M
	c = base.B2i32(s == 0)
	goto a
h:
	if e == d {
		b = -1
		goto c
	}
	t = Fn9479(m, k, l, g)
	a = m.M
	b = t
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
func Fn63903(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 36)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15052352
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 8))) = c
	*I(p.Add(b, u(a))) = 11569536
	*I(p.Add(b, v(u(a))+8)) = a + 24
	*J(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 8))) = c
	return a
}
func Fn63907(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(b, v(u(l0))+24)) = a
	if u(a) <= 15 {
		*I(p.Add(b, v(u(l0))+28)) = a + 1
		c = 0
		d = a<<4 + 15052096
	} else {
		c = 137
		d = 0
	}
	*I(p.Add(b, v(u(l0))+20)) = d
	return c
}
func Fn63937(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn9012(m, 60)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(b, v(u(a))+4)) = 15052736
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 4))) = 0
	*J(p.Add(b, v(u(a))+48)) = 4294967297
	*I(p.Add(b, u(a))) = 11570004
	*I(p.Add(b, v(u(a))+8)) = a + 48
	return a
}
func Fn63952(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn9012(m, 76)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(b, v(u(a))+4)) = 15052864
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 4))) = 0
	*J(p.Add(b, v(u(a))+64)) = 4294967297
	*I(p.Add(b, u(a))) = 11570284
	*I(p.Add(b, v(u(a))+8)) = a + 64
	return a
}
func Fn63984(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn9012(m, 36)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(b, v(u(a))+4)) = 15053120
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))) = 0
	*J(p.Add(b, v(u(a))+24)) = 4294967297
	*I(p.Add(b, u(a))) = 11570740
	*I(p.Add(b, v(u(a))+8)) = a + 24
	return a
}
func Fn64178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, l, f, x, n, g, y, z, o, c, A, h, C, D, q, b i
	var E, r, d, k i
	var s, e, t j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if w == 0 {
		goto d
	}
	l = 0
	f = l0 + 40
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = Fn61831(m, 18574840, x)
	a = m.M
	if n != 0 {
		goto f
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	y = *I(p.Add(a, v(u(f))+8))
	switch y {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		o = 0
	case 4:
		goto j
	}
k:
	c = o
a:
	if c == 0 {
		k = l
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+4))
	if u(A) < 2 {
		goto d
	}
	h = l0 + 64
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	C = base.B2i32(e == 0)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if D != 1 {
		goto l
	}
	b = C ^ 1
c:
	E = *I(p.Add(a, v(u(h))+8))
	switch E {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
		r = 0
	}
r:
	d = r
b:
	if d == 0 {
		k = l
		goto e
	}
d:
	k = 1
e:
	return k
f:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 504, 8)))
	z = Fn63385(m, f, base.B2i32(s == 0), s)
	a = m.M
	o = z
	goto k
j:
	c = base.B2i32(g&255 == 0)
	goto a
i:
	c = 1
	goto a
h:
	c = base.B2i32(g&255 != 0)
	goto a
g:
	c = base.B2i32(g&255 != 0)
	goto a
l:
	q = -1
	if e == 0 {
		b = q
		goto c
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if v(e) < v(t) {
		b = q
		goto c
	}
	b = base.B2i32(v(t) < v(e))
	goto c
p:
	r = base.B2i32(0 < b)
	goto r
q:
	d = i(u(b) >> 31)
	goto b
o:
	d = base.B2i32(b < 1)
	goto b
n:
	d = base.B2i32(-1 < b)
	goto b
m:
	d = base.B2i32(b == 0)
	goto b
}
func Fn64290(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+32)) = b
	e = *I(p.Add(a, v(u(l0))+24))
	if u(b) < u(e) {
		*I(p.Add(a, v(u(l0))+36)) = b + 1
		f = *I(p.Add(a, v(u(l0))+20))
		c = 0
		d = f + b*1128
	} else {
		c = 137
		d = 0
	}
	*I(p.Add(a, v(u(l0))+28)) = d
	return c
}
func Fn64517(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	_ = g
	c = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 0 {
		goto b
	}
	b = d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn64520(m, c, b, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto c
	}
b:
	g = Fn64478(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn64546(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn64608(m *base.Module) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = Fn52206(m, 2112, 0)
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
			base.MemoryFill(m, a, i(0), i(2104))
			*J(p.Add(b, base.MemoryEA(m, v(u(a)), 2104, 8))) = 1
		}
		return a
	}
}
func Fn64642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, g, o, q, h, j, r, c, s, d, t, w, x, y, l i
	var e, z, A, C, D i
	_, _, _, _, _ = q, s, z, C, D
	f = 23987804
	n = i(*B(p.Add(a, base.MemoryEA(m, 23987804, 0, 1))))
	if n&15 != 0 {
		goto b
	}
	g = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if o == g {
		goto c
	}
b:
	q = Fn9547(m, f, 0)
	a = m.M
c:
	h = 1
	j = l1&h | 8
	r = m.G0
	c = r - 16
	m.G0 = c
	s = Fn9566(m, h, c+12)
	a = m.M
	Fn9501(m, 17643840)
	a = m.M
	if l0 == 0 {
		goto d
	}
	d = Fn9483(m, l0, 31)
	a = m.M
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, i(17643856), l0, d)
e:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17643856, 1))) = b(t)
f:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 14761852, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, 0, 17643888, 4))) = j
	if j&8 == x {
		goto a
	}
	y = *I(p.Add(a, k[66]))
	if -1 < y {
		goto a
	}
	l = 0
	e = Fn9088(m, 3, 8194, l)
	a = m.M
	*I(p.Add(a, k[66])) = e
	if e < l {
		goto a
	}
	z = Fn9079(m, e, 9719960, 12)
	a = m.M
a:
	Fn9502(m, 17643840)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	C = Fn9566(m, A, 0)
	a = m.M
	m.G0 = c + 16
	D = Fn9550(m, 23987804)
	a = m.M
	return 0
d:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 17643856, 1))) = b(w)
	goto f
}
func Fn64865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, c, j, d, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 3080, 4)))
	b = Fn14724(m, e, f, l2+8, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b != 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, u(l1)))
			d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 304, 4)))
			if d == 0 {
			} else {
				k = *I(p.Add(a, v(u(l1))+56))
				base.MemoryCopy(m, c, k, d)
			}
		}
	}
	return b
}
func Fn65101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, h, c, k, l, n, o, q, r i
	var e, f j
	g = m.G0
	d = Fn9798(m, 128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	e = base.I64_extend_i32_u(l2)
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
		goto a
	}
	l = i(*B(p.Add(a, v(u(c))+107)))
	if l&1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+80)) = 22
a:
	n = 1
	*B(p.Add(a, v(u(c))+103)) = b(n)
c:
	o = Fn65102(m, l0, d, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return o
	}
b:
	m.ExcPending = 0
	m.G0 = g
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
func Fn65113(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var f, d, g, c, h, k, l, n, o, q i
	var e j
	f = m.G0
	d = Fn9798(m, 128)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	c = Fn12990(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l2
	*I(p.Add(a, u(c))) = 9948728
	h = 8
	*B(p.Add(a, v(u(c))+98)) = b(h)
	*I(p.Add(a, v(u(c))+80)) = 21
	if l2 < e {
		goto a
	}
	k = i(*B(p.Add(a, v(u(c))+107)))
	if k&1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+80)) = 22
a:
	l = 1
	*B(p.Add(a, v(u(c))+103)) = b(l)
c:
	n = Fn65102(m, l0, d, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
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
func Fn65161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, k, l, h, c i
	var n j
	d = 1
	if l0 == 0 {
		c = d
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if e == 0 {
			c = d
		} else {
			f = 1
			g = e + l1<<3
			k = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
			if k != f {
				h = f
			} else {
				l = *I(p.Add(a, u(g)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = n
				h = 0
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(h)
			c = 0
		}
	}
	return c
}
func Fn65162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, h, k, g, c i
	var l j
	d = 1
	if l0 == 0 {
		c = d
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if e == 0 {
			c = d
		} else {
			f = e + l1<<3
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
			if h != 2 {
				g = 1
			} else {
				k = *I(p.Add(a, u(f)))
				l = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = l
				g = 0
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(g)
			c = 0
		}
	}
	return c
}
func Fn65163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, k, l, j, c i
	var n d
	e = 1
	if l0 == 0 {
		c = e
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if f == 0 {
			c = e
		} else {
			g = 3
			h = f + l1<<(uint(g)%32)
			k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
			if k != g {
				j = 1
			} else {
				l = *I(p.Add(a, u(h)))
				n = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = n
				j = 0
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(j)
			c = 0
		}
	}
	return c
}
func Fn65213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g i
	var h j
	c = m.G0
	b = Fn9012(m, 124)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn65216(m, b, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA32(m, 0, 23988284, 23988288))) = e
		return
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, b, 124)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn65255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, a, c, d i
	if u(l2) < u(l5) {
		b = l2
	} else {
		b = l5
	}
	if u(l3) < u(b) {
		a = l3
	} else {
		a = b
	}
	if l1 == l4 {
	} else {
		if a == 0 {
		} else {
			if a == 0 {
			} else {
				base.MemoryCopy(m, l1, l4, a)
			}
		}
	}
	c = Fn65360(m, l0, l1, l1+a, l1+l2, l3-a, l6)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn65271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var a, c, d, e, f, b, g, h, j i
	if u(l2) <= u(l1) {
		j = 0
	} else {
		a = l1
		c = 0
		for {
			d = 1
			e = i(*S(p.Add(k, base.MemoryEA(m, v(u(a)), 0, 1))))
			if e < 0 {
				f = 2
			} else {
				f = d
			}
			if u((e+95)&255) < 63 {
				b = d
			} else {
				b = f
			}
			g = b + c
			h = a + b
			if u(h) < u(l2) {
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
func Fn65343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d, k, l, e, n, f, g, h, j i
	if u(l2) <= u(l1) {
		j = 0
		goto a
	}
	a = l1
	c = 0
b:
	d = c + 1
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 4, 4)))
	e = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0, a, l2)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	f = 1
	if u(f) < u(e) {
		goto d
	}
	g = f
e:
	h = a + g
	if u(h) < u(l2) {
		a = h
		c = d
		goto b
	}
	j = d
a:
	return j
c:
	return 0
d:
	g = e
	goto e
}
func Fn65402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var a, c, d, e, f, b, g, h, j i
	if u(l2) <= u(l1) {
		j = 0
	} else {
		a = l1
		c = 0
		for {
			d = 1
			e = i(*S(p.Add(k, base.MemoryEA(m, v(u(a)), 0, 1))))
			if e < 0 {
				f = 2
			} else {
				f = d
			}
			if u((e+95)&255) < 63 {
				b = d
			} else {
				b = f
			}
			g = b + c
			h = a + b
			if u(h) < u(l2) {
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
func Fn65440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, a, d, e, f i
	var g j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(b, v(u(a))+8)) = e
	g = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = g
	Fn65441(m, l0, a, l1, l2, l3, l4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn65514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b, d, e, f, g i
	a = l2
b:
	if a < 4 {
		goto a
	}
	b = l1 + -4 + a
	d = i(*B(p.Add(c, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	if d != 32 {
		goto a
	}
	e = i(*B(p.Add(c, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 1))))
	if g == 0 {
		a = a + -4
		goto b
	}
a:
	return a
}
func Fn65635(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
func Fn65671(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, d j
	var c, g, h, k, a i
	e = j(*U(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4))))
	f = j(*U(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4))))
	d = e*24 + f
	if 838 < v(d) {
		goto b
	}
	c = 0
	if d != 838 {
		a = c
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g != 59 {
		a = c
		goto a
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h != 59 {
		a = c
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if k == 0 {
		a = c
		goto a
	}
b:
	a = 1
a:
	return a
}
func Fn65699(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, f, g, h, k, l i
	var n, b, c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+8))
	n = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	b = base.I64_extend_i32_u(d<<6|e<<12|f)<<24 | base.I64_extend_i32_u((g*13+h)<<5|k)<<41 + n
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if l != 0 {
		c = 0 - b
	} else {
		c = b
	}
	return c
}
func Fn65727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, k, c, l, n, o, d i
	var q, r j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	b = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9463(m, l0+4, b, 16)
	a = m.M
	if h != 0 {
		c = 0
		goto b
	}
	k = Fn65735(m, l0+20, b+16)
	a = m.M
	c = k
b:
	if c == 0 {
		d = 0
		goto c
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	q = m.T0[n].(func(*base.Module, i) j)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	d = base.B2i32(q == r)
c:
	return d
a:
	return 0
}
func Fn65934(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, g, c, h, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	b = l1 - e
	if u(b) <= u(d) {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
		c = d
		for {
			h = Fn65935(m, l0, e+c, l2, b, g, 0)
			a = m.M
			f = h + c
			if u(f) < u(b) {
				c = f
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+28)) = b
	return
}
func Fn65982(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g i
	_ = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30120, 4)))
	switch c + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+v(k[68])))
	e = Fn65988(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	b = 0
	*I(p.Add(a, v(u(l0))+v(k[69]))) = b
	*J(p.Add(a, v(u(l0))+v(k[68]))) = 0
	return b
a:
	g = *I(p.Add(a, v(u(l0))+v(k[67])))
	return g
b:
	*I(p.Add(a, v(u(l0))+v(k[69]))) = 0
	goto a
c:
	return 0
}
func Fn66067(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, f, e, l, g, b, n, o, q, h, c, r, s, t, j, d i
	var w, x, y i
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if k&1 == 0 {
	} else {
		f = l0 + 4
		e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		if e&1 == 0 {
			g = e
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 0, 4)))
			g = l
		}
		if g != 0 {
		} else {
			b = e & -2
			if b == 0 {
			} else {
				n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
				if -1 < n {
				} else {
					o = *I(p.Add(a, v(u(b))+4))
					q = *I(p.Add(a, v(u(b))+12))
					Fn9018(m, o, q&2147483647)
					a = m.M
				}
				Fn9018(m, b, 16)
				a = m.M
			}
			*I(p.Add(a, u(f))) = 0
		}
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4)))
	if h == 2 {
	} else {
		c = h ^ 2
		if c&3 != 0 {
		} else {
			r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < r {
			} else {
				s = *I(p.Add(a, u(c)))
				t = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, s, t&2147483647)
				a = m.M
			}
			Fn9018(m, c, 12)
			a = m.M
		}
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4)))
	if j == 2 {
	} else {
		d = j ^ 2
		if d&3 != 0 {
		} else {
			w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
			if -1 < w {
			} else {
				x = *I(p.Add(a, u(d)))
				y = *I(p.Add(a, v(u(d))+8))
				Fn9018(m, x, y&2147483647)
				a = m.M
			}
			Fn9018(m, d, 12)
			a = m.M
		}
	}
	return l0
}
func Fn66378(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = b + (d-b+3)&-4
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, e-c)
		a = m.M
	}
	return l0
}
