package p289

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p288"
	"sync/atomic"
	p "unsafe"
)

func Fn282(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, b, e, j, k, d, f, l, n, o, q, g i
	_ = n
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	e = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	if l0 == c {
		d = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		d = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = k
a:
	f = Fn1286(m, d, 256)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f == 0 {
		g = e
		goto c
	}
	n = Fn1277(m, f, 105, 0, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(b))+12))
	g = q
c:
	m.G0 = b + 16
	return g
b:
	return 0
}
func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, g, c, d, h, j, k, e, l, n, o, a i
	f = Fn3258(m, l0, 890277)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	c = 0
	d = Fn3220(m, l0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 1 {
		a = c
		goto b
	}
	if l2 == i(u(d)>>3) {
		goto c
	}
	a = c
b:
	return a
c:
	n = Fn3268(m, l0, l1, l2)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	a = n
	goto b
d:
	j = Fn3258(m, l0, 1004420)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	e = 0
	if u(l2) < 3 {
		a = e
		goto b
	}
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if l != 4 {
		a = e
		goto b
	}
	goto c
a:
	return 0
}
func Fn923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, b, g, k, l, n, o, q, c, r, d i
	var s j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if f != 256 {
		d = 1
		goto b
	}
	e = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 266, 2))))
	k = g + e
	*H(p.Add(a, v(u(b))+266)) = h(k)
	s = j(*H(p.Add(a, v(u(b))+264)))
	l = Fn3788(m, l1, s, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = e
		goto b
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 523650, 1015, 502317)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = c
b:
	return d
a:
	return 0
}
func Fn931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, b, f, g, n, o, e, h, d i
	j = m.G0
	c = j - 16
	m.G0 = c
	if l2 == 257 {
		goto b
	}
	k = Fn3775(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = c + 16
	return d
b:
	b = 0
	f = c + 12
	if f == b {
		e = b
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if g == 0 {
		e = b
		goto c
	}
	n = *I(p.Add(a, v(u(l1))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = n - o
	e = 1
c:
	if e == 0 {
		d = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if h < 0 {
		d = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = 0
	*I(p.Add(a, v(u(l0))+176)) = h
	d = 1
	goto a
d:
	return 0
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, k, d, l i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = *I(p.Add(a, u(l0)))
	c = Fn1115(m, 0, b+12, g, l1, l2, l3)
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
	Fn2573(m, 526834, 73, 38265)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 13, 110, d, d)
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
func Fn1530(m *base.Module, l0 int32, l1 int32) int32 {
	var c, d, a, e, f, g, b, h, j, k i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 531510, 289, 269218)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 14, 105, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l1 != 0 {
		goto c
	}
	Fn2571(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531510, 294, 269218)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 14, 107, b, b)
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
c:
	j = Fn1496(m, l0, l1)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn2143(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, j, b, k, c, d, l, n, o, q, r, s, e i
	f = Fn1365(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f
	h = Fn1365(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h
	b = Fn1365(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*I(p.Add(a, v(u(l0))+16)) = b
	d = *I(p.Add(a, v(u(l0))+8))
	if d == c {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+12))
	if l == 0 {
		goto b
	}
	if b != 0 {
		e = 1
		goto c
	}
b:
	Fn1363(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+12))
	Fn1363(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+16))
	Fn1363(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
c:
	return e
a:
	return 0
}
func Fn2321(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, c, d, h, j, e, f i
	b = Fn3731(m, 32, 528659, 55)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		f = 0
		goto b
	}
	c = 4096
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	d = Fn3731(m, c, 528659, 60)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	if d != 0 {
		goto c
	}
	Fn3734(m, b, 528659, 62)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	return f
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = b
	e = 1
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, v(u(l0))+28)) = 0
	f = e
	goto b
}
func Fn2570(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, h, j, d, k, l, e, f, n i
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn2550(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	if c == 0 {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 4)))
		if l0 != 0 {
			d = 0
		} else {
			d = -1
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
		k = *I(p.Add(a, v(u(b))+8))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d ^ -1
		l = *I(p.Add(a, v(u(b))+12))
		e = 2
		f = c + j<<(uint(e)%32)
		n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		*I(p.Add(a, u(f))) = n | l&e
	}
	m.G0 = b + 16
	return
}
func Fn2625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, j, k, e, l i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn2612(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	if c == d {
		e = d
		goto b
	}
	h = Fn2624(m, l3, l4, l5, b+12, c, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2603(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = h
b:
	if l6 == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = l
c:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn3220(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, h, j, b, k, l, c, n, g i
	if l0 == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, v(u(l0))+8))
	if e == 0 {
		b = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	if f == 0 {
		b = d
		goto b
	}
	h = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = h
b:
	if 0 < b {
		g = b
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531237, 71, 111974)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 166, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = c
d:
	return g
a:
	return 0
}
func Fn3275(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, h, j, b, k, l, c, n, g i
	if l0 == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	e = *I(p.Add(a, v(u(l0))+8))
	if e == 0 {
		b = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	if f == 0 {
		b = d
		goto b
	}
	h = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = h
b:
	if 0 < b {
		g = b
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531237, 1877, 360239)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 167, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = c
d:
	return g
a:
	return 0
}
func Fn3467(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, f, g, h, j, k, a i
	b = 0
	if 65535 < u(l1) {
		a = b
		goto a
	}
	if u(l1) < 256 {
		goto d
	}
	c = Fn3788(m, l0, 130, 1)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c == 0 {
		a = b
		goto a
	}
	e = Fn3788(m, l0, base.I64_extend_i32_u(l1), 2)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	a = b
a:
	return a
c:
	a = 1
	goto a
d:
	if u(l1) < 128 {
		goto e
	}
	g = Fn3788(m, l0, 129, 1)
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		a = b
		goto a
	}
e:
	j = Fn3788(m, l0, base.I64_extend_i32_u(l1), 1)
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		a = b
		goto a
	}
	goto c
b:
	return 0
}
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, j, k, c, l, d, n, o, q, r, e i
	_, _ = j, q
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	h = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	j = Fn9386(m, h, 1561491, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn1313(m, l1, 238545)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	d = 0
	n = Fn4231(m, c, d, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn1260(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = n
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn3724(m *base.Module, l0 int32) {
	a := m.M
	var c, k, l, n, b, h, o, j, e, f, q, r, s, d, g, t i
	var w, x, y i
	_, _ = w, y
	c = Fn3719(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if c == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = Fn9564(m, l)
	a = m.M
	if base.B2i32(n == 0) == 0 {
		goto c
	}
	b = 0
e:
	h = *I(p.Add(a, u(c)))
	if h != 0 {
		goto f
	}
	j = -1
g:
	if j <= b {
		goto a
	}
	e = *I(p.Add(a, u(c)))
	f = 0
	if e == f {
		d = f
		goto b
	}
	if b < 0 {
		d = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q <= b {
		d = 0
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+b<<2)), 0, 4)))
	d = s
b:
	if d != l0 {
		goto h
	}
	g = *I(p.Add(a, u(c)))
	if g == 0 {
		goto a
	}
	if b < 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t <= b {
		goto a
	}
	w = Fn4787(m, g, b)
	a = m.M
a:
	x = *I(p.Add(a, v(u(c))+4))
	y = Fn9562(m, x)
	a = m.M
c:
	return
d:
	return
h:
	b = b + 1
	goto e
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = o
	goto g
}
func Fn3810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g i
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 530304, 369, 348638)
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
	c = Fn3803(m, l0, l1, l3, l3, 5, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	return 0
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l2
	return 1
}
func Fn4228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, c, d, e, b, f, g, h, j, k, l, n i
	_, _ = g, l
	a = Fn1259(m, 9376888)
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
	Fn2573(m, 520522, 286, 38475)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 9, 524295, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn1277(m, a, 106, 0, l0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn4225(m, a, l1, l2, l3, l4, l5)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn1260(m, a)
	n = m.ExcPending
	if n == 0 {
		return j
	}
a:
	return 0
}
func Fn4235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, c, d, e, b, f, g, h, j, k, l, n i
	_, _ = g, l
	a = Fn1259(m, 9376888)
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
	Fn2573(m, 520522, 416, 37372)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 9, 524295, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn1277(m, a, 106, 0, l0)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn4230(m, a, l1, l2, l3, l4, l5)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn1260(m, a)
	n = m.ExcPending
	if n == 0 {
		return j
	}
a:
	return 0
}
func Fn4317(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, g, h, j, c, k, d, e, l, n, o, f i
	if l1 != 0 {
		d = l1
		e = 0
		goto b
	}
	b = 0
	a = Fn5490(m, b, b)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		d = a
		e = a
		goto b
	}
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 523979, 112, 397021)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 33, 524299, c, c)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	l = Fn4330(m, l0, 52, 23, d)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		f = 1
		goto c
	}
	Fn1039(m, e)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
c:
	return f
a:
	return 0
}
func Fn4390(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var j, l, k, e, d, f, b, g, n, o, q, c, r, s, h, t i
	var w, x, y, z i
	_ = w
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j != 0 {
		goto e
	}
	k = -1
f:
	e = 0
	d = k
c:
	if d < 1 {
		goto g
	}
	f = *I(p.Add(a, v(u(l1))+4))
	b = d + -1
	g = 0
	if f == g {
		c = g
		goto a
	}
	if b < 0 {
		c = g
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n <= b {
		c = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+b<<2)), 0, 4)))
	c = q
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if r != s {
		d = b
		goto c
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h == 0 {
		goto b
	}
	if b < 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t <= b {
		goto b
	}
	w = Fn4787(m, h, b)
	a = m.M
b:
	Fn4373(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	e = e + 1
	d = b
	goto c
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = l
	goto f
g:
	if e == 0 {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn4388(m, y, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
h:
	return
d:
	return
}
func Fn4417(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, j, l, n, o, e i
	b = -28
c:
	c = b + 4
	if c == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
	g = Fn4437(m, l0, f, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = c
		goto c
	}
b:
	e = 0
e:
	return e
d:
	d = 1
	j = Fn4441(m, l0, 141149, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j != 1 {
		goto b
	}
	n = Fn4441(m, l0, 254631, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 2 {
		e = d
		goto e
	}
	goto b
a:
	return 0
}
func Fn4451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, d, k, l, n, o, q, e, r, s i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if c == 0 {
		d = b
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = m.T0[c].(func(*base.Module, i) i)(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, k, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	if e == 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+4))
	m.T0[e].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	return n
c:
	j = *I(p.Add(a, u(l0)))
	d = j
	goto b
a:
	return 0
}
func Fn5385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, g, d, e, f, h, j, k, l, b i
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	f = *I(p.Add(a, v(u(d))+24))
	if f != 0 {
		goto d
	}
	if e != 0 {
		goto b
	}
	b = c
a:
	return b
e:
	k = m.T0[f].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	b = k
	goto a
b:
	h = m.T0[e].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return h
d:
	if e == 0 {
		goto e
	}
	goto b
c:
	return 0
}
func Fn5455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, w, x, b, j, y, k, e, f, z, A, C, c, g, D, l i
	var E, F, G, n, o, q, h, H, r, J, K, L, s, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if w&4 != 0 {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if x&3 == 0 {
		goto b
	}
	b = 0
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if j != 0 {
		goto f
	}
	k = -1
g:
	if b < k {
		goto h
	}
	return 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	r = h - H
	if r != 0 {
		s = r
		goto c
	}
	if h != 0 {
		goto i
	}
	t = 0
j:
	return base.B2i32(t == 0)
k:
	return 1
h:
	e = *I(p.Add(a, v(u(d))+12))
	f = 0
	if e == f {
		c = f
		goto a
	}
	if b < 0 {
		c = f
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z <= b {
		c = 0
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+b<<2)), 0, 4)))
	c = C
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	l = g - D
	if l != 0 {
		n = l
		goto d
	}
	if g != 0 {
		goto l
	}
	o = 0
m:
	if o != 0 {
		b = b + 1
		goto e
	}
	goto k
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = y
	goto g
d:
	o = n
	goto m
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	G = Fn9463(m, E, F, g)
	a = m.M
	n = G
	goto d
c:
	t = s
	goto j
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	L = Fn9463(m, J, K, h)
	a = m.M
	s = L
	goto c
}
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, h, e, f, j, b, k, l, n, o, g, q, r, s, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l2 != 0 {
		e = l2
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = h
c:
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = Fn5457(m, f, e, j&16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		c = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = n
	o = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = o | 4
	g = 1
	q = Fn5453(m, l0, b, l3, l4, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = g
		goto b
	}
	Fn5456(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
b:
	return c
a:
	return 0
}
func Fn5629(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d, j, k, b, l, e i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 520594, 460, 1077468)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 11, 786690, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d != 0 {
		e = d
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520594, 466, 1077468)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 114, b, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = b
c:
	return e
a:
	return 0
}
func Fn5873(m *base.Module, l0 int32) int32 {
	var a, c, b, d, e, f i
	a = Fn3730(m, 848, 531769, 340)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	base.MemoryCopy(m, a, l0, i(848))
	b = 624
	d = Fn4095(m, a+b, l0+b, a+128, a+376)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	return a
b:
	return 0
a:
	return 0
c:
	Fn3734(m, a, 531769, 345)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var e, f, b, a, d i
	e = 0
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		a = l5
		goto b
	}
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		a = l5
		goto b
	}
	if u(l5) < u(b) {
		d = e
		goto c
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = l4 + l5 - b
	a = l5 - b
b:
	if u(l3) < u(a) {
		d = e
		goto c
	}
	if l1 == 0 {
		goto a
	}
	if l4 == l1 {
		goto a
	}
	if a == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, l4, a)
a:
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = a
	d = 1
c:
	return d
}
func Fn6066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) {
	a := m.M
	var e, f, c, g, h, j, d i
	if l5&512 == 0 {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
		f = e | 64
		*B(p.Add(a, v(u(l0))+80)) = b(f)
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = l6
	*I(p.Add(a, v(u(l0))+56)) = l4
	c = 3
	*I(p.Add(a, v(u(l0))+64)) = i(u(l3) >> (uint(c) % 32))
	*I(p.Add(a, v(u(l0))+60)) = i(u(l1) >> (uint(c) % 32))
	*I(p.Add(a, v(u(l0))+68)) = i(u(l2) >> (uint(c) % 32))
	g = i(*B(p.Add(a, v(u(l0))+80)))
	h = g | i(u(base.I32_wrap_i64(l5))>>(uint(c)%32))&32 | 1
	*B(p.Add(a, v(u(l0))+80)) = b(h)
	if l7 == 0 {
	} else {
		if l7 != 0 {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
			d = j
		} else {
			d = 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = d
	}
	return
}
func Fn6086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, j, k, l, c i
	b = 0
	if l2 == b {
		c = b
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if f&21 != 20 {
		c = b
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+8))
	if u(d) < u(l2) {
		c = b
		goto a
	}
	e = l0 + 53
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, e+d-l2, l1, l2)
b:
	g = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l0, e, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		c = b
		goto a
	}
	*I(p.Add(a, v(u(l0))+48)) = 2
	c = 1
a:
	return c
c:
	return 0
}
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, n, f, c, j, o, g, d, k, q, h, e, r, s, t i
	var w i
	b = l0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch l {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	b = b + 8
	goto e
b:
	c = l0
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto i
	}
	if j != 10 {
		goto j
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	g = o
k:
	d = l0
l:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k == 0 {
		goto m
	}
	if k != 40 {
		goto n
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	h = q
o:
	if f == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	e = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	s = m.T0[h].(func(*base.Module, i, i, i) i)(m, e, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		goto d
	}
	return e
f:
	f = 0
	goto b
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	f = n
	goto b
i:
	g = 0
	goto k
j:
	c = c + 8
	goto h
m:
	h = 0
	goto o
n:
	d = d + 8
	goto l
a:
	return 0
d:
	m.T0[g].(func(*base.Module, i))(m, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
c:
	return 0
}
func Fn6915(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, c, q, r, s i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn6914(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = Fn5724(m, f, g, b+16, b+20)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	n = Fn5724(m, k, l, b+24, b+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	c = 4
	q = Fn5709(m, b+c, l0+c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	return b
b:
	return 0
a:
	return 0
c:
	Fn6916(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, a, f, c, g, d, h, j, k, l, n, o, b, q, r i
	e = 0
	a = Fn2607(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = Fn2612(m, l0, 1041545, 0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a == 0 {
		b = e
		goto b
	}
	if c == 0 {
		b = e
		goto b
	}
	d = 0
	h = Fn2614(m, a, c, d)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		b = d
		goto b
	}
	k = Fn2615(m, a, l1, l2)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = d
		goto b
	}
	n = Fn2618(m, a, l3, 64)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = base.B2i32(n != 0)
b:
	Fn2608(m, a)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2603(m, c)
	r = m.ExcPending
	if r == 0 {
		return b
	}
a:
	return 0
}
func Fn7831(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, c, q, r, s i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn7829(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = Fn5724(m, f, g, b+12, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn5724(m, k, l, b+4, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	c = 20
	q = Fn5715(m, b+c, l0+c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	return b
b:
	return 0
a:
	return 0
c:
	Fn7832(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, k, l, n, d, o, q, r, e, s, t, w i
	var x j
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(c))+4)) = 1768911987
	h = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = Fn7976(m, c+4, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		x = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 4
		o = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
		if -1 < o {
		} else {
			q = *I(p.Add(a, u(d)))
			r = *I(p.Add(a, v(u(d))+8))
			Fn9018(m, q, r&2147483647)
			a = m.M
		}
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(x)
			m.ExcPending = 1
		}
		return 0
	}
	e = c + 4
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < s {
	} else {
		t = *I(p.Add(a, u(e)))
		w = *I(p.Add(a, v(u(e))+8))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	m.G0 = c + 16
	return k
}
func Fn7977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, k, l, n, d, o, q, r, e, s, t, w i
	var x j
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(c))+4)) = 1819243635
	h = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	k = Fn7976(m, c+4, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		x = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 4
		o = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
		if -1 < o {
		} else {
			q = *I(p.Add(a, u(d)))
			r = *I(p.Add(a, v(u(d))+8))
			Fn9018(m, q, r&2147483647)
			a = m.M
		}
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(x)
			m.ExcPending = 1
		}
		return 0
	}
	e = c + 4
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < s {
	} else {
		t = *I(p.Add(a, u(e)))
		w = *I(p.Add(a, v(u(e))+8))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	m.G0 = c + 16
	return k
}
func Fn8164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, j, k, d, l, g, n, h, e i
	c = l1
	f = -1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if j == 0 {
		e = f
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, v(u(l0))+12))
	if u(d) <= u(k) {
		e = f
		goto a
	}
	if c != -1 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = d + -1
	return 0
a:
	return e
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	if l&16 != 0 {
		goto c
	}
	g = -1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))))
	if n != c&255 {
		e = g
		goto a
	}
c:
	h = d + -1
	*I(p.Add(a, v(u(l0))+12)) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(c)
	e = c
	goto a
}
func Fn8542(m *base.Module) {
	var a, b, c, d, e, f, g, h, j, k i
	_, _, _ = d, g, j
	a = base.AtomicLoad32_8u(m, i(0), i(17641656))
	if a&1 != 0 {
		goto b
	}
	b = Fn8947(m, 17641656)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = Fn9255(m, 3650, 0, 1024)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn8949(m, 17641656)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = Fn7973(m, 17641632, 9694840, 2)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn7973(m, 17641644, 9694852, 2)
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn9028(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, h, j, k, l, d, n i
	_, _ = h, k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn9025(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	h = Fn9386(m, c, 9331134, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9376(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, i, i))(m, 1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
}
func Fn9135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn9478(m, l2)
	b = m.Wasi_snapshot_preview1.Path_filestat_get(m, l0, l1, l2, a, l3)
	return b & 65535
}
func Fn9333(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n, o i
	if l0 == 0 {
	} else {
		d = m.G1
		c = *I(p.Add(a, base.MemoryEA(m, v(u(d+376)), 0, 4)))
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(e)
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 109, 1))) = b(f)
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 110, 1))) = b(g)
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))) = b(h)
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))) = b(j)
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 113, 1))) = b(k)
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 114, 1))) = b(l)
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 115, 1))) = b(n)
	}
	Fn9339(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	return
}
func Fn9541(m *base.Module, l0 int32) int32 {
	var y u
	a := m.M
	var z, j, A, B, C, c, D, d, l, n, E, e, o, F, G, f i
	var H, q, J, r, K, s, L, N, O, t, b, P, w, g, x, h i
	var Q, R i
	_, _, _, _, _, _ = A, F, K, L, O, R
	z = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(z+376)), 0, 4)))
	A = Fn9563(m, 17691968, 0)
	a = m.M
	B = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+376)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17643168, 4)))
	if c == D {
		goto c
	}
	d = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(17643168), 4))), base.Ui32(d), base.Ui32(c)))
	if l == d {
		goto a
	}
	n = l
d:
	E = 17643168
	e = 0
	Fn9503(m, E, 17691452, n, e)
	a = m.M
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(17643168), 4))), base.Ui32(e), base.Ui32(c)))
	if o != 0 {
		n = o
		goto d
	}
a:
	f = j
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+l0<<2)), 0, 4))) = 0
	q = *I(p.Add(a, v(u(f))+8))
	if q != j {
		f = q
		goto e
	}
	J = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	if r == J {
		goto f
	}
	*I(p.Add(a, k[1])) = r + -1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0<<2)), 17692016, 4))) = 0
	t = 17691968
h:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 17691968, 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, 17691968, 4, 4)))
	w = 0
	g = b & 2147483647
	if g == 1 {
		goto i
	}
	x = b + -1
j:
	if g == 2147483647 {
		goto k
	}
	h = x
l:
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(b), base.Ui32(h)))
	if b != Q {
		goto h
	}
	if h != 0 {
		goto b
	}
	if P != 0 {
		goto m
	}
	if -1 < b {
		goto b
	}
m:
	R = Fn9368(m, t, g)
	a = m.M
b:
	return 0
c:
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	*I(p.Add(a, k[1])) = G + 1
	goto a
f:
	K = base.AtomicFence(m)
	s = 0
	*I(p.Add(a, k[2])) = s
	L = base.AtomicFence(m)
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17691452, 4)))
	if N == s {
		goto n
	}
	O = Fn9368(m, 17643168, 1)
	a = m.M
n:
	goto g
i:
	x = w
	goto j
k:
	h = w
	goto l
}
func Fn9629(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, j, d i
	_ = f
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	f = Fn64575(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
c:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if j != 1 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto d
	}
	Fn9058(m, d)
	a = m.M
d:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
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
}
func Fn9859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c, o, q, r, s, t i
	_, _, _, _ = d, k, q, s
	d = Fn9813(m, l2, 40)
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
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn28764(m, l2, 1555618, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 14770864, 4)))
	o = Fn9478(m, c)
	a = m.M
	q = Fn28764(m, l2, c, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9813(m, l2, 41)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var b, j, k, l, c, n, o, q i
	var e d
	var g, h f
	b = Fn12029(m, l0, l1, l3, l2, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		return f(1)
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if l != 0 {
		goto b
	}
	c = 8
c:
	e = Fn9879(m, l1, k, c, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if base.F64_ne(e, d(-1)) != 0 {
		goto d
	}
	g = Fn13329(m, b, l5, f(0.1111))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+160)))
	if q != 0 {
		goto e
	}
	h = g
f:
	return h
a:
	return f(0)
d:
	return base.F32_demote_f64(e)
b:
	c = 9
	goto c
e:
	h = base.F32_sub(f(1), g)
	goto f
}
func Fn10631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, b, n, o, q, r, c i
	var s j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	s = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 21 < u(g) {
		goto b
	}
	h = Fn28750(m, l1, 21)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		c = 0
		goto c
	}
b:
	l = *I(p.Add(a, u(l1)))
	if l2 != 0 {
		goto d
	}
	b = -10
e:
	n = *I(p.Add(a, base.MemoryEA(m, 108, 15060140, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i, i, j) i)(m, 15060140, l, 21, b, s)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = q
	c = l1
c:
	return c
a:
	return 0
d:
	b = 10
	goto e
}
func Fn10635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, h, e, j, c, k, f, l, n, o, q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	e = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	if e == 0 {
	} else {
		base.MemoryCopy(m, d, d+l1, e)
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
		if o != 1 {
		} else {
			q = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(q)
		}
		return
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+l1)), 0, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	n = (k^f)&l ^ f
	*B(p.Add(a, u(c))) = b(n)
	return
}
func Fn10788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, k, l, n, o, q, d i
	var r j
	e = m.G0
	b = e - 48
	m.G0 = b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 404, 4)))
	c = m.T0[h].(func(*base.Module, i, j, i, i, i, i) i)(m, l0, r, 0, f, b+8, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c&-3 != 0 {
		d = c
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 396, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, b+8, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
b:
	m.G0 = b + 48
	return d
a:
	return 0
}
func Fn10903(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, j, f, e, g, k i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	c = *I(p.Add(a, v(u(l0))+4))
	j = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(j)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4))) = 0
	if 6 < u(d) {
		goto a
	}
	f = i(1) << (uint(d) % 32)
	if f&6 != 0 {
		goto b
	}
	if f&24 != 0 {
		goto c
	}
	if i(1)<<(uint(d)%32)&96 != 0 {
		e = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(e)
		*H(p.Add(a, v(u(c))+5)) = h(e)
		return e
	}
a:
	return 0
c:
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))) = h(k)
	goto a
b:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(g)
	return g
}
func Fn11034(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, e, f j
	var g, k, l, d, n, o i
	c = l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch g + -1 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	default:
	case 7:
		goto e
	}
f:
	return
e:
	o = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = c
	goto f
d:
	n = *I(p.Add(a, v(u(l0))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = u(c)
	return
c:
	d = *I(p.Add(a, v(u(l0))+4))
	e = j(v(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
	f = j(v(c) >> 8)
	*B(p.Add(a, v(u(d))+1)) = b(f)
	*B(p.Add(a, u(d))) = b(c)
	return
b:
	l = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(c)
	return
a:
	k = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(c)
	return
}
func Fn11411(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var b, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 308, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 308, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 15060140 {
		goto b
	}
	b = 32
c:
	m.T0[h].(func(*base.Module, i, i, i, i))(m, l, o, q, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
b:
	b = 0
	goto c
}
func Fn11523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, r, s, t, b i
	var w, x j
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 2 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 664, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9471(m, 312822, r)
	a = m.M
	if t != 0 {
		b = c
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
	b = base.B2i32(w == x)
b:
	return b
a:
	return 0
}
func Fn11526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, r, s, t, b i
	var w, x j
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 2 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 664, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9471(m, 312835, r)
	a = m.M
	if t != 0 {
		b = c
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
	b = base.B2i32(w == x)
b:
	return b
a:
	return 0
}
func Fn11529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, r, s, t, b i
	var w, x j
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 2 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 664, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9471(m, 312839, r)
	a = m.M
	if t != 0 {
		b = c
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
	b = base.B2i32(w == x)
b:
	return b
a:
	return 0
}
func Fn11541(m *base.Module, l0 int32) int64 {
	a := m.M
	var r, c, s, g, t, w, h, x, d, e, y, k, z, f, l, A i
	var C, n, D, o i
	var q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 232, 4)))
	h = m.T0[w].(func(*base.Module, i, i, i) i)(m, g, c+8, 32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		q = 0
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		if e|d != 0 {
			k = d*365 + e*31 + y + -31
			if 2 < u(e) {
				z = base.I32_div_s(e<<2+23, i(-10))
				f = d
				l = k + z
			} else {
				f = d + -1
				l = k
			}
			A = base.I32_div_s(f, i(4))
			C = base.I32_div_s(f, i(100))
			n = 3
			D = base.I32_div_s(C*n+n, i(-4))
			o = A + l + D
		} else {
			o = 0
		}
		q = base.I64_extend_i32_s(o)
	}
	m.G0 = c + 48
	return q
}
func Fn11595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, h, k, l, d, n, o, q, r i
	var s, e, f j
	c = l2
	base.MemoryCopy(m, l0, l1, i(40))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(c)
	g = *I(p.Add(a, v(u(l0))+20))
	h = *I(p.Add(a, v(u(l0))+16))
	k = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, v(u(l0))+4))
	if l != 0 {
		d = 0
	} else {
		d = k * 24
	}
	n = *I(p.Add(a, v(u(l0))+12))
	s = j(*U(p.Add(a, v(u(l0))+24)))
	e = base.I64_extend_i32_s(g|h<<6|(d+n)<<12)<<24 + s
	o = i(*B(p.Add(a, v(u(l0))+28)))
	if o != 0 {
		f = 0 - e
	} else {
		f = e
	}
	*J(p.Add(a, v(u(l0))+40)) = f
	q = Fn65686(m, l0, l0+48, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+84)) = q
	return
}
func Fn11892(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn11893(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn12017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, c, g, h, j, d, k, l, n, e, o i
	_ = g
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(f) <= u(l3) {
		goto b
	}
	b = l3 << 2
	c = 0
c:
	if c == 0 {
		goto d
	}
	g = Fn9813(m, l2, 44)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	j = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j+b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 220, 4)))
	m.T0[l].(func(*base.Module, i, i, i, i))(m, d, l1, l2, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = c + 1
	o = *I(p.Add(a, v(u(l0))+128))
	if u(l3+e) < u(o) {
		b = b + 4
		c = e
		goto c
	}
b:
	return
a:
	return
}
func Fn12208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, o, q, r, c i
	var s, t, w j
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	f = *I(p.Add(a, v(u(l0))+116))
	g = Fn12209(m, l0+160, l1, l0, e, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4)))
	if l == 3 {
		c = d
		goto b
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8)))
	*J(p.Add(a, v(u(l0))+144)) = s
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	t = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 1
	*B(p.Add(a, v(u(l0))+103)) = b(r)
	w = j(v(t) >> 63)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 1))) = b(w)
	c = 0
b:
	return c
a:
	return 0
}
func Fn12217(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var g, h, k, l, n, o, q, r, c, d i
	var s, e, f j
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 69, 1))) = b(g)
	h = Fn12214(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = 1
	f = 0
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	return f
b:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	s = m.T0[n].(func(*base.Module, i, i, i, i) j)(m, l0+40, l0+8, l0+69, l0+68)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+69)))
	r = i(*B(p.Add(a, v(u(l0))+68)))
	c = q | r&255
	if c != 0 {
		goto d
	}
	e = s
e:
	d = base.B2i32(c != 0)
	f = e
	goto c
a:
	return 0
d:
	e = 0
	goto e
}
func Fn12225(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, g, c, e, h, l, n i
	var o d
	var q j
	f = m.G0
	g = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9228, 1))))
	h = 1
	*B(p.Add(a, v(u(c))+v(k[3]))) = b(h)
	o = Fn12216(m, l0+160, l0+106)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		q = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9228, 1))) = b(e)
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(q)
			m.ExcPending = 1
		}
		return d(0)
	}
	*B(p.Add(a, v(u(c))+v(k[3]))) = b(e)
	return o
}
func Fn12227(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, c, d, g, h, l i
	var n, o j
	e = m.G0
	f = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9228, 1))))
	g = 1
	*B(p.Add(a, v(u(c))+v(k[3]))) = b(g)
	n = Fn12217(m, l0+160, l0+106)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		l = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9228, 1))) = b(d)
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	*B(p.Add(a, v(u(c))+v(k[3]))) = b(d)
	return n
}
func Fn12231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, d, g, h, l, n i
	var o j
	e = m.G0
	f = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9228, 1))))
	g = 1
	*B(p.Add(a, v(u(c))+v(k[3]))) = b(g)
	h = Fn12220(m, l0+160, l0+106, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = e
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9228, 1))) = b(d)
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	*B(p.Add(a, v(u(c))+v(k[3]))) = b(d)
	return h
}
func Fn12263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c, o, q, r, s, t i
	_, _, _ = d, k, s
	d = Fn28764(m, l2, 1475960, 10)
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
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9813(m, l2, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 220, 4)))
	m.T0[q].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9813(m, l2, 41)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
}
func Fn12592(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn12593(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn12608(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn12609(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn12612(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn12613(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn12682(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn12683(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn12688(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn12689(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn12882(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn12883(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn12888(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn12889(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn12920(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+196)) = c
		*B(p.Add(a, v(u(l0))+200)) = b(c)
		f = *I(p.Add(a, v(u(l0))+184))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+184)) = 0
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
func Fn12921(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+196)) = c
		*B(p.Add(a, v(u(l0))+200)) = b(c)
		f = *I(p.Add(a, v(u(l0))+184))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+184)) = 0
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
	return
}
func Fn12940(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k, l, n i
	var d j
	_ = l
	e = m.G0
	b = e - 16
	m.G0 = b
	c = Fn9798(m, 128)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	g = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+28))
	k = *I(p.Add(a, v(u(l0))+44))
	*J(p.Add(a, u(b))) = d
	l = Fn12941(m, c, b, g, h, k, 4, 3)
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
func Fn13017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k, l, n, o, q, r, s, t, w i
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
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	q = *I(p.Add(a, v(u(l0))+44))
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l1, n, o, q)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return t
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
func Fn13053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, b i
	var r, s j
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1022, 1))))
	if e&2 != 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 188, 4)))
	r = m.T0[g].(func(*base.Module, i) j)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if base.B2i32(r == 0) == 0 {
		goto c
	}
	b = 1
a:
	return b & 1
c:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 188, 4)))
	s = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if s&-2305843009213693953 != 0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+1024))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1105, 1))))
	b = q
	goto a
b:
	return 0
}
func Fn13484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, c, d, k, l, h, n, o, q, r, s, e, t, j, f i
	g = 1
	if l2 < g {
		f = g
		goto b
	}
	b = l0
	c = l1
	d = l2 + -1
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = Fn13483(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn13483(m, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 80, 4)))
	e = m.T0[s].(func(*base.Module, i, i, i) i)(m, h, o, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	j = 4
	if d != 0 {
		b = b + j
		c = c + j
		d = d + -1
		goto c
	}
	f = e
b:
	return f
a:
	return 0
}
func Fn13695(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+240)) = c
		*B(p.Add(a, v(u(l0))+244)) = b(c)
		f = *I(p.Add(a, v(u(l0))+228))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+228)) = 0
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
func Fn13696(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+240)) = c
		*B(p.Add(a, v(u(l0))+244)) = b(c)
		f = *I(p.Add(a, v(u(l0))+228))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+228)) = 0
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
	return
}
func Fn13879(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, j, k, e, l, n, f, o i
	var g, q d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 128, 4)))
	g = m.T0[j].(func(*base.Module, i) d)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	l = *I(p.Add(a, v(u(l0))+4))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if n != 1 {
		goto c
	}
	if e&1 != 0 {
		goto a
	}
	f = 1
	*B(p.Add(a, v(u(l0))+8)) = b(f)
	return f
b:
	return 0
a:
	return 0
c:
	if e&1 != 0 {
		goto d
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_eq(g, q) != 0 {
		goto a
	}
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	o = 0
	*B(p.Add(a, v(u(l0))+8)) = b(o)
	return 1
}
func Fn13880(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, k, d, l, n, e, o i
	var f, q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	f = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	l = *I(p.Add(a, v(u(l0))+4))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if n != 1 {
		goto c
	}
	if d&1 != 0 {
		goto a
	}
	e = 1
	*B(p.Add(a, v(u(l0))+8)) = b(e)
	return e
b:
	return 0
a:
	return 0
c:
	if d&1 != 0 {
		goto d
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if f == q {
		goto a
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	o = 0
	*B(p.Add(a, v(u(l0))+8)) = b(o)
	return 1
}
func Fn13908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, d, e, f, g, o, q, r, c, s, h, k, l i
	var t, w j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != n {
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
	o = Fn13909(m, l0, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if o != 0 {
		l = d
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+8))
	c = r
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	s = *I(p.Add(a, v(u(l0))+4))
	h = s + c<<4
	k = 8
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = w
	l = 0
e:
	return l
b:
	g = e
	goto c
d:
	return 0
}
func Fn14575(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l0 == 0 {
		return 0
	}
	if 1073741824 <= u(l0) {
		goto b
	}
	b = Fn52206(m, l0<<2, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn14601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<2, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn14794(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, g, h, j, k, l, d, n, o, q, r i
	_, _ = k, q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto b
	}
	Fn14793(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 468, 4)))
	if c == 0 {
		goto c
	}
	Fn28420(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+468)) = 0
c:
	h = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 464, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
b:
	return
a:
	return
}
func Fn15102(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, b, j, k, l, n, o, q, r, s, t, g, w, e i
	var h, x i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			h = d
		} else {
			b = f + -36
			for {
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, v(u(b))+24))
					l = *I(p.Add(a, v(u(b))+32))
					Fn9018(m, k, l&2147483647)
					a = m.M
				}
				n = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < n {
				} else {
					o = *I(p.Add(a, v(u(b))+12))
					q = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, o, q&2147483647)
					a = m.M
				}
				r = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < r {
				} else {
					s = *I(p.Add(a, u(b)))
					t = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, s, t&2147483647)
					a = m.M
				}
				if c != b {
					b = b + -36
					continue
				}
				break
				break
			}
			g = *I(p.Add(a, u(l0)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			e = w
			h = g
		}
		*I(p.Add(a, v(u(d))+4)) = c
		x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
		Fn9018(m, e, x-e)
		a = m.M
	}
	return
}
func Fn15203(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, d, k, l, n, o, q i
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	c = 1
	f = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(c)))
	if f != c {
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
	d = 1
	k = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), base.Ui32(d)))
	if k != d {
		goto a
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	m.T0[n].(func(*base.Module, i))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn15289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, b, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G i
	var H j
	d = m.G0
	c = d - 48
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 820, 4)))
	b = Fn15509(m, c+12, l1+100, e, l1+564, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15271(m, b, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < y {
		goto c
	}
	z = *I(p.Add(a, v(u(b))+24))
	A = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, z, A&2147483647)
	a = m.M
c:
	B = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < B {
		goto d
	}
	C = *I(p.Add(a, v(u(b))+12))
	D = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, C, D&2147483647)
	a = m.M
d:
	E = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < E {
		goto e
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
e:
	m.G0 = c + 48
	return
b:
	k = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < l {
		goto f
	}
	n = *I(p.Add(a, v(u(b))+24))
	o = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, n, o&2147483647)
	a = m.M
f:
	q = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < q {
		goto g
	}
	r = *I(p.Add(a, v(u(b))+12))
	s = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, r, s&2147483647)
	a = m.M
g:
	t = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < t {
		goto h
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn15370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, y, x, d, b, e, c, Q, k, R, z, T, l, U, A, V i
	var f, W, g, B, C, D, n, E, F, X, o, Y, G, Z, q, aa i
	var H, ab, h, ac, j, J, K, L, r, N, O, P, s, t i
	_, _, _, _ = R, U, Y, aa
	w = l0 + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y != 0 {
		goto e
	}
	s = w
	t = w
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	return t
e:
	d = w
	e = y
	x = d
	b = e
b:
	c = b + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	z = l2
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	A = c
i:
	V = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto j
	}
	f = l
k:
	W = *I(p.Add(a, v(u(l2))+4))
	if k < 0 {
		goto l
	}
	g = k
m:
	if u(f) < u(g) {
		goto n
	}
	B = g
o:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		n = C
		goto c
	}
	if g == f {
		n = 0
		goto c
	}
	if u(g) < u(f) {
		goto p
	}
	D = 1
q:
	n = D
c:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < n)-base.B2i32(n < E)) {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F != 0 {
		d = b
		e = F
		x = d
		b = e
		goto b
	}
	s = b
	t = b
	goto a
s:
	s = b
	t = O
	goto a
r:
	X = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	Y = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	G = c
u:
	Z = *I(p.Add(a, u(l2)))
	q = i(*S(p.Add(a, v(u(l2))+11)))
	aa = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	H = l2
w:
	ab = *I(p.Add(a, v(u(l2))+4))
	if q < 0 {
		goto x
	}
	h = q
y:
	ac = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto z
	}
	j = o
A:
	if u(h) < u(j) {
		goto B
	}
	J = j
C:
	K = Fn9463(m, G, H, J)
	a = m.M
	if K != 0 {
		r = K
		goto d
	}
	if j == h {
		r = 0
		goto d
	}
	if u(j) < u(h) {
		goto D
	}
	L = 1
E:
	r = L
d:
	N = 0
	if -1 < base.I32_extend8_s(base.B2i32(N < r)-base.B2i32(r < N)) {
		s = b
		t = x
		goto a
	}
	O = b + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if P != 0 {
		d = O
		e = P
		x = d
		b = e
		goto b
	}
	goto s
f:
	z = Q
	goto g
h:
	A = T
	goto i
j:
	f = V
	goto k
l:
	g = W
	goto m
n:
	B = f
	goto o
p:
	D = -1
	goto q
t:
	G = X
	goto u
v:
	H = Z
	goto w
x:
	h = ab
	goto y
z:
	j = ac
	goto A
B:
	J = h
	goto C
D:
	L = -1
	goto E
}
func Fn15383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*24, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn15393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*24, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn15399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<2, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn15438(m *base.Module, l0 int32) {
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
	Fn9018(m, l0+-8, 32)
	a = m.M
	return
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
	return
}
func Fn15476(m *base.Module, l0 int32) {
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
	Fn9018(m, l0+-16, 40)
	a = m.M
	return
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
	return
}
func Fn15780(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9969532
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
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
	e = *I(p.Add(a, v(u(l0))+60))
	f = 0
	*I(p.Add(a, v(u(l0))+60)) = f
	if e == f {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9969512
	g = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+44))
		j = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	return l0
}
func Fn15928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*24, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn15948(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g, h, e, b, j i
	f = m.G0
	c = 12
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
	if d == 0 {
		goto b
	}
	Fn26325(m, 0, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	e = c + 4
	if e != 24 {
		c = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, j-b)
	a = m.M
d:
	return l0
c:
	m.ExcPending = 0
	m.G0 = f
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
}
func Fn16008(m *base.Module, l0 int32) {
	a := m.M
	var h, c, d, j, e, b, k, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		c = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		b = c
		for {
			if b == l0 {
				break
			}
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			f = 0
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			*I(p.Add(a, v(u(b))+8)) = f
			if g == f {
			} else {
				Fn9018(m, g, 432)
				a = m.M
			}
			Fn9018(m, b, 12)
			a = m.M
			b = k
			continue
			break
		}
	}
	return
}
func Fn16009(m *base.Module, l0 int32) {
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
		*I(p.Add(a, base.MemoryEA(m, 0, 17822504, 4))) = l0
		t = Fn9550(m, 17822468)
		a = m.M
		return
	}
	return
}
func Fn16711(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, k i
	var d, e j
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if g != 4 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = 0
	} else {
		c = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4))) = c
		h = *I(p.Add(a, v(u(l0))+240))
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = c
		d = 1
		*J(p.Add(a, v(u(l0))+224)) = d
		k = *I(p.Add(a, v(u(l0))+296))
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = c
		*B(p.Add(a, v(u(l0))+236)) = b(c)
		*B(p.Add(a, v(u(l0))+292)) = b(c)
		*J(p.Add(a, v(u(l0))+280)) = d
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+352)), 0, 8))) = e
	return
}
func Fn16753(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, e, h, k, l, n, o, q i
	var r d
	var c j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 128, 4)))
	r = m.T0[k].(func(*base.Module, i) d)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	if q != 1 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 1
		*J(p.Add(a, v(u(b))+8)) = 0
		*D(p.Add(a, u(b))) = r
		return
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	return
}
func Fn16951(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, d, r, s, t, w i
	var x i
	_, _, _ = f, k, o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	f = Fn11016(m, c, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 780, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+252))
	o = Fn11014(m, c, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	t = r & (s ^ -1)
	*B(p.Add(a, u(d))) = b(t)
	return
a:
	return
b:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if w != 1 {
		goto c
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(x)
c:
	return
}
func Fn17429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, g, a, h, f, j, d i
	e = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	switch l0 {
	case 0:
		goto b
	case 1, 3:
		goto c
	case 2:
		goto d
	default:
		d = e
	}
a:
	m.G0 = a + 16
	return d
c:
	j = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 106, 1))) = b(j)
	d = e
	goto a
d:
	f = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 106, 1))) = b(f)
	d = f
	goto a
b:
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 4, 4))) = 369753
	*I(p.Add(c, u(a))) = l1
	Fn52178(m, 1690, 0, a)
	c = m.M
	h = m.ExcPending
	if h == 0 {
		d = 1
		goto a
	}
	return 0
}
func Fn17442(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn17443(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn17468(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn17469(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn17472(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn17473(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn17613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, d, l, n, o, e, f, g, c, q, h, j, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	if k != 0 {
		goto c
	}
	d = Fn9012(m, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = d
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = 0
	c = n
d:
	q = *I(p.Add(a, v(u(l0))+12))
	h = l1 - g + q
	if u(h) < u(c) {
		goto e
	}
	j = h
f:
	Fn17630(m, l0, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = o - b
	f = 1
	g = b
	c = i(u(e+f)>>(uint(f)%32)) + e
	goto d
a:
	return
e:
	j = c
	goto f
}
func Fn17633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, j, k, c, f, b, l, g, n, d i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	e = Fn9012(m, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = e
c:
	c = 0
	f = l1 + 16
	if f == c {
		d = c
		goto b
	}
	b = Fn9055(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		d = c
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	*I(p.Add(a, u(b))) = l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = n
	d = 1
b:
	return d
a:
	return 0
}
func Fn17640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, A, k j
	var C, l, D, n, E, c, F, d, o, e, f, g, q, r, s, t i
	var w, h i
	x = j(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	y = *J(p.Add(a, u(l0)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	l = C & 4096
	if l != 0 {
		goto b
	}
	b = y
c:
	z = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	A = *J(p.Add(a, u(l1)))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	n = D & 4096
	if n != 0 {
		goto d
	}
	k = A
e:
	if b != k {
		return 0
	}
	E = *I(p.Add(a, v(u(l0))+16))
	if l != 0 {
		goto f
	}
	c = E
g:
	F = *I(p.Add(a, v(u(l1))+16))
	if n != 0 {
		goto h
	}
	d = F
i:
	if c != d {
		goto j
	}
	return 1
b:
	b = 21 - x
	goto c
d:
	k = 21 - z
	goto e
j:
	o = base.I32_wrap_i64(b)
	e = 0
	if o == e {
		h = e
		goto a
	}
	f = c
	g = d
	q = o
k:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if r != s {
		goto l
	}
	t = 1
	w = q + -1
	if w != 0 {
		f = f + t
		g = g + t
		q = w
		goto k
	}
	h = e
a:
	return base.B2i32(h == 0)
f:
	c = l0
	goto g
h:
	d = l1
	goto i
l:
	h = r - s
	goto a
}
func Fn17732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, A, k j
	var C, l, D, n, E, c, F, d, o, e, f, g, q, r, s, t i
	var w, h i
	x = j(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	y = *J(p.Add(a, u(l0)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	l = C & 4096
	if l != 0 {
		goto b
	}
	b = y
c:
	z = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	A = *J(p.Add(a, u(l1)))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	n = D & 4096
	if n != 0 {
		goto d
	}
	k = A
e:
	if b != k {
		return 0
	}
	E = *I(p.Add(a, v(u(l0))+16))
	if l != 0 {
		goto f
	}
	c = E
g:
	F = *I(p.Add(a, v(u(l1))+16))
	if n != 0 {
		goto h
	}
	d = F
i:
	if c != d {
		goto j
	}
	return 1
b:
	b = 21 - x
	goto c
d:
	k = 21 - z
	goto e
j:
	o = base.I32_wrap_i64(b)
	e = 0
	if o == e {
		h = e
		goto a
	}
	f = c
	g = d
	q = o
k:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if r != s {
		goto l
	}
	t = 1
	w = q + -1
	if w != 0 {
		f = f + t
		g = g + t
		q = w
		goto k
	}
	h = e
a:
	return base.B2i32(h == 0)
f:
	c = l0
	goto g
h:
	d = l1
	goto i
l:
	h = r - s
	goto a
}
func Fn17836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, f, g, h, j, k, l, n, o, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if b == e {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, c, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if j&255 != l {
		goto a
	}
	*I(p.Add(a, u(l1))) = -995
	n = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = n + 1
	o = *I(p.Add(a, v(u(l0))+4))
	d = o
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = d
	return
a:
	*I(p.Add(a, u(l1))) = -993
	d = 0
	goto c
b:
	return
}
func Fn17936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, b, z, A, k j
	var C, l, D, n, E, c, F, d, o, e, f, g, q, r, s, t i
	var w, h i
	x = j(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	y = *J(p.Add(a, u(l0)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	l = C & 4096
	if l != 0 {
		goto b
	}
	b = y
c:
	z = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	A = *J(p.Add(a, u(l1)))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	n = D & 4096
	if n != 0 {
		goto d
	}
	k = A
e:
	if b != k {
		return 0
	}
	E = *I(p.Add(a, v(u(l0))+16))
	if l != 0 {
		goto f
	}
	c = E
g:
	F = *I(p.Add(a, v(u(l1))+16))
	if n != 0 {
		goto h
	}
	d = F
i:
	if c != d {
		goto j
	}
	return 1
b:
	b = 21 - x
	goto c
d:
	k = 21 - z
	goto e
j:
	o = base.I32_wrap_i64(b)
	e = 0
	if o == e {
		h = e
		goto a
	}
	f = c
	g = d
	q = o
k:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if r != s {
		goto l
	}
	t = 1
	w = q + -1
	if w != 0 {
		f = f + t
		g = g + t
		q = w
		goto k
	}
	h = e
a:
	return base.B2i32(h == 0)
f:
	c = l0
	goto g
h:
	d = l1
	goto i
l:
	h = r - s
	goto a
}
func Fn18256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c, o, q, r, s, t i
	_, _, _, _ = d, k, q, s
	d = Fn28764(m, l2, 1475757, 8)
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
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn28764(m, l2, 1520013, 7)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = Fn9478(m, c)
	a = m.M
	q = Fn28764(m, l2, c, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9813(m, l2, 41)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
}
func Fn18264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, d, h, j, k, l, n, e, o, q, r, s i
	_ = r
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 296, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	o = Fn9478(m, e)
	a = m.M
	q = *I(p.Add(a, v(u(l0))+44))
	r = Fn28755(m, l1, e, o, 15078284, q, c+12)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 16
		return l1
	}
a:
	return 0
}
func Fn18265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, d, h, j, k, l, n, e, o, q, r, s i
	_ = r
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 296, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	o = Fn9478(m, e)
	a = m.M
	q = *I(p.Add(a, v(u(l0))+44))
	r = Fn28755(m, l1, e, o, 15078284, q, c+12)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 16
		return l1
	}
a:
	return 0
}
func Fn18343(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18344(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18345(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18346(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18382(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18383(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18408(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18409(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, d, k, l, n i
	c = Fn12006(m, l0, l1, 0, -1, 1, 8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	h = *I(p.Add(a, v(u(l0))+44))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	d = g * j << 2
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto c
	}
	k = 15
	*B(p.Add(a, v(u(l0))+98)) = b(k)
	return c
a:
	return c
b:
	return 0
c:
	if !(16777215 < u(d)) {
		l = 250
		*B(p.Add(a, v(u(l0))+98)) = b(l)
		return c
	}
	n = 251
	*B(p.Add(a, v(u(l0))+98)) = b(n)
	goto a
}
func Fn18418(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18419(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18435(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18436(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18439(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18440(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18461(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18462(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18463(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18464(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18467(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18468(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18471(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18472(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18474(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18475(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18482(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18483(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18487(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn18488(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn18493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g * 154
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
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(e)
	l = 1
	*B(p.Add(a, v(u(l0))+105)) = b(l)
	return e
}
func Fn18556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g * 97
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
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(e)
	l = 1
	*B(p.Add(a, v(u(l0))+105)) = b(l)
	return e
}
func Fn18611(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, f, h, k, l, n, o, q, c, r, s, d i
	var t j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if h != 1 {
		goto b
	}
	k = Fn14716(m, f, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(l0))+36)) = b(n)
	c = k
c:
	if c == 0 {
		goto d
	}
	r = Fn18612(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
b:
	o = Fn14717(m, f, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto c
	}
a:
	return 0
d:
	d = *I(p.Add(a, v(u(l0))+32))
	if d == 0 {
		goto e
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = t + 1
e:
	return 0
}
func Fn18613(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, f, h, k, l, n, o, q, c, r, s, d i
	var t j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if h != 1 {
		goto b
	}
	k = Fn14723(m, f, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(l0))+36)) = b(n)
	c = k
c:
	if c == 0 {
		goto d
	}
	r = Fn18612(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
b:
	o = Fn14722(m, f, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto c
	}
a:
	return 0
d:
	d = *I(p.Add(a, v(u(l0))+32))
	if d == 0 {
		goto e
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = t + 1
e:
	return 0
}
func Fn18695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, j, f, c, k, l, n, g, d, o, q, r, h, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(l2) < u(j) {
		goto d
	}
	f = 0
	c = Fn18802(m, l0, l3, l4, l5, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		b = f
		goto b
	}
	l = Fn18806(m, c, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		h = c
		goto c
	}
	b = f
b:
	return b
c:
	b = h
	goto b
d:
	g = 0
	d = Fn18932(m, l0, l3, l4, l5, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		b = g
		goto b
	}
	q = Fn18936(m, d, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = g
		goto b
	}
	h = d
	goto c
a:
	return 0
}
func Fn18697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, j, f, c, k, l, n, g, d, o, q, r, h, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(l2) < u(j) {
		goto d
	}
	f = 0
	c = Fn18816(m, l0, l3, l4, l5, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		b = f
		goto b
	}
	l = Fn18821(m, c, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		h = c
		goto c
	}
	b = f
b:
	return b
c:
	b = h
	goto b
d:
	g = 0
	d = Fn18946(m, l0, l3, l4, l5, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		b = g
		goto b
	}
	q = Fn18951(m, d, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = g
		goto b
	}
	h = d
	goto c
a:
	return 0
}
func Fn18699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, j, f, c, k, l, n, g, d, o, q, r, h, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(l2) < u(j) {
		goto d
	}
	f = 0
	c = Fn18832(m, l0, l3, l4, l5, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		b = f
		goto b
	}
	l = Fn18836(m, c, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		h = c
		goto c
	}
	b = f
b:
	return b
c:
	b = h
	goto b
d:
	g = 0
	d = Fn18962(m, l0, l3, l4, l5, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		b = g
		goto b
	}
	q = Fn18966(m, d, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = g
		goto b
	}
	h = d
	goto c
a:
	return 0
}
func Fn18701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, j, f, c, k, l, n, g, d, o, q, r, h, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(l2) < u(j) {
		goto d
	}
	f = 0
	c = Fn18846(m, l0, l3, l4, l5, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		b = f
		goto b
	}
	l = Fn18850(m, c, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		h = c
		goto c
	}
	b = f
b:
	return b
c:
	b = h
	goto b
d:
	g = 0
	d = Fn18976(m, l0, l3, l4, l5, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		b = g
		goto b
	}
	q = Fn18980(m, d, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = g
		goto b
	}
	h = d
	goto c
a:
	return 0
}
func Fn18703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, j, f, c, k, l, n, g, d, o, q, r, h, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(l2) < u(j) {
		goto d
	}
	f = 0
	c = Fn18860(m, l0, l3, l4, l5, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		b = f
		goto b
	}
	l = Fn18864(m, c, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		h = c
		goto c
	}
	b = f
b:
	return b
c:
	b = h
	goto b
d:
	g = 0
	d = Fn18990(m, l0, l3, l4, l5, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		b = g
		goto b
	}
	q = Fn18994(m, d, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = g
		goto b
	}
	h = d
	goto c
a:
	return 0
}
func Fn18705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, j, f, c, k, l, n, g, d, o, q, r, h, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(l2) < u(j) {
		goto d
	}
	f = 0
	c = Fn18875(m, l0, l3, l4, l5, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		b = f
		goto b
	}
	l = Fn18879(m, c, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		h = c
		goto c
	}
	b = f
b:
	return b
c:
	b = h
	goto b
d:
	g = 0
	d = Fn19005(m, l0, l3, l4, l5, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		b = g
		goto b
	}
	q = Fn19009(m, d, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = g
		goto b
	}
	h = d
	goto c
a:
	return 0
}
func Fn18759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 134217728 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<5, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn18761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, y, x, d, b, e, c, Q, k, R, z, T, l, U, A, V i
	var f, W, g, B, C, D, n, E, F, X, o, Y, G, Z, q, aa i
	var H, ab, h, ac, j, J, K, L, r, N, O, P, s, t i
	_, _, _, _ = R, U, Y, aa
	w = l0 + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y != 0 {
		goto e
	}
	s = w
	t = w
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	return t
e:
	d = w
	e = y
	x = d
	b = e
b:
	c = b + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	z = l2
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	A = c
i:
	V = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto j
	}
	f = l
k:
	W = *I(p.Add(a, v(u(l2))+4))
	if k < 0 {
		goto l
	}
	g = k
m:
	if u(f) < u(g) {
		goto n
	}
	B = g
o:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		n = C
		goto c
	}
	if g == f {
		n = 0
		goto c
	}
	if u(g) < u(f) {
		goto p
	}
	D = 1
q:
	n = D
c:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < n)-base.B2i32(n < E)) {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F != 0 {
		d = b
		e = F
		x = d
		b = e
		goto b
	}
	s = b
	t = b
	goto a
s:
	s = b
	t = O
	goto a
r:
	X = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	Y = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	G = c
u:
	Z = *I(p.Add(a, u(l2)))
	q = i(*S(p.Add(a, v(u(l2))+11)))
	aa = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	H = l2
w:
	ab = *I(p.Add(a, v(u(l2))+4))
	if q < 0 {
		goto x
	}
	h = q
y:
	ac = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto z
	}
	j = o
A:
	if u(h) < u(j) {
		goto B
	}
	J = j
C:
	K = Fn9463(m, G, H, J)
	a = m.M
	if K != 0 {
		r = K
		goto d
	}
	if j == h {
		r = 0
		goto d
	}
	if u(j) < u(h) {
		goto D
	}
	L = 1
E:
	r = L
d:
	N = 0
	if -1 < base.I32_extend8_s(base.B2i32(N < r)-base.B2i32(r < N)) {
		s = b
		t = x
		goto a
	}
	O = b + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if P != 0 {
		d = O
		e = P
		x = d
		b = e
		goto b
	}
	goto s
f:
	z = Q
	goto g
h:
	A = T
	goto i
j:
	f = V
	goto k
l:
	g = W
	goto m
n:
	B = f
	goto o
p:
	D = -1
	goto q
t:
	G = X
	goto u
v:
	H = Z
	goto w
x:
	h = ab
	goto y
z:
	j = ac
	goto A
B:
	J = h
	goto C
D:
	L = -1
	goto E
}
func Fn18765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, y, x, d, b, e, c, Q, k, R, z, T, l, U, A, V i
	var f, W, g, B, C, D, n, E, F, X, o, Y, G, Z, q, aa i
	var H, ab, h, ac, j, J, K, L, r, N, O, P, s, t i
	_, _, _, _ = R, U, Y, aa
	w = l0 + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y != 0 {
		goto e
	}
	s = w
	t = w
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	return t
e:
	d = w
	e = y
	x = d
	b = e
b:
	c = b + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	z = l2
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	A = c
i:
	V = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto j
	}
	f = l
k:
	W = *I(p.Add(a, v(u(l2))+4))
	if k < 0 {
		goto l
	}
	g = k
m:
	if u(f) < u(g) {
		goto n
	}
	B = g
o:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		n = C
		goto c
	}
	if g == f {
		n = 0
		goto c
	}
	if u(g) < u(f) {
		goto p
	}
	D = 1
q:
	n = D
c:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < n)-base.B2i32(n < E)) {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F != 0 {
		d = b
		e = F
		x = d
		b = e
		goto b
	}
	s = b
	t = b
	goto a
s:
	s = b
	t = O
	goto a
r:
	X = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	Y = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	G = c
u:
	Z = *I(p.Add(a, u(l2)))
	q = i(*S(p.Add(a, v(u(l2))+11)))
	aa = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	H = l2
w:
	ab = *I(p.Add(a, v(u(l2))+4))
	if q < 0 {
		goto x
	}
	h = q
y:
	ac = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto z
	}
	j = o
A:
	if u(h) < u(j) {
		goto B
	}
	J = j
C:
	K = Fn9463(m, G, H, J)
	a = m.M
	if K != 0 {
		r = K
		goto d
	}
	if j == h {
		r = 0
		goto d
	}
	if u(j) < u(h) {
		goto D
	}
	L = 1
E:
	r = L
d:
	N = 0
	if -1 < base.I32_extend8_s(base.B2i32(N < r)-base.B2i32(r < N)) {
		s = b
		t = x
		goto a
	}
	O = b + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if P != 0 {
		d = O
		e = P
		x = d
		b = e
		goto b
	}
	goto s
f:
	z = Q
	goto g
h:
	A = T
	goto i
j:
	f = V
	goto k
l:
	g = W
	goto m
n:
	B = f
	goto o
p:
	D = -1
	goto q
t:
	G = X
	goto u
v:
	H = Z
	goto w
x:
	h = ab
	goto y
z:
	j = ac
	goto A
B:
	J = h
	goto C
D:
	L = -1
	goto E
}
func Fn18796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, y, x, d, b, e, c, Q, k, R, z, T, l, U, A, V i
	var f, W, g, B, C, D, n, E, F, X, o, Y, G, Z, q, aa i
	var H, ab, h, ac, j, J, K, L, r, N, O, P, s, t i
	_, _, _, _ = R, U, Y, aa
	w = l0 + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y != 0 {
		goto e
	}
	s = w
	t = w
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	return t
e:
	d = w
	e = y
	x = d
	b = e
b:
	c = b + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	z = l2
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	A = c
i:
	V = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto j
	}
	f = l
k:
	W = *I(p.Add(a, v(u(l2))+4))
	if k < 0 {
		goto l
	}
	g = k
m:
	if u(f) < u(g) {
		goto n
	}
	B = g
o:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		n = C
		goto c
	}
	if g == f {
		n = 0
		goto c
	}
	if u(g) < u(f) {
		goto p
	}
	D = 1
q:
	n = D
c:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < n)-base.B2i32(n < E)) {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F != 0 {
		d = b
		e = F
		x = d
		b = e
		goto b
	}
	s = b
	t = b
	goto a
s:
	s = b
	t = O
	goto a
r:
	X = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	Y = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	G = c
u:
	Z = *I(p.Add(a, u(l2)))
	q = i(*S(p.Add(a, v(u(l2))+11)))
	aa = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	H = l2
w:
	ab = *I(p.Add(a, v(u(l2))+4))
	if q < 0 {
		goto x
	}
	h = q
y:
	ac = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto z
	}
	j = o
A:
	if u(h) < u(j) {
		goto B
	}
	J = j
C:
	K = Fn9463(m, G, H, J)
	a = m.M
	if K != 0 {
		r = K
		goto d
	}
	if j == h {
		r = 0
		goto d
	}
	if u(j) < u(h) {
		goto D
	}
	L = 1
E:
	r = L
d:
	N = 0
	if -1 < base.I32_extend8_s(base.B2i32(N < r)-base.B2i32(r < N)) {
		s = b
		t = x
		goto a
	}
	O = b + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if P != 0 {
		d = O
		e = P
		x = d
		b = e
		goto b
	}
	goto s
f:
	z = Q
	goto g
h:
	A = T
	goto i
j:
	f = V
	goto k
l:
	g = W
	goto m
n:
	B = f
	goto o
p:
	D = -1
	goto q
t:
	G = X
	goto u
v:
	H = Z
	goto w
x:
	h = ab
	goto y
z:
	j = ac
	goto A
B:
	J = h
	goto C
D:
	L = -1
	goto E
}
func Fn18799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 153391690 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*28, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn18819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, g, h, k, n, o, q, f, r, c, s i
	var t, w j
	var x d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e != l {
		f = e
		goto a
	}
	g = e << 1
	h = 20
	if u(h) < u(g) {
		goto b
	}
	k = h
c:
	n = Fn18818(m, l0, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n != 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+8))
	f = q
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	r = *I(p.Add(a, v(u(l0))+4))
	c = r + f<<5
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(s)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = x
e:
	return
b:
	k = g
	goto c
d:
	return
}
func Fn18828(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, b, c, j, e, k, l i
	var n, f, o, g d
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	e = Fn18829(m, c, c+j<<5, l1, b+15, b+14)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return d(0)
	}
	n = *D(p.Add(a, v(u(l0))+16))
	f = base.F64_sub(d(1), n)
	l = *I(p.Add(a, v(u(l0))+76))
	if e == l {
		g = f
	} else {
		o = *D(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
		g = base.F64_sub(f, o)
	}
	m.G0 = b + 16
	return g
}
func Fn18871(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var x, o, b, y, q, z, c, e, f, r, s, A, g, h, k, B i
	var l, n j
	var C, t, E, w d
	_ = A
	x = m.G0
	o = x - 16
	m.G0 = o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	q = b + y*48
	if q == b {
		k = b
	} else {
		z = base.I32_div_s(q-b, i(48))
		l = Fn65705(m, l1)
		a = m.M
		c = b
		e = z
		for {
			f = i(u(e) >> 1)
			r = 48
			s = c + f*r
			n = Fn65705(m, s)
			a = m.M
			A = base.B2i32(l < n)
			if l < n {
				g = c
			} else {
				g = s + r
			}
			if l < n {
				h = f
			} else {
				h = e + (f ^ -1)
			}
			if h != 0 {
				c = g
				e = h
				continue
			}
			break
			break
		}
		k = g
	}
	C = *D(p.Add(a, v(u(l0))+16))
	t = base.F64_sub(d(1), C)
	B = *I(p.Add(a, v(u(l0))+76))
	if k == B {
		w = t
	} else {
		E = *D(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 8)))
		w = base.F64_sub(t, E)
	}
	m.G0 = o + 16
	return w
}
func Fn18886(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var w, n, b, x, o, c, e, q, f, g, r, y, h, j, k, l i
	var z i
	var A, s, C, t d
	w = m.G0
	n = w - 16
	m.G0 = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	o = b + x<<6
	if o == b {
		l = b
	} else {
		c = b
		e = (o - b) >> 6
		for {
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
			f = i(u(e) >> 1)
			g = c + f<<6
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
			if q != r {
				h = base.B2i32(u(r) < u(q))
			} else {
				y = Fn52037(m, l1, g, 0)
				a = m.M
				h = i(u(y) >> 31)
			}
			if h != 0 {
				j = c
			} else {
				j = g + 64
			}
			if h != 0 {
				k = f
			} else {
				k = e + (f ^ -1)
			}
			if k != 0 {
				c = j
				e = k
				continue
			}
			break
			break
		}
		l = j
	}
	A = *D(p.Add(a, v(u(l0))+16))
	s = base.F64_sub(d(1), A)
	z = *I(p.Add(a, v(u(l0))+76))
	if l == z {
		t = s
	} else {
		C = *D(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
		t = base.F64_sub(s, C)
	}
	m.G0 = n + 16
	return t
}
func Fn18925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, o, E, F, G, H, J, K, L, N, q, O, P, n, d, c i
	var e, b, Q, R, S, T, V, W, X, Y, r, Z, aa, s, t, w i
	var f, g i
	var ab, ac, x, y, z, h, ad, ae, A, C, D, k j
	l = l0 + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o != 0 {
		goto e
	}
	f = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return g
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	switch E {
	case 0:
		goto f
	case 1, 3:
		goto g
	case 2:
		goto h
	default:
		z = 0
	}
i:
	h = z
b:
	d = l
	e = o
	n = d
	c = e
c:
	b = c + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	switch Q {
	case 0:
		goto j
	case 1, 3:
		goto k
	case 2:
		goto l
	default:
		D = 0
	}
m:
	k = D
d:
	if k <= h {
		goto n
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s != 0 {
		d = c
		e = s
		n = d
		c = e
		goto c
	}
	f = c
	g = c
	goto a
h:
	J = *I(p.Add(a, v(u(l2))+20))
	K = *I(p.Add(a, v(u(l2))+16))
	L = *I(p.Add(a, v(u(l2))+8))
	N = *I(p.Add(a, v(u(l2))+4))
	if N != 0 {
		goto o
	}
	q = L * 24
p:
	O = *I(p.Add(a, v(u(l2))+12))
	ac = j(*U(p.Add(a, v(u(l2))+24)))
	x = base.I64_extend_i32_s(J|K<<6|(q+O)<<12)<<24 + ac
	P = i(*B(p.Add(a, v(u(l2))+28)))
	if P != 0 {
		goto q
	}
	y = x
r:
	z = y
	goto i
g:
	ab = Fn65699(m, l2)
	a = m.M
	h = ab
	goto b
f:
	F = *I(p.Add(a, u(l2)))
	G = *I(p.Add(a, v(u(l2))+4))
	H = *I(p.Add(a, v(u(l2))+8))
	h = base.I64_extend_i32_u((F*13+G)<<5|H) << 41
	goto b
o:
	q = 0
	goto p
q:
	y = 0 - x
	goto r
s:
	f = c
	g = t
	goto a
n:
	if h <= k {
		f = c
		g = n
		goto a
	}
	t = c + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if w != 0 {
		d = t
		e = w
		n = d
		c = e
		goto c
	}
	goto s
l:
	V = *I(p.Add(a, v(u(b))+20))
	W = *I(p.Add(a, v(u(b))+16))
	X = *I(p.Add(a, v(u(b))+8))
	Y = *I(p.Add(a, v(u(b))+4))
	if Y != 0 {
		goto t
	}
	r = X * 24
u:
	Z = *I(p.Add(a, v(u(b))+12))
	ae = j(*U(p.Add(a, v(u(b))+24)))
	A = base.I64_extend_i32_s(V|W<<6|(r+Z)<<12)<<24 + ae
	aa = i(*B(p.Add(a, v(u(b))+28)))
	if aa != 0 {
		goto v
	}
	C = A
w:
	D = C
	goto m
k:
	ad = Fn65699(m, b)
	a = m.M
	k = ad
	goto d
j:
	R = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, v(u(b))+4))
	T = *I(p.Add(a, v(u(b))+8))
	k = base.I64_extend_i32_u((R*13+S)<<5|T) << 41
	goto d
t:
	r = 0
	goto u
v:
	C = 0 - A
	goto w
}
func Fn19130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, e, l, n, f, g i
	var d, k j
	a = Fn12992(m, l0, l1)
	c = m.M
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 136, 8))) = d
	e = 0
	*I(p.Add(c, v(u(a))+128)) = e
	*J(p.Add(c, v(u(a))+120)) = d
	*J(p.Add(c, v(u(a))+112)) = -8589934592
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 188, 4))) = e
	*J(p.Add(c, v(u(a))+180)) = 25769803776
	*J(p.Add(c, v(u(a))+172)) = 4294967296
	*J(p.Add(c, v(u(a))+164)) = d
	*I(p.Add(c, u(a))) = 10112556
	*J(p.Add(c, base.MemoryEA(m, v(u(a+144)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = d
	*H(p.Add(c, base.MemoryEA(m, v(u(a+160)), 0, 2))) = h(e)
	l = i(*B(p.Add(c, v(u(a))+111)))
	n = l | 1
	*B(p.Add(c, v(u(a))+111)) = b(n)
	k = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 192, 8))) = k
	*I(p.Add(c, u(a))) = 10113260
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 220, 4))) = l3
	f = 0
	*I(p.Add(c, v(u(a))+216)) = f
	*B(p.Add(c, v(u(a))+212)) = b(f)
	*I(p.Add(c, v(u(a))+208)) = f
	g = 1
	*B(p.Add(c, v(u(a))+205)) = b(g)
	*I(p.Add(c, v(u(a))+164)) = l2
	*I(p.Add(c, v(u(a))+152)) = -1
	*H(p.Add(c, v(u(a))+105)) = h(g)
	*J(p.Add(c, base.MemoryEA(m, v(u(a+197)), 0, 8))) = k
	return a
}
func Fn19263(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, e, n, c, f, o, q, r, s, b, g, h, j, t, d, k i
	_ = r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if n == 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+144)) = 0
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	f = 0
	*I(p.Add(a, v(u(l0))+56)) = f
	if c == f {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	b = l0 + 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
		goto d
	}
	h = 0
	*I(p.Add(a, u(b))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
	j = 18399584
	*I(p.Add(a, v(u(b))+8)) = j
	*I(p.Add(a, v(u(b))+4)) = j
	t = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = t
	d = g
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, d)
	a = m.M
	if k != 0 {
		d = k
		goto e
	}
d:
	return l0
c:
	return 0
}
func Fn19385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, g, d, r, s, e, t, k, f, w, x i
	var y, z, c, l, n j
	o = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = y
	q = 12
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	r = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	s = 256
	*H(p.Add(a, v(u(l0))+96)) = h(s)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	t = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if t&4096 != 0 {
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = n
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l2
	w = 11
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	*I(p.Add(a, u(l0))) = 9822124
	x = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 2))) = h(x)
	*B(p.Add(a, v(u(l0))+104)) = b(o)
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = n
	return l0
}
func Fn19386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, g, d, r, s, e, t, k, f, w, x i
	var y, z, c, l, n j
	o = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = y
	q = 12
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	r = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	s = 256
	*H(p.Add(a, v(u(l0))+96)) = h(s)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	t = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if t&4096 != 0 {
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = n
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l2
	w = 12
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	*I(p.Add(a, u(l0))) = 9820644
	x = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 2))) = h(x)
	*B(p.Add(a, v(u(l0))+104)) = b(o)
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = n
	return l0
}
func Fn20349(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn20350(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn20352(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn20353(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn20361(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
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
func Fn20362(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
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
	return
}
func Fn20600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, j, k, l, c, n, d, b, e, o, q, r, f, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, 23)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	Fn20599(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if c == n {
		goto b
	}
	d = 0
	b = d
	e = d
d:
	o = *I(p.Add(a, v(u(l0))+36))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+b)), 0, 4)))
	Fn20600(m, q, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = e + 1
	s = *I(p.Add(a, v(u(l0))+40))
	if u(f) < u(s) {
		b = b + 4
		e = f
		goto d
	}
b:
	return
a:
	return
}
func Fn20849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, k, l, e, n, f i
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
		l = *I(p.Add(a, v(u(l1))+4))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1024, 4)))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1029, 1))) = b(n)
		*I(p.Add(a, v(u(e))+324)) = l0 + 32
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 8)))
		q = *J(p.Add(a, v(u(l0))+24))
		*J(p.Add(a, v(u(f))+136)) = o | q
	}
	m.G0 = c + 16
	return d
}
func Fn20884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, j, k, g, l, h, n, c, o, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e == f {
		d = 0
		goto a
	}
	b = e
b:
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	g = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<(uint(g)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	h = l + b&255<<(uint(g)%32)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	c = Fn10068(m, n, l0, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if c != 0 {
		d = c
		goto a
	}
	if f+-1 != b {
		b = b + 1
		goto b
	}
	d = c
a:
	return d
c:
	return 0
}
func Fn20907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, d, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var b i
	e = m.G0
	c = e - 16
	m.G0 = c
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, c+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = Fn10178(m, j, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		b = d
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	q = Fn21342(m, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = d
		goto b
	}
	s = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1024, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = w
	b = 0
b:
	m.G0 = c + 16
	return b
a:
	return 0
}
func Fn20916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, b, j, k, f, l, n, g i
	if l0 == l1 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = i(u(h) >> 1)
	*I(p.Add(a, v(u(l0))+8)) = c
	*I(p.Add(a, v(u(l0))+4)) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == e {
		goto a
	}
	b = d
b:
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	f = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<(uint(f)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	Fn20757(m, l0, l+b&255<<(uint(f)%32))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	g = b + 1
	if e != g {
		b = g
		goto b
	}
a:
	return l0
c:
	return 0
}
func Fn20951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, k, l, e, n, f i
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
		l = *I(p.Add(a, v(u(l1))+4))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1024, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 324, 4))) = l0 + 40
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1029, 1))) = b(n)
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 8)))
		q = *J(p.Add(a, v(u(l0))+24))
		*J(p.Add(a, v(u(f))+136)) = o | q
	}
	m.G0 = c + 16
	return d
}
func Fn20952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, n, b, o, d, q, r, s, e i
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn16390(m, g, 20000, c+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		e = 1
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	d = 2
	q = *I(p.Add(a, v(u(l0))+24))
	r = Fn26118(m, k, l, n, b, o<<1&d, d, 3, q, b, b, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.B2i32(r == 0)
b:
	m.G0 = c + 16
	return e
a:
	return 0
}
func Fn21573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, f, g, w, x, o, y, z, l, n, q, r, s, t, A i
	var C, D, E, F i
	var e j
	_ = x
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = l1
	*I(p.Add(a, v(u(l0))+140)) = 10241864
	*I(p.Add(a, v(u(l0))+132)) = 10233016
	*I(p.Add(a, v(u(l0))+136)) = 14
	c = l0 + 152
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*I(p.Add(a, v(u(c))+28)) = d
	e = 0
	*J(p.Add(a, v(u(c))+20)) = e
	f = 1
	*B(p.Add(a, v(u(c))+12)) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(f)
	*I(p.Add(a, u(c))) = 10222776
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = d
	*I(p.Add(a, v(u(c))+52)) = d
	*J(p.Add(a, v(u(c))+44)) = e
	g = 14814388
	*I(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = d
	*I(p.Add(a, v(u(c))+56)) = g
	*J(p.Add(a, v(u(c))+68)) = e
	*I(p.Add(a, v(u(c))+36)) = l0 + 184
	*I(p.Add(a, v(u(c))+60)) = l0 + 208
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+236)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = d
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*I(p.Add(a, v(u(c))+96)) = l0 + 244
	*I(p.Add(a, v(u(c))+92)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, v(u(c))+116)) = l0 + 264
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+284)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+292)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = d
	*J(p.Add(a, v(u(c))+232)) = e
	*B(p.Add(a, v(u(c))+216)) = b(f)
	*B(p.Add(a, v(u(c))+200)) = b(f)
	*B(p.Add(a, v(u(c))+184)) = b(f)
	*B(p.Add(a, v(u(c))+168)) = b(f)
	*B(p.Add(a, v(u(c))+152)) = b(f)
	*I(p.Add(a, v(u(c))+244)) = g
	*I(p.Add(a, v(u(c))+248)) = l0 + 396
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = d
	*I(p.Add(a, v(u(c))+268)) = d
	w = 256
	*I(p.Add(a, v(u(c))+260)) = l0 + 408
	*I(p.Add(a, v(u(c))+256)) = g
	*I(p.Add(a, v(u(c))+272)) = g
	*I(p.Add(a, v(u(c))+276)) = l0 + 424
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = g
	*I(p.Add(a, v(u(c))+288)) = l0 + 436
	*I(p.Add(a, v(u(c))+300)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = e
	*H(p.Add(a, v(u(c))+296)) = h(w)
	x = 10242168
	o = *I(p.Add(a, base.MemoryEA(m, 10242168, 4, 4)))
	*I(p.Add(a, u(l0))) = o
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 10242168, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4))) = z
	l = 0
	for {
		n = l0 + l
		q = n + 4
		*I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4))) = q
		*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 14814388
		r = 12
		*I(p.Add(a, base.MemoryEA(m, v(u(n+r)), 0, 4))) = 0
		s = l + r
		if s != 108 {
			l = s
			continue
		}
		break
		break
	}
	t = *I(p.Add(a, k[4]))
	*I(p.Add(a, u(l0))) = t
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 10242168, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4))) = C
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-16)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 10242168, 16, 4)))
	*I(p.Add(a, v(u(l0))+120)) = 0
	*J(p.Add(a, v(u(l0))+124)) = 0
	*I(p.Add(a, v(u(l0))+116)) = l0 + 112
	*I(p.Add(a, v(u(l0))+112)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+E)), 0, 4))) = F
	*I(p.Add(a, v(u(l0))+132)) = 10242048
	*I(p.Add(a, u(l0))) = 10241892
	*I(p.Add(a, u(c))) = 10242152
	return l0
}
func Fn22091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, f, k, l, n, o, q, g, d, h, e i
	j = m.G0
	c = j - 16
	m.G0 = c
	f = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = Fn16390(m, k, 20000, c+15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = f
		goto b
	}
	o = Fn22088(m, l1, l0+20, l0+36)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		e = f
		goto b
	}
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 1))) = b(g)
	h = 1
	*I(p.Add(a, v(u(d))+244)) = h
	*I(p.Add(a, v(u(d))+200)) = h
	e = g
b:
	m.G0 = c + 16
	return e
a:
	return 0
}
func Fn22093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, f, j, k, l, n, o, g, d, e i
	h = m.G0
	c = h - 16
	m.G0 = c
	f = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn16390(m, j, 20000, c+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = f
		goto b
	}
	n = Fn22088(m, l1, l0+20, l0+36)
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
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 1))) = b(g)
	*I(p.Add(a, v(u(d))+244)) = 3
	*I(p.Add(a, v(u(d))+200)) = 1
	e = g
b:
	m.G0 = c + 16
	return e
a:
	return 0
}
func Fn22204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, d, g, j, k, l, n, o, q, r, s i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if e == 0 {
		goto a
	}
	f = i(*B(p.Add(a, v(u(l0))+73)))
	if f&1 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 4)))
	if d != 0 {
		g = *I(p.Add(a, v(u(l0))+80))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		base.MemoryCopy(m, c, k, d)
		return
	}
b:
	return
a:
	l = *I(p.Add(a, v(u(l0))+24))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(l)
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	m.T0[r].(func(*base.Module, i, i, i))(m, l0, o+2, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
	return
}
func Fn22595(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l0 == 0 {
		return 0
	}
	if 1073741824 <= u(l0) {
		goto b
	}
	b = Fn52206(m, l0<<2, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn22636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, e, c, g, h i
	var k, l j
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = 0
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, v(u(l0))+12)) = k
	l = *J(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	f = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = f
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	*I(p.Add(a, v(u(l0))+24)) = e
	*I(p.Add(a, v(u(l0))+20)) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(g)
	if c == d {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		*I(p.Add(a, v(u(c))+8)) = h + 1
	}
	return l0
}
func Fn22688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, j, k, l, n, o i
	_ = n
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if u(e-c) < 40 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 40
	b = c
c:
	if b == 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	n = Fn22695(m, b, l1, j, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	return b
b:
	f = Fn52150(m, l0, 40)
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
func Fn22823(m *base.Module, l0 int32) {
	a := m.M
	var j, d, e, k, f, c, g, h, b, l, n, o, q, r i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if j == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		d = *I(p.Add(a, v(u(l0))+4))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		k = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = e
		if d == l0 {
		} else {
			c = d
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				h = c + 8
				b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
				if b == 0 {
				} else {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					Fn22824(m, h, l)
					a = m.M
					n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
					Fn22824(m, h, n)
					a = m.M
					o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
					if -1 < o {
					} else {
						q = *I(p.Add(a, v(u(b))+16))
						r = *I(p.Add(a, v(u(b))+24))
						Fn9018(m, q, r&2147483647)
						a = m.M
					}
					Fn9018(m, b, 32)
					a = m.M
				}
				Fn9018(m, c, 20)
				a = m.M
				if g != l0 {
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
func Fn22834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, y, x, d, b, e, c, Q, k, R, z, T, l, U, A, V i
	var f, W, g, B, C, D, n, E, F, X, o, Y, G, Z, q, aa i
	var H, ab, h, ac, j, J, K, L, r, N, O, P, s, t i
	_, _, _, _ = R, U, Y, aa
	w = l0 + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y != 0 {
		goto e
	}
	s = w
	t = w
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	return t
e:
	d = w
	e = y
	x = d
	b = e
b:
	c = b + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	z = l2
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	A = c
i:
	V = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto j
	}
	f = l
k:
	W = *I(p.Add(a, v(u(l2))+4))
	if k < 0 {
		goto l
	}
	g = k
m:
	if u(f) < u(g) {
		goto n
	}
	B = g
o:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		n = C
		goto c
	}
	if g == f {
		n = 0
		goto c
	}
	if u(g) < u(f) {
		goto p
	}
	D = 1
q:
	n = D
c:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < n)-base.B2i32(n < E)) {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F != 0 {
		d = b
		e = F
		x = d
		b = e
		goto b
	}
	s = b
	t = b
	goto a
s:
	s = b
	t = O
	goto a
r:
	X = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	Y = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	G = c
u:
	Z = *I(p.Add(a, u(l2)))
	q = i(*S(p.Add(a, v(u(l2))+11)))
	aa = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	H = l2
w:
	ab = *I(p.Add(a, v(u(l2))+4))
	if q < 0 {
		goto x
	}
	h = q
y:
	ac = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto z
	}
	j = o
A:
	if u(h) < u(j) {
		goto B
	}
	J = j
C:
	K = Fn9463(m, G, H, J)
	a = m.M
	if K != 0 {
		r = K
		goto d
	}
	if j == h {
		r = 0
		goto d
	}
	if u(j) < u(h) {
		goto D
	}
	L = 1
E:
	r = L
d:
	N = 0
	if -1 < base.I32_extend8_s(base.B2i32(N < r)-base.B2i32(r < N)) {
		s = b
		t = x
		goto a
	}
	O = b + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if P != 0 {
		d = O
		e = P
		x = d
		b = e
		goto b
	}
	goto s
f:
	z = Q
	goto g
h:
	A = T
	goto i
j:
	f = V
	goto k
l:
	g = W
	goto m
n:
	B = f
	goto o
p:
	D = -1
	goto q
t:
	G = X
	goto u
v:
	H = Z
	goto w
x:
	h = ab
	goto y
z:
	j = ac
	goto A
B:
	J = h
	goto C
D:
	L = -1
	goto E
}
func Fn22863(m *base.Module, l0 int32) {
	a := m.M
	var b, k, d, c, e, f, g, h, l, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		if k == 0 {
		} else {
			d = *I(p.Add(a, v(u(b))+12))
			if d == 0 {
			} else {
				c = d
				for {
					e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					Fn22871(m, c+8)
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
			f = 0
			*I(p.Add(a, v(u(b))+12)) = f
			g = *I(p.Add(a, v(u(b))+4))
			if g == f {
			} else {
				h = g << 2
				if h == 0 {
				} else {
					l = *I(p.Add(a, u(b)))
					base.MemoryFill(m, l, i(0), h)
				}
			}
			*I(p.Add(a, v(u(b))+20)) = 0
		}
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
	} else {
		Fn9058(m, j)
		a = m.M
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return
}
func Fn22903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, e, j, k i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1864, 4)))
	if f == base.B2i32(c != 0) {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	*B(p.Add(a, v(u(l0))+4)) = b(base.B2i32(d == 0))
	if d != 0 {
		goto a
	}
	Fn45207(m, l1+6608, l0+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h != 0 {
		goto a
	}
	e = Fn9012(m, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10272532
	return 0
a:
	return 0
c:
	k = 0
	*B(p.Add(a, v(u(l0))+4)) = b(k)
	goto a
b:
	return 0
}
func Fn23266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o i
	_, _ = h, n
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b+8, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if g != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
b:
	m.G0 = b + 16
	return
a:
	return
c:
	h = Fn28764(m, l1, 1529802, 7)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	n = Fn28764(m, l1, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, d, e, b, h, j, k, l, n, o, f i
	_, _ = j, l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c == d {
		goto b
	}
	e = 1
	b = c
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e&1 == 0 {
		goto d
	}
	j = Fn28764(m, l1, 822978, 12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	Fn23426(m, h, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *I(p.Add(a, u(b)))
	if f != d {
		e = 0
		b = f
		goto c
	}
b:
	return
d:
	l = Fn28764(m, l1, 1409934, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return
}
func Fn23431(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+132)) = 0
	}
	c = *I(p.Add(a, v(u(l0))+104))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+104)) = 0
	}
	d = *I(p.Add(a, v(u(l0))+88))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+88)) = 0
	}
	e = *I(p.Add(a, v(u(l0))+72))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+72)) = 0
	}
	f = *I(p.Add(a, v(u(l0))+56))
	if f == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+56)) = 0
	}
	g = *I(p.Add(a, v(u(l0))+40))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+40)) = 0
	}
	return l0
}
func Fn23439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, e, c, f, j, k, l, n, o, g, q i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l0
b:
	d = b + 112
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, f, h, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	if n != 0 {
		d = e
		goto c
	}
a:
	return c
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if g == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	if q == 0 {
		b = g
		goto b
	}
	goto a
e:
	return 0
}
func Fn23772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, d, l, c, n, e, o i
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = *I(p.Add(a, v(u(l0))+20))
	k = *I(p.Add(a, v(u(l0))+24))
	d = Fn15260(m, l1, g, h, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if d != 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
		if u(n+-3) < 2 {
		} else {
			f = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = f
			e = 0
			*I(p.Add(a, v(u(c))+588)) = e
			*B(p.Add(a, v(u(c))+76)) = b(e)
			*I(p.Add(a, v(u(c))+72)) = 1
			o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
			*I(p.Add(a, v(u(c))+624)) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = f
		}
	}
	return d
}
func Fn23930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, j, k, f, d, b, l, n, g, o, q, r, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if e == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k != 10 {
		goto b
	}
	f = l0 + 4
c:
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b == d {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4)))
	if l != l0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(b))+4))
	g = Fn23931(m, b, n, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if g == 0 {
		f = b + 4
		goto c
	}
	c = g
a:
	return c
b:
	q = Fn23931(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto a
	}
d:
	return 0
}
func Fn24095(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, d, h, e, b, j, k, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
	b = c
b:
	if b == l0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn24228(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	b = j
	goto b
a:
	return
c:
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
d:
	return
}
func Fn24133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, d, k, c, l, e, n, o, f, b, q, r, s, g, t i
	_, _ = o, t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	d = m.T0[j].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	c = d + 3128
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l&15 != 0 {
		goto d
	}
	e = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if n == e {
		goto e
	}
d:
	o = Fn9547(m, c, 0)
	a = m.M
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if f == 0 {
		goto f
	}
	b = f
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1676, 4)))
	if q == 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1704, 1))))
	if r&1 != 0 {
		goto b
	}
	Fn23143(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, v(u(b))+8))
	if g != 0 {
		b = g
		goto g
	}
f:
	t = Fn9550(m, c)
	a = m.M
c:
	return
a:
	return
}
func Fn24451(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, t, b, d, h, w, x, e, f, j, y, g, z, k, l i
	var n, A, o, q, r, B i
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 52
	Fn20794(m, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = l0 + 16
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if d == h {
		goto b
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = d
	f = d * 40
c:
	j = base.I32_div_u_s(e, i(25))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+x<<2+j<<2)), 0, 4)))
	g = y + (f - j*1000)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4)))
	k = 1
	l = i(u(z) >> (uint(k) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = l
	n = e + k
	if h != n {
		e = n
		f = f + 40
		goto c
	}
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = i(u(A) >> 1)
	*I(p.Add(a, v(u(b))+8)) = o
	*I(p.Add(a, v(u(b))+4)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = 0
	*I(p.Add(a, u(l0))) = r
	if q == r {
		goto d
	}
	Fn20692(m, l0, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
}
func Fn24588(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g == 0 {
		goto b
	}
	d = 1
c:
	m.G0 = b + 16
	return d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(c))+136)) = n | o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 32
	k = Fn20863(m, c, b+8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto c
	}
a:
	return 0
}
func Fn24723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, k, e i
	var l, n, o j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, g, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c != 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
		*J(p.Add(a, v(u(d))+136)) = l | 128
		k = *I(p.Add(a, v(u(l1))+48))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 8))) = n
		e = *I(p.Add(a, v(u(l1))+48))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
		*J(p.Add(a, v(u(e))+112)) = o | 65536
	}
	m.G0 = b + 16
	return c
}
func Fn24725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, k, e i
	var l, n, o j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, g, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c != 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
		*J(p.Add(a, v(u(d))+136)) = l | 128
		k = *I(p.Add(a, v(u(l1))+48))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 8))) = n
		e = *I(p.Add(a, v(u(l1))+48))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
		*J(p.Add(a, v(u(e))+112)) = o | 67108864
	}
	m.G0 = b + 16
	return c
}
func Fn24727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, k, e i
	var l, n, o j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, g, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c != 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
		*J(p.Add(a, v(u(d))+136)) = l | 128
		k = *I(p.Add(a, v(u(l1))+48))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 8))) = n
		e = *I(p.Add(a, v(u(l1))+48))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
		*J(p.Add(a, v(u(e))+112)) = o | 134217728
	}
	m.G0 = b + 16
	return c
}
func Fn24749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, k, e i
	var l, n, o j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn16390(m, g, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c != 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
		*J(p.Add(a, v(u(d))+136)) = l | 128
		k = *I(p.Add(a, v(u(l1))+48))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 8))) = n
		e = *I(p.Add(a, v(u(l1))+48))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
		*J(p.Add(a, v(u(e))+112)) = o | 262144
	}
	m.G0 = b + 16
	return c
}
func Fn24753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, e, k, d, l, f i
	var n, o j
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16390(m, h, 20000, c+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if e != 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 169, 1))) = b(l)
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 8)))
		*J(p.Add(a, v(u(f))+136)) = n | 128
		o = *J(p.Add(a, v(u(d))+112))
		*J(p.Add(a, v(u(d))+112)) = o | 2147483648
	}
	m.G0 = c + 16
	return e
}
func Fn24755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, e, c i
	var k, l, n j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16390(m, g, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if d != 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = k | 128
		c = *I(p.Add(a, v(u(l1))+48))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
		*J(p.Add(a, v(u(c))+112)) = l | 34359738368
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = n
	}
	m.G0 = b + 16
	return d
}
func Fn25294(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, e, k, l, n, b, f, o, c, q, g, r, s, t, d i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 364, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if j == e {
		d = 0
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	l = *I(p.Add(a, v(u(l0))+56))
	n = *I(p.Add(a, v(u(l0))+48))
	b = n + e<<2
	f = 0
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = Fn25293(m, o, k-l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if c != 0 {
		d = c
		goto a
	}
	g = f + 1
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 364, 4)))
	t = *I(p.Add(a, v(u(l0))+52))
	if u(g) < u(s-t) {
		b = b + 4
		f = g
		goto b
	}
	d = c
a:
	return d
c:
	return 0
}
func Fn25409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, e, c, k, l, f, n, g, o, q, h i
	if l0 == 0 {
		goto b
	}
	Fn28157(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if d == e {
		goto c
	}
	c = d
d:
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	f = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(f)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n+c&255<<(uint(f)%32))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	Fn25409(m, o, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = c + 1
	if e != h {
		c = h
		goto d
	}
c:
	return
a:
	return
}
func Fn25521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	_, _, _ = d, g, l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 628, 4)))
	if c != 5 {
		goto b
	}
	d = Fn28764(m, l1, 1509837, 13)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 554, 1))))
	if f&64 == 0 {
		goto c
	}
	g = Fn28764(m, l1, 1519180, 6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = *I(p.Add(a, v(u(l0))+236))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1042, 1))))
	if k != 1 {
		goto d
	}
	l = Fn28764(m, l1, 1521735, 7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	return
a:
	return
}
func Fn25621(m *base.Module, l0 int32) {
	a := m.M
	var d, f, e, g, b, h, j, k, l, c i
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	f = *I(p.Add(a, v(u(l0))+60))
	if d == f {
		goto c
	}
	e = d + -4
	*I(p.Add(a, v(u(l0))+64)) = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = g
a:
	if c != -2147483648 {
		goto b
	}
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if b != h {
		*I(p.Add(a, v(u(l0))+88)) = b + 1
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		c = j
		goto a
	}
	k = Fn52090(m, l0+72)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
	return
}
func Fn25671(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, e, c, k, f, l, n, g, o, h, q, r, s, t, w i
	var d i
	b = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 344, 4)))
	if e == b {
		d = b
		goto a
	}
	c = e
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 268, 4)))
	g = m.T0[n].(func(*base.Module, i) i)(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if g != 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if h == 0 {
		d = b
		goto a
	}
	c = h
	goto b
a:
	return d
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 220, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, q, r, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = base.B2i32(t != 0)
		goto a
	}
c:
	return 0
}
func Fn26102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, e, x, c, y, z, h, k, l, d, n, A, o, C, q i
	var f, r, D, s, E, F, G, K, L, t, g i
	var N, O j
	if l1 == 0 {
		goto e
	}
	b = l1
f:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 495, 1))))
	if w != 1 {
		goto b
	}
	e = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	z = *I(p.Add(a, v(u(l0))+1712))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = z
	h = *I(p.Add(a, v(u(l0))+52))
	if h == e {
		f = e
		goto c
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 2))))
	l = k + -1
	d = h
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 192, 4)))
	if A != k+7 {
		goto a
	}
	o = *I(p.Add(a, v(u(n))+188))
	C = Fn9463(m, o, b+655, l)
	a = m.M
	if C != 0 {
		goto a
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 8)))
	O = *J(p.Add(a, v(u(c))+8))
	if N != O {
		goto a
	}
	f = d
c:
	m.G0 = c + 16
	if f != 0 {
		goto b
	}
	r = 1
	D = *I(p.Add(a, v(u(b))+480))
	if D != 18 {
		g = r
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	E = *I(p.Add(a, v(u(b))+12))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	K = m.T0[G].(func(*base.Module, i, i, i) i)(m, s, 542566, E)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	if K != 0 {
		g = r
		goto d
	}
b:
	t = *I(p.Add(a, v(u(b))+4))
	if t != 0 {
		b = t
		goto f
	}
e:
	g = 0
d:
	return g
i:
	f = e
	goto c
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if q != 0 {
		d = q
		goto g
	}
	goto i
h:
	return 0
}
func Fn26258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, l, c, d, e, f, n, o, a, g, q, h i
	_ = o
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 168, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 260, 4)))
	c = l
	d = 0
a:
	e = i(u(d+c) >> 1)
	f = Fn26263(m, k+e*j*20, l3, l1, l2)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = base.B2i32(-1 < f)
	if -1 < f {
		goto c
	}
	a = e
d:
	if -1 < f {
		goto e
	}
	g = d
f:
	if u(g) < u(a) {
		c = a
		d = g
		goto a
	}
	if l1 != 0 {
		h = a
		goto g
	}
	q = *I(p.Add(b, v(u(l0))+260))
	h = a + base.B2i32(u(a) < u(q))
g:
	return h
b:
	return 0
c:
	a = c
	goto d
e:
	g = e + 1
	goto f
}
func Fn26300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, k, l, n, d, f, o, b, q, r, s, t i
	var w, x, y, z, e j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 398, 1))))
	if g != 1 {
		goto a
	}
	h = *I(p.Add(a, v(u(c))+68))
	if l1 != h {
		goto c
	}
	*J(p.Add(a, v(u(c))+120)) = 0
	return
a:
	return
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if k != 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(c))+16))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2+-4)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if d == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if f == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if o != 0 {
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8)))
	if w == 0 {
		goto a
	}
d:
	b = *I(p.Add(a, v(u(l0))+4))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 398, 1))))
	if q != 1 {
		goto e
	}
	r = *I(p.Add(a, v(u(b))+68))
	if l1 == r {
		e = 0
		goto b
	}
	s = i(*B(p.Add(a, v(u(l0))+43)))
	if s != 1 {
		goto f
	}
	t = *I(p.Add(a, v(u(b))+176))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(t+l1*176)), 168, 8)))
	e = x
b:
	*J(p.Add(a, v(u(b))+120)) = e
e:
	goto a
f:
	y = *J(p.Add(a, v(u(l0))+32))
	z = Fn25666(m, b, y^-1, l1)
	a = m.M
	e = z
	goto b
}
func Fn26318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, c i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if e&12 != 0 {
		goto b
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	f = *I(p.Add(a, v(u(l1))+12))
	if f == 0 {
		c = l1
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = g + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	if l0 == 0 {
		c = l1
		goto a
	}
	h = Fn26319(m, l0+236, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(a, v(u(b))+12))
		c = k
		goto a
	}
	return 0
}
func Fn26446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, d, g, h, k, l, n, o, c, q, e, r, s, t i
	var w, x j
	_, _, _, _ = h, n, s, t
	b = l1 + 3128
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if f&15 != 0 {
		goto a
	}
	d = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if g == d {
		goto b
	}
a:
	h = Fn9547(m, b, 0)
	a = m.M
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 560, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+1024)) = l
	n = Fn9550(m, b)
	a = m.M
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	base.AtomicStore32_8(m, l1, i(1060), o)
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1032, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 564, 8))) = w
	x = *J(p.Add(a, v(u(l0))+4))
	c = l1 + 3156
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q&15 != 0 {
		goto c
	}
	e = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if r == e {
		goto d
	}
c:
	s = Fn9547(m, c, 0)
	a = m.M
d:
	*J(p.Add(a, v(u(l1))+1032)) = x
	t = Fn9550(m, c)
	a = m.M
	return
}
func Fn26532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d != l0 {
		goto d
	}
	*I(p.Add(a, u(c))) = 0
d:
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 3 {
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 736, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 23 {
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = l0
a:
	return 0
c:
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(q)
	goto a
b:
	return 0
}
func Fn26566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, k, l, n, o, q, r, s, t, d, w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 280, 4)))
	c = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 3 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 280, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 1))))
	if s != 1 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if t&16 == 0 {
		goto b
	}
	d = 1
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(d)
b:
	return 0
a:
	return 0
}
func Fn26580(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, h, j, b, k, l, c, g, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if e == f {
		d = 1
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+32))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	b = e
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+j<<2+i(u(b)>>6)&67108860)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+b&255<<2)), 0, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 109, 1))))
	if f+-1 == b {
		d = c
		goto a
	}
	g = 1
	if c&g != 0 {
		b = b + g
		goto b
	}
	d = c
a:
	return d & 1
}
func Fn26587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, e i
	var k, f j
	c = Fn19151(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(h)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 211, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = 0
	*I(p.Add(a, u(c))) = 9987748
	k = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	f = k * 21
	if base.I32_wrap_i64(j(v(f)>>32)) != 0 {
		e = -1
	} else {
		e = base.I32_wrap_i64(f)
	}
	*I(p.Add(a, v(u(c))+80)) = e
	return c
}
func Fn26728(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, l i
	var c j
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6244, 4)))
	*I(p.Add(a, v(u(b))+v(k[5]))) = 0
	c = *J(p.Add(a, v(u(b))+1432))
	*J(p.Add(a, v(u(b))+1432)) = c & -25165825
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*J(p.Add(a, v(u(b))+1432)) = c
	*I(p.Add(a, v(u(b))+v(k[5]))) = e
	return h
}
func Fn27017(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, j, k, l, n, o, q, r, s, e, t, w, x i
	var f i
	_ = l
	c = 1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if g != c {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = h + -1
	*I(p.Add(a, v(u(l0))+16)) = d
	j = *I(p.Add(a, v(u(l0))+12))
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+d)), 0, 1))) = b(k)
	l = Fn28764(m, l0+12, 1089515, 26)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+16))
	s = i(*B(p.Add(a, v(u(l0))+8)))
	e = 0
	t = i(*B(p.Add(a, v(u(l0))+9)))
	w = Fn43746(m, o, 1, q, r, s, e, t, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		f = c
		goto c
	}
b:
	f = 0
c:
	return f
a:
	return 0
}
func Fn27150(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, f, b, g, q, r, s, h, c, t, j, k i
	_ = t
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 408, 4)))
	d = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == f {
		goto b
	}
	b = e
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, g+32, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = b + 4
	c = *I(p.Add(a, v(u(d))+4))
	t = base.B2i32(b == c)
	if b == c {
		goto d
	}
	j = h
e:
	if b == c {
		goto f
	}
	k = h
g:
	if k != f {
		b = j
		goto c
	}
b:
	return
a:
	return
d:
	j = b
	goto e
f:
	k = c
	goto g
}
func Fn27279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, c, d, q, r, s, g, t, w, x, h, y, z, k i
	var l, A, C, D, e, E, f, n, F, G j
	o = m.G0
	b = o - 48
	m.G0 = b
	c = b + 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = base.I32_div_s(d+8, i(9))
	if d < 19 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if r != 0 {
		goto c
	}
	l = 1000000000000000000
d:
	*J(p.Add(a, u(c))) = l
	h = 2
e:
	if h != 0 {
		k = 1
		goto f
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, v(u(b))+8)) = G
	y = Fn27280(m, b+8, l1, l2, b+28)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	k = y
f:
	m.G0 = b + 48
	return k
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 8 < u(d+-10) {
		goto h
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	A = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	C = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))))
	e = A*1000000000 + C
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	if u(s+16) < 17 {
		f = 0
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	E = j(*I(p.Add(a, base.MemoryEA(m, v(u(w+q<<2)), 0, 4))))
	f = E
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if x != 1 {
		goto j
	}
	n = 0
	*J(p.Add(a, v(u(c))+8)) = n - f
	*J(p.Add(a, u(c))) = n - e
j:
	h = 0
	goto e
c:
	l = -1000000000000000000
	goto d
h:
	if 8 < u(d+-1) {
		e = 0
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	D = j(*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))))
	e = D
	goto a
g:
	return 0
}
func Fn27282(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, c, e, n, o, g i
	var h d
	var k, f, q, r j
	l = m.G0
	b = l - 48
	m.G0 = b
	c = b + 32
	if base.F64_gt(l0, d(1e+18)) == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*J(p.Add(a, u(c))) = 1000000000000000000
	e = 2
a:
	if e != 0 {
		g = 1
		goto c
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, v(u(b))+8)) = r
	n = Fn27280(m, b+8, l1, l2, b+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	g = n
c:
	m.G0 = b + 48
	return g
b:
	if base.F64_lt(l0, d(-1e+18)) != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
		*J(p.Add(a, u(c))) = -1000000000000000000
		e = 2
		goto a
	}
	if base.F64_gt(l0, d(0)) != 0 {
		goto e
	}
	h = base.F64_ceil(l0)
f:
	k = base.I64_trunc_sat_f64_s(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = k
	f = base.I64_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(base.F64_sub(l0, base.F64_convert_i64_s(k)), d(1e+09))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
	if f < 1000000000 {
		goto g
	}
	*J(p.Add(a, v(u(c))+8)) = 999999999
	e = 0
	goto a
e:
	h = base.F64_floor(l0)
	goto f
g:
	if -1000000000 < f {
		goto h
	}
	*J(p.Add(a, v(u(c))+8)) = -999999999
h:
	e = 0
	goto a
d:
	return 0
}
func Fn27285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, d, e, D, E, F, n, G, H, K, o, q, g, r, L i
	var s, t, N, O, P, Q, R, w i
	var x, S, T, V, f, W, h, y, X, Y, Z, k, l, z, A j
	_, _ = Q, R
	C = m.G0
	c = C - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	d = c + 32
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = base.I32_div_s(e+8, i(9))
	if e < 19 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if E != 0 {
		goto d
	}
	x = 1000000000000000000
e:
	*J(p.Add(a, u(d))) = x
	o = 2
f:
	if o != 0 {
		w = 1
		goto g
	}
	q = c + 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(c))+8)) = Y
	g = c + 28
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	r = Fn65677(m, Z, l1, g)
	a = m.M
	if r != 0 {
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	s = L | base.I32_wrap_i64(j(v(k)>>63))
	*B(p.Add(a, v(u(l1))+28)) = b(s)
	if s != 0 {
		goto h
	}
	l = k
i:
	z = 1000
	A = base.I64_div_s(l, z)
	*U(p.Add(a, v(u(l1))+24)) = u(A)
	t = base.I32_wrap_i64(l - A*z)
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 1436, 1))))
	if P&1 == 0 {
		goto j
	}
	Q = Fn65695(m, l1, t, g)
	a = m.M
k:
	w = r
g:
	m.G0 = c + 48
	return w
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 8 < u(e+-10) {
		goto l
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = j(*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	T = j(*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))))
	f = S*1000000000 + T
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = f
	if u(F+16) < 17 {
		h = 0
		goto m
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	W = j(*I(p.Add(a, base.MemoryEA(m, v(u(H+D<<2)), 0, 4))))
	h = W
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = h
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if K != 1 {
		goto n
	}
	y = 0
	*J(p.Add(a, v(u(d))+8)) = y - h
	*J(p.Add(a, u(d))) = y - f
n:
	o = 0
	goto f
d:
	x = -1000000000000000000
	goto e
l:
	if 8 < u(e+-1) {
		f = 0
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	V = j(*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))))
	f = V
	goto b
a:
	goto k
h:
	l = 0 - k
	goto i
j:
	R = Fn65693(m, l1, t, g)
	a = m.M
	goto a
}
func Fn27288(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var z, c, e, f, n, g, o, A, q, r, C, D, E, F, G, s i
	var t d
	var w, h, H, K, L, k, l, x, y j
	_, _ = F, G
	z = m.G0
	c = z - 48
	m.G0 = c
	e = c + 32
	if base.F64_gt(l0, d(1e+18)) == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	*J(p.Add(a, u(e))) = 1000000000000000000
	f = 2
a:
	if f != 0 {
		s = 1
		goto d
	}
	n = c + 8
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(c))+8)) = K
	g = c + 28
	L = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	o = Fn65677(m, L, l1, g)
	a = m.M
	if o != 0 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	q = A | base.I32_wrap_i64(j(v(k)>>63))
	*B(p.Add(a, v(u(l1))+28)) = b(q)
	if q != 0 {
		goto e
	}
	l = k
f:
	x = 1000
	y = base.I64_div_s(l, x)
	*U(p.Add(a, v(u(l1))+24)) = u(y)
	r = base.I32_wrap_i64(l - y*x)
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1436, 1))))
	if E&1 == 0 {
		goto g
	}
	F = Fn65695(m, l1, r, g)
	a = m.M
h:
	s = o
d:
	m.G0 = c + 48
	return s
c:
	if base.F64_lt(l0, d(-1e+18)) != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
		*J(p.Add(a, u(e))) = -1000000000000000000
		f = 2
		goto a
	}
	if base.F64_gt(l0, d(0)) != 0 {
		goto i
	}
	t = base.F64_ceil(l0)
j:
	w = base.I64_trunc_sat_f64_s(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = w
	h = base.I64_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(base.F64_sub(l0, base.F64_convert_i64_s(w)), d(1e+09))))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = h
	if h < 1000000000 {
		goto k
	}
	*J(p.Add(a, v(u(e))+8)) = 999999999
	f = 0
	goto a
i:
	t = base.F64_floor(l0)
	goto j
k:
	if -1000000000 < h {
		goto l
	}
	*J(p.Add(a, v(u(e))+8)) = -999999999
l:
	f = 0
	goto a
b:
	goto h
e:
	l = 0 - k
	goto f
g:
	G = Fn65693(m, l1, r, g)
	a = m.M
	goto b
}
func Fn27773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, b, e, g, h, k, l, n, o, c i
	var q j
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if q == 1 {
		c = d
		goto b
	}
	e = Fn24176(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, e, 33554432)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 233907
	Fn52178(m, 3640, 0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn28108(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var h, a, f, b, j, c, d, k, g i
	h = m.G0
	a = h - 16
	m.G0 = a
	f = 1102
	if u(l1+-193) < 4294967104 {
		c = 1
		d = f
		goto a
	}
	b = Fn28109(m, l0, l1)
	e = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	switch b + -1 {
	case 0:
		c = b
		d = f
		goto a
	case 1:
		goto c
	default:
		g = 0
	}
d:
	m.G0 = a + 16
	return g
a:
	*I(p.Add(e, base.MemoryEA(m, v(u(a)), 0, 4))) = l0
	Fn52178(m, d, 0, a)
	e = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	g = c
	goto d
c:
	c = b
	d = 1059
	goto a
b:
	return 0
}
func Fn28342(m *base.Module, l0 int32) {
	a := m.M
	var e, c, b, d, f, g, h, j i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 14814388 {
		goto a
	}
	b = c
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	Fn23201(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d != 14814388 {
		b = d
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l0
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
func Fn28351(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var l, c, n, b, o, q, r, s, t, w, x, d, f, e, y, z i
	var A i
	var B, g, C, D, h j
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if n != 3 {
		D = Fn65680(m, l1, c+8, l2)
		a = m.M
		h = D
	} else {
		b = *I(p.Add(a, u(l1)))
		o = *I(p.Add(a, v(u(l1))+4))
		q = *I(p.Add(a, v(u(l1))+8))
		r = *I(p.Add(a, v(u(l1))+12))
		s = *I(p.Add(a, v(u(l1))+16))
		t = *I(p.Add(a, v(u(l1))+20))
		if b&3 == 0 {
			w = base.I32_rem_s(b, i(100))
			if w == 0 {
				x = base.I32_rem_s(b, i(400))
				d = base.B2i32(x == 0)
			} else {
				d = 1
			}
		} else {
			d = 0
		}
		f = -1
		e = b + f
		y = base.I32_div_s(e, i(4))
		z = base.I32_div_s(e, i(-100))
		A = base.I32_div_s(e, i(400))
		B = j(*U(p.Add(a, base.MemoryEA(m, v(u(o<<2+d*48+i(k[6]))), 0, 4))))
		g = 60
		C = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))))
		h = (((base.I64_extend_i32_s(b*365+y+z+A+-719527)+base.I64_extend_i32_s(q+f)+B)*24+base.I64_extend_i32_s(r))*g+base.I64_extend_i32_s(s))*g + base.I64_extend_i32_s(t) - C
	}
	m.G0 = c + 16
	return h
}
func Fn28432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 357913942 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*12, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn28592(m *base.Module, l0 int32) {
	a := m.M
	var h, b, j, d, e, c, f, k, l, n, o, q, g i
	_ = o
	h = m.G0
	b = h - 16
	m.G0 = b
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if j != 1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
		goto a
	}
	c = d
b:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, k, f, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = c + 4
	if g != e {
		c = g
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	return
}
func Fn29100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, c, d, b, l, n, e, o, q, r, s, f i
	var g j
	_, _ = l, q
	h = m.G0
	Fn29101(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = 0
c:
	return f
b:
	c = i(m.ExcTag)
	g = j(m.ExcVals[0])
	m.ExcPending = 0
	if c == 0 {
		goto d
	}
	m.ExcPending = 1
a:
	return 0
d:
	d = i(g)
	m.G0 = h
	b = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 10839972
	*I(p.Add(a, u(b))) = 0
	l = Fn9026(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if o != e {
		goto e
	}
	q = Fn9042(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = e
	goto c
e:
	{
		m.ExcTag = u(c)
		m.ExcVals[0] = v(g)
		m.ExcPending = 1
	}
	goto a
}
func Fn29118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<2, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn29613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, c, k, l, b, d, e, f i
	var n, o j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l4
	*I(p.Add(a, v(u(l0))+4)) = l3
	g = 115
	*H(p.Add(a, u(l0))) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l4
	*I(p.Add(a, v(u(l0))+36)) = l3
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+20)) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = o
	c = 1
	k = base.B2i32(l2 == 65)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if k^base.B2i32(l == c) != 0 {
		b = c
	} else {
		b = -1
	}
	d = 0 - b
	if l2 == 65 {
		e = d
	} else {
		e = b
	}
	*I(p.Add(a, v(u(l0))+16)) = e
	if l2 == 65 {
		f = b
	} else {
		f = d
	}
	*I(p.Add(a, v(u(l0))+12)) = f
	return
}
func Fn29657(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 44)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn29658(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 20
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 44)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn29928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, h, b, k, l, n, o, e, d i
	var q, r j
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn29931(m, c+16, g, h, c+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(b))) = n
	*I(p.Add(a, u(l1))) = l
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, v(u(b))+4)) = r
	*J(p.Add(a, v(u(l1))+4)) = q
	o = m.G0
	e = 16
	d = o - e
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
	Fn29938(m, d+12)
	a = m.M
	m.G0 = d + e
	m.G0 = c + 32
	return
}
func Fn30236(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e i
	var f, d j
	c = 0
	for {
		a = l0 + c
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
		f = -1
		*J(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a+12)), 0, 8))) = f
		*I(p.Add(b, base.MemoryEA(m, v(u(a+20)), 0, 4))) = -1
		d = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = d
		e = c + 56
		if e != 112 {
			c = e
			continue
		}
		break
		break
	}
	return l0
}
func Fn30448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 97612894 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*44, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn30467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*24, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn30480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*24, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn30501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 97612894 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*44, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn30520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*24, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn30533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 178956971 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*24, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn30550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, g, b, h, c, k, l, f, n, o, q i
	var r, s d
	var t, w j
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G0
	c = h - 16
	m.G0 = c
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = r
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(c))) = s
	k = Fn29370(m, c+8, c)
	a = m.M
	if k == e {
		f = e
		goto a
	}
	l = Fn29440(m, l0, l1)
	a = m.M
	f = l
a:
	m.G0 = c + 16
	if f != 0 {
		goto b
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	w = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = w
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	return l3
c:
	return 0
}
func Fn30552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, b, g, c, e, h, k, l, n i
	var o, q j
	f = m.G0
	d = 32
	b = f - d
	m.G0 = b
	g = m.G0
	c = g - d
	m.G0 = c
	e = c + 16
	Fn29839(m, l0, e)
	a = m.M
	Fn29839(m, l1, c)
	a = m.M
	h = Fn29840(m, e, c)
	a = m.M
	m.G0 = c + d
	if h != 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return l3
b:
	return 0
}
func Fn30575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, g, h, k, l, d, c, o, e i
	var q, r, s, t, w, x, y j
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(n)
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = q
	f = 24
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = s
	g = 40
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = t
	h = 48
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = w
	k = 56
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = x
	l = 64
	d = l0 + l
	c = l1 + l
	Fn31819(m, d)
	a = m.M
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	e = 0
	*I(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, u(c))) = e
	return l0
}
func Fn30634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, g, h, k, l, d, c, o, e i
	var q, r, s, t, w, x, y j
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(n)
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = q
	f = 24
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = s
	g = 40
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = t
	h = 48
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = w
	k = 56
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = x
	l = 64
	d = l0 + l
	c = l1 + l
	Fn31819(m, d)
	a = m.M
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = o
	e = 0
	*I(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, u(c))) = e
	return l0
}
func Fn30793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, d, e, f, g, o, q, r, s, c, h i
	var k, l j
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != e {
		f = *I(p.Add(a, u(l1)))
		g = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		q = base.I32_div_s(d-o, i(168))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		s = base.I32_div_s(e-r, i(-168))
		c = i(u(f-g)>>2)*24 + q + s
	} else {
		c = 0
	}
	k = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	l = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(b))) = l
	*J(p.Add(a, v(u(b))+8)) = k
	*J(p.Add(a, v(u(b))+16)) = l
	if c != 0 {
		h = 62 - base.I32_clz(c)<<1
	} else {
		h = 0
	}
	Fn30986(m, b+8, b, l2, h, 1)
	a = m.M
	m.G0 = b + 32
	return
}
func Fn30846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30839(m, l0, l+24)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn30868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30839(m, l0, l+24)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn30930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, c, f, e, g, n, k, o i
	var q, r d
	var s, t, w, x j
	l = m.G0
	b = l - 224
	m.G0 = b
	c = Fn30940(m, b+56)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = r
	base.MemoryFill(m, b+16, i(0), i(40))
	e = b + 56
	g = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(l0))) = n
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = g
	k = 10841320
	*I(p.Add(a, v(u(l0))+8)) = k
	w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = x
	*I(p.Add(a, v(u(l0))+32)) = k
	base.MemoryCopy(m, l0+56, b+112, i(49))
	base.MemoryCopy(m, l0+112, b+168, i(49))
	o = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 2))) = h(o)
	base.MemoryCopy(m, l0+170, b+14, i(42))
	m.G0 = b + 224
	return
}
func Fn30945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, d, k, e, l i
	var n, o, q, r j
	f = m.G0
	b = f - 224
	m.G0 = b
	Fn30947(m, b+56, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	base.MemoryFill(m, b+16, i(0), i(40))
	c = b + 56
	d = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(l0))) = k
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = d
	e = 10841320
	*I(p.Add(a, v(u(l0))+8)) = e
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = r
	*I(p.Add(a, v(u(l0))+32)) = e
	base.MemoryCopy(m, l0+56, b+112, i(49))
	base.MemoryCopy(m, l0+112, b+168, i(49))
	l = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 2))) = h(l)
	base.MemoryCopy(m, l0+170, b+14, i(42))
	m.G0 = b + 224
	return
}
func Fn31201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30839(m, l0, l+24)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn31209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30839(m, l0, l+24)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn31316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, f, j, c, d, k, e, l, n, o, q, r, g, s, t i
	var w i
	_, _ = t, w
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = h
	for {
		if b == l1+4 {
			break
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if f == 0 {
			c = b
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				if c != k {
					c = d
					continue
				}
				break
				break
			}
			e = d
		} else {
			j = Fn31424(m, f)
			a = m.M
			e = j
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		if l != 1 {
			b = e
			continue
		}
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		q = *I(p.Add(a, v(u(b))+20))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
		g = o + r
		s = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>2)&1073741820)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(s+g&15*248)), 32, 4))) = -1
		t = Fn31552(m, l1, b)
		a = m.M
		w = Fn31349(m, b+20)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
		b = e
		continue
		break
	}
	return
}
func Fn31458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(c) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l3
	*I(p.Add(a, v(u(c))+12)) = l4
	f = 0
	*B(p.Add(a, v(u(c))+8)) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = g
	d = c + 20
b:
	*I(p.Add(a, v(u(l0))+4)) = d
	return d + -20
a:
	j = Fn31460(m, l0, l1, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto b
	}
	return 0
}
func Fn31732(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e i
	var f, d j
	c = 0
	for {
		a = l0 + c
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
		f = -1
		*J(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a+12)), 0, 8))) = f
		*I(p.Add(b, base.MemoryEA(m, v(u(a+20)), 0, 4))) = -1
		d = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = d
		e = c + 56
		if e != 112 {
			c = e
			continue
		}
		break
		break
	}
	return l0
}
func Fn31773(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn31774(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 8
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 32)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn31797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, f, g, k, l i
	var n, o, q, r, s, t j
	_ = k
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(h)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = n
	c = 24
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = q
	d = 40
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = r
	e = 48
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = s
	f = 56
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = t
	g = 64
	k = Fn31804(m, l0+g, l1+g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return l0
}
func Fn31822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, l, n, f, o, c, e, q i
	var r, g, k j
	d = Fn9012(m, 112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = r
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = o
	c = d + 32
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = g
	*J(p.Add(a, v(u(c))+16)) = g
	e = 0
	*B(p.Add(a, u(c))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = e
	k = 0
	*J(p.Add(a, v(u(c))+64)) = k
	*J(p.Add(a, v(u(c))+56)) = -4616189618054758400
	*I(p.Add(a, v(u(c))+52)) = -1
	*J(p.Add(a, v(u(c))+44)) = -1
	*H(p.Add(a, v(u(c))+40)) = h(e)
	*J(p.Add(a, v(u(c))+32)) = k
	*I(p.Add(a, v(u(c))+8)) = 10841320
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
}
func Fn31852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30839(m, l0, l+32)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn31871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, k, l, n, o, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		return 1
	}
	b = d
	f = e
b:
	if b == f {
		j = 1
		goto a
	}
	g = b + 4
	c = g
c:
	h = *I(p.Add(a, v(u(l0))+4))
	if c != h {
		goto d
	}
	b = g
	f = h
	goto b
a:
	return j
e:
	j = 0
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn31849(m, l1, l, k, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn31875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30839(m, l0, l+32)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn31882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30839(m, l0, l+32)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn31885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30839(m, l0, l+32)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn31913(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn31914(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 8
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 32)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn32123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, k, l, n, o, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		return 1
	}
	b = d
	f = e
b:
	if b == f {
		j = 1
		goto a
	}
	g = b + 4
	c = g
c:
	h = *I(p.Add(a, v(u(l0))+4))
	if c != h {
		goto d
	}
	b = g
	f = h
	goto b
a:
	return j
e:
	j = 0
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn32119(m, l1, l, k, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn32155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30812(m, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e j
	var f, n, g, b, o, c, q, r, d, h, s, k, l i
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = e
	f = 10841320
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	n = m.G0
	g = 32
	b = n - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + g
	o = m.G0
	c = o - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, u(l1)))
	d = r
	for {
		if d != q {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
			if s != 0 {
				k = 0
			} else {
				k = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h + k
			l = 8
			Fn32147(m, l2, l0, c+l)
			a = m.M
			d = d + l
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	return
}
func Fn32185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, j, k, c, e, l, f, n, g, d, o i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	c = k
	for {
		if c != j {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
			if l != 0 {
				f = 0
			} else {
				f = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e + f
			n = m.G0
			g = 48
			d = n - g
			m.G0 = d
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
			Fn32171(m, d, b+8, o)
			a = m.M
			Fn30839(m, l0, d)
			a = m.M
			m.G0 = d + g
			c = c + 8
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn32194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30812(m, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e j
	var f, n, g, b, o, c, q, r, d, h, s, k, l i
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = e
	f = 10841320
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	n = m.G0
	g = 32
	b = n - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + g
	o = m.G0
	c = o - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, u(l1)))
	d = r
	for {
		if d != q {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
			if s != 0 {
				k = 0
			} else {
				k = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h + k
			l = 8
			Fn32147(m, l2, l0, c+l)
			a = m.M
			d = d + l
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	return
}
func Fn32239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30812(m, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e j
	var f, l, g, b, n, c, o, q, d, h, r, k i
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = e
	f = 10841320
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	l = m.G0
	g = 32
	b = l - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + g
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, u(l1)))
	d = q
	for {
		if d != o {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))))
			if r != 0 {
				k = 0
			} else {
				k = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h + k
			Fn32231(m, l2, l0, c+8)
			a = m.M
			d = d + 16
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	return
}
func Fn32261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30812(m, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32262(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e j
	var f, l, g, b, n, c, o, q, d, h, r, k i
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = e
	f = 10841320
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	l = m.G0
	g = 32
	b = l - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + g
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, u(l1)))
	d = q
	for {
		if d != o {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))))
			if r != 0 {
				k = 0
			} else {
				k = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h + k
			Fn32231(m, l2, l0, c+8)
			a = m.M
			d = d + 16
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	return
}
func Fn32335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 214748365 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*20, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn32583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, k, l, n, o, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		return 1
	}
	b = d
	f = e
b:
	if b == f {
		j = 1
		goto a
	}
	g = b + 4
	c = g
c:
	h = *I(p.Add(a, v(u(l0))+4))
	if c != h {
		goto d
	}
	b = g
	f = h
	goto b
a:
	return j
e:
	j = 0
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn32579(m, l1, l, k, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn32729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, k, l, n, o, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		return 1
	}
	b = d
	f = e
b:
	if b == f {
		j = 1
		goto a
	}
	g = b + 4
	c = g
c:
	h = *I(p.Add(a, v(u(l0))+4))
	if c != h {
		goto d
	}
	b = g
	f = h
	goto b
a:
	return j
e:
	j = 0
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn32725(m, l1, l, k, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn32830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, d, e, f, g, o, q, r, s, c, h i
	var k, l j
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != e {
		f = *I(p.Add(a, u(l1)))
		g = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		q = base.I32_div_s(d-o, i(168))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		s = base.I32_div_s(e-r, i(-168))
		c = i(u(f-g)>>2)*24 + q + s
	} else {
		c = 0
	}
	k = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	l = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(b))) = l
	*J(p.Add(a, v(u(b))+8)) = k
	*J(p.Add(a, v(u(b))+16)) = l
	if c != 0 {
		h = 62 - base.I32_clz(c)<<1
	} else {
		h = 0
	}
	Fn33018(m, b+8, b, l2, h, 1)
	a = m.M
	m.G0 = b + 32
	return
}
func Fn32901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn32915(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn32919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn32915(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn32979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, c, f, e, g, n, k, o i
	var q, r d
	var s, t, w, x j
	l = m.G0
	b = l - 224
	m.G0 = b
	c = Fn32988(m, b+56)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = r
	base.MemoryFill(m, b+16, i(0), i(40))
	e = b + 56
	g = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(l0))) = n
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = g
	k = 10841392
	*I(p.Add(a, v(u(l0))+8)) = k
	w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = x
	*I(p.Add(a, v(u(l0))+32)) = k
	base.MemoryCopy(m, l0+56, b+112, i(49))
	base.MemoryCopy(m, l0+112, b+168, i(49))
	o = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 2))) = h(o)
	base.MemoryCopy(m, l0+170, b+14, i(42))
	m.G0 = b + 224
	return
}
func Fn32989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, d, k, e, l i
	var n, o, q, r j
	f = m.G0
	b = f - 224
	m.G0 = b
	Fn32992(m, b+56, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	base.MemoryFill(m, b+16, i(0), i(40))
	c = b + 56
	d = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(l0))) = k
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = d
	e = 10841392
	*I(p.Add(a, v(u(l0))+8)) = e
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = r
	*I(p.Add(a, v(u(l0))+32)) = e
	base.MemoryCopy(m, l0+56, b+112, i(49))
	base.MemoryCopy(m, l0+112, b+168, i(49))
	l = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 2))) = h(l)
	base.MemoryCopy(m, l0+170, b+14, i(42))
	m.G0 = b + 224
	return
}
func Fn33228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn32915(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn33236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn32915(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn33332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, f, j, c, d, k, e, l, n, o, q, r, g, s, t i
	var w i
	_, _ = t, w
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = h
	for {
		if b == l1+4 {
			break
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if f == 0 {
			c = b
			for {
				d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				if c != k {
					c = d
					continue
				}
				break
				break
			}
			e = d
		} else {
			j = Fn31424(m, f)
			a = m.M
			e = j
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		if l != 1 {
			b = e
			continue
		}
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		q = *I(p.Add(a, v(u(b))+20))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
		g = o + r
		s = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>2)&1073741820)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(s+g&15*248)), 32, 4))) = -1
		t = Fn31552(m, l1, b)
		a = m.M
		w = Fn31349(m, b+20)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
		b = e
		continue
		break
	}
	return
}
func Fn33400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(c) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l3
	*I(p.Add(a, v(u(c))+12)) = l4
	f = 0
	*B(p.Add(a, v(u(c))+8)) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = g
	d = c + 20
b:
	*I(p.Add(a, v(u(l0))+4)) = d
	return d + -20
a:
	j = Fn33402(m, l0, l1, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto b
	}
	return 0
}
func Fn33658(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e i
	var f, d j
	c = 0
	for {
		a = l0 + c
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
		f = -1
		*J(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a+12)), 0, 8))) = f
		*I(p.Add(b, base.MemoryEA(m, v(u(a+20)), 0, 4))) = -1
		d = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = d
		e = c + 56
		if e != 112 {
			c = e
			continue
		}
		break
		break
	}
	return l0
}
func Fn33711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, f, g, k, l i
	var n, o, q, r, s, t j
	_ = k
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(h)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = n
	c = 24
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = q
	d = 40
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = r
	e = 48
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = s
	f = 56
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = t
	g = 64
	k = Fn31804(m, l0+g, l1+g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return l0
}
func Fn33747(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn33748(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 12
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 36)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn33761(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn33762(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 12
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 36)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn33779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, l, n, f, o, c, e, q i
	var r, g, k j
	d = Fn9012(m, 112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = r
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = o
	c = d + 32
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = g
	*J(p.Add(a, v(u(c))+16)) = g
	e = 0
	*B(p.Add(a, u(c))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = e
	k = 0
	*J(p.Add(a, v(u(c))+64)) = k
	*J(p.Add(a, v(u(c))+56)) = -4616189618054758400
	*I(p.Add(a, v(u(c))+52)) = -1
	*J(p.Add(a, v(u(c))+44)) = -1
	*H(p.Add(a, v(u(c))+40)) = h(e)
	*J(p.Add(a, v(u(c))+32)) = k
	*I(p.Add(a, v(u(c))+8)) = 10841392
	q = 1
	*B(p.Add(a, v(u(l0))+8)) = b(q)
	return
}
func Fn33823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn33838(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn33840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, k, l, n, o, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		return 1
	}
	b = d
	f = e
b:
	if b == f {
		j = 1
		goto a
	}
	g = b + 4
	c = g
c:
	h = *I(p.Add(a, v(u(l0))+4))
	if c != h {
		goto d
	}
	b = g
	f = h
	goto b
a:
	return j
e:
	j = 0
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn33820(m, l1, l, k, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn33844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn33838(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn33851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn33838(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn33854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn33838(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, k, l, n, o, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		return 1
	}
	b = d
	f = e
b:
	if b == f {
		j = 1
		goto a
	}
	g = b + 4
	c = g
c:
	h = *I(p.Add(a, v(u(l0))+4))
	if c != h {
		goto d
	}
	b = g
	f = h
	goto b
a:
	return j
e:
	j = 0
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn34069(m, l1, l, k, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn34106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn34141(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn34138(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, c, d, j, e, k i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, u(l1)))
	c = h
a:
	if c == g {
		m.G0 = b + 16
		return
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	if j != 0 {
		goto b
	}
	e = 24
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + e
	Fn34098(m, l2, l0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = c + 8
	goto a
b:
	e = 0
	goto c
d:
	return
}
func Fn34148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var e, c, a i
	var f, g, h, j, k d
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
	Fn30096(m, a+40, a+32, a+24, a+16, a+8, l0)
	b = m.M
	k = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	m.G0 = a + c
	return
}
func Fn34153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn34141(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn34138(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn34218(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn34215(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn34218(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn34215(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 214748365 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*20, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn34567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, k, l, n, o, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		return 1
	}
	b = d
	f = e
b:
	if b == f {
		j = 1
		goto a
	}
	g = b + 4
	c = g
c:
	h = *I(p.Add(a, v(u(l0))+4))
	if c != h {
		goto d
	}
	b = g
	f = h
	goto b
a:
	return j
e:
	j = 0
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn34563(m, l1, l, k, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn34713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, k, l, n, o, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		return 1
	}
	b = d
	f = e
b:
	if b == f {
		j = 1
		goto a
	}
	g = b + 4
	c = g
c:
	h = *I(p.Add(a, v(u(l0))+4))
	if c != h {
		goto d
	}
	b = g
	f = h
	goto b
a:
	return j
e:
	j = 0
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn34709(m, l1, l, k, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	if n != 0 {
		c = c + 4
		goto c
	}
	goto e
f:
	return 0
}
func Fn35104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<2, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn35235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, c, l, o, q d
	var n, b i
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	n = 1
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_ge(g, h) == 0 {
		goto b
	}
	if base.F64_le(f, e) != 0 {
		b = n
		goto a
	}
b:
	j = base.F64_sub(e, h)
	if base.F64_ge(j, d(6.283185307179586)) != 0 {
		b = n
		goto a
	}
	k = base.F64_sub(f, g)
	if base.F64_lt(j, k) != 0 {
		b = 0
		goto a
	}
	c = Fn29860(m, l2, l0)
	a = m.M
	if base.F64_lt(c, d(0)) != 0 {
		goto c
	}
	l = c
d:
	o = *D(p.Add(a, u(l2)))
	q = *D(p.Add(a, u(l3)))
	b = base.F64_le(base.F64_add(k, base.F64_add(l, o)), q)
a:
	return b
c:
	l = base.F64_add(c, d(6.283185307179586))
	goto d
}
func Fn35480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30812(m, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn35481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e j
	var f, n, g, b, o, c, q, r, d, h, s, k, l i
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = e
	f = 10841320
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	n = m.G0
	g = 32
	b = n - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + g
	o = m.G0
	c = o - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, u(l1)))
	d = r
	for {
		if d != q {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
			if s != 0 {
				k = 0
			} else {
				k = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h + k
			l = 8
			Fn35474(m, l2, l0, c+l)
			a = m.M
			d = d + l
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	return
}
func Fn35482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, j, k, c, e, l, f, n, g, d, o i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	c = k
	for {
		if c != j {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
			if l != 0 {
				f = 0
			} else {
				f = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e + f
			n = m.G0
			g = 48
			d = n - g
			m.G0 = d
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
			Fn32171(m, d, b+8, o)
			a = m.M
			Fn30839(m, l0, d)
			a = m.M
			m.G0 = d + g
			c = c + 8
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn35487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30812(m, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn35488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e j
	var f, n, g, b, o, c, q, r, d, h, s, k, l i
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = e
	f = 10841320
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	n = m.G0
	g = 32
	b = n - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + g
	o = m.G0
	c = o - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, u(l1)))
	d = r
	for {
		if d != q {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
			if s != 0 {
				k = 0
			} else {
				k = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h + k
			l = 8
			Fn35474(m, l2, l0, c+l)
			a = m.M
			d = d + l
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	return
}
func Fn35543(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e i
	var f, d j
	c = 0
	for {
		a = l0 + c
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
		f = -1
		*J(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a+12)), 0, 8))) = f
		*I(p.Add(b, base.MemoryEA(m, v(u(a+20)), 0, 4))) = -1
		d = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = d
		e = c + 56
		if e != 112 {
			c = e
			continue
		}
		break
		break
	}
	return l0
}
func Fn35667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30812(m, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn35668(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e j
	var f, l, g, b, n, c, o, q, d, h, r, k i
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = e
	f = 10841320
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	l = m.G0
	g = 32
	b = l - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + g
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, u(l1)))
	d = q
	for {
		if d != o {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))))
			if r != 0 {
				k = 0
			} else {
				k = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h + k
			Fn35661(m, l2, l0, c+8)
			a = m.M
			d = d + 16
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	return
}
func Fn35674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn30812(m, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn35675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e j
	var f, l, g, b, n, c, o, q, d, h, r, k i
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, v(u(l0))+32)) = e
	f = 10841320
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+24)) = f
	l = m.G0
	g = 32
	b = l - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + g
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, u(l1)))
	d = q
	for {
		if d != o {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))))
			if r != 0 {
				k = 0
			} else {
				k = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h + k
			Fn35661(m, l2, l0, c+8)
			a = m.M
			d = d + 16
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	return
}
func Fn35854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn35859(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn35855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn35857(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn35857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, c, d, j, e, k i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, u(l1)))
	c = h
a:
	if c == g {
		m.G0 = b + 16
		return
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	if j != 0 {
		goto b
	}
	e = 24
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + e
	Fn35848(m, l2, l0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = c + 8
	goto a
b:
	e = 0
	goto c
d:
	return
}
func Fn35862(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn35859(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn35863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn35857(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn36006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn36011(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn36007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn36009(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn36014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn36011(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn36015(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn36009(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn36668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b j
	var f, c, h, e i
	var k d
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = g | 2199023255552
	f = *I(p.Add(a, v(u(l0))+8))
	if f != 0 {
		e = f
		goto a
	}
	c = Fn23481(m, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	b = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = b & -9
	if b&549755813376 == 8192 {
		e = c
		goto a
	}
	*J(p.Add(a, v(u(l0))+16)) = b&-4947802324489 | 8192
	e = c
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = k
	return
b:
	return
}
func Fn36669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b j
	var f, c, h, e i
	var k d
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = g | 2199023255552
	f = *I(p.Add(a, v(u(l0))+8))
	if f != 0 {
		e = f
		goto a
	}
	c = Fn23481(m, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	b = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = b & -9
	if b&549755813376 == 8192 {
		e = c
		goto a
	}
	*J(p.Add(a, v(u(l0))+16)) = b&-4947802324489 | 8192
	e = c
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = k
	return
b:
	return
}
func Fn36999(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn37000(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 8
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 32)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn37183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn37131(m, l2, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn37186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn37131(m, l2, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn37322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn37111(m, l2, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn37325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn37111(m, l2, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn37353(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn37124(m, l2, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn37356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var e, g, f, b, h, k, d, l i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	g = m.G0
	f = 32
	b = g - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn30816(m, b+16)
	a = m.M
	m.G0 = b + f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	d = k
	for {
		if d != h {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn37124(m, l2, l0, l)
			a = m.M
			d = d + 4
			continue
		}
		break
		break
	}
	return
}
func Fn37406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn37391(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn37409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn37391(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn37473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn37460(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn37476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn37460(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn37504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn37479(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn37507(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c j
	var d, f, e, b, g i
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	d = 10841392
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	f = m.G0
	e = 32
	b = f - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(b))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b
	*I(p.Add(a, v(u(b))+20)) = b + 8
	Fn32855(m, b+16)
	a = m.M
	m.G0 = b + e
	Fn37479(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn37899(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, g, b, c, d, h, l, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4)))
	if 5 < u(f) {
		g = -1
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10841544, 4)))
		g = k
	}
	b = l0 + 200
	c = g
	for {
		if b+-32 != l1 {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if 5 < u(h) {
				e = -1
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10841544, 4)))
				e = l
			}
			if e < c {
				j = e
			} else {
				j = c
			}
			b = b + 168
			c = j
			continue
		}
		break
		break
	}
	d = l0
	for {
		if d == l1 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 4))) = c
		d = d + 168
		continue
		break
	}
	return
}
func Fn37955(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn37956(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 8
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 32)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn38121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, k, g, b, c, d, h, l, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 4)))
	if 5 < u(f) {
		g = -1
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10841544, 4)))
		g = k
	}
	b = l1 + 200
	c = g
	for {
		if b+-32 != l2 {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if 5 < u(h) {
				e = -1
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10841544, 4)))
				e = l
			}
			if e < c {
				j = e
			} else {
				j = c
			}
			b = b + 168
			c = j
			continue
		}
		break
		break
	}
	d = l1
	for {
		if d == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 4))) = c
		d = d + 168
		continue
		break
	}
	return
}
func Fn38428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, k, g, b, c, d, h, l, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 4)))
	if 5 < u(f) {
		g = -1
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10841544, 4)))
		g = k
	}
	b = l1 + 200
	c = g
	for {
		if b+-32 != l2 {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if 5 < u(h) {
				e = -1
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10841544, 4)))
				e = l
			}
			if e < c {
				j = e
			} else {
				j = c
			}
			b = b + 168
			c = j
			continue
		}
		break
		break
	}
	d = l1
	for {
		if d == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 4))) = c
		d = d + 168
		continue
		break
	}
	return
}
func Fn38525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, g, b, c, d, h, l, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4)))
	if 5 < u(f) {
		g = -1
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10841544, 4)))
		g = k
	}
	b = l0 + 200
	c = g
	for {
		if b+-32 != l1 {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if 5 < u(h) {
				e = -1
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10841544, 4)))
				e = l
			}
			if e < c {
				j = e
			} else {
				j = c
			}
			b = b + 168
			c = j
			continue
		}
		break
		break
	}
	d = l0
	for {
		if d == l1 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 4))) = c
		d = d + 168
		continue
		break
	}
	return
}
func Fn38713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, k, g, b, c, d, h, l, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 4)))
	if 5 < u(f) {
		g = -1
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10841544, 4)))
		g = k
	}
	b = l1 + 200
	c = g
	for {
		if b+-32 != l2 {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if 5 < u(h) {
				e = -1
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10841544, 4)))
				e = l
			}
			if e < c {
				j = e
			} else {
				j = c
			}
			b = b + 168
			c = j
			continue
		}
		break
		break
	}
	d = l1
	for {
		if d == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 4))) = c
		d = d + 168
		continue
		break
	}
	return
}
func Fn38956(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, k, g, b, c, d, h, l, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 4)))
	if 5 < u(f) {
		g = -1
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10841544, 4)))
		g = k
	}
	b = l1 + 200
	c = g
	for {
		if b+-32 != l2 {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if 5 < u(h) {
				e = -1
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10841544, 4)))
				e = l
			}
			if e < c {
				j = e
			} else {
				j = c
			}
			b = b + 168
			c = j
			continue
		}
		break
		break
	}
	d = l1
	for {
		if d == l2 {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 4))) = c
		d = d + 168
		continue
		break
	}
	return
}
func Fn39121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, c, q, e, r, f, g, s, b, t, w, h, j, k i
	var x, y i
	var z, A d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 3 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if u(c) < 2 {
		goto a
	}
	if c != 2 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = r + -24
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	z = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(b))) = A
	t = Fn29370(m, b+8, b)
	a = m.M
	if t == g {
		h = g
		goto d
	}
	w = Fn29440(m, e, f)
	a = m.M
	h = w
d:
	m.G0 = b + 16
	if h != 0 {
		goto a
	}
c:
	j = *I(p.Add(a, v(u(l0))+8))
	k = 1
	*I(p.Add(a, v(u(l0))+8)) = j | k
	if u(k) < u(j) {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if y == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
a:
	return
b:
	return
}
func Fn39180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, k, c, l, n, o, q, d, b, e, r, f, g, s, t i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 3 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if u(c) < 2 {
		goto a
	}
	if c != 2 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = m.G0
	d = 32
	b = q - d
	m.G0 = b
	e = b + 16
	Fn29839(m, n, e)
	a = m.M
	Fn29839(m, o+-24, b)
	a = m.M
	r = Fn29840(m, e, b)
	a = m.M
	m.G0 = b + d
	if r != 0 {
		goto a
	}
c:
	f = *I(p.Add(a, v(u(l0))+8))
	g = 1
	*I(p.Add(a, v(u(l0))+8)) = f | g
	if u(g) < u(f) {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
a:
	return
b:
	return
}
func Fn39307(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, k, c, l, n, o, q, d, b, e, r, f, g, s, t i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 3 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if u(c) < 2 {
		goto a
	}
	if c != 2 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = m.G0
	d = 32
	b = q - d
	m.G0 = b
	e = b + 16
	Fn29839(m, n, e)
	a = m.M
	Fn29839(m, o+-24, b)
	a = m.M
	r = Fn29840(m, e, b)
	a = m.M
	m.G0 = b + d
	if r != 0 {
		goto a
	}
c:
	f = *I(p.Add(a, v(u(l0))+8))
	g = 1
	*I(p.Add(a, v(u(l0))+8)) = f | g
	if u(g) < u(f) {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
a:
	return
b:
	return
}
func Fn39367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, c, q, e, r, f, g, s, b, t, w, h, j, k i
	var x, y i
	var z, A d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 3 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if u(c) < 2 {
		goto a
	}
	if c != 2 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = r + -24
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	z = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(b))) = A
	t = Fn29370(m, b+8, b)
	a = m.M
	if t == g {
		h = g
		goto d
	}
	w = Fn29440(m, e, f)
	a = m.M
	h = w
d:
	m.G0 = b + 16
	if h != 0 {
		goto a
	}
c:
	j = *I(p.Add(a, v(u(l0))+8))
	k = 1
	*I(p.Add(a, v(u(l0))+8)) = j | k
	if u(k) < u(j) {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if y == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
a:
	return
b:
	return
}
func Fn40316(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn40317(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 8
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 32)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn40539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	var e, f, g, h, j, k, l, n, o, q, r, s d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = *I(p.Add(a, u(l0)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_lt(e, f) != 0 {
		g = e
	} else {
		g = f
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = g
	h = *D(p.Add(a, v(u(b))+8))
	j = *D(p.Add(a, v(u(c))+8))
	if base.F64_lt(j, h) != 0 {
		k = h
	} else {
		k = j
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_lt(l, n) != 0 {
		o = l
	} else {
		o = n
	}
	*D(p.Add(a, v(u(l1))+8)) = o
	q = *D(p.Add(a, v(u(b))+16))
	r = *D(p.Add(a, v(u(c))+16))
	if base.F64_lt(r, q) != 0 {
		s = q
	} else {
		s = r
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = s
	return
}
func Fn40558(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn40559(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 8
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 32)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn40818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var e, c, a i
	var f, g, h, j, k d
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
	Fn30096(m, a+40, a+32, a+24, a+16, a+8, l0)
	b = m.M
	k = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	m.G0 = a + c
	return
}
func Fn40827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, c, g, h i
	var d j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	c = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = c
	d = -4294967296
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = d
	*J(p.Add(a, v(u(b))+8)) = d
	Fn40834(m, l0, l1, l2, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn40835(m, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn40991(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	var b, a, c, e, f, g, h, k, l, n i
	var o d
	var q j
	_, _ = h, l
	b = m.G0
	a = b - 48
	m.G0 = a
	Fn40992(m, a+28, l1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn40998(m, a, l2)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	o = Fn40996(m, a+28, a, l0+8)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = Fn35000(m, a+28)
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 48
		return o
	}
a:
	return d(0)
b:
	g = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn35000(m, a+28)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn41010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, g, b, h, c, k, l, f, n, o, q i
	var r, s d
	var t, w j
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G0
	c = h - 16
	m.G0 = c
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = r
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(c))) = s
	k = Fn29370(m, c+8, c)
	a = m.M
	if k == e {
		f = e
		goto a
	}
	l = Fn29440(m, l0, l1)
	a = m.M
	f = l
a:
	m.G0 = c + 16
	if f == 0 {
		goto b
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	w = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = w
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	return l3
c:
	return 0
}
func Fn41013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, b, g, c, e, h, k, l, n i
	var o, q j
	f = m.G0
	d = 32
	b = f - d
	m.G0 = b
	g = m.G0
	c = g - d
	m.G0 = c
	e = c + 16
	Fn29839(m, l0, e)
	a = m.M
	Fn29839(m, l1, c)
	a = m.M
	h = Fn29840(m, e, c)
	a = m.M
	m.G0 = c + d
	if h == 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return l3
b:
	return 0
}
func Fn41217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, j, k, c, e, l, f, n, g, d, o i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	c = k
	for {
		if c != j {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
			if l != 0 {
				f = 0
			} else {
				f = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e + f
			n = m.G0
			g = 48
			d = n - g
			m.G0 = d
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
			Fn32171(m, d, b+8, o)
			a = m.M
			Fn30839(m, l0, d)
			a = m.M
			m.G0 = d + g
			c = c + 8
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn41424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, c, d, j, e, k i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, u(l1)))
	c = h
a:
	if c == g {
		m.G0 = b + 16
		return
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	if j != 0 {
		goto b
	}
	e = 24
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + e
	Fn41094(m, l2, l0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = c + 8
	goto a
b:
	e = 0
	goto c
d:
	return
}
func Fn41834(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 44)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn41835(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 20
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 44)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn41920(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn41921(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 12
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 36)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn41932(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn41933(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 8
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 32)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn41978(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 44)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn41979(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 20
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 44)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn42224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, q, r, s, c, t, g, h, k, l d
	var w, e, f, x i
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	b = base.F64_mul(n, d(0.5))
	w = m.G0
	e = w - 16
	m.G0 = e
	f = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(f) {
		if u(f) < 2146435072 {
			x = Fn11984(m, b, e)
			a = m.M
			q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			r = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			s = Fn11988(m, q, r, x&1)
			a = m.M
			c = s
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(f) < 1044381696 {
			c = b
		} else {
			o = Fn11988(m, b, d(0), 0)
			a = m.M
			c = o
		}
	}
	m.G0 = e + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = c
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(c, d(1.819152))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = d(0)
	h = *D(p.Add(a, u(l4)))
	k = base.F64_sub(d(1), base.F64_mul(h, h))
	if base.F64_le(k, g) != 0 {
		l = g
	} else {
		l = base.F64_sqrt(k)
	}
	*D(p.Add(a, u(l4))) = base.F64_mul(base.F64_mul(t, d(0.819152)), l)
	return
}
func Fn42887(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64) float64 {
	n := m.M
	var h, o, j, b, c, e, k, f, q, l d
	var a, g i
	h = d(0)
	o = *D(p.Add(n, base.MemoryEA(m, v(u(l0)), 40, 8)))
	b = h
	e = o
	g = 32
	f = h
	j = b
	c = e
	a = g
	k = f
	for {
		if a == -8 {
			break
		}
		q = *D(p.Add(n, base.MemoryEA(m, v(u(l0+a)), 0, 8)))
		l = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(l2, l2), c), j), q)
		b = c
		e = l
		g = a + -8
		f = l
		j = b
		c = e
		a = g
		k = f
		continue
		break
	}
	return base.F64_add(base.F64_mul(k, l3), l1)
}
func Fn42954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, q, c, h, r i
	var s, t, w, x, e, y, f, g, z, A, B, C, b, E d
	k = base.AtomicLoad32_8u(m, i(0), i(18376384))
	if k&1 != 0 {
		goto b
	}
	l = Fn8947(m, 18376384)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376376, 8))) = 4604180019048437077
	Fn8949(m, 18376384)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, 0, 18376376, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = base.F64_mul(w, x)
	q = m.G0
	c = q - 16
	m.G0 = c
	h = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(h) {
		goto d
	}
	if u(h) < 1044816030 {
		b = d(1)
		goto a
	}
	y = Fn11982(m, e, d(0))
	a = m.M
	b = y
a:
	m.G0 = c + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(s, t), b)
	E = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = E
	return
c:
	return
d:
	if !(u(h) < 2146435072) {
		b = base.F64_sub(e, e)
		goto a
	}
	r = Fn11984(m, e, c)
	a = m.M
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	g = *D(p.Add(a, u(c)))
	switch r & 3 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	}
	z = Fn11982(m, g, f)
	a = m.M
	b = z
	goto a
g:
	C = Fn11985(m, g, f, 1)
	a = m.M
	b = C
	goto a
f:
	B = Fn11982(m, g, f)
	a = m.M
	b = base.F64_neg(B)
	goto a
e:
	A = Fn11985(m, g, f, 1)
	a = m.M
	b = base.F64_neg(A)
	goto a
}
func Fn42978(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 44)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn42979(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 20
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 44)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn42988(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, k, l, n, o, q i
	var r, s j
	c = m.G0
	d = Fn9012(m, 44)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn42989(m, d, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 20
	Fn15430(m, b+e, l0+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return b
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 44)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn43166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, k, c, l, n, o, q, d, b, e, r, f, g, s, t i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 3 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if u(c) < 2 {
		goto a
	}
	if c != 2 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = m.G0
	d = 32
	b = q - d
	m.G0 = b
	e = b + 16
	Fn29839(m, n, e)
	a = m.M
	Fn29839(m, o+-24, b)
	a = m.M
	r = Fn29840(m, e, b)
	a = m.M
	m.G0 = b + d
	if r != 0 {
		goto a
	}
c:
	f = *I(p.Add(a, v(u(l0))+8))
	g = 1
	*I(p.Add(a, v(u(l0))+8)) = f | g
	if u(g) < u(f) {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
a:
	return
b:
	return
}
func Fn43175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, k, c, l, n, o, q, d, b, e, r, f, g, s, t i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 3 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if u(c) < 2 {
		goto a
	}
	if c != 2 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = m.G0
	d = 32
	b = q - d
	m.G0 = b
	e = b + 16
	Fn29839(m, n, e)
	a = m.M
	Fn29839(m, o+-24, b)
	a = m.M
	r = Fn29840(m, e, b)
	a = m.M
	m.G0 = b + d
	if r != 0 {
		goto a
	}
c:
	f = *I(p.Add(a, v(u(l0))+8))
	g = 1
	*I(p.Add(a, v(u(l0))+8)) = f | g
	if u(g) < u(f) {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
a:
	return
b:
	return
}
func Fn43554(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	_ = g
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10996380
	Fn43572(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 11147356
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	Fn9018(m, b, f-b)
	a = m.M
c:
	g = Fn43955(m, l0+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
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
func Fn43557(m *base.Module, l0 int32) {
	a := m.M
	var f, c, d, g, e, b, h, j, k, l i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		c = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		g = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		b = c
		for {
			if b == l0 {
				break
			}
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
			if -1 < j {
			} else {
				k = *I(p.Add(a, v(u(b))+8))
				l = *I(p.Add(a, v(u(b))+16))
				Fn9018(m, k, l&2147483647)
				a = m.M
			}
			Fn9018(m, b, 20)
			a = m.M
			b = h
			continue
			break
		}
	}
	return
}
func Fn43695(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	_ = g
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10997248
	Fn43807(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 11147356
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	Fn9018(m, b, f-b)
	a = m.M
c:
	g = Fn43955(m, l0+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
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
func Fn44164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, k, l, n, o i
	var q j
	_ = n
	d = m.G0
	b = d - 272
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = base.I64_rotl(q, j(32))
	c = b + 16
	g = Fn9423(m, c, 256, 50826, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l1, c, g, 15060140)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 272
		return 0
	}
a:
	return 0
}
func Fn44524(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10997512
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 1))))
	if e&2 == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-20)), 0, 4)))
		Fn9058(m, f)
		a = m.M
	}
	return b
}
func Fn44764(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, c, l, e, d, f, n, g, o, h i
	_ = k
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	k = base.B2i32(b < 0)
	if b < 0 {
		c = j
	} else {
		c = b
	}
	if c == 0 {
		h = b
	} else {
		l = *I(p.Add(a, v(u(l0))+8))
		if b < 0 {
			e = l
		} else {
			e = l0 + 8
		}
		d = e
		f = c << 2
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, n)
			a = m.M
			g = f + -4
			if g != 0 {
				d = d + 4
				f = g
				continue
			}
			break
			break
		}
		o = *I(p.Add(a, v(u(l0))+4))
		h = o
	}
	if h < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
}
func Fn44865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, c, d, q, e, f i
	var r j
	g = m.G0
	b = g - 16
	m.G0 = b
	Fn44876(m, b+4, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	l = Fn44877(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	m.G0 = b + 16
	return l
b:
	return 0
d:
	o = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = 0
	*I(p.Add(a, v(u(b))+4)) = d
	if c == d {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+8)), 4, 1))))
	if q != 1 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	f = 0
	*I(p.Add(a, v(u(c))+16)) = f
	if e == f {
		goto a
	}
	Fn9058(m, e)
	a = m.M
a:
	Fn9058(m, c)
	a = m.M
c:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto b
e:
	if c == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn44913(m *base.Module, l0 int32) {
	a := m.M
	var f, C, g, D, k, n, l, h, E, o, q, r, j, s, t, F i
	var c, d, G, H, w, x, y, J, K, z, e, L, N, O, P, Q i
	var A i
	_ = D
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = f
	*B(p.Add(a, v(u(l0))+84)) = b(f)
	C = *I(p.Add(a, v(u(l0))+48))
	g = *I(p.Add(a, v(u(l0))+40))
	D = base.B2i32(g < f)
	if g < f {
		k = C
	} else {
		k = g
	}
	if k < 1 {
	} else {
		n = l0 + 44
		l = l0 + 76
		h = 1
		for {
			E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			if g < f {
				o = E
			} else {
				o = n
			}
			q = o + h<<2 + -4
			r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			if r == 0 {
				t = l
			} else {
				j = l
				for {
					s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
					if s != 0 {
						j = s + 16
						continue
					}
					break
					break
				}
				*I(p.Add(a, u(j))) = r
				*I(p.Add(a, u(q))) = 0
				t = j
			}
			if h != k {
				l = t
				h = h + 1
				continue
			}
			break
			break
		}
	}
	F = *I(p.Add(a, v(u(l0))+40))
	if F < 0 {
		*I(p.Add(a, v(u(l0))+48)) = 0
	} else {
		*I(p.Add(a, v(u(l0))+40)) = 0
	}
	c = *I(p.Add(a, v(u(l0))+32))
	d = c + 20
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if G == 0 {
	} else {
		H = *I(p.Add(a, v(u(d))+12))
		Fn44947(m, d, H)
		a = m.M
		w = 0
		*I(p.Add(a, v(u(d))+12)) = w
		x = *I(p.Add(a, v(u(d))+4))
		if x == w {
		} else {
			y = x << 2
			if y == 0 {
			} else {
				J = *I(p.Add(a, u(d)))
				base.MemoryFill(m, J, i(0), y)
			}
		}
		*I(p.Add(a, v(u(d))+20)) = 0
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = K
	z = c + 48
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if e == 0 {
	} else {
		L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn44942(m, z, L)
		a = m.M
		N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn44942(m, z, N)
		a = m.M
		O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 43, 1))))
		if -1 < O {
		} else {
			P = *I(p.Add(a, v(u(e))+32))
			Q = *I(p.Add(a, v(u(e))+40))
			Fn9018(m, P, Q&2147483647)
			a = m.M
		}
		Fn9058(m, e)
		a = m.M
	}
	A = 0
	*I(p.Add(a, v(u(c))+52)) = A
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = A
	return
}
func Fn44922(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var f, n, e, g, c, o, h, k, d, l, b i
	var q, r j
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = *I(p.Add(a, v(u(l0))+40))
	if e < f {
		goto c
	}
	g = e
d:
	if g < l1 {
		b = f
		goto a
	}
	c = 0
	o = *I(p.Add(a, v(u(l0))+44))
	if e < c {
		goto e
	}
	h = l0 + 44
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+l1<<2+-4)), 0, 4)))
	if k == 0 {
		b = c
		goto a
	}
	d = k
g:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if l2 < q {
		b = c
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if l2 < r {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l == 0 {
		b = c
		goto a
	}
	d = l
	goto g
a:
	return b
c:
	g = n
	goto d
e:
	h = o
	goto f
b:
	b = 1
	goto a
	goto b
}
func Fn45077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 268435456 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<4, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn45106(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 11014576
	*I(p.Add(a, u(l0))) = 11014108
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c
	*J(p.Add(a, v(u(l0))+24)) = 0
	*I(p.Add(a, v(u(l0))+4)) = 11014160
	d = *I(p.Add(a, v(u(l0))+12))
	if d == c {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 0
	return l0
}
func Fn45109(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, c, h, d, j i
	e = m.G0
	a = e - 32
	m.G0 = a
	f = Fn26320(m, 0, l1+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = f
	c = a + 12
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = c
	Fn45110(m, a+24, l0+140, c, 9958345, a+20, a+19)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
		j = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 20, 4)))
		*I(p.Add(b, v(u(d))+20)) = j + 1
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn45111(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var g, n, o, q, d, r, s, t, w, x, y, z, c, b, A, h i
	var e, j, f, C, D, k i
	_, _, _, _, _ = q, t, x, z, D
	g = 1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if n != g {
		k = g
		goto a
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if o < 1 {
		goto d
	}
	q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4))), base.Ui32(i(1))))
	d = l0 + 52
	r = Fn45174(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto e
	}
	t = Fn45178(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
a:
	return k
d:
	z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4))), base.Ui32(i(-1))))
	c = l0 + 16
f:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = 0
	e = b & 2147483647
	if e == 1 {
		goto g
	}
	j = b + -1
h:
	if e == 2147483647 {
		goto i
	}
	f = j
j:
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(f)))
	if b != C {
		goto f
	}
	if f != 0 {
		goto c
	}
	if A != 0 {
		goto k
	}
	if -1 < b {
		goto c
	}
k:
	D = Fn9368(m, c, e)
	a = m.M
c:
	k = 0
	goto a
e:
	x = Fn45177(m, d)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
b:
	return 0
g:
	j = h
	goto h
i:
	f = h
	goto j
}
func Fn45299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, h, c, a, d, k, l, w, n, o, q, x, r, s, t i
	var e, f i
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
	c = g
	d = j
	h = c
	a = d
b:
	k = a + 16
	l = Fn15126(m, l2, k)
	b = m.M
	if l&255 != 0 {
		n = l
		goto e
	}
	w = Fn15126(m, l2+12, a+28)
	b = m.M
	n = w
e:
	if -1 < base.I32_extend8_s(n) {
		goto f
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if o != 0 {
		c = a
		d = o
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
c:
	e = a
	f = s
	goto a
f:
	q = Fn15126(m, k, l2)
	b = m.M
	if q&255 != 0 {
		r = q
		goto g
	}
	x = Fn15126(m, a+28, l2+12)
	b = m.M
	r = x
g:
	if -1 < base.I32_extend8_s(r) {
		e = a
		f = h
		goto a
	}
	s = a + 4
	t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
	if t != 0 {
		c = s
		d = t
		h = c
		a = d
		goto b
	}
	goto c
	goto c
}
func Fn45387(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_ = f
	b = base.AtomicLoad32_8u(m, i(0), i(18381692))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18381692)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18381684, 8))) = 0
	*I(p.Add(a, k[7])) = 11016440
	*I(p.Add(a, k[8])) = 18381684
	f = Fn9255(m, 18889, e, 1024)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn8949(m, 18381692)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return 18381676
a:
	return 0
}
func Fn45699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 1073741824 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<2, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn45786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, F, G, K, d, c, L, n, N, t, O, P, Q, R, S, o i
	var T, w, U, V, q, e, f, x, W, y, X, Y, z, g, A, C i
	var D, r, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var s, E j
	_, _, _, _ = K, L, Q, aa
	l = l1
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 4, 12))) = 12884901888
	*B(p.Add(a, v(u(l0))+1)) = b(l)
	F = l ^ 1
	*B(p.Add(a, u(l0))) = b(F)
	if l != 0 {
		goto f
	}
	G = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18385180, 18385181))))
	if G != 1 {
		goto g
	}
	K = 0
	d = *I(p.Add(a, base.MemoryEA32(m, 0, 18385184, 18385188)))
	c = *I(p.Add(a, base.MemoryEA32(m, 0, 18385196, 18385200)))
	L = base.B2i32(u(c) <= u(d))
	if u(c) <= u(d) {
		goto h
	}
	n = d
i:
	N = *I(p.Add(a, base.MemoryEA32(m, u(n), 0, 4)))
	if N != 0 {
		goto b
	}
	t = n + 4
	if u(t) < u(c) {
		n = t
		goto i
	}
h:
	O = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	P = *I(p.Add(a, k[9]))
	if O&(P^-1) != 0 {
		goto b
	}
g:
	Q = 0
	R = i(*B(p.Add(a, k[10])))
	*B(p.Add(a, k[11])) = b(R)
	S = i(*H(p.Add(a, k[12])))
	*H(p.Add(a, k[13])) = h(S)
c:
	*I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4))) = 18383984
	Fn45602(m, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *I(p.Add(a, k[14]))
	if af == ae {
		goto j
	}
	ag = Fn45788(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ag
j:
	if l2 != 0 {
		goto d
	}
	ai = i(*B(p.Add(a, v(u(l0))+1)))
	if ai&1 != 0 {
		goto d
	}
	Fn45789(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	Fn45603(m, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	return l0
b:
	if u(c) <= u(d) {
		goto k
	}
	o = d
l:
	T = *I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4)))
	if T != -1 {
		goto m
	}
	w = o + 4
	if u(w) < u(c) {
		o = w
		goto l
	}
k:
	U = *I(p.Add(a, k[9]))
	V = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	if U|V == -1 {
		goto n
	}
m:
	q = d
	e = 18383984
	f = -3000
	s = 0
o:
	x = f + 3000
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(u(x)>>3))), 0, 1))))
	if i(u(W)>>(uint(x&7)%32))&1 == 0 {
		z = q
		g = e
		goto p
	}
	if 18385008 <= u(e+10) {
		goto q
	}
	y = Fn65654(m, s, e, -10)
	a = m.M
	X = 44
	*B(p.Add(a, base.MemoryEA32(m, u(y), 0, 1))) = b(X)
	Y = *I(p.Add(a, k[15]))
	z = Y
	g = y + 1
p:
	E = s + 1
	if E != 14000 {
		q = z
		e = g
		f = f + 1
		s = E
		goto o
	}
	A = 18383984
	if g == A {
		goto r
	}
	C = g + -1
s:
	r = C
e:
	Z = 0
	*B(p.Add(a, base.MemoryEA32(m, u(r), 0, 1))) = b(Z)
	goto c
n:
	aa = 0
	ab = i(*B(p.Add(a, k[16])))
	*B(p.Add(a, k[11])) = b(ab)
	ac = i(*H(p.Add(a, k[17])))
	*H(p.Add(a, k[13])) = h(ac)
	goto c
q:
	D = e + -1
	if 4294966295 < u(f) {
		r = D
		goto e
	}
	*I(p.Add(a, base.MemoryEA32(m, u(D), 0, 4))) = 3026478
	r = e + 2
	goto e
r:
	C = A
	goto s
a:
	return 0
}
func Fn45838(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f i
	var d, b j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6624, 4))) = c
	*I(p.Add(a, v(u(l0))+1864)) = c
	*I(p.Add(a, v(u(l0))+1684)) = c
	d = *J(p.Add(a, v(u(l0))+1440))
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711089, 1))))
	if e != 0 {
		b = d | 262656
	} else {
		b = d&-262657 | 512
	}
	*J(p.Add(a, v(u(l0))+1440)) = b
	if b&524288 == 0 {
	} else {
		*J(p.Add(a, v(u(l0))+1440)) = b&-524545 | 256
		f = *I(p.Add(a, v(u(l0))+v(k[18])))
		*I(p.Add(a, v(u(l0))+v(k[18]))) = f | 2
	}
	return
}
func Fn45860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, k, l, d, e, n, b, f, o, g i
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18381856, 4)))
	if u(h) <= 255 {
		goto c
	}
	b = 3080
a:
	f = 0
	Fn52178(m, b, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = b
d:
	return g
c:
	c = 3076
	if l1 == 0 {
		b = c
		goto a
	}
	j = Fn9478(m, l1)
	a = m.M
	k = Fn28109(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		b = c
		goto a
	}
	d = 1
	e = Fn45416(m, d, d, l1, 18381844)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	if e != 0 {
		g = 0
		goto d
	}
	b = 1201
	goto a
b:
	return 0
}
func Fn45907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, c, n, o, q, e, f, g, h, k, r i
	var s j
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*J(p.Add(a, u(l0))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l1 == d {
		goto b
	}
	Fn45909(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn45910(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return l0
a:
	q = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto c
	}
	Fn45900(m, f, g)
	a = m.M
	h = *I(p.Add(a, u(e)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn9018(m, k, r-k)
	a = m.M
c:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	return 0
}
func Fn46580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, y, x, d, b, e, c, Q, k, R, z, T, l, U, A, V i
	var f, W, g, B, C, D, n, E, F, X, o, Y, G, Z, q, aa i
	var H, ab, h, ac, j, J, K, L, r, N, O, P, s, t i
	_, _, _, _ = R, U, Y, aa
	w = l0 + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y != 0 {
		goto e
	}
	s = w
	t = w
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	return t
e:
	d = w
	e = y
	x = d
	b = e
b:
	c = b + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	R = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	z = l2
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	A = c
i:
	V = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto j
	}
	f = l
k:
	W = *I(p.Add(a, v(u(l2))+4))
	if k < 0 {
		goto l
	}
	g = k
m:
	if u(f) < u(g) {
		goto n
	}
	B = g
o:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		n = C
		goto c
	}
	if g == f {
		n = 0
		goto c
	}
	if u(g) < u(f) {
		goto p
	}
	D = 1
q:
	n = D
c:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < n)-base.B2i32(n < E)) {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if F != 0 {
		d = b
		e = F
		x = d
		b = e
		goto b
	}
	s = b
	t = b
	goto a
s:
	s = b
	t = O
	goto a
r:
	X = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	Y = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	G = c
u:
	Z = *I(p.Add(a, u(l2)))
	q = i(*S(p.Add(a, v(u(l2))+11)))
	aa = base.B2i32(q < 0)
	if q < 0 {
		goto v
	}
	H = l2
w:
	ab = *I(p.Add(a, v(u(l2))+4))
	if q < 0 {
		goto x
	}
	h = q
y:
	ac = *I(p.Add(a, v(u(c))+4))
	if o < 0 {
		goto z
	}
	j = o
A:
	if u(h) < u(j) {
		goto B
	}
	J = j
C:
	K = Fn9463(m, G, H, J)
	a = m.M
	if K != 0 {
		r = K
		goto d
	}
	if j == h {
		r = 0
		goto d
	}
	if u(j) < u(h) {
		goto D
	}
	L = 1
E:
	r = L
d:
	N = 0
	if -1 < base.I32_extend8_s(base.B2i32(N < r)-base.B2i32(r < N)) {
		s = b
		t = x
		goto a
	}
	O = b + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if P != 0 {
		d = O
		e = P
		x = d
		b = e
		goto b
	}
	goto s
f:
	z = Q
	goto g
h:
	A = T
	goto i
j:
	f = V
	goto k
l:
	g = W
	goto m
n:
	B = f
	goto o
p:
	D = -1
	goto q
t:
	G = X
	goto u
v:
	H = Z
	goto w
x:
	h = ab
	goto y
z:
	j = ac
	goto A
B:
	J = h
	goto C
D:
	L = -1
	goto E
}
func Fn47298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 67108864 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<6, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 67108864 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<6, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 97612894 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*44, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 97612894 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*44, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 67108864 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<6, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 67108864 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<6, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 97612894 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*44, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 67108864 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<6, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 67108864 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1<<6, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 97612894 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*44, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47485(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47491(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47490(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47490(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47524(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47530(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47529(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47529(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47551(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47557(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47556(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47556(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47575(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47581(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47580(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47580(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47602(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47608(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47607(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47607(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47629(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47635(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47634(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47634(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47659(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47665(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47664(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47664(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47686(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47692(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47691(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47691(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47710(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47716(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47715(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47715(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, w, x, y, e, K, d, z, A, o, c, B, f i
	var g, h, k, L, q, C, N, D, E, r, l, s, O, P, Q, R i
	var S, T i
	var n, t, U, V j
	_, _, _, _ = G, K, Q, S
	F = m.G0
	b = F - 48
	m.G0 = b
	G = Fn47740(m, b+12, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		goto g
	}
	Fn47746(m, l0, s, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	S = Fn47745(m, b+12)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
h:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn47745(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = l0 + 36
	y = x
	e = w
i:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	K = base.B2i32(v(t) < v(n))
	if v(t) < v(n) {
		goto j
	}
	d = e
k:
	if v(t) < v(n) {
		goto l
	}
	z = 0
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if A != 0 {
		y = d
		e = A
		goto i
	}
	o = 0
	if d == x {
		l = o
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(n) < v(U) {
		l = o
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if c == 0 {
		l = o
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if B != 0 {
		r = B
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == g {
		goto d
	}
	h = 0
n:
	k = f + h
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if L != c {
		goto o
	}
	q = g - f - h + -4
	C = k + 4
	if C != g {
		goto p
	}
	D = 0
q:
	*I(p.Add(a, v(u(l0))+212)) = k + q
	r = D
c:
	*I(p.Add(a, v(u(c))+4)) = r + 1
	l = c
b:
	s = l
	goto f
j:
	d = y
	goto k
l:
	z = 4
	goto m
d:
	r = 0
	goto c
o:
	E = h + 4
	if f+E != g {
		h = E
		goto n
	}
	goto d
p:
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, k, C, q)
r:
	N = *I(p.Add(a, v(u(c))+4))
	D = N
	goto q
}
func Fn47776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 76695845 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*56, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn47785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, d, h, j i
	if l1 == 0 {
		return 0
	}
	if 107374183 <= u(l1) {
		goto b
	}
	b = Fn52206(m, l1*40, 1040)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		return b
	}
	d = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9706628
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
func Fn48856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, t, k, l, c, w, n, o, f, g, x, d, y, q i
	var z, A, C, h, j, e, D, E, F i
	r = m.G0
	b = r - 16
	m.G0 = b
	Fn48848(m, b+4, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		goto f
	}
	l = l0 + 4
	f = l
	g = l
a:
	*I(p.Add(a, u(b))) = f
	x = *I(p.Add(a, u(b)))
	d = *I(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = d
	y = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if q == 0 {
		goto g
	}
	*I(p.Add(a, u(l0))) = q
g:
	z = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, z, d)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = A + 1
	C = *I(p.Add(a, v(u(b))+4))
	h = 0
	*I(p.Add(a, v(u(b))+4)) = h
	j = b + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, u(j))) = h
	if e == h {
		goto h
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 1))))
	if D != 1 {
		goto b
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < E {
		goto b
	}
	F = *I(p.Add(a, v(u(e))+16))
	Fn9058(m, F)
	a = m.M
b:
	Fn9018(m, e, 28)
	a = m.M
h:
	m.G0 = b + 16
	return C
e:
	return 0
f:
	c = k
c:
	w = Fn25398(m, t+16, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(w) {
		goto i
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != 0 {
		c = n
		goto c
	}
	f = c
	g = c
	goto a
d:
	f = c
	g = c + 4
	goto a
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if o != 0 {
		c = o
		goto c
	}
	goto d
	goto d
}
func Fn48887(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11060948
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11060784
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, d)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11060364
	*I(p.Add(a, u(b))) = 11060236
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, f)
		a = m.M
	}
	return b
}
func Fn50453(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11080912
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11080740
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, d)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11081208
	*I(p.Add(a, u(b))) = 11081080
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, f)
		a = m.M
	}
	return b
}
func Fn50855(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 184)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11084960
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(56))
	return a
}
func Fn50864(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 184)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11085312
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(56))
	return a
}
func Fn50867(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 168)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11085444
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(40))
	return a
}
func Fn50870(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 168)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11085552
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(40))
	return a
}
func Fn50873(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 176)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11085672
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(48))
	return a
}
func Fn50876(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 176)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11085792
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(48))
	return a
}
func Fn50879(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 168)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11085920
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(40))
	return a
}
func Fn50888(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 168)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11086252
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(40))
	return a
}
func Fn50891(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 168)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11086364
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(40))
	return a
}
func Fn50894(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 168)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11086496
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(40))
	return a
}
func Fn50897(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 168)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11086612
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(40))
	return a
}
func Fn50903(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 184)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11086852
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(56))
	return a
}
func Fn50906(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 176)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11086980
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(48))
	return a
}
func Fn50909(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 184)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11087100
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(56))
	return a
}
func Fn50915(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 168)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11087340
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(40))
	return a
}
func Fn50921(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 184)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11087576
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(56))
	return a
}
func Fn50927(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 176)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11087800
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(48))
	return a
}
func Fn50930(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 176)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11087912
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(48))
	return a
}
func Fn50933(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, e i
	var k j
	a = Fn9012(m, 168)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, a+c, l0+c, i(91))
	*I(p.Add(b, u(a))) = 11088044
	d = 120
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(b, base.MemoryEA(m, v(u(a+d)), 0, 2))) = h(g)
	k = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 8))) = k
	e = 128
	base.MemoryCopy(m, a+e, l0+e, i(40))
	return a
}
func Fn51908(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, e, f, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < g {
			} else {
				h = *I(p.Add(a, v(u(b))+16))
				Fn9058(m, h)
				a = m.M
			}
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
		j = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, j<<2)
		a = m.M
	}
	return l0
}
func Fn51953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s i
	var t j
	_, _ = o, r
	d = m.G0
	b = d - 96
	m.G0 = b
	c = Fn51947(m, b+8, l0, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	k = Fn51948(m, l0, c, f, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn51949(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 96
	return k
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = Fn51949(m, c)
	a = m.M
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
	goto a
}
func Fn52106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if d != 0 {
	} else {
		c = *I(p.Add(a, u(l1)))
		if c != l1 {
			b = *I(p.Add(a, v(u(l1))+4))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
			if e != l1 {
			} else {
				*I(p.Add(a, v(u(l0))+104)) = b
			}
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
			if f != l1 {
			} else {
				*I(p.Add(a, v(u(l0))+108)) = b
			}
		} else {
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
		}
		*I(p.Add(a, u(l1))) = 0
	}
	*I(p.Add(a, v(u(l1))+28)) = d + 1
	return
}
func Fn52142(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, c, l, e, d, f, n, g, o, h i
	_ = k
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	k = base.B2i32(b < 0)
	if b < 0 {
		c = j
	} else {
		c = b
	}
	if c == 0 {
		h = b
	} else {
		l = *I(p.Add(a, v(u(l0))+8))
		if b < 0 {
			e = l
		} else {
			e = l0 + 8
		}
		d = e
		f = c << 2
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, n)
			a = m.M
			g = f + -4
			if g != 0 {
				d = d + 4
				f = g
				continue
			}
			break
			break
		}
		o = *I(p.Add(a, v(u(l0))+4))
		h = o
	}
	if h < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
}
func Fn52519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, l, h, b, j, n, o, k i
	d = l0 + 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = e
	g = d
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	h = Fn9471(m, l, f)
	a = m.M
	if h < 0 {
		goto c
	}
	b = c
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(h)>>29)&4)), 0, 4)))
	if j != 0 {
		c = j
		g = b
		goto b
	}
	if b == d {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = Fn9471(m, f, n)
	a = m.M
	if -1 < o {
		k = b
		goto e
	}
a:
	k = d
e:
	return k
c:
	b = g
	goto d
}
func Fn52731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l, c, d, b, e, n, o, q, r, s, t, f i
	var g j
	_, _ = n, r
	h = m.G0
	k = Fn52719(m, l0+56, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = k
c:
	return f
b:
	c = i(m.ExcTag)
	g = j(m.ExcVals[0])
	m.ExcPending = 0
	if c == 0 {
		goto d
	}
	m.ExcPending = 1
a:
	return 0
d:
	d = i(g)
	m.G0 = h
	b = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11148108
	e = 0
	*I(p.Add(a, u(b))) = e
	n = Fn9026(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if q != 1 {
		goto e
	}
	r = Fn9042(m, d)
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
	f = e
	goto c
e:
	{
		m.ExcTag = u(c)
		m.ExcVals[0] = v(g)
		m.ExcPending = 1
	}
	goto a
}
func Fn52732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, c, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+8))
	base.MemoryCopy(m, l1, d, b)
a:
	c = *I(p.Add(a, v(u(l0))+8))
	if c == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if c == e {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+80))
	m.T0[f].(func(*base.Module, i, i))(m, l0+72, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l2 - b
	*I(p.Add(a, v(u(l0))+20)) = l1 + b
	return
c:
	return
}
func Fn53092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var f, a, j, g, c, e, h, k i
	f = 0
	if l2 < f {
		c = f
		goto a
	}
	a = Fn9055(m, l2+1)
	d = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	g = 0
	*B(p.Add(d, base.MemoryEA(m, v(u(a+l2)), 0, 1))) = b(g)
	if l2 == g {
		c = a
		goto a
	}
	if l2 == 0 {
		c = a
		goto a
	}
	base.MemoryCopy(m, a, l1, l2)
	c = a
a:
	*I(p.Add(d, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	e = c
d:
	h = i(*B(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 1))))
	if h == 92 {
		goto e
	}
	if h != 0 {
		goto b
	}
	return
c:
	return
b:
	e = e + 1
	goto d
e:
	k = 47
	*B(p.Add(d, u(e))) = b(k)
	goto b
}
func Fn53103(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, k, l, n, e, o, q, c, r, f, g, s, t, w, h i
	var x j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if b == 0 {
		goto b
	}
	d = 0
	k = *I(p.Add(a, v(u(l0))+252))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = Fn16217(m, k, l, n, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+244))
	if e != 0 {
		goto c
	}
	c = q
d:
	r = *I(p.Add(a, v(u(l0))+240))
	if r == 1 {
		goto e
	}
	f = c
f:
	if 0 < f {
		h = 2
		goto g
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	x = m.T0[t].(func(*base.Module, i) j)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = base.B2i32(x != 0)
g:
	return h
a:
	return 0
c:
	c = e
	goto d
e:
	f = d - c
	goto f
}
func Fn53814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, k, l i
	var n j
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 211
	*I(p.Add(a, v(u(b))+8)) = 518928
	n = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = n
	Fn58606(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14853748, 4)))
	h = base.I32_div_u_s(l1, g)
	c = Fn53859(m, h, 26, f, 3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = c
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4))) = l0 + 132
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn53887(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	var h j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn9055(m, 72)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = c
	if c != 0 {
		goto b
	}
	Fn58989(m, 206239, 505635, 324)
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
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 327
	*I(p.Add(a, v(u(b))+8)) = 505635
	h = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = h
	Fn58606(m, c, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.G0 = b + 16
	return
}
func Fn53926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, c, f, g, h, k, l, n i
	var o j
	_ = f
	b = 0
	d = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = b
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if e&64 == b {
		goto a
	}
	c = *I(p.Add(a, v(u(l1))+28))
	if c == 0 {
		goto a
	}
	f = Fn7951(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return
b:
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < k {
		goto c
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	return
}
func Fn53953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, j, k, s, c, d, t, w, x, y, z, e, l, n, A i
	var f, g, B, C, D, E, F, h, o, G, q i
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	j = l0 + 176
	k = b + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	c = l0 + 180
	d = Fn54024(m, j, k, s, c)
	a = m.M
	if d == c {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = Fn9471(m, w, y)
	a = m.M
	if -1 < z {
		e = d
		goto c
	}
b:
	e = c
c:
	if e != l0+180 {
		o = e
		goto a
	}
	l = l0 + 188
	n = b + 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = l0 + 192
	g = Fn54024(m, l, n, A, f)
	a = m.M
	if g == f {
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	F = Fn9471(m, C, E)
	a = m.M
	if -1 < F {
		h = g
		goto e
	}
d:
	h = f
e:
	if h != l0+192 {
		o = h
		goto a
	}
	q = 0
f:
	m.G0 = b + 16
	return q
a:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	q = G
	goto f
}
func Fn54142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, j, b, e, f, k, g, l, n, o, q, r, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if d == 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(c))+4))
	b = j
	e = d << 2
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if k != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, u(f)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, g, l1, l)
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
	h = e + -4
	if h != 0 {
		b = b + 4
		e = h
		goto c
	}
	goto a
d:
	return 0
}
func Fn54349(m *base.Module, l0 int32) int32 {
	var c, a, d, e, b i
	c = 1
	a = l0 + -8
	if 30 < u(a) {
		goto a
	}
	d = i(1) << (uint(a) % 32)
	if d&1140850689 != 0 {
		goto d
	}
	if d&301989888 != 0 {
		goto b
	}
	if i(1)<<(uint(a)%32)&671088640 == 0 {
		goto a
	}
	b = c
c:
	return b
b:
	b = 2
	goto c
a:
	switch l0 + -1 {
	case 0:
		b = c
		goto c
	case 1:
		goto b
	default:
	}
	Fn58989(m, 0, 507200, 457)
	e = m.ExcPending
	if e != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 8
e:
	return 0
}
func Fn54629(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11155732
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(172), 4)))))
	if c == 0 {
		goto b
	}
	Fn58989(m, 1088076, 507107, 1040)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return l0
a:
	m.ExcPending = 0
	m.G0 = b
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
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if e == 0 {
		goto d
	}
	Fn58989(m, 1085708, 507107, 1041)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto c
e:
	return 0
}
func Fn55039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, b, g, h, e, j i
	f = m.G0
	c = f - 16
	m.G0 = c
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	b = Fn55005(m, c+4, d, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	*I(p.Add(a, v(u(b))+4)) = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = b
	*I(p.Add(a, u(l0))) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = j + 1
	m.G0 = c + 16
	return
}
func Fn55223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, j, k, l i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d == 0 {
		goto b
	}
	Fn58989(m, 203266, 505913, 1531)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	b = Fn55190(m, g, h, l0+36)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = b
	*I(p.Add(a, v(u(l0))+20)) = b
	k = Fn55217(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
c:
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
func Fn55285(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var b, d, e, f i
	var c j
	b = 0
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = b
	c = 0
	*J(p.Add(a, v(u(l0))+32)) = c
	*I(p.Add(a, v(u(l0))+28)) = l3
	*I(p.Add(a, v(u(l0))+24)) = b
	*J(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+8)) = l1
	*J(p.Add(a, u(l0))) = c
	if l3 != 0 {
		return l0
	}
	Fn58989(m, 205759, 517310, 1000)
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
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn55324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, f, b, g, h, c, l, n, o, d, e i
	var q j
	k = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 7) & -8
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(q) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	return d + e
b:
	m.ExcPending = 0
	m.G0 = k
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
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = o
	goto a
}
func Fn55490(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f, g i
	var h j
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 21474836480
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 78
	*I(p.Add(b, v(u(a))+24)) = 500776
	h = *J(p.Add(b, v(u(a))+24))
	*J(p.Add(b, v(u(a))+8)) = h
	e = Fn53750(m, a+16, 18514668, 2, c, c, a+8, l0, c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 184, 4)))
	m.G0 = a + 32
	return g + 38
}
func Fn55694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, k, d, l, e, f, q, g, n, o i
	var r j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == l2 {
		o = h
	} else {
		b = l1
		c = h
		for {
			r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
			k = *I(p.Add(a, v(u(b))+4))
			if k == 0 {
				e = b
				for {
					f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
					q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if e != q {
						e = f
						continue
					}
					break
					break
				}
				g = f
			} else {
				d = k
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					if l != 0 {
						d = l
						continue
					}
					break
					break
				}
				g = d
			}
			n = c + 8
			if g != l2 {
				b = g
				c = n
				continue
			}
			break
			break
		}
		o = n
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	return
}
func Fn56222(m *base.Module, l0 int32) {
	a := m.M
	var g, d, e, c, h, b, j, k, l, n, o, q, r, s, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 364, 4)))
	if d == 0 {
		goto a
	}
	e = d
	c = 0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h+c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	if j != 0 {
		goto c
	}
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 148, 4)))
	m.T0[l].(func(*base.Module, i))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
e:
	f = e + -1
	if f != 0 {
		e = f
		c = c + 4
		goto b
	}
a:
	return
c:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn10635(m, b, q-r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto e
	}
d:
	return
}
func Fn56747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, c, h, d, k, l, n, o, q, r, s i
	var t, e j
	if l1 != 0 {
		goto b
	}
	b = 0
	e = 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	d = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, c+39, h|d, d, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn56710(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, q+50, b, 4, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 4)))
	t = *J(p.Add(a, v(u(l1))+48))
	b = f + -1
	e = t
	goto c
a:
	return
}
func Fn56756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, b, j, k, l, n, o, q, r, s i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = h + -57
	if u(c) < u(d) {
		goto b
	}
	b = d
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57543(m, f+49, g, b, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, n+39, b, 4, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = r + b
	s = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = s - b
	return b
b:
	b = c
	goto c
a:
	return 0
}
func Fn56845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, c, h, d, k, l, n, o, q, r, s i
	var t, e j
	if l1 != 0 {
		goto b
	}
	b = 0
	e = 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	d = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, c+39, h|d, d, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn56688(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, q+50, b, 4, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 4)))
	t = *J(p.Add(a, v(u(l1))+48))
	b = f + -1
	e = t
	goto c
a:
	return
}
func Fn56936(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var c, k, l, n, d, e, f, o, g, h, q, r i
	c = Fn56934(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	d = n + c<<2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	*I(p.Add(a, u(d))) = l1
	if e != 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		g = 9
		h = f + (o-f)>>(uint(g)%32)&67108856*(c&511) + i(u(c)>>12)
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
		r = i(j(q) | j(i(1)<<(uint(i(u(c)>>(uint(g)%32))&7)%32)))
		*B(p.Add(a, u(h))) = b(r)
	}
	return
}
func Fn57108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var c, a, d, e, f, g, h i
	c = m.G0
	a = c - 528
	m.G0 = a
	d = i(*B(p.Add(b, base.MemoryEA(m, 0, 18514676, 1))))
	if d != 1 {
		goto b
	}
	Fn58989(m, 427958, 510257, 432)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = l3
	Fn57288(m, a+8, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn57290(m, l1, l2, a+16)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 528
		return g
	}
a:
	return 0
}
func Fn57162(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, h, j, b, e, k, c, f, l, n i
	g = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+8))
	Fn57891(m, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	c = e
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto d
	}
c:
	return l0
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn57205(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var w, N, x, y, c, z, g, A, h, k, O, l, e, B, f, n i
	var C, o, D, q, r, P, b, E, s, t i
	var Q, R, F, G, H, S, K, L, T, U, V j
	w = 0
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	R = Fn57206(m, Q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if v(base.I64_trunc_sat_f64_u(base.F64_floor(base.F64_mul(base.F64_convert_i64_u(R), d(0.95))))&-512) < v(l2) {
		t = w
		goto a
	}
	F = *J(p.Add(a, v(u(l0))+48))
	G = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = l1 + 8
	if x == y {
		L = G
		goto d
	}
	H = G
	c = x
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if z == 0 {
		goto f
	}
	g = z
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A != 0 {
		g = A
		goto g
	}
	l = g
h:
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	K = S + H
	if l != y {
		H = K
		c = l
		goto e
	}
	L = K
d:
	if base.F64_ge(base.F64_mul(base.F64_convert_i64_u(F), d(0.96875)), base.F64_convert_i64_u(L)) == 0 {
		t = w
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+4))
	B = l1 + 8
	if e == B {
		s = e
		goto b
	}
	f = e
	n = e
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if C == 0 {
		goto j
	}
	o = C
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if D != 0 {
		o = D
		goto k
	}
	b = o
l:
	if b == B {
		s = f
		goto b
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	if v(T) < v(U) {
		goto m
	}
	E = f
n:
	f = E
	n = b
	goto i
a:
	return t
c:
	return 0
f:
	h = c
o:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != O {
		h = k
		goto o
	}
	l = k
	goto h
p:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 8)))
	t = base.B2i32(v(V) <= v(j(v(F)>>5)))
	goto a
q:
	if s != l1+8 {
		goto p
	}
	return 1
b:
	goto q
j:
	q = n
r:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != P {
		q = r
		goto r
	}
	b = r
	goto l
m:
	E = b
	goto n
}
func Fn57216(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	switch c {
	case 0:
		b = 884177
		goto a
	case 1:
		goto c
	default:
	}
	Fn58989(m, 0, 502953, 416)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = Fn9478(m, b)
	a = m.M
	if 4294966782 < u(e+-512) {
		goto d
	}
	Fn58989(m, 1077290, 502953, 419)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = 259137
	goto a
b:
	return
d:
	g = Fn9465(m, 18468548, b)
	a = m.M
	return
}
func Fn57230(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, j, k, b, l, c, n, d, e, r, f, s, o, q i
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = l0 + 8
	if h == j {
		q = g
	} else {
		k = g
		b = h
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			if l == 0 {
				d = b
				for {
					e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					if d != r {
						d = e
						continue
					}
					break
					break
				}
				f = e
			} else {
				c = l
				for {
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if n != 0 {
						c = n
						continue
					}
					break
					break
				}
				f = c
			}
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
			o = k + s
			if f != j {
				k = o
				b = f
				continue
			}
			break
			break
		}
		q = o
	}
	return q
}
func Fn57332(m *base.Module, l0 int32) {
	a := m.M
	var e, f i
	var g, h, l, d, n, c, o j
	_ = e
	e = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	*B(p.Add(a, k[19])) = b(f)
	g = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 2628, 4))))
	*J(p.Add(a, k[20])) = g
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	*J(p.Add(a, k[21])) = h
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	*J(p.Add(a, k[22])) = l
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < d {
		c = d
	} else {
		n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
		c = n
	}
	o = base.I64_div_u_s(c, j(496))
	*J(p.Add(a, k[23])) = c + o<<4 + 12
	return
}
func Fn57380(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, d, g, h i
	e = l0 + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
	} else {
		c = f * 4108
		for {
			d = l0 + c
			g = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = g
			*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))) = b(g)
			base.MemoryFill(m, d+-4108, i(0), i(4097))
			h = c + -4108
			if h != 0 {
				c = h
				continue
			}
			break
			break
		}
	}
	Fn9019(m, e)
	a = m.M
	return
}
func Fn57762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, d, e, f, g, b, l, n, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	d = 0 - (j<<9 | k<<1)
	if -1 < d {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if e != 0 {
		goto b
	}
	f = 0
c:
	g = c + f
	b = g + d
d:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	if l1 != l<<8&16128|n {
		goto e
	}
	return b
a:
	return 0
b:
	f = i(512) << (uint(e) % 32)
	goto c
e:
	h = b + 2
	if u(h) < u(g) {
		b = h
		goto d
	}
	goto a
	goto a
}
func Fn57796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l2
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	*I(p.Add(a, v(u(l0))+4)) = d<<24 | l1
	Fn52803(m, 0, b+12, b+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = (f*5+g)<<24&520093696 | h&-520093697
	m.G0 = b + 16
	return
}
func Fn58125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	var g, h, k, l, n j
	_, _, _, _, _ = g, h, k, l, n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	b = c + e<<6 + 56
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16384, 4)))
	switch f + -1 {
	case 0, 1:
		h = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
	case 2:
		k = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
	case 3:
		l = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
	case 4:
		n = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
	default:
		g = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
	}
	return 10
}
func Fn58133(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, h, j, k, f, l, g, d, n, o, b i
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))))
	if h&128 != 0 {
		b = c
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 1))))
	if j != 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 264, 4)))
	if f != 0 {
		d = f
		goto b
	}
	l = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	if g == 0 {
		goto c
	}
	d = g
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5848, 4)))
	if n != 0 {
		b = c
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6048, 1))))
	if o != 0 {
		b = c
		goto a
	}
c:
	b = 0
a:
	return b
}
func Fn58729(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d, f, e, g i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a == 0 {
		goto a
	}
	c = l0 + 12
	d = a
b:
	f = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f == l1 {
		goto c
	}
	e = d + -1
	if e != 0 {
		c = c + 4
		d = e
		goto b
	}
	if a != 1 {
		goto d
	}
a:
	*I(p.Add(b, v(u(l0))+8)) = a + 1
	*I(p.Add(b, base.MemoryEA(m, v(u(l0+a<<2)), 12, 4))) = l1
c:
	return
d:
	Fn58989(m, 1068938, 338445, 579)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
}
func Fn58757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, k, aj, ak, al, am, C, D, E, an, q, r, F, ao, s, G i
	var J, ap, K, L, N, O, aq, P, t, n, ar, as, e, Q, at, au i
	var av, aw, ax, R, S, ay, c, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, g, aP, w, x, aQ, aR, T, l, f i
	var U, V, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, j, a8, W, X, a9, Y, ba, bb, bc, y, Z, bd, z i
	var aa, ab, o, ac, A, ad, be, bf, ae, af, ag, ah, bg, bh i
	_ = bh
	ai = m.G0
	k = ai - 16
	m.G0 = k
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = aj
	ak = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(k))+8)) = ak
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	C = l0 - al + am + -18
	D = k + 8
	E = 3
	an = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	switch an + E {
	case 0, 2:
		t = E
		goto e
	default:
	}
	q = *I(p.Add(a, u(D)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	F = 5
	if r != 0 {
		goto f
	}
	N = 0
	O = F
g:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if aq != 0 {
		goto h
	}
	P = 0
i:
	t = P + O
e:
	if u(C) < u(t) {
		goto c
	}
	n = k + 8
	ar = *I(p.Add(a, u(l2)))
	as = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(as)
	e = *I(p.Add(a, u(l2)))
	Q = e + 1
	*I(p.Add(a, u(l2))) = Q
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	switch at + 3 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	S = e + 3
	*I(p.Add(a, u(l2))) = S
	ay = *I(p.Add(a, u(n)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	if 127 < u(c) {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(c)
	g = 1
a:
	aP = *I(p.Add(a, u(l2)))
	w = aP + g
	*I(p.Add(a, u(l2))) = w
	x = *I(p.Add(a, u(n)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if aQ != 0 {
		goto m
	}
	o = 0
	ac = x
	A = w
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	if ad == 0 {
		af = A
		goto o
	}
	if o == 0 {
		goto p
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	base.MemoryCopy(m, A, be, o)
p:
	bf = *I(p.Add(a, u(l2)))
	ae = bf + o
	*I(p.Add(a, u(l2))) = ae
	af = ae
o:
	ag = af - Q
	ah = 8
	bg = ag<<(uint(ah)%32) | i(u(ag&65280)>>(uint(ah)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(bg)
	bh = *I(p.Add(a, u(l2)))
c:
	m.G0 = k + 16
	return base.B2i32(u(t) <= u(C))
f:
	ao = *I(p.Add(a, v(u(q))+4))
	s = ao
	G = F
	J = r
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	K = ap + G + 2
	L = J + -1
	if L != 0 {
		s = s + 4
		G = K
		J = L
		goto q
	}
	N = i(u(r+7) >> 3)
	O = K
	goto g
h:
	P = N
	goto i
d:
	*I(p.Add(a, u(l2))) = R
	goto c
j:
	aw = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(aw)
	ax = *I(p.Add(a, u(l2)))
	R = ax + 2
	goto d
k:
	au = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(au)
	av = *I(p.Add(a, u(l2)))
	R = av + 2
	goto d
l:
	if !(16383 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(c)
		az = i(u(c)>>8) | 128
		*B(p.Add(a, v(u(e))+3)) = b(az)
		g = 2
		goto a
	}
	if !(2097151 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(c)
		aA = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+4)) = b(aA)
		aB = i(u(c)>>16) | 192
		*B(p.Add(a, v(u(e))+3)) = b(aB)
		g = 3
		goto a
	}
	if !(268435455 < u(c)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(c)
		aC = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+5)) = b(aC)
		aD = i(u(c) >> 16)
		*B(p.Add(a, v(u(e))+4)) = b(aD)
		aE = i(u(c)>>24) | 224
		*B(p.Add(a, v(u(e))+3)) = b(aE)
		g = 4
		goto a
	}
	if !(u(c) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(c)
		aF = i(u(c)>>8) & 251
		*B(p.Add(a, v(u(e))+3)) = b(aF)
		g = 2
		goto a
	}
	if !(u(c) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(c)
		aG = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+4)) = b(aG)
		aH = i(u(c)>>16) & 253
		*B(p.Add(a, v(u(e))+3)) = b(aH)
		g = 3
		goto a
	}
	if !(u(c) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(c)
		aI = 254
		*B(p.Add(a, v(u(e))+3)) = b(aI)
		aJ = i(u(c) >> 8)
		*B(p.Add(a, v(u(e))+5)) = b(aJ)
		aK = i(u(c) >> 16)
		*B(p.Add(a, v(u(e))+4)) = b(aK)
		g = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))) = b(c)
	aL = 240
	*B(p.Add(a, v(u(e))+3)) = b(aL)
	aM = i(u(c) >> 8)
	*B(p.Add(a, v(u(e))+6)) = b(aM)
	aN = i(u(c) >> 16)
	*B(p.Add(a, v(u(e))+5)) = b(aN)
	aO = i(u(c) >> 24)
	*B(p.Add(a, v(u(e))+4)) = b(aO)
	g = 5
	goto a
m:
	aR = *I(p.Add(a, v(u(x))+4))
	T = 0
	l = T
	f = w
	U = aR
	V = T
r:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(U+l)), 0, 4)))
	if 127 < u(d) {
		goto s
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(d)
	j = 1
b:
	a8 = *I(p.Add(a, u(l2)))
	W = a8 + j
	*I(p.Add(a, u(l2))) = W
	X = *I(p.Add(a, u(n)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(a9+l)), 0, 4)))
	if Y == 0 {
		goto t
	}
	ba = *I(p.Add(a, u(X)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+l)), 0, 4)))
	base.MemoryCopy(m, W, bb, Y)
t:
	bc = *I(p.Add(a, u(l2)))
	y = *I(p.Add(a, u(n)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(Z+l)), 0, 4)))
	z = bc + bd
	*I(p.Add(a, u(l2))) = z
	aa = V + 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if u(aa) < u(ab) {
		l = l + 4
		f = z
		U = Z
		V = aa
		goto r
	}
	o = i(u(ab+7) >> 3)
	ac = y
	A = z
	goto n
s:
	if !(16383 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(d)
		aS = i(u(d)>>8) | 128
		*B(p.Add(a, u(f))) = b(aS)
		j = 2
		goto b
	}
	if !(2097151 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(d)
		aT = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+1)) = b(aT)
		aU = i(u(d)>>16) | 192
		*B(p.Add(a, u(f))) = b(aU)
		j = 3
		goto b
	}
	if !(268435455 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(d)
		aV = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(aV)
		aW = i(u(d) >> 16)
		*B(p.Add(a, v(u(f))+1)) = b(aW)
		aX = i(u(d)>>24) | 224
		*B(p.Add(a, u(f))) = b(aX)
		j = 4
		goto b
	}
	if !(u(d) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(d)
		aY = i(u(d)>>8) & 251
		*B(p.Add(a, u(f))) = b(aY)
		j = 2
		goto b
	}
	if !(u(d) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(d)
		aZ = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+1)) = b(aZ)
		a0 = i(u(d)>>16) & 253
		*B(p.Add(a, u(f))) = b(a0)
		j = 3
		goto b
	}
	if !(u(d) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(d)
		a1 = 254
		*B(p.Add(a, u(f))) = b(a1)
		a2 = i(u(d) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(a2)
		a3 = i(u(d) >> 16)
		*B(p.Add(a, v(u(f))+1)) = b(a3)
		j = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(d)
	a4 = 240
	*B(p.Add(a, u(f))) = b(a4)
	a5 = i(u(d) >> 8)
	*B(p.Add(a, v(u(f))+3)) = b(a5)
	a6 = i(u(d) >> 16)
	*B(p.Add(a, v(u(f))+2)) = b(a6)
	a7 = i(u(d) >> 24)
	*B(p.Add(a, v(u(f))+1)) = b(a7)
	j = 5
	goto b
}
func Fn58911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, k, l, c, e, n, o, f, g, h i
	var q, r, s, t j
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if d == b {
		c = b
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5844, 4)))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+36)), 0, 1))))
		c = l & 1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	if e == 0 {
		f = b
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 5844, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n+36)), 0, 4)))
		f = o & 1
	}
	if f != c {
		h = c
	} else {
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8)))
		g = 184
		r = base.AtomicLoad64_32u(m, l0, g)
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 8)))
		t = base.AtomicLoad64_32u(m, l1, g)
		h = base.B2i32(v(s+t) <= v(q+r))
	}
	return h
}
func Fn58918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	var k j
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if u(b) < 2 {
		goto c
	}
	if b != 2 {
		goto d
	}
	if l1 == 0 {
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if k != 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 1))))
	if c != 0 {
		goto e
	}
	Fn58919(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	return
c:
	Fn58903(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
d:
	Fn58989(m, 0, 503479, 3360)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if e != 0 {
		goto a
	}
	Fn58896(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
}
func Fn59278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = 11205552
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	Fn59360(m, f, l0+8, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn59360(m, e, l0+4, b+12)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return l0
	}
a:
	return 0
}
func Fn59358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var d, f, g, h, a, e, c, j, k i
	_ = j
	d = 0
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if d < f {
		a = d
		goto a
	}
	switch l3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*I(p.Add(b, u(l4))) = 1
	a = 0
a:
	if a != 0 {
		goto e
	}
	e = 9359917
f:
	c = 0
	j = Fn59375(m, l0, e, c, c, c)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	return
b:
	a = 9359917
	goto a
c:
	if l2 == 0 {
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a = h
	goto a
d:
	if l1 == 0 {
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a = g
	goto a
e:
	e = a
	goto f
g:
	return
}
func Fn59417(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o i
	var q j
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	c = Fn60392(m, 168)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = Fn59414(m, c, d, g, h-d, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn59424(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, k, c, l, n, o, q, d, j, r, s i
	_ = r
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e < 1 {
		goto a
	}
	f = 0
	g = e
	b = f
	h = f
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k+b)), 0, 4)))
	if c == 0 {
		d = g
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	q = *I(p.Add(a, u(l0)))
	d = q
c:
	j = h + 1
	if j < d {
		g = d
		b = b + 4
		h = j
		goto b
	}
a:
	r = Fn59425(m, l0+4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return l0
	}
d:
	return 0
}
func Fn59432(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, g, e, h, j, k, l, n, c, d i
	f = Fn9478(m, l0)
	b = m.M
	a = f + 1
	if a == 0 {
		d = 11206224
		goto a
	}
	g = 0
	e = *I(p.Add(b, base.MemoryEA(m, 0, 18525556, 4)))
	if e == g {
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, 0, 18525560, 4)))
	j = m.T0[e].(func(*base.Module, i, i) i)(m, h, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = j
d:
	if c != 0 {
		d = c
		goto a
	}
	return 0
a:
	if a == 0 {
		goto e
	}
	base.MemoryCopy(m, d, l0, a)
e:
	return d
b:
	l = Fn9055(m, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto d
	}
c:
	return 0
}
func Fn59470(m *base.Module, l0 int32) int32 {
	n := m.M
	var d, a, e, f, b, g, h, j, l, c i
	d = 7
	a = 1
c:
	e = 0
	f = a << 2
	b = *I(p.Add(n, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 4)))
	if l0 < b {
		c = e
		goto a
	}
	g = a + 2
	h = *I(p.Add(n, base.MemoryEA(m, v(u(f+i(k[25]))), 0, 4)))
	if l0 < h {
		goto b
	}
	j = 1
	l = d + -1
	if u(j) < u(l) {
		d = l
		a = (h-b)<<(uint(j)%32) + g
		goto c
	}
	c = e
a:
	return c
b:
	c = (l0-b)<<1 + g
	goto a
	goto b
}
func Fn59673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, a, e, j, k, g, l, d, h i
	if l1 != l2 {
		goto c
	}
	h = 0
d:
	return h & 255
c:
	c = i(*H(p.Add(b, base.MemoryEA(m, v(u(l2+-2)), 0, 2))))
	if l2-l1 < 3 {
		a = c
		goto a
	}
	if c&64512 != 56320 {
		a = c
		goto a
	}
	f = i(*H(p.Add(b, base.MemoryEA(m, v(u(l2+-4)), 0, 2))))
	if f&64512 != 55296 {
		a = c
		goto a
	}
	a = c + f<<10 + -56613888
a:
	e = 0
	j = i(*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if a < j {
		d = e
		goto b
	}
	if 65535 < u(a) {
		goto e
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(k+i(u(a)>>8))), 0, 1))))
	if g == 0 {
		d = e
		goto b
	}
	if i(1)<<(uint(i(u(a)>>5)&7)%32)&g == 0 {
		d = e
		goto b
	}
e:
	l = Fn59646(m, l0, a)
	b = m.M
	d = l
b:
	h = d
	goto d
}
func Fn59869(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, c, k, l i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11295772
	Fn60173(m, 18525976)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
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
	c = 0
	*I(p.Add(a, v(u(l0))+4)) = c
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(18526000), 4)))))
	Fn8040(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return l0
b:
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
func Fn59932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y i
	_ = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	g = *I(p.Add(a, v(u(l0))+20))
	h = Fn59933(m, l1, f, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(*S(p.Add(a, v(u(l0))+12)))
	l = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i) i)(m, l1, k, l, q+s+-1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*I(p.Add(a, v(u(l0))+8)) = x
		return
	}
a:
	return
}
func Fn59995(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, l, g, h, e, n, j, k, f, o, q, r i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == b {
		f = b
	} else {
		d = *I(p.Add(a, v(u(l0))+4))
		l = base.I32_div_s(d+-32, i(32))
		if d < 1 {
			f = b
		} else {
			g = 1
			h = 0
			e = c
			for {
				n = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
				j = h*37 + n
				k = e + (l<<(uint(g)%32) + 2)
				if u(k) < u(c+d<<(uint(g)%32)) {
					h = j
					e = k
					continue
				}
				break
				break
			}
			f = j
		}
	}
	o = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+16))
	return o ^ f ^ q ^ r
}
func Fn60137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, h, c, j, k, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = d
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = Fn9471(m, h, j)
	a = m.M
	if k != 0 {
		goto e
	}
	return 0
a:
	return 1
c:
	g = 0
	*I(p.Add(a, u(l1))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	*I(p.Add(a, u(l0))) = b
	goto a
b:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	*I(p.Add(a, u(l1))) = f
	*I(p.Add(a, v(u(c))+4)) = b
	goto a
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e != 0 {
		c = e
		goto d
	}
	goto b
	goto b
}
func Fn60143(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, b, a, c, d i
	if -1 < l1 {
		b = l1
		goto b
	}
	f = Fn9478(m, l0)
	e = m.M
	b = f
b:
	if b != 1 {
		goto a
	}
	a = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if u((a+-48)&255) < 10 {
		goto c
	}
	if 25 < u((a&-33+-65)&255) {
		goto a
	}
c:
	if u((a+-65)&255) < 26 {
		goto d
	}
	c = a
e:
	if c&255 != 120 {
		d = 1
		goto f
	}
a:
	d = 0
f:
	return d
d:
	c = a | 32
	goto e
}
func Fn60278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, b, k, c, l, n, o, q i
	_ = o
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
	Fn60279(m, l0, g, h, 0)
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
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l != 0 {
		goto d
	}
c:
	Fn60623(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	return l0
a:
	return l0
b:
	return 0
d:
	o = Fn60638(m, b, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn60290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e, f, g, j i
	_ = f
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn60289(m, l0, l1, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l1 == l2 {
		goto b
	}
	if l1 == 56319 {
		goto c
	}
	if l1+1 == l2 {
		goto d
	}
c:
	e = 45
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 2))) = h(e)
	f = Fn60342(m, l0, a+14, 0, 1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	Fn60289(m, l0, l2, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return
a:
	return
}
func Fn60380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, d, n, e, o, q, b, r, s, f, g, j, k i
	l = l2
	c = 0
	d = i(*T(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = -1
	o = Fn60343(m, l0, e, e, 1, c, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if o == 0 {
	} else {
		if d < 0 {
			b = n
		} else {
			b = d >> 5
		}
		if b < 1 {
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			s = i(*H(p.Add(a, v(u(l0))+4)))
			if s&2 != 0 {
				f = l0 + 6
			} else {
				f = r
			}
			g = b + -1
			if u(l1) < u(g) {
				j = l1
			} else {
				j = g
			}
			if l1 < 0 {
				k = 0
			} else {
				k = j
			}
			*H(p.Add(a, base.MemoryEA(m, v(u(f+k<<1)), 0, 2))) = h(l)
		}
	}
	return l0
}
func Fn60489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n, o, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	c = 0
	e = i(*H(p.Add(a, u(l3))))
	if u(e) < 20 {
		b = c
	} else {
		f = i(*B(p.Add(a, v(u(l3))+4)))
		if f != 0 {
			b = c
		} else {
			g = i(*B(p.Add(a, v(u(l3))+5)))
			if g != 0 {
				b = c
			} else {
				h = i(*B(p.Add(a, v(u(l3))+6)))
				if h != 2 {
					b = c
				} else {
					j = i(*B(p.Add(a, v(u(l3))+8)))
					if j != 82 {
						b = c
					} else {
						k = i(*B(p.Add(a, v(u(l3))+9)))
						if k != 101 {
							b = c
						} else {
							l = i(*B(p.Add(a, v(u(l3))+10)))
							if l != 115 {
								b = c
							} else {
								n = i(*B(p.Add(a, v(u(l3))+11)))
								if n != 66 {
									b = c
								} else {
									o = i(*B(p.Add(a, v(u(l3))+12)))
									b = base.B2i32(u((o+-1)&255) < 3)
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
func Fn60845(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, k, l, n, e, o, q, c, r, f, g, s, t, w, h i
	var x j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if b == 0 {
		goto b
	}
	d = 0
	k = *I(p.Add(a, v(u(l0))+252))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = Fn16217(m, k, l, n, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+244))
	if e != 0 {
		goto c
	}
	c = q
d:
	r = *I(p.Add(a, v(u(l0))+240))
	if r == 1 {
		goto e
	}
	f = c
f:
	if 0 < f {
		h = 2
		goto g
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	x = m.T0[t].(func(*base.Module, i) j)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = base.B2i32(x != 0)
g:
	return h
a:
	return 0
c:
	c = e
	goto d
e:
	f = d - c
	goto f
}
func Fn60905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h d
	var e, f, c i
	var k, l j
	if l1 != 0 {
		g = Fn9283(m, base.F64_convert_i32_u(l1))
		a = m.M
		b = base.F64_add(g, d(1))
	} else {
		b = d(0)
	}
	e = 8
	f = l0 + e
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = b
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(l2))+8)) = base.F64_add(b, h)
	c = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = c + 16
	k = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	return 0
}
func Fn61443(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, d, j, e, c, k i
	_ = g
	f = m.G1
	a = *I(p.Add(b, base.MemoryEA(m, v(u(f+544)), 0, 4)))
	if a == 0 {
	} else {
		g = 2200
		h = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, a, i(2200), 4)))))
		d = h & -4
		j = d | 1
		atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(2200), 4))), u(j))
		e = 1024
		if u(l1) < u(e) {
			c = l1
		} else {
			c = e
		}
		if l0 == 0 {
		} else {
			if l1 == 0 {
			} else {
				if c == 0 {
				} else {
					base.MemoryCopy(m, a+2212, l0, c)
				}
			}
		}
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 3236, 4))) = c
		k = d + 6
		atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(2200), 4))), u(k))
	}
	return
}
func Fn61555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, f, g, h, k, e, d, l, b i
	var n, o j
	c = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if f != 1 {
		b = c
		goto a
	}
	g = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700612, 1))))
	if h&1 == g {
		b = c
		goto a
	}
	k = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k+544)), 0, 4)))
	if e == 0 {
		b = c
		goto a
	}
	d = Fn61856(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 440, 8))) = n
	o = *J(p.Add(a, v(u(e))+456))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 448, 8))) = o
	b = d
a:
	return b
b:
	return 0
}
func Fn61609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, c, l, n, o, q, r, s, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 112, 16044356, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	b = m.T0[h].(func(*base.Module, i, i, i, i, i, i) i)(m, 16044356, l0, e, l2, f, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		d = b
		goto b
	}
	c = 100
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 356, 4)))
	o = *I(p.Add(a, k[26]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i, i) i)(m, 16044356, l0+c, l, l2+c, n, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
b:
	return d
a:
	return 0
}
func Fn61626(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, l, d, e i
	_ = h
	b = 0
b:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+b, i(0), 4)))))
	if a == g {
		goto a
	}
	h = 68
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	if u(l1) < u(c) {
		goto a
	}
	if u(j+k*896) <= u(l1) {
		goto a
	}
	l = base.I32_rem_u_s(l1-c, i(896))
	if l == 0 {
		e = l1
		goto c
	}
a:
	d = b + 4
	if d != 512 {
		b = d
		goto b
	}
	e = 0
c:
	return e
}
func Fn61652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, z, b, g, h, j, c, k, d, l, e, n, A, o, C, q i
	var D, r, s, t, w, x, y, E, F, G, H, K i
	f = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	g = 32
	h = f
	j = g
	c = l1 + 196
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = base.I32_rotl((i(u(k*-862048943)>>17)|k*380141568)*461845907^h, i(13))*5 + -430675100
	l = j + -4
	if l != 0 {
		h = d
		j = l
		c = c + 4
		goto c
	}
	e = l1 + 228
	n = 0
	switch f {
	default:
		s = d
	case 1:
		q = n
		goto a
	case 2:
		o = n
		goto b
	case 3:
		goto d
	}
e:
	t = s ^ g
	w = 16
	x = (i(u(t)>>(uint(w)%32)) ^ t) * -2048144789
	y = (i(u(x)>>13) ^ x) * -1028477387
	*J(p.Add(a, u(b))) = base.I64_extend_i32_u(i(u(y)>>(uint(w)%32)) ^ y)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 112, 15996320, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	m.T0[G].(func(*base.Module, i, i, i, i, i))(m, 15996320, l1, E, b, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	K = *I(p.Add(a, u(b)))
	m.G0 = b + 16
	return K
a:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	r = q ^ D
	s = (i(u(r*-862048943)>>17)|r*380141568)*461845907 ^ d
	goto e
b:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	q = C<<8 | o
	goto a
d:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	o = A << 16
	goto b
f:
	return 0
}
func Fn61768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d, e, f, g, h, j i
	_, _, _, _, _ = b, c, d, e, g
	if l2 == 0 {
	} else {
		Fn9058(m, l2)
		a = 1
		base.AtomicStore32_8(m, l0, i(192), a)
		b = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(200), 4))), base.Ui32(a)))
		c = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(212), 4))), base.Ui32(a)))
		d = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(208), 4))), base.Ui32(l1)))
		e = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(220), 4))), base.Ui32(l1)))
		f = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(216), 4))), base.Ui32(a)))
		if f != 0 {
		} else {
			g = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(216), 4))), base.Ui32(i(1))))
		}
		h = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(224), 4))), base.Ui32(l1)))
		if u(l1) <= u(h) {
		} else {
			j = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(224), 4))), u(j))
		}
	}
	return
}
func Fn61787(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, l, d, e i
	_ = h
	b = 0
b:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+b, i(0), 4)))))
	if a == g {
		goto a
	}
	h = 68
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	if u(l1) < u(c) {
		goto a
	}
	if u(j+k*768) <= u(l1) {
		goto a
	}
	l = base.I32_rem_u_s(l1-c, i(768))
	if l == 0 {
		e = l1
		goto c
	}
a:
	d = b + 4
	if d != 512 {
		b = d
		goto b
	}
	e = 0
c:
	return e
}
func Fn61827(m *base.Module, l0 int64) int32 {
	var c u
	a := m.M
	var n, D, b, o, q, h, r, e, E, f, F, G, s, t, w, H i
	var J, x, k, g, K, L, y, z, A, B, N, C, d, l i
	var O j
	_ = F
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	if l0 == 0 {
		l = n
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = 0
	*I(p.Add(a, v(u(b))+4)) = 18574840
	o = b + 8
d:
	c++
	if c&2047 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if 65535 < u(h) {
		goto a
	}
	r = h & 255
	e = i(u(h) >> 8)
e:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	E = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+148+e<<2, i(0), 4)))))
	if f == E {
		goto a
	}
	F = 68
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	s = 3904
	t = r * s
	w = G + t
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	x = H + J*s
	if u(x) <= u(w) {
		goto b
	}
	k = t
	g = w
f:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+464, i(0), 4)))))
	if K&3 != 2 {
		goto g
	}
	L = base.I32_div_s(k, i(3904))
	y = L + e<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = y
	C = y + 1
	d = g
h:
	*I(p.Add(a, u(o))) = C
	if d == 0 {
		l = d
		goto c
	}
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4))))
	if l0 != O {
		goto d
	}
	l = d
c:
	m.G0 = b + 16
	return l
a:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(8), 4)))))
	C = N
	d = 0
	goto h
b:
	B = e + 1
	if B != 256 {
		r = 0
		e = B
		goto e
	}
	goto a
g:
	z = 3904
	A = g + z
	if u(A) < u(x) {
		k = k + z
		g = A
		goto f
	}
	goto b
	goto b
}
func Fn61828(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, l, d, e i
	_ = h
	b = 0
b:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+b, i(0), 4)))))
	if a == g {
		goto a
	}
	h = 68
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	if u(l1) < u(c) {
		goto a
	}
	if u(j+k*72) <= u(l1) {
		goto a
	}
	l = base.I32_rem_u_s(l1-c, i(72))
	if l == 0 {
		e = l1
		goto c
	}
a:
	d = b + 4
	if d != 4096 {
		b = d
		goto b
	}
	e = 0
c:
	return e
}
func Fn61829(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, l, d, e i
	_ = h
	b = 0
b:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+b, i(0), 4)))))
	if a == g {
		goto a
	}
	h = 68
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	if u(l1) < u(c) {
		goto a
	}
	if u(j+k*72) <= u(l1) {
		goto a
	}
	l = base.I32_rem_u_s(l1-c, i(72))
	if l == 0 {
		e = l1
		goto c
	}
a:
	d = b + 4
	if d != 4096 {
		b = d
		goto b
	}
	e = 0
c:
	return e
}
func Fn61831(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, l, d, e i
	_ = h
	b = 0
b:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+b, i(0), 4)))))
	if a == g {
		goto a
	}
	h = 68
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	if u(l1) < u(c) {
		goto a
	}
	if u(j+k*3904) <= u(l1) {
		goto a
	}
	l = base.I32_rem_u_s(l1-c, i(3904))
	if l == 0 {
		e = l1
		goto c
	}
a:
	d = b + 4
	if d != 1024 {
		b = d
		goto b
	}
	e = 0
c:
	return e
}
func Fn61832(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, l, d, e i
	_ = h
	b = 0
b:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+b, i(0), 4)))))
	if a == g {
		goto a
	}
	h = 68
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	if u(l1) < u(c) {
		goto a
	}
	if u(j+k*704) <= u(l1) {
		goto a
	}
	l = base.I32_rem_u_s(l1-c, i(704))
	if l == 0 {
		e = l1
		goto c
	}
a:
	d = b + 4
	if d != 16384 {
		b = d
		goto b
	}
	e = 0
c:
	return e
}
func Fn61833(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, l, d, e i
	_ = h
	b = 0
b:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+b, i(0), 4)))))
	if a == g {
		goto a
	}
	h = 68
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	if u(l1) < u(c) {
		goto a
	}
	if u(j+k*224) <= u(l1) {
		goto a
	}
	l = base.I32_rem_u_s(l1-c, i(224))
	if l == 0 {
		e = l1
		goto c
	}
a:
	d = b + 4
	if d != 1024 {
		b = d
		goto b
	}
	e = 0
c:
	return e
}
func Fn61959(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, l, d, e i
	_ = h
	b = 0
b:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+b, i(0), 4)))))
	if a == g {
		goto a
	}
	h = 68
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	if u(l1) < u(c) {
		goto a
	}
	if u(j+k*704) <= u(l1) {
		goto a
	}
	l = base.I32_rem_u_s(l1-c, i(704))
	if l == 0 {
		e = l1
		goto c
	}
a:
	d = b + 4
	if d != 16384 {
		b = d
		goto b
	}
	e = 0
c:
	return e
}
func Fn61977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	if 191 < u(l2+-1) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = l2
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l1, l2)
a:
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if d == c {
		goto c
	}
	b = *I(p.Add(a, v(u(l0))+192))
	e = *I(p.Add(a, base.MemoryEA(m, 108, 15996320, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i, i, i) i)(m, 15996320, l0, b, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+192)) = g
c:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = 0
	goto a
d:
	return
}
func Fn61978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	if 191 < u(l2+-1) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = l2
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l1, l2)
a:
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if d == c {
		goto c
	}
	b = *I(p.Add(a, v(u(l0))+192))
	e = *I(p.Add(a, base.MemoryEA(m, 108, 15996320, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i, i, i) i)(m, 15996320, l0, b, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+192)) = g
c:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = 0
	goto a
d:
	return
}
func Fn62046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, k, d, l, n, o, q, f, r, g, h, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if j&k == 0 {
		goto a
	}
	c = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(c)
	return
a:
	f = 0
	r = *I(p.Add(a, v(u(l0))+4))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if g != 0 {
		goto d
	}
	h = f
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	c = f
	goto b
c:
	d = 1
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if l != d {
		goto f
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if n == 0 {
		goto a
	}
	c = d
	goto b
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	if q != 0 {
		c = d
		goto b
	}
	goto a
d:
	h = g + 1900
	goto e
}
func Fn62085(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, c, l, e, d, f, n, g, o, h i
	_ = k
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	k = base.B2i32(b < 0)
	if b < 0 {
		c = j
	} else {
		c = b
	}
	if c == 0 {
		h = b
	} else {
		l = *I(p.Add(a, v(u(l0))+8))
		if b < 0 {
			e = l
		} else {
			e = l0 + 8
		}
		d = e
		f = c << 2
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, n)
			a = m.M
			g = f + -4
			if g != 0 {
				d = d + 4
				f = g
				continue
			}
			break
			break
		}
		o = *I(p.Add(a, v(u(l0))+4))
		h = o
	}
	if h < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
}
func Fn62088(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, c, l, e, d, f, n, g, o, h i
	_ = k
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	k = base.B2i32(b < 0)
	if b < 0 {
		c = j
	} else {
		c = b
	}
	if c == 0 {
		h = b
	} else {
		l = *I(p.Add(a, v(u(l0))+8))
		if b < 0 {
			e = l
		} else {
			e = l0 + 8
		}
		d = e
		f = c << 2
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, n)
			a = m.M
			g = f + -4
			if g != 0 {
				d = d + 4
				f = g
				continue
			}
			break
			break
		}
		o = *I(p.Add(a, v(u(l0))+4))
		h = o
	}
	if h < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
}
func Fn62089(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, c, l, e, d, f, n, g, o, h i
	_ = k
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	k = base.B2i32(b < 0)
	if b < 0 {
		c = j
	} else {
		c = b
	}
	if c == 0 {
		h = b
	} else {
		l = *I(p.Add(a, v(u(l0))+8))
		if b < 0 {
			e = l
		} else {
			e = l0 + 8
		}
		d = e
		f = c << 2
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, n)
			a = m.M
			g = f + -4
			if g != 0 {
				d = d + 4
				f = g
				continue
			}
			break
			break
		}
		o = *I(p.Add(a, v(u(l0))+4))
		h = o
	}
	if h < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
}
func Fn62157(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	var b, g, a, h, c, j, k, l, d, e i
	_ = h
	b = 0
b:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0+148+b, i(0), 4)))))
	if a == g {
		goto a
	}
	h = 68
	c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	if u(l1) < u(c) {
		goto a
	}
	if u(j+k*576) <= u(l1) {
		goto a
	}
	l = base.I32_rem_u_s(l1-c, i(576))
	if l == 0 {
		e = l1
		goto c
	}
a:
	d = b + 4
	if d != 512 {
		b = d
		goto b
	}
	e = 0
c:
	return e
}
func Fn62326(m *base.Module, l0 int32, l1 int32) {
	var V u
	a := m.M
	var h, c, k, g, W, l, e, X, Y, n, o, d, f, Z, aa i
	var q, ab, ac, ad, ae, r, af, s, t, ag, ah, ai, aj, w, ak, x j
	var y, al, am, an, ao, z, ap, A, C, aq, ar, as, at, D, au, E j
	var F, av, aw, ax, ay, G, az, H, K, aA, aB, aC, aD, L, aE, N j
	var O, aF, aG, aH, aI, P, aJ, Q, R, aK, aL, aM, aN, S, aO, T j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
	if 63 < u(h+-1) {
	} else {
		c = l0 + 8
		k = h
		g = l1 + 420
		for {
			V++
			if V&2047 == 0 {
				base.SpinRelax()
			}
			W = 0
			l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
			if l == W {
			} else {
				e = l + 200
				X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
				if X != 1 {
				} else {
					Y = 1
					*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(Y)
					q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
					if q == 0 {
					} else {
						ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
						*J(p.Add(a, v(u(c))+8)) = ab + q
						ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
						ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
						*J(p.Add(a, v(u(c))+16)) = ac + ad
						ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
						r = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
						if v(ae) <= v(r) {
						} else {
							*J(p.Add(a, v(u(c))+24)) = r
						}
						af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
						s = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
						if v(s) <= v(af) {
						} else {
							*J(p.Add(a, v(u(c))+32)) = s
						}
					}
					t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
					if t == 0 {
					} else {
						ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
						*J(p.Add(a, v(u(c))+40)) = ag + t
						ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
						ai = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
						*J(p.Add(a, v(u(c))+48)) = ah + ai
						aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
						w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
						if v(aj) <= v(w) {
						} else {
							*J(p.Add(a, v(u(c))+56)) = w
						}
						ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
						x = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
						if v(x) <= v(ak) {
						} else {
							*J(p.Add(a, v(u(c))+64)) = x
						}
					}
					y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
					if y == 0 {
					} else {
						al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
						*J(p.Add(a, v(u(c))+72)) = al + y
						am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
						an = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
						*J(p.Add(a, v(u(c))+80)) = am + an
						ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
						z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 8)))
						if v(ao) <= v(z) {
						} else {
							*J(p.Add(a, v(u(c))+88)) = z
						}
						ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
						A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8)))
						if v(A) <= v(ap) {
						} else {
							*J(p.Add(a, v(u(c))+96)) = A
						}
					}
					C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 8)))
					if C == 0 {
					} else {
						aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
						*J(p.Add(a, v(u(c))+104)) = aq + C
						ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
						as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8)))
						*J(p.Add(a, v(u(c))+112)) = ar + as
						at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
						D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8)))
						if v(at) <= v(D) {
						} else {
							*J(p.Add(a, v(u(c))+120)) = D
						}
						au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
						E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8)))
						if v(E) <= v(au) {
						} else {
							*J(p.Add(a, v(u(c))+128)) = E
						}
					}
				}
			}
			n = k + -1
			if n != 0 {
				k = n
				g = g + 4
				continue
			}
			break
			break
		}
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(676), 4)))))
	if o == 0 {
	} else {
		d = l0 + 8
		f = o + 200
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		if Z != 1 {
		} else {
			aa = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aa)
			F = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			if F == 0 {
			} else {
				av = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
				*J(p.Add(a, v(u(d))+8)) = av + F
				aw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
				ax = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
				*J(p.Add(a, v(u(d))+16)) = aw + ax
				ay = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
				G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
				if v(ay) <= v(G) {
				} else {
					*J(p.Add(a, v(u(d))+24)) = G
				}
				az = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
				H = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
				if v(H) <= v(az) {
				} else {
					*J(p.Add(a, v(u(d))+32)) = H
				}
			}
			K = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
			if K == 0 {
			} else {
				aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
				*J(p.Add(a, v(u(d))+40)) = aA + K
				aB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
				aC = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
				*J(p.Add(a, v(u(d))+48)) = aB + aC
				aD = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
				L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
				if v(aD) <= v(L) {
				} else {
					*J(p.Add(a, v(u(d))+56)) = L
				}
				aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
				N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
				if v(N) <= v(aE) {
				} else {
					*J(p.Add(a, v(u(d))+64)) = N
				}
			}
			O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
			if O == 0 {
			} else {
				aF = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
				*J(p.Add(a, v(u(d))+72)) = aF + O
				aG = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
				aH = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
				*J(p.Add(a, v(u(d))+80)) = aG + aH
				aI = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
				P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 8)))
				if v(aI) <= v(P) {
				} else {
					*J(p.Add(a, v(u(d))+88)) = P
				}
				aJ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
				Q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 8)))
				if v(Q) <= v(aJ) {
				} else {
					*J(p.Add(a, v(u(d))+96)) = Q
				}
			}
			R = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 8)))
			if R == 0 {
			} else {
				aK = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
				*J(p.Add(a, v(u(d))+104)) = aK + R
				aL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
				aM = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8)))
				*J(p.Add(a, v(u(d))+112)) = aL + aM
				aN = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
				S = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8)))
				if v(aN) <= v(S) {
				} else {
					*J(p.Add(a, v(u(d))+120)) = S
				}
				aO = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
				T = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8)))
				if v(T) <= v(aO) {
				} else {
					*J(p.Add(a, v(u(d))+128)) = T
				}
			}
		}
	}
	return
}
func Fn63957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	var g, h, k, l j
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(172), 4)))))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8))) = g
	*I(p.Add(a, v(u(l0))+20)) = l1
	d = *I(p.Add(a, v(u(l1))+176))
	*I(p.Add(a, v(u(l0))+24)) = d
	h = *J(p.Add(a, v(u(l1))+180))
	*J(p.Add(a, v(u(l0))+28)) = h
	k = *J(p.Add(a, v(u(l1))+188))
	*J(p.Add(a, v(u(l0))+36)) = k
	l = *J(p.Add(a, v(u(l1))+196))
	*J(p.Add(a, v(u(l0))+44)) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 212, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = e
	if b&3 != 2 {
		c = 1
	} else {
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(172), 4)))))
		c = base.B2i32(b != f)
	}
	return c
}
func Fn63966(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, e i
	var d j
	a = Fn9012(m, 436)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = d
	*I(p.Add(c, v(u(a))+4)) = 15052992
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 216, 4))) = e
	*I(p.Add(c, u(a))) = 11570564
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 412, 8))) = d
	*B(p.Add(c, v(u(a))+220)) = b(e)
	*B(p.Add(c, v(u(a))+24)) = b(e)
	*I(p.Add(c, v(u(a))+8)) = a + 424
	*J(p.Add(c, base.MemoryEA(m, v(u(a+420)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+428)), 0, 8))) = d
	return a
}
func Fn64174(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 472)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15054528
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 220, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, u(a))) = 11573852
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 416, 4))) = d
	*B(p.Add(c, v(u(a))+28)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 464, 4))) = d
	*J(p.Add(c, v(u(a))+456)) = e
	*B(p.Add(c, v(u(a))+224)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 456
	return a
}
func Fn64414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h j
	var k, c, l, d, n, b, e, f i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4607182418800017408
	g = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4))))
	*J(p.Add(a, v(u(l0))+104)) = g
	k = *I(p.Add(a, v(u(l0))+472))
	h = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))))
	*J(p.Add(a, v(u(l0))+96)) = h
	c = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 372, 4)))
	if d == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
		b = n + 80
		e = d
		for {
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 4607182418800017408
			f = e + -1
			if f != 0 {
				b = b + 112
				e = f
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn64755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, c, h, j, k, l i
	_ = f
	d = m.G0
	a = d - 80
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 680, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = e
	f = Fn9423(m, a+16, 64, 49754, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = a + 16
	h = Fn9478(m, c)
	b = m.M
	j = Fn28621(m, l0, c, h)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.G0 = a + 80
	return j
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64950(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, k, l, n, o, c, q, d i
	var r j
	_ = k
	b = m.G0
	if l0 == 0 {
		d = 1
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn28621(m, e, 86496, 6)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	c = f
d:
	d = c
b:
	return d
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	if h != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	k = Fn9042(m, i(r))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn52473(m, 86496)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 1
	goto d
e:
	return 0
}
func Fn64952(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, k, l, n, o, c, q, d i
	var r j
	_ = k
	b = m.G0
	if l0 == 0 {
		d = 1
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn28621(m, e, 321885, 8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	c = f
d:
	d = c
b:
	return d
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	if h != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	k = Fn9042(m, i(r))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn52473(m, 321885)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 1
	goto d
e:
	return 0
}
func Fn64958(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, k, l, n, o, c i
	var q j
	_ = h
	b = 0
	d = m.G0
	if l0 == b {
		c = b
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn28624(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	Fn9058(m, l0)
	a = m.M
	c = b
b:
	return c
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	if g != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = d
	h = Fn9042(m, i(q))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn52473(m, 84080)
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
	c = 1
	goto b
d:
	return 0
}
func Fn65361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, g, d, e, f, l, n, h, j, k i
	if u(l2) < u(l4) {
		goto a
	}
	b = l4
b:
	if l5 != 0 {
		goto c
	}
	c = l2
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = l1
	e = l3
	f = b
e:
	if f == 0 {
		goto f
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+n)), 0, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+l)), 0, 1))))
	if j == k {
		d = d + h
		e = e + h
		f = f + -1
		goto e
	}
	return j - k
a:
	b = l2
	goto b
c:
	c = b
	goto d
f:
	return base.B2i32(u(l4) < u(c)) - base.B2i32(u(c) < u(l4))
}
func Fn66118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, b, h, j, k, l, n, o, e, q i
	_ = o
	if u(l1) < 16 {
		goto a
	}
	c = 28 - base.I32_clz(l1+-1)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if u(f) <= u(c) {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = g + c<<2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b != 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, u(d))) = h
		return b
	}
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if u(l1) <= u(j-k) {
		goto b
	}
	l = Fn66115(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	return l
b:
	o = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	q = e + l1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(q))
	return e
c:
	return 0
}
func Fn66309(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, j, k, l, g, n, h, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e < 1 {
		h = b
		goto a
	}
	c = b + 4
	f = e
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	g = f + -1
	if g != 0 {
		c = c + 4
		f = g
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+12))
	h = n
a:
	o = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, h, o<<2+4)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = 0
	return
d:
	return
}
func Fn66390(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, c i
	var h j
	d = m.G0
	a = d - 32
	m.G0 = a
	e = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if e == 3 {
		c = l0
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = 28862
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*I(p.Add(b, v(u(a))+16)) = a + 24
	h = *J(p.Add(b, v(u(a))+16))
	*J(p.Add(b, v(u(a))+8)) = h
	*I(p.Add(b, v(u(a))+24)) = a + 28
	Fn66394(m, l0, a+8)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(b, v(u(a))+28))
	c = g
a:
	m.G0 = a + 32
	return c
b:
	return 0
}
func Fn66419(m *base.Module, l0 int32) {
	c := m.M
	var e, k, f, g, a, d, h, l, n, j, o i
	e = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	k = base.B2i32(e == 46)
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0-k)), 0, 1))))
	if f&129 != 1 {
		goto a
	}
	if e == 46 {
		goto b
	}
	g = 0
c:
	a = g + l0 + -1
	d = f
d:
	h = d & 255
	if h == 46 {
		goto e
	}
	if h != 57 {
		goto f
	}
	l = 48
	*B(p.Add(c, base.MemoryEA(m, v(u(a+1)), 0, 1))) = b(l)
e:
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	a = a + -1
	d = n
	goto d
a:
	return
b:
	g = -1
	goto c
f:
	j = 1
	o = d + j
	*B(p.Add(c, base.MemoryEA(m, v(u(a+j)), 0, 1))) = b(o)
	goto a
}
func Fn66474(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, e, f, b, g j
	var n, h, a, k, l i
	d = Fn66473(m, l1)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	e = 1000000000
	f = base.I64_div_s(d, e)
	b = d - f*e
	h = base.I32_wrap_i64(b) << 2
	if b < 0 {
		a = h + -294967296
	} else {
		a = h
	}
	g = b>>61 + f
	k = base.B2i32(g < 0) & base.B2i32(3999999999 < u(a))
	if k != 0 {
		l = a + 294967299
	} else {
		l = a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = i(u(l) >> 2)
	*J(p.Add(c, u(l0))) = g + base.I64_extend_i32_u(k)
	return
}
