package p268

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p267"
	"sync/atomic"
	p "unsafe"
)

func Fn192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, d, e, f, b, g, r, h, s, n, t, w, x, j, y i
	var k, z, A, o, q i
	if l1 == 0 {
		return 0
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = 0
	d = l
d:
	if d != 0 {
		goto e
	}
	e = 0
	f = e
	b = l
	g = e
f:
	if u(b) <= u(g) {
		q = e
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+20))
	h = r + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4)))
	if s == 0 {
		j = b
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if n == 0 {
		j = b
		goto b
	}
	t = Fn5344(m, n, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if t == 0 {
		o = h
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+24))
	j = x
b:
	f = f + 20
	b = j
	g = g + 1
	goto f
a:
	return q
c:
	*I(p.Add(a, u(l0))) = o
	q = 1
	goto a
e:
	y = *I(p.Add(a, v(u(l0))+20))
	k = y + c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if z != l1 {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k+4)), 0, 4)))
	if A != 0 {
		o = k
		goto c
	}
h:
	c = c + 20
	d = d + -1
	goto d
g:
	return 0
}
func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, o, f, q, r, s, t, w, x, g, y, h, e i
	var j, k, z, A, C, b i
	c = Fn5349(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	d = 1
	n = Fn3258(m, c, 1004420)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = d
		goto a
	}
	f = Fn527(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	s = Fn513(m, l0, f, base.B2i32(r == 0))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto c
	}
	if l2 == 0 {
		b = d
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 18, 1))))
	if x&3 == 0 {
		b = d
		goto a
	}
	switch f + -23 {
	case 0:
		g = 794
		goto d
	case 1:
		goto e
	default:
		b = 0
	}
a:
	return b
c:
	return 0
b:
	return 0
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3756, 4)))
	h = 0
	e = h
	j = y + 1
f:
	k = j + -1
	if k == 0 {
		b = h
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+3752))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	if g != C {
		e = e + 4
		j = k
		goto f
	}
	b = 1
	goto a
e:
	g = 795
	goto d
}
func Fn668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, d, k, l, e, n, o, q, b, r, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2492, 4)))
	if g == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if u(c) < 16385 {
		goto c
	}
	Fn2573(m, 525115, 1073, 442258)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn654(m, l0, 22, 140, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	if u(c) < 16385 {
		f = 1
		goto d
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 525115, 1084, 442258)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
	Fn654(m, l0, 22, 146, b, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = b
d:
	return f
a:
	return 0
c:
	Fn2573(m, 525115, 1078, 442258)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn654(m, l0, 30, 107, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b j
	var e, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, c, B, d i
	_ = q
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	e = Fn3788(m, l1, 45, 2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	g = Fn3774(m, l1, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	k = Fn3774(m, l1, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = Fn3788(m, l1, 1, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = base.B2i32(b&1024 == 0)
	if b&1024 == 0 {
		goto c
	}
	r = Fn3788(m, l1, 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
c:
	t = Fn3775(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	x = Fn3775(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
b:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 522350, 627, 160001)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
d:
	if b&1024 == 0 {
		goto e
	}
	d = 3
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2196, 4))) = d
	return 1
a:
	return 0
e:
	d = 2
	goto f
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, r, b, k, l, c, s, t, d, n, e, w, x, o, f, y i
	var q, z, A, C, g, D, h i
	j = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(l) < 2 {
		e = j
		goto b
	}
	c = *I(p.Add(a, u(l1)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	d = s<<8 | t
	if l+-2 != d {
		e = j
		goto b
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	n = c + 2
	*I(p.Add(a, u(l1))) = n + d
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = d
	*I(p.Add(a, u(k))) = n
	e = 1
b:
	if e == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2212, 4)))
	Fn3734(m, w, 338166, 454)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2212, 8))) = 0
	o = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if f == 0 {
		h = o
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	q = Fn3750(m, y, f, 338166, 463)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2212)) = q
	if q == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+2216)) = f
	h = o
d:
	m.G0 = b + 16
	return h
c:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 522350, 2057, 420939)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 50, 159, g, g)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		h = g
		goto d
	}
a:
	return 0
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, e, g, b, h, j, k, l, n, o, c, q, d i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2200, 4)))
	if f == 0 {
		d = 2
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+604))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if g == 64 {
		goto a
	}
	b = *I(p.Add(a, v(u(e))+24))
	if b == 4 {
		goto a
	}
	if b == 1024 {
		goto a
	}
	if b == 262144 {
		goto a
	}
	if b == 8388608 {
		goto a
	}
	if b != 4194304 {
		goto d
	}
a:
	*I(p.Add(a, v(u(l0))+2200)) = 0
	return 2
c:
	return d
d:
	h = Fn3788(m, l1, 22, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		goto e
	}
	k = Fn3788(m, l1, 0, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		d = 1
		goto c
	}
e:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn2573(m, 523925, 1904, 298937)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = c
		goto c
	}
b:
	return 0
}
func Fn908(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, k, c, l, f, n, o, g, q, r, s, h, t, w, x i
	var d, y, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = Fn906(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		return 0
	}
	c = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2072, 4)))
	if l == -1 {
		b = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 364, 4)))
	if f == 0 {
		b = c
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+32))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 368, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 522379, 2992, 89640)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 113, 328, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
b:
	return b
c:
	if -1 < g {
		b = c
		goto b
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 522379, 2997, 89640)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, 305, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = d
	goto b
}
func Fn947(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, j, k, l, c, n, o, q, r, s, t, d, w i
	var x, y, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2304, 4)))
	if f != 0 {
		goto b
	}
	g = Fn139(m, l0, 1)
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
	return 1
c:
	b = Fn2607(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2304)) = b
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531317, 2855, 543489)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	o = *I(p.Add(a, v(u(l0))+292))
	q = Fn2621(m, b, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 531317, 2860, 543489)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, 786691, d, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+2304))
	Fn2608(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(l0))+2304)) = e
	return e
}
func Fn1405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, r, b, s, c, l, t, d, w, n, o, x, e, f, g, y i
	var h, z, q, A, j i
	_, _ = x, A
	k = 0
	r = m.G0
	b = r - 16
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if s != 0 {
		j = k
	} else {
		c = *I(p.Add(a, v(u(l0))+4))
		if c == 0 {
			j = k
		} else {
			l = *I(p.Add(a, u(l0)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			if t == l1 {
				d = -1
			} else {
				d = 0
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
			w = *I(p.Add(a, v(u(b))+12))
			*I(p.Add(a, v(u(b))+12)) = d ^ -1
			n = 1
			if n < c {
				o = c
			} else {
				o = n
			}
			x = *I(p.Add(a, v(u(b))+12))
			e = o + -1
			f = l + 4
			g = w & 1
			for {
				if e == 0 {
					j = g
					break
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				if y != 0 {
					h = 0
				} else {
					h = -1
				}
				*I(p.Add(a, v(u(b))+12)) = h
				z = *I(p.Add(a, v(u(b))+12))
				q = -1
				*I(p.Add(a, v(u(b))+12)) = h ^ q
				A = *I(p.Add(a, v(u(b))+12))
				e = e + q
				f = f + 4
				g = z & g
				continue
				break
			}
		}
	}
	return j
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, s, k, t, w, x, y, z, A, l, B, C, D, b, E i
	var c, f, F, g, n, d, G, e, h, H, j, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if base.B2i32(q == 0) == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 521830, 217, 43437)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 3, 103, k, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
d:
	w = *I(p.Add(a, u(l3)))
	x = *I(p.Add(a, v(u(l3))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+x<<2+-4)), 0, 4)))
	if y != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 521830, 227, 43437)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 3, 107, l, l)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
e:
	C = Fn1435(m, l0, l1, l2, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		return 0
	}
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		n = b
		goto f
	}
	E = *I(p.Add(a, u(l0)))
	c = b
	f = b<<2 + E + -4
g:
	if 1 <= c {
		goto h
	}
	g = 0
i:
	*I(p.Add(a, v(u(l0))+4)) = g
	n = g
f:
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
b:
	if l1 == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d < 1 {
		o = d
		goto j
	}
	G = *I(p.Add(a, u(l1)))
	e = d
	h = d<<2 + G + -4
k:
	if 1 <= e {
		goto l
	}
	j = 0
m:
	*I(p.Add(a, v(u(l1))+4)) = j
	o = j
j:
	if o != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 0
c:
	return 1
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if F != 0 {
		g = c
		goto i
	}
	c = c + -1
	f = f + -4
	goto g
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if H != 0 {
		j = e
		goto m
	}
	e = e + -1
	h = h + -4
	goto k
}
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, b, f, n, e, o, g, q, r, h, j, s, t, k, w i
	var c i
	d = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 == d {
		c = d
		goto b
	}
	f = Fn9460(m, l0, b+12, 10)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e == 0 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if o == 0 {
		goto c
	}
	if e != l0+l1 {
		c = d
		goto b
	}
c:
	if 0 <= f {
		goto d
	}
	h = 187
	j = 760
e:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 525462, j, 535342)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 13, h, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	g = 1
	q = Fn1102(m, l2, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = g
		goto b
	}
	h = 524301
	j = 764
	goto e
}
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, q, b, j, k, r, l, n, o, s, t, e, f, w i
	var x, y, z, A, d i
	c = 0
	if l2 < c {
		d = c
		goto b
	}
	if l0 == 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		b = g
		goto f
	}
e:
	h = Fn1811(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	b = h
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j != 0 {
		l = j
		goto g
	}
	k = Fn1365(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = k
	l = k
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if n != 0 {
		e = l
		f = n
		goto h
	}
	o = Fn1365(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = o
	t = *I(p.Add(a, u(b)))
	e = t
	f = o
h:
	if e == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	w = Fn3472(m, e, f, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
c:
	if l0 == 0 {
		goto j
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if y != 0 {
		d = c
		goto b
	}
j:
	Fn1812(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
b:
	return d
a:
	return 0
i:
	if l0 == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if A != 0 {
		goto d
	}
	*I(p.Add(a, u(l0))) = b
d:
	d = b
	goto b
}
func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, q, b, j, k, r, l, n, o, s, t, e, f, w i
	var x, y, z, A, d i
	c = 0
	if l2 < c {
		d = c
		goto b
	}
	if l0 == 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		b = g
		goto f
	}
e:
	h = Fn1893(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	b = h
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j != 0 {
		l = j
		goto g
	}
	k = Fn1365(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = k
	l = k
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if n != 0 {
		e = l
		f = n
		goto h
	}
	o = Fn1365(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = o
	t = *I(p.Add(a, u(b)))
	e = t
	f = o
h:
	if e == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	w = Fn3472(m, e, f, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
c:
	if l0 == 0 {
		goto j
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if y != 0 {
		d = c
		goto b
	}
j:
	Fn1894(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
b:
	return d
a:
	return 0
i:
	if l0 == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if A != 0 {
		goto d
	}
	*I(p.Add(a, u(l0))) = b
d:
	d = b
	goto b
}
func Fn1972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, z, A, B, c, e, C, b, n, D, o, E, f, F, G, H i
	var J, K, L, N, O, P, Q, R, S, q, d, r, T, s, U, g i
	var t, w, x, h, j, V, W, y, X, k i
	l = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if z != 0 {
		k = l
		goto c
	}
	A = Fn2069(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		k = l
		goto c
	}
	c = 0
	if l2 != 0 {
		b = l2
		n = c
		goto d
	}
	e = Fn1417(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e != 0 {
		b = e
		n = e
		goto d
	}
	return 0
c:
	return k
a:
	return 0
d:
	Fn1421(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = Fn1423(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	G = Fn2068(m, l0, l1, o, f, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = c
		goto b
	}
	J = *I(p.Add(a, v(u(l1))+8))
	K = Fn1369(m, J, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = c
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+12))
	O = Fn1369(m, N, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = c
		goto b
	}
	Q = *I(p.Add(a, v(u(l1))+16))
	R = Fn1373(m, Q, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = c
		goto b
	}
	q = 1
	*I(p.Add(a, v(u(l1))+20)) = q
	d = q
b:
	if b == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if r == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+36)) = r + -1
h:
	Fn1420(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = d
	goto c
e:
	goto h
g:
	T = *I(p.Add(a, v(u(b))+24))
	s = T + -1
	*I(p.Add(a, v(u(b))+24)) = s
	U = *I(p.Add(a, v(u(b))+20))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(U+s<<2)), 0, 4)))
	t = *I(p.Add(a, v(u(b))+32))
	if u(t) <= u(g) {
		goto f
	}
	w = *I(p.Add(a, v(u(b))+12))
	x = g - t
	*I(p.Add(a, v(u(b))+12)) = w + x
	h = x
	j = (w + -1) & 15
i:
	if h == 0 {
		goto f
	}
	if j != 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(b))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = W
	y = 15
k:
	h = h + 1
	j = y
	goto i
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = g
	goto e
j:
	y = j + -1
	goto k
}
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, k, x, y, z, d, f, A, b, l, B, c, C, D, E, F i
	var G, H, J, K, L, N, e, n, O, o, P, g, q, r, s, h i
	var j, Q, R, t, S i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 204, 4)))
	if k == 0 {
		goto f
	}
	x = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if z == 0 {
		goto c
	}
	d = 0
	if l3 != 0 {
		b = l3
		l = d
		goto g
	}
	f = Fn1419(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	b = f
	l = f
g:
	Fn1421(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = Fn1423(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto b
	}
	D = Fn1373(m, c, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = d
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+8))
	G = Fn1439(m, c, F, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		e = d
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, v(u(l0))+92))
	L = Fn1670(m, l1, l2, c, J, b, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = base.B2i32(L != 0)
b:
	if b == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if n == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+36)) = n + -1
i:
	Fn1420(m, l)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return e
	}
a:
	return 0
c:
	return 0
d:
	goto i
h:
	O = *I(p.Add(a, v(u(b))+24))
	o = O + -1
	*I(p.Add(a, v(u(b))+24)) = o
	P = *I(p.Add(a, v(u(b))+20))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(P+o<<2)), 0, 4)))
	q = *I(p.Add(a, v(u(b))+32))
	if u(q) <= u(g) {
		goto e
	}
	r = *I(p.Add(a, v(u(b))+12))
	s = g - q
	*I(p.Add(a, v(u(b))+12)) = r + s
	h = s
	j = (r + -1) & 15
j:
	if h == 0 {
		goto e
	}
	if j != 0 {
		goto k
	}
	Q = *I(p.Add(a, v(u(b))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = R
	t = 15
l:
	h = h + 1
	j = t
	goto j
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = g
	goto d
k:
	t = j + -1
	goto l
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dC, at, by, aj, dD, dE, b, ak, dF, dG, c, bz, bA, au, bB, bC i
	var bD, bE, bF, bG, bH, bI, F, bJ, bK, bL, bM, e, bN, bO, av, bP i
	var bQ, bR, bS, bT, bU, bV, bW, G, bX, bY, bZ, b0, b1, d, f, g i
	var b2, b3, aw, b4, b5, b6, b7, b8, b9, ca, cb, H, cc, cd, ce, cf i
	var ax, cg, dH, dI, al, dJ, dK, ay, ch, dL, dM, am, dN, dO, az, ci i
	var dP, dQ i
	var J, aA, h, k, Q, l, X, aB, an, n, aC, aD, bm, o, Y, aE j
	var R, q, K, aF, aG, aH, aI, ao, aJ, aK, aL, cj, Z, ck, aa, cl j
	var aM, cm, aN, cn, co, aO, dR, bs, bn, cp, cq, cr, cs, ct, cu, cv j
	var dS, bt, cw, cx, aP, dT, cy, cz, dU, cA, cB, cC, dV, cD, cE, cF j
	var dW, dX, cG, cH, dY, cI, cJ, dZ, d0, L, aQ, r, s, S, t, ab j
	var aR, ap, w, aS, aT, bo, x, ac, aU, T, y, N, aV, aW, aX, aY j
	var aq, aZ, a0, a1, cK, ad, cL, ae, cM, a2, cN, a3, cO, cP, a4, d1 j
	var bu, bp, cQ, cR, cS, cT, cU, cV, cW, d2, bv, cX, cY, a5, d3, cZ j
	var c0, d4, c1, c2, c3, d5, c4, c5, c6, d6, d7, c7, c8, d8, c9, da j
	var d9, ea, O, a6, z, A, V, B, af, a7, ar, C, a8, a9, bq, D j
	var ag, ba, W, E, P, bb, bc, bd, be, as, bf, bg, bh, db, ah, dc j
	var ai, dd, bi, de, bj, df, dg, bk, eb, bw, br, dh, di, dj, dk, dl j
	var dm, dn, ec, bx, do, dp, bl, ed, dq, dr, ee, ds, dt, du, ef, dv j
	var dw, dx, eg, eh, dy, dz, ei, dA, dB, ej, ek j
	dC = m.G0
	at = dC - 48
	m.G0 = at
	by = l1 + 40
	aj = 0
	for {
		if aj == 40 {
			break
		}
		dD = *I(p.Add(a, base.MemoryEA(m, v(u(l1+aj)), 0, 4)))
		dE = *I(p.Add(a, base.MemoryEA(m, v(u(by+aj)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+aj)), 0, 4))) = dD + dE
		aj = aj + 4
		continue
		break
	}
	b = l0 + 40
	ak = 0
	for {
		if ak == 40 {
			break
		}
		dF = *I(p.Add(a, base.MemoryEA(m, v(u(by+ak)), 0, 4)))
		dG = *I(p.Add(a, base.MemoryEA(m, v(u(l1+ak)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+ak)), 0, 4))) = dF - dG
		ak = ak + 4
		continue
		break
	}
	c = l0 + 80
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	J = base.I64_extend_i32_s(bz)
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	au = 1
	aA = base.I64_extend_i32_s(bA << (uint(au) % 32))
	h = j(*I(p.Add(a, u(l2))))
	k = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	Q = base.I64_extend_i32_s(bB)
	l = j(*I(p.Add(a, v(u(l0))+16)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	X = base.I64_extend_i32_s(bC)
	bD = *I(p.Add(a, v(u(l0))+12))
	aB = base.I64_extend_i32_s(bD << (uint(au) % 32))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	an = base.I64_extend_i32_s(bE)
	n = j(*I(p.Add(a, v(u(l0))+8)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aC = base.I64_extend_i32_s(bF)
	bG = *I(p.Add(a, v(u(l0))+4))
	aD = base.I64_extend_i32_s(bG << (uint(au) % 32))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	bm = base.I64_extend_i32_s(bH)
	o = j(*I(p.Add(a, u(l0))))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	F = 19
	Y = base.I64_extend_i32_s(bI * F)
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aE = base.I64_extend_i32_s(bJ << (uint(au) % 32))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	R = base.I64_extend_i32_s(bK * F)
	q = j(*I(p.Add(a, v(u(l0))+32)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	K = base.I64_extend_i32_s(bL * F)
	bM = *I(p.Add(a, v(u(l0))+28))
	aF = base.I64_extend_i32_s(bM << (uint(au) % 32))
	aG = base.I64_extend_i32_s(bA)
	aH = base.I64_extend_i32_s(bD)
	aI = base.I64_extend_i32_s(bG)
	ao = base.I64_extend_i32_s(bH * F)
	aJ = base.I64_extend_i32_s(bJ)
	aK = base.I64_extend_i32_s(bM)
	aL = base.I64_extend_i32_s(bF * F)
	cj = J*aB + h*l + Q*n + X*aD + an*o + aL*aE + ao*q + Y*aF + R*k + K*aA
	Z = 33554432
	ck = cj + Z
	aa = 26
	cl = J*l + h*aG + Q*aH + X*n + an*aI + aC*o + ao*aJ + Y*q + R*aK + K*k + ck>>(uint(aa)%64)
	aM = 16777216
	cm = cl + aM
	aN = 25
	cn = J*aA + h*k + Q*l + X*aB + an*n + aC*aD + bm*o + Y*aE + R*q + K*aF + cm>>(uint(aN)%64)
	co = cn + Z
	aO = 4227858432
	dR = cn - co&aO
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = u(dR)
	bs = base.I64_extend_i32_s(bC * F)
	bn = base.I64_extend_i32_s(bE * F)
	cp = base.I64_extend_i32_s(bB * F)
	cq = base.I64_extend_i32_s(bz*F)*aE + h*o + cp*q + bs*aF + bn*k + aL*aA + ao*l + Y*aB + R*n + K*aD
	cr = cq + Z
	cs = J*o + h*aI + cp*aJ + bs*q + bn*aK + aL*k + ao*aG + Y*l + R*aH + K*n + cr>>(uint(aa)%64)
	ct = cs + aM
	cu = J*aD + h*n + Q*o + bs*aE + q*bn + aL*aF + ao*k + Y*aA + R*l + K*aB + ct>>(uint(aN)%64)
	cv = cu + Z
	dS = cu - cv&aO
	*U(p.Add(a, v(u(c))+8)) = u(dS)
	bt = base.I64_extend_i32_s(bI)
	cw = J*k + h*aK + Q*aG + X*l + an*aH + aC*n + bm*aI + o*bt + R*aJ + K*q + co>>(uint(aa)%64)
	cx = cw + aM
	aP = 4261412864
	dT = cw - cx&aP
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = u(dT)
	cy = J*n + h*aH + Q*aI + X*o + bn*aJ + aL*q + ao*aK + Y*k + R*aG + K*l + cv>>(uint(aa)%64)
	cz = cy + aM
	dU = cy - cz&aP
	*U(p.Add(a, v(u(c))+12)) = u(dU)
	cA = base.I64_extend_i32_s(bK)
	cB = J*aF + h*q + Q*k + X*aA + an*l + aC*aB + bm*n + bt*aD + o*cA + K*aE + cx>>(uint(aN)%64)
	cC = cB + Z
	dV = cB - cC&aO
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = u(dV)
	cD = -67108864
	cE = cz>>(uint(aN)%64) + (cj - ck&cD)
	cF = cE + Z
	dW = cl - cm&aP + j(v(cF)>>(uint(aa)%64))
	*U(p.Add(a, v(u(c))+20)) = u(dW)
	dX = cE - cF&aO
	*U(p.Add(a, v(u(c))+16)) = u(dX)
	cG = J*q + h*aJ + Q*aK + X*k + an*aG + aC*l + bm*aH + bt*n + cA*aI + o*base.I64_extend_i32_s(bL) + cC>>(uint(aa)%64)
	cH = cG + aM
	dY = cG - cH&aP
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = u(dY)
	cI = cH>>(uint(aN)%64)*19 + (cq - cr&cD)
	cJ = cI + Z
	dZ = cs - ct&aP + j(v(cJ)>>(uint(aa)%64))
	*U(p.Add(a, v(u(c))+4)) = u(dZ)
	d0 = cI - cJ&aO
	*U(p.Add(a, u(c))) = u(d0)
	e = l2 + 40
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	L = base.I64_extend_i32_s(bN)
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	av = 1
	aQ = base.I64_extend_i32_s(bO << (uint(av) % 32))
	r = j(*I(p.Add(a, u(e))))
	s = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	S = base.I64_extend_i32_s(bP)
	t = j(*I(p.Add(a, v(u(b))+16)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ab = base.I64_extend_i32_s(bQ)
	bR = *I(p.Add(a, v(u(b))+12))
	aR = base.I64_extend_i32_s(bR << (uint(av) % 32))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ap = base.I64_extend_i32_s(bS)
	w = j(*I(p.Add(a, v(u(b))+8)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	aS = base.I64_extend_i32_s(bT)
	bU = *I(p.Add(a, v(u(b))+4))
	aT = base.I64_extend_i32_s(bU << (uint(av) % 32))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	bo = base.I64_extend_i32_s(bV)
	x = j(*I(p.Add(a, u(b))))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	G = 19
	ac = base.I64_extend_i32_s(bW * G)
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	aU = base.I64_extend_i32_s(bX << (uint(av) % 32))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	T = base.I64_extend_i32_s(bY * G)
	y = j(*I(p.Add(a, v(u(b))+32)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	N = base.I64_extend_i32_s(bZ * G)
	b0 = *I(p.Add(a, v(u(b))+28))
	aV = base.I64_extend_i32_s(b0 << (uint(av) % 32))
	aW = base.I64_extend_i32_s(bO)
	aX = base.I64_extend_i32_s(bR)
	aY = base.I64_extend_i32_s(bU)
	aq = base.I64_extend_i32_s(bV * G)
	aZ = base.I64_extend_i32_s(bX)
	a0 = base.I64_extend_i32_s(b0)
	a1 = base.I64_extend_i32_s(bT * G)
	cK = L*aR + r*t + S*w + ab*aT + ap*x + a1*aU + aq*y + ac*aV + T*s + N*aQ
	ad = 33554432
	cL = cK + ad
	ae = 26
	cM = L*t + r*aW + S*aX + ab*w + ap*aY + aS*x + aq*aZ + ac*y + T*a0 + N*s + cL>>(uint(ae)%64)
	a2 = 16777216
	cN = cM + a2
	a3 = 25
	cO = L*aQ + r*s + S*t + ab*aR + ap*w + aS*aT + bo*x + ac*aU + T*y + N*aV + cN>>(uint(a3)%64)
	cP = cO + ad
	a4 = 4227858432
	d1 = cO - cP&a4
	*U(p.Add(a, v(u(b))+24)) = u(d1)
	bu = base.I64_extend_i32_s(bQ * G)
	bp = base.I64_extend_i32_s(bS * G)
	cQ = base.I64_extend_i32_s(bP * G)
	cR = base.I64_extend_i32_s(bN*G)*aU + r*x + cQ*y + bu*aV + bp*s + a1*aQ + aq*t + ac*aR + T*w + N*aT
	cS = cR + ad
	cT = L*x + r*aY + cQ*aZ + bu*y + bp*a0 + a1*s + aq*aW + ac*t + T*aX + N*w + cS>>(uint(ae)%64)
	cU = cT + a2
	cV = L*aT + r*w + S*x + bu*aU + y*bp + a1*aV + aq*s + ac*aQ + T*t + N*aR + cU>>(uint(a3)%64)
	cW = cV + ad
	d2 = cV - cW&a4
	*U(p.Add(a, v(u(b))+8)) = u(d2)
	bv = base.I64_extend_i32_s(bW)
	cX = L*s + r*a0 + S*aW + ab*t + ap*aX + aS*w + bo*aY + x*bv + T*aZ + N*y + cP>>(uint(ae)%64)
	cY = cX + a2
	a5 = 4261412864
	d3 = cX - cY&a5
	*U(p.Add(a, v(u(b))+28)) = u(d3)
	cZ = L*w + r*aX + S*aY + ab*x + bp*aZ + a1*y + aq*a0 + ac*s + T*aW + N*t + cW>>(uint(ae)%64)
	c0 = cZ + a2
	d4 = cZ - c0&a5
	*U(p.Add(a, v(u(b))+12)) = u(d4)
	c1 = base.I64_extend_i32_s(bY)
	c2 = L*aV + r*y + S*s + ab*aQ + ap*t + aS*aR + bo*w + bv*aT + x*c1 + N*aU + cY>>(uint(a3)%64)
	c3 = c2 + ad
	d5 = c2 - c3&a4
	*U(p.Add(a, v(u(b))+32)) = u(d5)
	c4 = -67108864
	c5 = c0>>(uint(a3)%64) + (cK - cL&c4)
	c6 = c5 + ad
	d6 = cM - cN&a5 + j(v(c6)>>(uint(ae)%64))
	*U(p.Add(a, v(u(b))+20)) = u(d6)
	d7 = c5 - c6&a4
	*U(p.Add(a, v(u(b))+16)) = u(d7)
	c7 = L*y + r*aZ + S*a0 + ab*s + ap*aW + aS*t + bo*aX + bv*w + c1*aY + x*base.I64_extend_i32_s(bZ) + c3>>(uint(ae)%64)
	c8 = c7 + a2
	d8 = c7 - c8&a5
	*U(p.Add(a, v(u(b))+36)) = u(d8)
	c9 = c8>>(uint(a3)%64)*19 + (cR - cS&c4)
	da = c9 + ad
	d9 = cT - cU&a5 + j(v(da)>>(uint(ae)%64))
	*U(p.Add(a, v(u(b))+4)) = u(d9)
	ea = c9 - da&a4
	*U(p.Add(a, u(b))) = u(ea)
	b1 = 120
	d = l0 + b1
	f = l2 + 80
	g = l1 + b1
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	O = base.I64_extend_i32_s(b2)
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	aw = 1
	a6 = base.I64_extend_i32_s(b3 << (uint(aw) % 32))
	z = j(*I(p.Add(a, u(g))))
	A = j(*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	V = base.I64_extend_i32_s(b4)
	B = j(*I(p.Add(a, v(u(f))+16)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	af = base.I64_extend_i32_s(b5)
	b6 = *I(p.Add(a, v(u(f))+12))
	a7 = base.I64_extend_i32_s(b6 << (uint(aw) % 32))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ar = base.I64_extend_i32_s(b7)
	C = j(*I(p.Add(a, v(u(f))+8)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	a8 = base.I64_extend_i32_s(b8)
	b9 = *I(p.Add(a, v(u(f))+4))
	a9 = base.I64_extend_i32_s(b9 << (uint(aw) % 32))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	bq = base.I64_extend_i32_s(ca)
	D = j(*I(p.Add(a, u(f))))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	H = 19
	ag = base.I64_extend_i32_s(cb * H)
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	ba = base.I64_extend_i32_s(cc << (uint(aw) % 32))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	W = base.I64_extend_i32_s(cd * H)
	E = j(*I(p.Add(a, v(u(f))+32)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	P = base.I64_extend_i32_s(ce * H)
	cf = *I(p.Add(a, v(u(f))+28))
	bb = base.I64_extend_i32_s(cf << (uint(aw) % 32))
	bc = base.I64_extend_i32_s(b3)
	bd = base.I64_extend_i32_s(b6)
	be = base.I64_extend_i32_s(b9)
	as = base.I64_extend_i32_s(ca * H)
	bf = base.I64_extend_i32_s(cc)
	bg = base.I64_extend_i32_s(cf)
	bh = base.I64_extend_i32_s(b8 * H)
	db = O*a7 + z*B + V*C + af*a9 + ar*D + bh*ba + as*E + ag*bb + W*A + P*a6
	ah = 33554432
	dc = db + ah
	ai = 26
	dd = O*B + z*bc + V*bd + af*C + ar*be + a8*D + as*bf + ag*E + W*bg + P*A + dc>>(uint(ai)%64)
	bi = 16777216
	de = dd + bi
	bj = 25
	df = O*a6 + z*A + V*B + af*a7 + ar*C + a8*a9 + bq*D + ag*ba + W*E + P*bb + de>>(uint(bj)%64)
	dg = df + ah
	bk = 4227858432
	eb = df - dg&bk
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = u(eb)
	bw = base.I64_extend_i32_s(b5 * H)
	br = base.I64_extend_i32_s(b7 * H)
	dh = base.I64_extend_i32_s(b4 * H)
	di = base.I64_extend_i32_s(b2*H)*ba + z*D + dh*E + bw*bb + br*A + bh*a6 + as*B + ag*a7 + W*C + P*a9
	dj = di + ah
	dk = O*D + z*be + dh*bf + bw*E + br*bg + bh*A + as*bc + ag*B + W*bd + P*C + dj>>(uint(ai)%64)
	dl = dk + bi
	dm = O*a9 + z*C + V*D + bw*ba + E*br + bh*bb + as*A + ag*a6 + W*B + P*a7 + dl>>(uint(bj)%64)
	dn = dm + ah
	ec = dm - dn&bk
	*U(p.Add(a, v(u(d))+8)) = u(ec)
	bx = base.I64_extend_i32_s(cb)
	do = O*A + z*bg + V*bc + af*B + ar*bd + a8*C + bq*be + D*bx + W*bf + P*E + dg>>(uint(ai)%64)
	dp = do + bi
	bl = 4261412864
	ed = do - dp&bl
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = u(ed)
	dq = O*C + z*bd + V*be + af*D + br*bf + bh*E + as*bg + ag*A + W*bc + P*B + dn>>(uint(ai)%64)
	dr = dq + bi
	ee = dq - dr&bl
	*U(p.Add(a, v(u(d))+12)) = u(ee)
	ds = base.I64_extend_i32_s(cd)
	dt = O*bb + z*E + V*A + af*a6 + ar*B + a8*a7 + bq*C + bx*a9 + D*ds + P*ba + dp>>(uint(bj)%64)
	du = dt + ah
	ef = dt - du&bk
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = u(ef)
	dv = -67108864
	dw = dr>>(uint(bj)%64) + (db - dc&dv)
	dx = dw + ah
	eg = dd - de&bl + j(v(dx)>>(uint(ai)%64))
	*U(p.Add(a, v(u(d))+20)) = u(eg)
	eh = dw - dx&bk
	*U(p.Add(a, v(u(d))+16)) = u(eh)
	dy = O*E + z*bf + V*bg + af*A + ar*bc + a8*B + bq*bd + bx*C + ds*be + D*base.I64_extend_i32_s(ce) + du>>(uint(ai)%64)
	dz = dy + bi
	ei = dy - dz&bl
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = u(ei)
	dA = dz>>(uint(bj)%64)*19 + (di - dj&dv)
	dB = dA + ah
	ej = dk - dl&bl + j(v(dB)>>(uint(ai)%64))
	*U(p.Add(a, v(u(d))+4)) = u(ej)
	ek = dA - dB&bk
	*U(p.Add(a, u(d))) = u(ek)
	ax = 0
	for {
		if ax == 40 {
			break
		}
		cg = l1 + 80 + ax
		dH = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
		dI = *I(p.Add(a, u(cg)))
		*I(p.Add(a, base.MemoryEA(m, v(u(at+ax)), 0, 4))) = dH + dI
		ax = ax + 4
		continue
		break
	}
	al = 0
	for {
		if al == 40 {
			break
		}
		dJ = *I(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 4)))
		dK = *I(p.Add(a, base.MemoryEA(m, v(u(b+al)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+al)), 0, 4))) = dJ - dK
		al = al + 4
		continue
		break
	}
	ay = 0
	for {
		if ay == 40 {
			break
		}
		ch = b + ay
		dL = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
		dM = *I(p.Add(a, base.MemoryEA(m, v(u(c+ay)), 0, 4)))
		*I(p.Add(a, u(ch))) = dL + dM
		ay = ay + 4
		continue
		break
	}
	am = 0
	for {
		if am == 40 {
			break
		}
		dN = *I(p.Add(a, base.MemoryEA(m, v(u(d+am)), 0, 4)))
		dO = *I(p.Add(a, base.MemoryEA(m, v(u(at+am)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+am)), 0, 4))) = dN + dO
		am = am + 4
		continue
		break
	}
	az = 0
	for {
		if az == 40 {
			break
		}
		ci = d + az
		dP = *I(p.Add(a, base.MemoryEA(m, v(u(at+az)), 0, 4)))
		dQ = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
		*I(p.Add(a, u(ci))) = dP - dQ
		az = az + 4
		continue
		break
	}
	m.G0 = at + 48
	return
}
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, e, o, f, q, r, s, t, w, x, y, z, A, h, d i
	var g, j, C, D, E, k, F, l i
	n = m.G0
	c = n - 224
	m.G0 = c
	e = Fn2612(m, l0, 1067314, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	l = 0
c:
	m.G0 = c + 224
	return l
b:
	f = 0
	q = Fn2624(m, l2, 32, c+160, f, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2603(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if q == 0 {
		k = f
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))))
	w = t & 248
	*B(p.Add(a, v(u(c))+160)) = b(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 191, 1))))
	y = x&63 | 64
	*B(p.Add(a, v(u(c))+191)) = b(y)
	Fn2167(m, c, c+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = m.G0
	h = 144
	d = A - h
	m.G0 = d
	g = d + 96
	Fn2175(m, g, c+80)
	a = m.M
	j = d + 48
	Fn2176(m, j, c, g)
	a = m.M
	Fn2176(m, d, c+40, g)
	a = m.M
	Fn2177(m, l1, d)
	a = m.M
	C = Fn2178(m, j)
	a = m.M
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	E = C<<7 ^ D
	*B(p.Add(a, v(u(l1))+31)) = b(E)
	m.G0 = d + h
	k = 1
d:
	Fn3737(m, c+160, 64)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		l = k
		goto c
	}
a:
	return 0
}
func Fn2219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, g, o, q, b, c, d, h, r, s, t, w i
	var e, x, l j
	f = 0
	n = m.G0
	g = n - 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = f - o&1
	q = *I(p.Add(a, v(u(g))+12))
	b = f
	e = 0
	for {
		if b != 56 {
			x = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4))))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
			l = e + x + base.I64_extend_i32_u(w&q)
			*U(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = u(l)
			b = b + 4
			e = j(v(l) >> 32)
			continue
		}
		break
		break
	}
	c = 0
	for {
		if c == 52 {
			break
		}
		d = l0 + c
		h = 4
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		*I(p.Add(a, u(d))) = r<<31 | i(u(s)>>1)
		c = c + h
		continue
		break
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	*I(p.Add(a, v(u(l0))+52)) = base.I32_wrap_i64(e)<<31 | i(u(t)>>1)
	return
}
func Fn2687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, d, j, c, e, k, f, l, n, o, q, r, s, t, g i
	_ = s
	h = m.G0
	b = h - 16
	m.G0 = b
	d = Fn2811(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if d < 0 {
		g = 0
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	e = l0 + 32
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4)))
	f = l0 + 48
	if k == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(c))+252))
	Fn4076(m, l2, l1, l3, c, e, f, b+12, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, v(u(b))+12))
	s = Fn2812(m, l0, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
c:
	m.G0 = b + 16
	return g
a:
	return 0
d:
	o = *I(p.Add(a, v(u(c))+248))
	Fn4074(m, l2, l1, l3, c, e, f, b+12, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2814(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, f, e, o, d, g, q, r, s, t, h, w, x, k, c i
	var l j
	n = m.G0
	b = n - 64
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = b + 64
	return c
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if 0 < e {
		c = e
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	if o == 0 {
		c = e
		goto a
	}
	d = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(d))+8)) = b + 12
	*I(p.Add(a, v(u(d))+4)) = 2
	*I(p.Add(a, u(d))) = 293991
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = l
	g = -1
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	s = Fn2909(m, q, r, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 1 {
		c = g
		goto a
	}
	h = l0 + 88
	w = Fn3822(m, b+16, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = g
		goto a
	}
	k = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = k
	c = k
	goto a
b:
	return 0
}
func Fn3219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, d, n, e, f, o, b, q, r, g, s, t, w, h i
	var x, y, z, A, B, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	k = Fn3247(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 408 {
		goto c
	}
	d = Fn3130(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = -1
	if d == 0 {
		b = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if f == 0 {
		b = e
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	b = o
b:
	if -1 < b {
		goto d
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 529188, 1822, 133196)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 163, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z != 1 {
		j = 0
		goto e
	}
	*I(p.Add(a, v(u(l2))+24)) = 0
	*I(p.Add(a, v(u(l2))+20)) = b
	A = Fn3145(m, l0, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = A
e:
	return j
c:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 529188, 1828, 133196)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 224, h, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, d, b, g, h, j, k, f, l, n, o, q i
	e = l0 + 32
	c = l1
	d = l2
	b = l3
	for {
		if u(b) < 1073741824 {
			break
		}
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		h = *I(p.Add(a, v(u(l0))+100))
		j = *I(p.Add(a, v(u(l0))+100))
		k = *I(p.Add(a, v(u(l0))+8))
		Fn3631(m, d, c, 8, 1073741824, g, h+128, j+256, e, k)
		a = m.M
		f = 1073741824
		c = c + f
		d = d + f
		b = b + -1073741824
		continue
		break
	}
	if b == 0 {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		n = *I(p.Add(a, v(u(l0))+100))
		o = *I(p.Add(a, v(u(l0))+100))
		q = *I(p.Add(a, v(u(l0))+8))
		Fn3631(m, d, c, 8, b, l, n+128, o+256, e, q)
		a = m.M
	}
	return 1
}
func Fn3860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, c, j, d, k, l, n, e, o, q, r, s i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == l3 {
		goto c
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 523578, 1421, 313324)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 129, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l2
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+12))
	if u(l2) <= u(k) {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 523578, 1428, 313324)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 116, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
b:
	return 1
d:
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, d, l1, l2)
e:
	if l3 != 4 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+12))
	if u(q) <= u(l2) {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+l2)), 0, 1))) = b(s)
	goto b
}
func Fn3926(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, k, l, n, o, q, r, s, t, w, e, c, d, f i
	var x, y, z, A i
	if l0 == 0 {
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	h = g | 2
	*B(p.Add(a, v(u(l0))+36)) = b(h)
	j = *I(p.Add(a, v(u(l0))+20))
	Fn3734(m, j, 529502, 295)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	Fn4796(m, l, 1128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+8))
	Fn4796(m, o, 1129)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+12))
	Fn4029(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+16))
	Fn4029(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	c = e
	d = e
c:
	f = *I(p.Add(a, v(u(l0))+24))
	x = *I(p.Add(a, v(u(l0))+28))
	if u(x) <= u(d) {
		goto d
	}
	Fn3924(m, f+c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = c + 20
	d = d + 1
	goto c
b:
	return
a:
	return
d:
	Fn3734(m, f, 529502, 305)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn3734(m, l0, 529502, 306)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, e, f, j, k, c, l, g, n, o, q, r, s, t, w i
	var x, y, z, A, C, D, E, F, G, H, b i
	_ = s
	if l0 == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	d = 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if h&d == 0 {
		b = d
		goto b
	}
d:
	e = 1
	f = Fn3952(m, l0, e, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f < 1 {
		goto c
	}
	if f != 1 {
		b = e
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn3934(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	o = Fn9558(m, n)
	a = m.M
	if base.B2i32(o == g) == 0 {
		b = g
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	r = *I(p.Add(a, v(u(c))+16))
	s = Fn9562(m, r)
	a = m.M
	if q&2 != 0 {
		b = 1
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+40))
	w = Fn2757(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+40))
	z = Fn2874(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+40))
	D = Fn2371(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+40))
	G = Fn4835(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = base.B2i32(w+z+D+G == 4)
b:
	return b
c:
	return 0
a:
	return 0
}
func Fn4128(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, h, j, l, d, n, o, q, r, s, b i
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17638412, 4)))
	if c == e {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638416, 4))) = l0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	g = 0
	h = *I(p.Add(a, k[1]))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4))) = g
	j = *I(p.Add(a, k[1]))
	Fn3459(m, j, 1199)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, k[1]))
	if -1 < l0 {
		goto c
	}
	Fn3453(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, k[2]))
	Fn4796(m, o, 1200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, k[3]))
	Fn4029(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
	*I(p.Add(a, k[2])) = b
	*I(p.Add(a, k[1])) = b
	*I(p.Add(a, k[3])) = b
	return
b:
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = f
	goto b
	goto b
}
func Fn4156(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, O, h, k, E, P, l, n, o, q, Q, R, r, s, F, c i
	var t, d, w, G, H, S, x, y, z, J, e, A, f, C, K, L i
	var T, D, U, g, V, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = *I(p.Add(a, u(l0)))
	switch O {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
		N = 0
	}
h:
	return N
a:
	V = *I(p.Add(a, u(l0)))
	N = V<<30 | g&1073741823
	goto h
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = U
	goto a
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	z = 0
	if y == z {
		D = z
		goto b
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if J == 0 {
		D = z
		goto b
	}
	e = 0
	A = y + 1
	f = J
	C = 256
i:
	if f&255 == 0 {
		goto j
	}
	K = (i(u(f)>>2) ^ f) & 15
	L = C | base.I32_extend8_s(f)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	e = i(j(e<<(uint(K)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(e))>>(uint(base.I64_extend_i32_u(32-K))%64))))) ^ L*L
	A = A + 1
	f = T
	C = C + 256
	goto i
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = 0
	if r == s {
		x = s
		goto c
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if F == 0 {
		x = s
		goto c
	}
	c = 0
	t = r + 1
	d = F
	w = 256
k:
	if d&255 == 0 {
		goto l
	}
	G = (i(u(d)>>2) ^ d) & 15
	H = w | base.I32_extend8_s(d)
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	c = i(j(c<<(uint(G)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(c))>>(uint(base.I64_extend_i32_u(32-G))%64))))) ^ H*H
	t = t + 1
	d = S
	w = w + 256
	goto k
d:
	h = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h < k {
		goto m
	}
	E = h
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = P
	n = h
	o = k << 20
	q = E
o:
	Q = base.I32_rem_u_s(n, i(24))
	if q == 0 {
		g = o
		goto a
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	l = l + 1
	n = n + 3
	o = i(j(R<<(uint(Q)%32)) ^ j(o))
	q = q + -1
	goto o
m:
	E = k
	goto n
p:
	g = x
	goto a
c:
	goto p
l:
	x = i(u(c)>>16) ^ c
	goto c
q:
	g = D
	goto a
b:
	goto q
j:
	D = i(u(e)>>16) ^ e
	goto b
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, j, h, c, e, f, d, k, l, n, o, g, q i
	b = Fn3731(m, 36, 526336, 25)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	h = 12288
	if u(l3) < u(h) {
		goto c
	}
	c = h
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	if l1 != 0 {
		goto e
	}
	e = 48
f:
	if u(e) < u(l2) {
		goto g
	}
	f = e
h:
	if u(f) < u(c) {
		goto i
	}
	d = c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = d
	if l1 == 0 {
		goto k
	}
	k = Fn3740(m, d, 526336, 38)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = k
l:
	*I(p.Add(a, u(b))) = g
	if g == 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+12)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l0
	return b
b:
	return 0
a:
	return 0
c:
	c = l3
	goto d
e:
	e = 16
	goto f
g:
	f = l2
	goto h
i:
	d = f
	goto j
k:
	n = Fn3731(m, d, 526336, 40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = n
	goto l
m:
	Fn3734(m, b, 526336, 50)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, c, b, n, f, g, o, q, r, s, t, w, x, h i
	var y, z, d i
	var A, B j
	e = 0
	k = Fn4684(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto c
	}
	g = Fn1368(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	if g == 0 {
		d = e
		goto b
	}
c:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = B
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = q
	r = *I(p.Add(a, v(u(b))+44))
	if r == 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(c))+44))
	Fn3734(m, s, 527191, 105)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+44))
	x = *I(p.Add(a, v(u(b))+48))
	h = Fn3750(m, w, x, 527191, 106)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = h
	if h == 0 {
		d = e
		goto b
	}
	z = *I(p.Add(a, v(u(b))+48))
	*I(p.Add(a, v(u(c))+48)) = z
d:
	d = 1
b:
	return d
a:
	return 0
}
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, f, j, c, r, k, g, s, l, t, w, x, y, n, z i
	var A, o, q, C, D, e i
	d = 0
	h = 8
	f = base.I32_rem_s(l2, h)
	j = base.I32_div_s(l2+7, h)
	if l2 < d {
		e = d
		goto a
	}
	if u(l3<<3) < u(l2) {
		e = d
		goto a
	}
	c = Fn5044(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if c == 0 {
		e = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if k != 0 {
		l = k
		goto d
	}
	g = Fn1156(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = g
	if g == 0 {
		goto c
	}
	l = g
d:
	t = Fn1099(m, l, l1, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		goto c
	}
	if f < 1 {
		goto e
	}
	x = *I(p.Add(a, v(u(c))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	n = y + j + -1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	A = z & (i(-256) >> (uint(f) % 32))
	*B(p.Add(a, u(n))) = b(A)
e:
	o = *I(p.Add(a, v(u(c))+4))
	q = 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	*I(p.Add(a, v(u(o))+12)) = (q-f)&7 | C&-16 | q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	return 1
a:
	return e
b:
	return 0
c:
	Fn5045(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = 0
	goto a
}
func Fn5209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, y, z, l, n, A, o, f, B, q, r, s, t, b i
	var c, C, w, g, D, E, F, d, G, x, H, J, K, h i
	e = 0
	if l1 == e {
		h = e
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if k == 0 {
		goto b
	}
	y = Fn1076(m, j, k)
	a = m.M
	if y == 0 {
		goto b
	}
	return 30
d:
	return 31
a:
	return h
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if z == 0 {
		goto f
	}
	l = l0 + 4
	n = *I(p.Add(a, v(u(l1))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = 256
	f = A & o
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if f == B&o {
		goto g
	}
	if f != 0 {
		goto h
	}
	q = 1
i:
	t = q
j:
	if t != 0 {
		goto d
	}
f:
	b = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		h = e
		goto a
	}
	c = 0
k:
	if b != 0 {
		goto l
	}
	w = -1
m:
	if w <= c {
		goto e
	}
	g = 0
	if b == g {
		d = g
		goto c
	}
	if c < 0 {
		d = g
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if D <= c {
		d = 0
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+c<<2)), 0, 4)))
	d = F
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if G != 4 {
		c = c + 1
		goto k
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if x == 0 {
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	J = Fn5335(m, x, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto n
	}
	if J != 0 {
		goto d
	}
e:
	h = 0
	goto a
g:
	r = Fn1076(m, l, n)
	a = m.M
	if f != 0 {
		goto o
	}
	s = r
p:
	t = s
	goto j
h:
	q = -1
	goto i
o:
	s = 0 - r
	goto p
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = C
	goto m
n:
	return 0
}
func Fn5290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e, f, b, g, a, h, j, k, c, l, n, o, q, r, s, d i
	var t, u i
	if l2 != 0 {
		goto b
	}
	Fn2571(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531962, 49, 899446)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 34, 107, b, b)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	a = Fn1159(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531962, 53, 899446)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 34, 524301, c, c)
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
c:
	n = Fn9478(m, l2)
	o = Fn1068(m, a, l2, n)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		return a
	}
	Fn2571(m)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531962, 57, 899446)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 34, 524301, d, d)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn1160(m, a)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
}
func Fn5344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, G, H, J, K, L, N, n, e, f, o, q, r, s, t, g i
	var w, x, O, P, b, y, Q, R, h, j, k, z, A, C, D, E i
	var l, c, F i
	_, _ = G, J
	if l0 == l1 {
		return 0
	}
	d = 0
	G = Fn5205(m, l0, -1, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	J = Fn5205(m, l1, -1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 134, 1))))
	if L&16 != 0 {
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 134, 1))))
	if N&16 != 0 {
		goto a
	}
	n = 180
	e = l0 + n
	f = l1 + n
	o = 20
e:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if q != r {
		goto f
	}
	s = 1
	t = o + -1
	if t != 0 {
		e = e + s
		f = f + s
		o = t
		goto e
	}
	g = 0
g:
	if g == 0 {
		goto a
	}
	w = -1
	if w < g {
		goto h
	}
	x = w
i:
	return x
c:
	return 0
a:
	O = *I(p.Add(a, v(u(l0))+68))
	if O != 0 {
		c = d
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if P != 0 {
		c = d
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+64))
	y = *I(p.Add(a, v(u(l1))+64))
	if y <= b {
		goto j
	}
	return -1
f:
	g = q - r
	goto g
h:
	x = 1
	goto i
b:
	F = 0
	return base.B2i32(F < c) - base.B2i32(c < F)
j:
	if !(b <= y) {
		return 1
	}
	Q = *I(p.Add(a, v(u(l0))+60))
	R = *I(p.Add(a, v(u(l1))+60))
	h = 0
	if b == h {
		l = h
		goto d
	}
	j = Q
	k = R
	z = b
k:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if A != C {
		goto l
	}
	D = 1
	E = z + -1
	if E != 0 {
		j = j + D
		k = k + D
		z = E
		goto k
	}
	l = h
d:
	c = l
	goto b
l:
	l = A - C
	goto d
}
func Fn5391(m *base.Module, l0 int32) {
	a := m.M
	var f, g, j, b, c, k, h, e, l, n, o, d, q, r, s, t i
	var w, x, y, z, A, B, C, D i
	_, _ = j, q
	if l0 == 0 {
		goto b
	}
	f = 1
	g = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), base.Ui32(f)))
	if g != f {
		goto d
	}
	j = base.AtomicFence(m)
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = 0
f:
	if b != 0 {
		goto g
	}
	h = -1
h:
	if h <= c {
		goto i
	}
	e = 0
	if b == e {
		d = e
		goto c
	}
	if c < 0 {
		d = e
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l <= c {
		d = 0
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+c<<2)), 0, 4)))
	d = o
c:
	q = Fn5382(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn5378(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = c + 1
	goto f
b:
	return
d:
	if 1 < g {
		goto b
	}
	goto e
i:
	Fn4778(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	Fn4796(m, w, 1634)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn3576(m, 4, l0, l0+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn5522(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn4029(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn3734(m, l0, 521849, 253)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = k
	goto h
a:
	return
}
func Fn5858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, aJ, aK, aL, d, ag, r, e, f, g, s, t, N, w, O, x i
	var P, ah, Q, R, h, o, S, aM, aN, ai, aO, aP, aQ, T, aR, aj i
	var aS, ak, al, y, z, A, C, D, am, E, an, ao, ap, aq, k, U i
	var j, V, aT, aU, aV, aW, aX, W, X, Y, Z, aY, ar, as, F, G i
	var H, J, K, at, au, L, av, aw, ax, ay, l, aa, c, ab, aZ, a0 i
	var a1, a2, a3, ac, ad, ae, n, af, a4, a5, a6, a7, a8, az, a9, aA i
	var ba, aB, aC, q, aD, aE, aF, bb, aG, bc, bd, aH, be, aI i
	b = l0 + 128
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = b
	aJ = *I(p.Add(a, v(u(l0))+56))
	if 1 < u(aJ+-1) {
		goto d
	}
	aK = i(*B(p.Add(a, v(u(l0))+80)))
	if aK&2 != 0 {
		goto d
	}
	aL = Fn2638(m, l1, l2<<3, b)
	a = m.M
	aE = aL
	aF = 794
f:
	*I(p.Add(a, v(u(l0))+48)) = aF
	bb = *I(p.Add(a, v(u(l0))+56))
	if bb == 2 {
		goto g
	}
	aG = 0
h:
	*I(p.Add(a, v(u(l0))+52)) = aG
	if -1 < aE {
		aI = 1
		goto i
	}
	Fn2571(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	Fn2573(m, 521181, 121, 26616)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	aH = 0
	Fn2574(m, 57, 101, aH, aH)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	aI = 0
i:
	return aI
d:
	d = l2 << 3
	ag = -1
	if l1 == 0 {
		q = ag
		goto a
	}
	if b == 0 {
		q = ag
		goto a
	}
	if d == 128 {
		goto c
	}
	if d == 256 {
		goto c
	}
	if d == 192 {
		goto c
	}
	aD = -2
j:
	aE = aD
	aF = 793
	goto f
a:
	aD = q
	goto j
c:
	if d != 128 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 10
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 24
	f = 65280
	g = 8
	s = r<<(uint(e)%32) | r&f<<(uint(g)%32) | (i(u(r)>>(uint(g)%32))&f | i(u(r)>>(uint(e)%32)))
	*I(p.Add(a, u(b))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = t<<(uint(e)%32) | t&f<<(uint(g)%32) | (i(u(t)>>(uint(g)%32))&f | i(u(t)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+4)) = N
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = w<<(uint(e)%32) | w&f<<(uint(g)%32) | (i(u(w)>>(uint(g)%32))&f | i(u(w)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+8)) = O
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = x<<(uint(e)%32) | x&f<<(uint(g)%32) | (i(u(x)>>(uint(g)%32))&f | i(u(x)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+12)) = P
	if d != 128 {
		goto l
	}
	ah = s
	Q = 9479440
	R = -160
m:
	h = b + R
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h+172)), 0, 4)))
	S = 1020
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&S)), 9475347, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&S)), 9476370, 1))))
	ai = 16
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9477393, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&S)), 9478416, 1))))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = aM<<24 ^ ah ^ aN<<(uint(ai)%32) ^ aO<<8 ^ aP ^ aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(h+176)), 0, 4))) = T
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(h+164)), 0, 4)))
	aj = aR ^ T
	*I(p.Add(a, base.MemoryEA(m, v(u(h+180)), 0, 4))) = aj
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(h+168)), 0, 4)))
	ak = aS ^ aj
	*I(p.Add(a, base.MemoryEA(m, v(u(h+184)), 0, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(h+188)), 0, 4))) = ak ^ o
	al = R + ai
	if al != 0 {
		ah = T
		Q = Q + 4
		R = al
		goto m
	}
n:
	q = 0
	goto a
k:
	if d == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 12
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 14
	goto e
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = 24
	A = 65280
	C = 8
	*I(p.Add(a, v(u(b))+16)) = y<<(uint(z)%32) | y&A<<(uint(C)%32) | (i(u(y)>>(uint(C)%32))&A | i(u(y)>>(uint(z)%32)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	am = D<<(uint(z)%32) | D&A<<(uint(C)%32) | (i(u(D)>>(uint(C)%32))&A | i(u(D)>>(uint(z)%32)))
	*I(p.Add(a, v(u(b))+20)) = am
	if d != 192 {
		goto o
	}
	E = -168
	an = s
	ao = P
	ap = N
	aq = O
	k = am
	U = 9479440
p:
	j = b + E
	V = 1020
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>14)&V)), 9475347, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>6)&V)), 9476370, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(k&255<<2)), 9477393, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>22)&V)), 9478416, 1))))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = aT<<24 ^ an ^ aU<<16 ^ aV<<8 ^ aW ^ aX
	*I(p.Add(a, base.MemoryEA(m, v(u(j+192)), 0, 4))) = W
	X = ap ^ W
	*I(p.Add(a, base.MemoryEA(m, v(u(j+196)), 0, 4))) = X
	Y = aq ^ X
	*I(p.Add(a, base.MemoryEA(m, v(u(j+200)), 0, 4))) = Y
	Z = ao ^ Y
	*I(p.Add(a, base.MemoryEA(m, v(u(j+204)), 0, 4))) = Z
	if E == 0 {
		goto n
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(j+184)), 0, 4)))
	ar = aY ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(j+208)), 0, 4))) = ar
	as = ar ^ k
	*I(p.Add(a, base.MemoryEA(m, v(u(j+212)), 0, 4))) = as
	E = E + 24
	an = W
	ao = Z
	ap = X
	aq = Y
	k = as
	U = U + 4
	goto p
o:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	G = 24
	H = 65280
	J = 8
	*I(p.Add(a, v(u(b))+24)) = F<<(uint(G)%32) | F&H<<(uint(J)%32) | (i(u(F)>>(uint(J)%32))&H | i(u(F)>>(uint(G)%32)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	at = K<<(uint(G)%32) | K&H<<(uint(J)%32) | (i(u(K)>>(uint(J)%32))&H | i(u(K)>>(uint(G)%32)))
	*I(p.Add(a, v(u(b))+28)) = at
	au = 0
	if d != 256 {
		q = au
		goto a
	}
	L = -192
	av = s
	aw = P
	ax = N
	ay = O
	l = at
	aa = 9479440
q:
	c = b + L
	ab = 1020
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>14)&ab)), 9475347, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>6)&ab)), 9476370, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255<<2)), 9477393, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>22)&ab)), 9478416, 1))))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = aZ<<24 ^ av ^ a0<<16 ^ a1<<8 ^ a2 ^ a3
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = ac
	ad = ax ^ ac
	*I(p.Add(a, base.MemoryEA(m, v(u(c+228)), 0, 4))) = ad
	ae = ay ^ ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = ae
	n = aw ^ ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+236)), 0, 4))) = n
	if L == 0 {
		q = au
		goto a
	}
	af = 1020
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&af)), 9475347, 1))))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&af)), 9476370, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&af)), 9477393, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9478416, 1))))
	az = a4<<24 ^ a5 ^ a6<<16 ^ a7<<8 ^ a8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = az
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c+212)), 0, 4)))
	aA = a9 ^ az
	*I(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 4))) = aA
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4)))
	aB = ba ^ aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 4))) = aB
	aC = aB ^ l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 4))) = aC
	L = L + 32
	av = ac
	aw = n
	ax = ad
	ay = ae
	l = aC
	aa = aa + 4
	goto q
g:
	aG = 795
	goto h
b:
	return 0
}
func Fn7100(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, B, c, C, D, E, F, G, r, H, l, J, b, K, L, N i
	var O, e, s, n, g, P, h, t, w, j, x, y, Q, z, R, A i
	var k, o, q, S, T, U, f i
	d = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	C = Fn7097(m, l0, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		f = d
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if E == 0 {
		f = d
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if F == 0 {
		f = d
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+64))
	if G == 0 {
		f = d
		goto b
	}
	r = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	l = Fn1416(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l == 0 {
		q = r
		goto e
	}
	b = Fn1365(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		q = r
		goto e
	}
	L = *I(p.Add(a, v(u(l0))+68))
	N = Fn3312(m, l, l0, L, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto g
	}
	e = *I(p.Add(a, v(u(l0))+64))
	if b == 0 {
		goto h
	}
	if e != 0 {
		goto i
	}
h:
	if b != 0 {
		goto j
	}
	s = base.B2i32(e != 0)
k:
	o = s
f:
	*I(p.Add(a, v(u(c))+12)) = base.B2i32(o == 0)
g:
	q = b
e:
	Fn1363(m, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn1420(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(c))+12))
	f = U
b:
	m.G0 = c + 16
	return f
a:
	return 0
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if n != 0 {
		goto l
	}
	g = 1
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if n != P {
		k = g
		goto c
	}
	h = *I(p.Add(a, v(u(b))+4))
	t = *I(p.Add(a, v(u(e))+4))
	if t < h {
		k = g
		goto c
	}
	if n != 0 {
		goto n
	}
	w = -1
o:
	if h < t {
		goto d
	}
	j = h<<2 + -4
	x = h + 1
p:
	y = x + -1
	if 1 <= y {
		goto q
	}
	o = 0
	goto f
j:
	s = -1
	goto k
l:
	g = -1
	goto m
c:
	o = k
	goto f
n:
	w = 1
	goto o
d:
	k = w
	goto c
q:
	Q = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Q+j)), 0, 4)))
	R = *I(p.Add(a, u(e)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(R+j)), 0, 4)))
	if u(A) < u(z) {
		k = g
		goto c
	}
	if u(A) <= u(z) {
		j = j + -4
		x = y
		goto p
	}
	goto d
	goto d
}
func Fn7253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, d, g, h, e, j, k, l, a i
	c = 0
	f = m.G0
	d = f - 16
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	if l1&131 == 0 {
		a = c
		goto a
	}
	if l0 == 0 {
		a = c
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if l1&128 == 0 {
		goto d
	}
	h = *I(p.Add(b, v(u(l0))+4))
	e = Fn7240(m, l0+52, d+12, l2, g&61440, h)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if l1&3 != 0 {
		goto e
	}
	a = e
a:
	m.G0 = d + 16
	return a
c:
	k = Fn4562(m, l0, l2, l1&1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	a = base.B2i32(k != 0)
	goto a
e:
	if e == 0 {
		a = c
		goto a
	}
	goto c
d:
	if l1&3 != 0 {
		goto c
	}
	a = 1
	goto a
b:
	return 0
}
func Fn7309(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, q, e, r, s, t, w, c, d, x, f i
	var g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn7310(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		h = 0
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = Fn2622(m, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	e = 8
	r = Fn5715(m, b+e, l0+e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
c:
	Fn7311(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
b:
	return h
a:
	return 0
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = w
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = x
	if c == 0 {
		goto e
	}
	f = 36
	base.MemoryCopy(m, b+f, l0+f, c)
e:
	if d == 0 {
		goto f
	}
	g = 708
	base.MemoryCopy(m, b+g, l0+g, d)
f:
	h = b
	goto b
}
func Fn7393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, g, y, h, c, e, z, A, C, D, E, o, F, G, H, J i
	var K, q, L, N, r, O, j, f, l, P, Q, s, t, R, k, w i
	var S, n, d i
	x = l1
	g = 0
	y = m.G0
	h = y - 16
	m.G0 = h
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 15, 1))) = b(x)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, u(c)))
	A = Fn2614(m, e, z, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 0 {
		d = g
		goto a
	}
	D = Fn2615(m, e, h+15, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		d = g
		goto a
	}
	o = c + 20
	F = *I(p.Add(a, v(u(l0))+132))
	G = Fn2615(m, e, o, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		d = g
		goto a
	}
	if l2 == 0 {
		goto d
	}
	J = Fn2615(m, e, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		d = g
		goto a
	}
d:
	q = 0
	L = Fn2616(m, e, c+242, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		d = q
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	O = *I(p.Add(a, v(u(l0))+132))
	j = r
	f = O + o + -1
	l = 0
e:
	if j == 0 {
		goto f
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+241+j)), 0, 1))))
	s = P + l&255 + Q
	*B(p.Add(a, u(f))) = b(s)
	t = -1
	j = j + t
	f = f + t
	l = i(u(s) >> 8)
	goto e
a:
	m.G0 = h + 16
	return d
b:
	return 0
g:
	d = 1
	goto a
f:
	if l&255 == 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+132))
	k = 0
h:
	if r-R == k {
		goto c
	}
	w = f + k
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	n = S + 1
	*B(p.Add(a, u(w))) = b(n)
	if n&255 != n {
		k = k + -1
		goto h
	}
c:
	goto g
}
func Fn7611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, d, e, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4)))
	switch l1 + -1 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	}
	if c != 2 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = g & -29
b:
	*I(p.Add(a, v(u(l0))+268)) = l1
	e = 1
	n = d&252 | l2 | l3<<(uint(e)%32)
	*B(p.Add(a, v(u(l0))+272)) = b(n)
	return e
a:
	return 0
f:
	if c != 3 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = l&-25 | 8
	goto b
e:
	if c != 3 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = k & -25
	goto b
d:
	if c != 2 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = j&-29 | 12
	goto b
c:
	if c != 2 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	d = h&-29 | 20
	goto b
}
func Fn8008(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var g, b, h, k, l, c, n, o i
	var e, d, f, q j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if h != 0 {
		goto c
	}
	Fn8001(m, 63, 482127)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = 6442450944000059713
	if l2 < e {
		goto f
	}
	d = e
g:
	f = base.I64_div_s(d, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	q = f*3294967296 + d
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(q)
	l = *I(p.Add(a, u(l1)))
	c = Fn9520(m, l0, l, b)
	a = m.M
	if c == 0 {
		goto b
	}
	if c == 73 {
		goto b
	}
	Fn8001(m, c, 476647)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
f:
	d = l2
	goto g
e:
	return
}
func Fn8144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q i
	var b, r j
	_ = o
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686480
	d = Fn8421(m, l0+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = 0
	*I(p.Add(a, u(l0))) = 9686584
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = f
	Fn43919(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < k {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+32))
	n = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, l, n&2147483647)
	a = m.M
c:
	*I(p.Add(a, u(l0))) = 9686480
	o = Fn8423(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn8383(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, k, l, n, o, q, c, r, s i
	var t j
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9689368
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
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
	if d == q {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+8))
	r = Fn9272(m, c)
	a = m.M
	if r == 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
c:
	return l0
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
e:
	return 0
}
func Fn8732(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c j
	var f, g, b, h, k, l, n, d, e, s, t, o, q, w, x, y i
	var r, z, A i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(c) < 4294967296 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = base.I32_wrap_i64(j(v(c) >> 32))
	h = g + b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(h) <= u(k) {
		o = f
		q = g
		goto c
	}
	l = k << 1
	n = h + 992
	if u(n) < u(l) {
		goto d
	}
	d = n
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, f, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(l1))+4))
	o = e
	q = t
c:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, o+q, base.I32_wrap_i64(c), b)
g:
	w = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = w + b
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	y = i(*H(p.Add(a, v(u(l0))+5)))
	r = 26
	Fn8730(m, x, l1, y<<(uint(r)%32)>>(uint(r)%32), 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
f:
	Fn9185(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l
	goto e
a:
	return
}
func Fn8734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, f, w, g, h, b, k, l, n, o, c, d, x, y, q i
	var r, z, A i
	var e j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = i(*H(p.Add(a, v(u(l0))+5)))
	f = 26
	Fn8730(m, s, l1, t<<(uint(f)%32)>>(uint(f)%32), 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	if v(e) < 4294967296 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = base.I32_wrap_i64(j(v(e) >> 32))
	k = h + b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(k) <= u(l) {
		q = g
		r = h
		goto c
	}
	n = l << 1
	o = k + 992
	if u(o) < u(n) {
		goto d
	}
	c = o
e:
	*I(p.Add(a, v(u(l1))+8)) = c
	d = Fn9061(m, g, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = d
	if d == 0 {
		goto f
	}
	y = *I(p.Add(a, v(u(l1))+4))
	q = d
	r = y
c:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, q+r, base.I32_wrap_i64(e), b)
g:
	z = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = z + b
b:
	return
a:
	return
f:
	Fn9185(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = n
	goto e
}
func Fn9143(m *base.Module) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Sched_yield(m)
	return a & 65535
}
func Fn9251(m *base.Module) {
	a := m.M
	var h, b, j, e, f, k, c, l, d, n, o, q, r, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = Fn9114(m, b+12, b+8)
	a = m.M
	if j != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e != 0 {
		goto d
	}
	g = 17643172
e:
	*I(p.Add(a, base.MemoryEA(m, 0, 14761840, 4))) = g
	m.G0 = b + 16
	return
b:
	Fn9074(m, 71)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e + 1
	if f == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(b))+8))
	c = Fn9055(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = Fn9060(m, f, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	Fn9058(m, c)
	a = m.M
c:
	Fn9074(m, 70)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = Fn9113(m, d, c)
	a = m.M
	if q == 0 {
		g = d
		goto e
	}
	Fn9058(m, c)
	a = m.M
	Fn9058(m, d)
	a = m.M
	goto b
a:
	return
}
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var q u
	a := m.M
	var e, f, g, h, b, r, s, t, j, d, w, l, n, o, x, c i
	var y, z i
	_ = z
	Fn9501(m, 17643180)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17643184, 4)))
	if e != 0 {
		g = e
		goto c
	}
	f = 17643192
	*I(p.Add(a, k[4])) = f
	g = f
c:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17643188, 4)))
	if h != 32 {
		j = g
		d = h
		goto a
	}
	b = Fn9060(m, 260, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if b != 0 {
		goto e
	}
	n = -1
f:
	o = 17643180
	x = *I(p.Add(a, base.MemoryEA(m, 17643180, 0, 4)))
	if -1 < x {
		goto b
	}
g:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, k[6]))
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(c), base.Ui32(c+2147483647)))
	if c != y {
		goto g
	}
	if c == -2147483647 {
		goto b
	}
	z = Fn9368(m, o, 1)
	a = m.M
b:
	return n
a:
	w = 0
	*I(p.Add(a, k[5])) = d + 1
	l = j + d<<2
	*I(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4))) = l0
	n = w
	goto f
e:
	s = 0
	t = *I(p.Add(a, k[4]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	*I(p.Add(a, k[4])) = b
	j = b
	d = s
	goto a
d:
	return 0
}
func Fn9418(m *base.Module, l0 int32) int32 {
	var D u
	a := m.M
	var n, f, E, F, G, H, g, d, o, J, q, r, s, c, t, K i
	var w, L, x, h, N, O, j, P, Q, R, y, z, l, S, T, V i
	var e, A, W, C i
	_ = O
	n = l0
	f = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(14762216), 4))), base.Ui32(f), base.Ui32(i(1073741823))))
	if E == f {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, 14762144, 72, 4)))
	G = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+376)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	if F&-1073741825 != g {
		goto g
	}
b:
	h = n & 255
	N = *I(p.Add(a, base.MemoryEA(m, 0, 14762220, 4)))
	if h == N {
		goto c
	}
	O = 0
	j = *I(p.Add(a, k[7]))
	P = *I(p.Add(a, k[8]))
	if j == P {
		goto c
	}
	*I(p.Add(a, k[7])) = j + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(n)
	y = h
d:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	z = 0
	l = *I(p.Add(a, k[9]))
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(14762216), 4))), base.Ui32(l), base.Ui32(z)))
	if l != S {
		goto d
	}
	if l&1073741824 == 0 {
		goto e
	}
	T = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(T)
	A = 1
h:
	W = Fn9158(m, 14762216, e+15)
	a = m.M
	if W != 0 {
		goto a
	}
	C = A + -1
	if C == 0 {
		goto a
	}
	A = C
	goto h
g:
	d = 14762216
	o = 0
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(o), base.Ui32(g)))
	if J == o {
		goto f
	}
	q = 0
	r = g | 1073741824
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(q), base.Ui32(r)))
	if s == q {
		goto f
	}
	c = s
i:
	if c&1073741824 == 0 {
		goto j
	}
	w = c
k:
	Fn9503(m, d, 0, w, 1)
	a = m.M
l:
	L = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(L), base.Ui32(r)))
	if x != 0 {
		c = x
		goto i
	}
f:
	goto b
j:
	t = c | 1073741824
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(t)))
	if K != c {
		goto l
	}
	w = t
	goto k
c:
	Q = Fn9388(m, 14762144, h)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		y = Q
		goto d
	}
	return 0
e:
	return y
a:
	m.G0 = e + 16
	goto e
	goto a
}
func Fn9445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, f, t, k, l, d, w, n, x, o, g, h, e, y, q i
	var z, r, A, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	t = *I(p.Add(a, v(u(l0))+20))
	k = *I(p.Add(a, v(u(l0))+24))
	l = t - k
	if u(f) < u(l) {
		d = f
	} else {
		d = l
	}
	if d == 0 {
		g = j
		h = f
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, j, k, d)
		}
		w = *I(p.Add(a, u(c)))
		n = w + d
		*I(p.Add(a, u(c))) = n
		x = *I(p.Add(a, v(u(c))+4))
		o = x - d
		*I(p.Add(a, v(u(c))+4)) = o
		g = n
		h = o
	}
	if u(h) < u(l2) {
		e = h
	} else {
		e = l2
	}
	if e == 0 {
		r = g
	} else {
		if e == 0 {
		} else {
			base.MemoryCopy(m, g, l1, e)
		}
		y = *I(p.Add(a, u(c)))
		q = y + e
		*I(p.Add(a, u(c))) = q
		z = *I(p.Add(a, v(u(c))+4))
		*I(p.Add(a, v(u(c))+4)) = z - e
		r = q
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(A)
	s = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+24)) = s
	*I(p.Add(a, v(u(l0))+20)) = s
	return l2
}
func Fn9589(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, l, c, d, n, o, q, r i
	var s j
	e = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 323152, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 1))) = b(f)
	g = *I(p.Add(a, k[10]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	s = *J(p.Add(a, base.MemoryEA(m, 0, 333770, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 65, 8))) = s
	l = i(*H(p.Add(a, base.MemoryEA(m, 0, 333778, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+73)), 0, 2))) = h(l)
	c = *I(p.Add(a, base.MemoryEA(m, 0, 1081504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 130, 4))) = c
	d = i(*H(p.Add(a, base.MemoryEA(m, 0, 1081508, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+134)), 0, 2))) = h(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 195, 4))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+199)), 0, 2))) = h(d)
	n = *I(p.Add(a, k[11]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+263)), 0, 4))) = n
	o = *I(p.Add(a, k[12]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, 0, 1431546, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+328)), 0, 4))) = q
	r = *I(p.Add(a, k[13]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 325, 4))) = r
	return e
}
func Fn9665(m *base.Module) {
	a := m.M
	var b, f, l, g, d, c, e, n, h, o, j, q i
	_ = q
	b = -1288
	for {
		*I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[14]))), 0, 4))) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[15]))), 0, 4))) = 9359917
		f = b + 8
		if f != 0 {
			b = f
			continue
		}
		break
		break
	}
	l = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14762336, 4)))
	if g == l {
	} else {
		d = g
		c = 14762352
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
			if u(e) < 396 {
			} else {
				if 1036 < u(e) {
				} else {
					n = base.I32_div_s(e+-396, i(4))
					h = n << 3
					*I(p.Add(a, base.MemoryEA(m, v(u(h)), 17818944, 4))) = d
					o = Fn9478(m, d)
					a = m.M
					*I(p.Add(a, base.MemoryEA(m, v(u(h)), 17818948, 4))) = o
				}
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			if j != 0 {
				d = j
				c = c + 16
				continue
			}
			break
			break
		}
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17820228, 4))) = 5
	*I(p.Add(a, k[16])) = 213874
	return
}
func Fn9934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, k, l, n, o, q, e, c, r, s, t, w, f, x, g i
	var y, z, A, C, D, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+116))
	if n != 0 {
		goto c
	}
	e = 8
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+e)), 0, 4)))
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto e
	}
	f = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	if f != 0 {
		h = 0
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = g
	*B(p.Add(a, v(u(l1))+12)) = b(g)
	*J(p.Add(a, u(l1))) = 1
	return l1
a:
	return 0
c:
	e = 4
	goto d
b:
	return h
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 152, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	h = A
	goto b
}
func Fn9952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, j, k, l, n, o, q, r, f, s, g, t, e i
	h = m.G0
	c = h - 16
	m.G0 = c
	d = Fn9947(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8964, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if o != 3 {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(q)
	e = 1
b:
	m.G0 = c + 16
	return e
a:
	return 0
c:
	if d == 0 {
		r = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(r)
		e = 0
		goto b
	}
	f = Fn17312(m, d, l1, c+15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	g = d + 106
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(t)
	e = f
	goto b
d:
	g = l0 + 105
	goto e
}
func Fn9963(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, h, j, d, k, l, e, t, n, w, x, y, z, A, f, g i
	var o, b, q, C, r, D, E, F, G, c i
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 1 < u((s+9)&255) {
		c = 0
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if h != 0 {
		goto c
	}
	b = 0
d:
	if b != 0 {
		c = b
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+164))
	if q == -1 {
		c = b
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C+q<<2)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = F
a:
	return c
c:
	j = 0
	d = j
	k = h
	l = j
	e = 4
e:
	if d != 0 {
		f = d
		g = k
		goto f
	}
	t = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t+e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+196))
	f = y
	g = A
f:
	o = l + 2
	if u(o) < u(g) {
		d = f
		k = g
		l = o
		e = e + 8
		goto e
	}
	b = f
	goto d
b:
	return 0
}
func Fn9970(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, n, o, q, c, f, g, h, r, s, t, w, x, y, j, z i
	var A, k, C, D i
	var E, l d
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(e)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if n == e {
		goto a
	}
	o = m.G1
	q = *I(p.Add(a, v(u(l0))+116))
	c = e
	f = q
	g = 0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4)))
	E = m.T0[s].(func(*base.Module, i) d)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8964, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	if y == 3 {
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j+c)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	if A == 0 {
		l = E
		goto e
	}
	k = g + 1
	C = *I(p.Add(a, v(u(l0))+128))
	if u(k) < u(C) {
		c = c + 4
		f = j
		g = k
		goto b
	}
a:
	D = 1
	*B(p.Add(a, v(u(l0))+106)) = b(D)
d:
	l = d(0)
e:
	return l
c:
	return d(0)
}
func Fn10016(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, d, l, e, n, o, q, c, f, g i
	h = m.G0
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(l-e) < 120 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 120
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, u(c))) = 9749180
	*I(p.Add(a, v(u(c))+16)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, v(u(c))+12)) = c + 29
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = g
c:
	return c
a:
	n = Fn52150(m, d, 120)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto b
	}
	m.ExcPending = 0
	m.G0 = h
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
func Fn10110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, n, o, q, d, r, s, t, w, e, x, f, y, g, h i
	var j, z, A, C, D, E, F, k, G, H, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	b = 1
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if l != b {
		goto c
	}
	n = Fn12001(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = b
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 264, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+116))
	if t != 0 {
		h = e
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = Fn10065(m, l1, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = f
	if f == 0 {
		c = b
		goto b
	}
	h = g
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 264, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	k = Fn10065(m, l1, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = k
	if k == 0 {
		c = b
		goto b
	}
c:
	c = 0
b:
	return c
a:
	return 0
}
func Fn10138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	return
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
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
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	*I(p.Add(a, v(u(l0))+168)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	*I(p.Add(a, v(u(l0))+172)) = q + 1
	return
}
func Fn10139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, l, n, o, d, e, q, r, s, t, c, w, j, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	if h == 14814388 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 4)))
	*I(p.Add(a, v(u(l0))+168)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 172, 4)))
	*I(p.Add(a, v(u(l0))+172)) = n + o
c:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 1))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 176, 4)))
	if e == 0 {
		c = d
		goto a
	}
	if d&1 != 0 {
		c = d
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+176))
	if q != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+176)) = e
	c = 0
a:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 304, 1))))
	j = w | c
	*B(p.Add(a, v(u(l0))+304)) = b(j)
	f = 0
	if j&255 == f {
		g = f
		goto b
	}
	*J(p.Add(a, v(u(l0))+144)) = 0
	g = f
b:
	return g
d:
	r = Fn10135(m, l0, l1, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	if r != 0 {
		g = 1
		goto b
	}
	t = i(*B(p.Add(a, v(u(l0))+304)))
	c = t
	goto a
e:
	return 0
}
func Fn10258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, d, j, e, k, l, n, c, o, q, r i
	f = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(j-e) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	c = e
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(c))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q != b {
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = c
d:
	*I(p.Add(a, u(b))) = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = r + 1
c:
	return 1
a:
	k = Fn52150(m, d, 8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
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
func Fn10732(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.M
	var n, d, e, f, a, g, h, o, q, k, l, r i
	var b j
	_ = o
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if n != 1 {
		goto d
	}
	if -1 < l1 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	a = 0
a:
	g = 1
	h = 0
	o = Fn10626(m, l0, g, 1264, g, h, h)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	k = a
	l = 3
f:
	r = *I(p.Add(c, v(u(l0))+4))
	*I(p.Add(c, base.MemoryEA(m, v(u(r)), 0, 4))) = k
	return l
g:
	a = -1
	goto a
c:
	k = f
	l = 0
	goto f
d:
	d = base.B2i32(l1 < 0) & l2
	if d != 0 {
		goto h
	}
	b = l1
i:
	if -2147483648 <= b {
		goto j
	}
	a = -2147483648
	goto a
b:
	if 4294967295 < v(l1) {
		goto g
	}
	f = base.I32_wrap_i64(l1)
	goto c
j:
	if b <= 2147483647 {
		goto k
	}
	a = 2147483647
	goto a
h:
	b = 2147483648
	goto i
k:
	e = base.I32_wrap_i64(b)
	if d != 0 {
		a = e
		goto a
	}
	f = e
	goto c
e:
	return 0
}
func Fn10837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, d, n, e, f, o, q, r, s, t, w i
	var x, y, z, A, c i
	_ = x
	g = m.G0
	b = g - 528
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if 59 < u(h) {
		goto c
	}
	j = *I(p.Add(a, v(u(l1))+16))
	if u(j) < 60 {
		goto d
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 208, 4)))
	d = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 6
	if u(d) < u(e) {
		goto e
	}
	f = e
f:
	o = Fn65686(m, l1, b+12, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = o
	r = Fn10785(m, l0, b+12, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = 7
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 136, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 3
b:
	m.G0 = b + 528
	return c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	z = Fn10838(m, l0, l1, b+12)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto b
	}
a:
	return 0
e:
	f = d
	goto f
}
func Fn11241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, d, k, l, n, c, e, o, f, q, r i
	g = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(j-d) < 152 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = d + 152
	c = d
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9766920
	e = 4
	base.MemoryCopy(m, c+e, l0+e, i(140))
	*I(p.Add(a, u(c))) = 9766520
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 2))) = h(o)
	f = 146
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(q)
	*I(p.Add(a, u(c))) = 9771152
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))) = b(r)
c:
	return c
a:
	k = Fn52150(m, l1, 152)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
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
func Fn11302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, d, k, l, n, c, e, o, f, q, r i
	g = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(j-d) < 152 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = d + 152
	c = d
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9766920
	e = 4
	base.MemoryCopy(m, c+e, l0+e, i(140))
	*I(p.Add(a, u(c))) = 9766520
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 2))) = h(o)
	f = 146
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(q)
	*I(p.Add(a, u(c))) = 9780120
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))) = b(r)
c:
	return c
a:
	k = Fn52150(m, l1, 152)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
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
func Fn11307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, d, k, l, n, c, e, o, f, q, r i
	g = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(j-d) < 152 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = d + 152
	c = d
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9766920
	e = 4
	base.MemoryCopy(m, c+e, l0+e, i(140))
	*I(p.Add(a, u(c))) = 9766520
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 2))) = h(o)
	f = 146
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(q)
	*I(p.Add(a, u(c))) = 9780520
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))) = b(r)
c:
	return c
a:
	k = Fn52150(m, l1, 152)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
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
func Fn11425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, k, l, b, d, e, n, o i
	var q j
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(g-c) < 160 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = c + 160
	b = c
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9766920
	d = 4
	base.MemoryCopy(m, b+d, l0+d, i(140))
	*I(p.Add(a, u(b))) = 9767332
	e = 152
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = n
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = q
	*I(p.Add(a, u(b))) = 9770204
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = o
c:
	return b
a:
	h = Fn52150(m, l1, 160)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = h
		goto b
	}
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
	return 0
}
func Fn11461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, k, l, b, d, e, n i
	var o, q j
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(g-c) < 168 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = c + 168
	b = c
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9766920
	d = 4
	base.MemoryCopy(m, b+d, l0+d, i(140))
	*I(p.Add(a, u(b))) = 9767332
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = o
	e = 152
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = n
	*I(p.Add(a, u(b))) = 9778120
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 8))) = q
c:
	return b
a:
	h = Fn52150(m, l1, 168)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = h
		goto b
	}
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
	return 0
}
func Fn11564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, r, s, t, w, x, e, y, g, h, c, z, k, l, A i
	var C, D, f i
	var n, o, E j
	q = m.G0
	d = q - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if r == 1 {
		goto c
	}
	f = 0
a:
	m.G0 = d + 16
	return f
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = Fn9693(m, 128, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
	g = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = g
	*I(p.Add(a, v(u(d))+8)) = 1089314
	h = 8
	n = j(*U(p.Add(a, base.MemoryEA(m, v(u(w)), 1608, 4))))
	c = Fn12990(m, e)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = n
	*I(p.Add(a, u(c))) = 9948728
	*B(p.Add(a, v(u(c))+98)) = b(h)
	*I(p.Add(a, v(u(c))+80)) = g
	if n < o {
		goto b
	}
	z = i(*B(p.Add(a, v(u(c))+107)))
	if z&1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+80)) = 2
b:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8)))
	k = 1
	*B(p.Add(a, v(u(c))+103)) = b(k)
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = E
f:
	l = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = e
	A = *I(p.Add(a, v(u(l))+4))
	if A == 0 {
		f = 1
		goto a
	}
d:
	C = Fn12001(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		f = C
		goto a
	}
e:
	return 0
}
func Fn11930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, o, q, r, e, s, t, f, w, x, g, y, z, h, A i
	var C, D, c, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if d == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = Fn12008(m, l1, d, n, 15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		l = 1
		goto c
	}
b:
	r = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 212, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 212, 4)))
	h = m.T0[z].(func(*base.Module, i) i)(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	C = 11
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	D = 1
	*B(p.Add(a, v(u(l0))+105)) = b(D)
	if u(h) < u(f) {
		goto d
	}
	c = h
e:
	*B(p.Add(a, v(u(l0))+104)) = b(c)
	j = 0
	k = c & 255
	*I(p.Add(a, v(u(l0))+80)) = k + base.B2i32(k != j) + 10
	l = j
c:
	return l
a:
	return 0
d:
	c = f
	goto e
}
func Fn11999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, q, r, f, s, t, e, w, g, k, x, y, z, A, l, C i
	var D, E, c, n, o, F j
	_ = x
	d = 0
	q = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = D
	r = 12
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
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
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(l0))+136)) = k
	*B(p.Add(a, v(u(l0))+132)) = b(k)
	*I(p.Add(a, u(l0))) = 9915788
	*I(p.Add(a, v(u(l0))+112)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = o
	if l2 != 0 {
		x = Fn11997(m, l0, l2+20, 1)
		a = m.M
		y = m.ExcPending
		if y != 0 {
			z = i(m.ExcTag)
			F = j(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = q
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
			if A != 1 {
			} else {
				l = 0
				*I(p.Add(a, v(u(l0))+36)) = l
				*B(p.Add(a, v(u(l0))+40)) = b(l)
				C = *I(p.Add(a, v(u(l0))+24))
				Fn9058(m, C)
				a = m.M
				*J(p.Add(a, v(u(l0))+24)) = 0
			}
			{
				m.ExcTag = u(z)
				m.ExcVals[0] = v(F)
				m.ExcPending = 1
			}
			return 0
		}
		return l0
	}
	*I(p.Add(a, v(u(l0))+128)) = 0
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	return l0
}
func Fn12188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, j, k, l, n, o, q, c, r, s, d, t i
	var w, x, y, z i
	_, _, _, _, _, _ = g, j, n, r, w, y
	e = m.G0
	b = e - 32
	m.G0 = b
	if l3&16384 == 0 {
		goto b
	}
	Fn12017(m, l0, l1, l2, 0, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
b:
	g = Fn28764(m, l2, 302394, 17)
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
	n = Fn9813(m, l2, 44)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = q
	c = 16
	r = Fn9423(m, b+c, c, 497770, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = b + 16
	t = Fn9478(m, d)
	a = m.M
	w = Fn28764(m, l2, d, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9813(m, l2, 41)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto c
	}
a:
	return
}
func Fn12281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, l, n, o, e, q, r, s, t, w, x, y, z, A, C i
	var E, F, f, g i
	var G d
	var h j
	_, _, _, _ = n, r, t, y
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(base.B2i32(c == 0))
	if c == 0 {
		return 0
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch k {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
		g = l2
	case 4:
		goto e
	}
f:
	return g
b:
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	E = Fn28756(m, l2, c, A, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	f = l2
h:
	g = f
	goto f
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	y = Fn28813(m, 30, c, l2, x, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return l2
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if q != 0 {
		goto i
	}
	r = Fn28753(m, l2, h, 0, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return l2
c:
	G = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = Fn28754(m, l2, G, l3, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l2
	}
a:
	return 0
i:
	t = Fn28753(m, l2, h, 1, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return l2
g:
	f = 0
	goto h
}
func Fn12997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, q, r, f, s, g, t, w, h, x, d i
	var y, z, A, C, e i
	j = m.G0
	c = j - 48
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0, c+8, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(q) < 37 {
		goto d
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(r)
e:
	y = *I(p.Add(a, u(l1)))
	z = i(*B(p.Add(a, v(u(l0))+104)))
	A = Fn65685(m, c+8, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	*I(p.Add(a, v(u(l1))+4)) = A
	e = l1
c:
	m.G0 = c + 48
	return e
b:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(g)
	if g != 0 {
		e = 0
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+44))
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(l0))+36)) = h
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	x = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, x)
	a = m.M
f:
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = t
	e = l0 + 24
	goto c
a:
	return 0
d:
	f = Fn28750(m, l1, 36)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	if f == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn12999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, e, V, W, X, Y, Z, aa, w, ab, x, ac, ad, y, ae, k i
	var d, f, z, af, l, ag, ah, g, j, A, C, n, c, D, E, F i
	var ai, o, G, J, q, r, K, L, aj, N, O, P, ak, Q, R, al i
	var s, S, am, an, ao, T, t i
	U = m.G0
	e = U - 48
	m.G0 = e
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 236, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, l0, e+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(Z) < 37 {
		goto d
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(aa)
e:
	d = e + 8
	f = *I(p.Add(a, u(l1)))
	z = i(*B(p.Add(a, v(u(l0))+104)))
	af = m.G0
	l = af - 16
	m.G0 = l
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if ag != 1 {
		g = f
		goto f
	}
	ah = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ah)
	g = f + 1
f:
	j = *I(p.Add(a, v(u(d))+12))
	A = Fn52020(m, l+15, j)
	a = m.M
	C = 2
	if C < A {
		goto g
	}
	n = C
h:
	c = g + n
	if n&1 != 0 {
		goto i
	}
	o = c
	G = j
j:
	if u(o) <= u(g) {
		goto k
	}
	J = o
	q = G
l:
	r = J + -2
	K = 100
	L = base.I32_div_u_s(q, K)
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u((q-L*K)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(aj)
	if u(g) < u(r) {
		J = r
		q = L
		goto l
	}
k:
	N = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(N)
	O = *I(p.Add(a, v(u(d))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(N)
	if 99 < u(O) {
		goto m
	}
	P = O
n:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(P<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(c))+1)) = h(ak)
	Q = *I(p.Add(a, v(u(d))+20))
	if 99 < u(Q) {
		goto o
	}
	R = Q
p:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(R<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(al)
	s = c + 6
	S = s - f
	if z == 0 {
		goto q
	}
	am = *I(p.Add(a, v(u(d))+24))
	an = Fn65683(m, s, am, z)
	a = m.M
	T = an + S
r:
	m.G0 = l + 16
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	*I(p.Add(a, v(u(l1))+4)) = T
	t = l1
c:
	m.G0 = e + 48
	return t
b:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(x)
	if x != 0 {
		t = 0
		goto c
	}
	ac = *I(p.Add(a, v(u(l0))+44))
	ad = i(*B(p.Add(a, v(u(l0))+40)))
	if ad != 1 {
		goto s
	}
	y = 0
	*I(p.Add(a, v(u(l0))+36)) = y
	*B(p.Add(a, v(u(l0))+40)) = b(y)
	ae = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ae)
	a = m.M
s:
	k = 0
	*B(p.Add(a, v(u(l0))+40)) = b(k)
	*I(p.Add(a, v(u(l0))+36)) = k
	*I(p.Add(a, v(u(l0))+28)) = k
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ac
	t = l0 + 24
	goto c
a:
	return 0
d:
	w = Fn28750(m, l1, 36)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(w)
	if w == 0 {
		goto e
	}
	goto b
g:
	n = A
	goto h
i:
	D = c + -1
	E = 10
	F = base.I32_div_u_s(j, E)
	ai = j - F*E | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ai)
	o = D
	G = F
	goto j
m:
	P = 0
	goto n
o:
	R = 0
	goto p
q:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ao)
	T = S
	goto r
}
func Fn13049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, e, n, c, o, g, f, d, q, h, r, s, t, w, k, x i
	var y j
	l = l6
	e = 0
	n = m.G0
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = 0
	*I(p.Add(a, v(u(c))+140)) = l5
	*I(p.Add(a, v(u(c))+136)) = l4
	*I(p.Add(a, v(u(c))+132)) = l3
	*I(p.Add(a, v(u(c))+128)) = l1
	*B(p.Add(a, v(u(c))+124)) = b(e)
	*I(p.Add(a, v(u(c))+120)) = l5
	*I(p.Add(a, v(u(c))+116)) = l4
	*I(p.Add(a, v(u(c))+112)) = l3
	*I(p.Add(a, u(c))) = 9927408
	if l5 == e {
		g = e
		goto b
	}
	o = Fn9478(m, l5)
	a = m.M
	g = o
b:
	*I(p.Add(a, v(u(c))+60)) = g
	*I(p.Add(a, v(u(c))+56)) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = l2
	f = 0
	*I(p.Add(a, v(u(c))+156)) = f
	*B(p.Add(a, v(u(c))+152)) = b(f)
	*I(p.Add(a, u(c))) = 9924648
	*B(p.Add(a, v(u(c))+124)) = b(l)
	if l2 == f {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	h = 1
	*I(p.Add(a, v(u(d))+92)) = q + h
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 103, 1))))
	if r != h {
		goto a
	}
	Fn13246(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
a:
	return c
c:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if w != 1 {
		goto d
	}
	k = 0
	*I(p.Add(a, v(u(c))+36)) = k
	*B(p.Add(a, v(u(c))+40)) = b(k)
	x = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, x)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn13084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, d, k, l, n, c, o, q, e, r, f, s, t, g, w i
	var x i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 520, 4)))
	d = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 4)))
	c = m.T0[n].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(q)
	if c != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	e = l0 + 24
	if c == e {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = *I(p.Add(a, v(u(c))+4))
	s = *I(p.Add(a, u(c)))
	t = i(*B(p.Add(a, v(u(l0))+40)))
	if t != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(l0))+36)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	w = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, w)
	a = m.M
d:
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+24)) = s
	x = 0
	*B(p.Add(a, v(u(l0))+40)) = b(x)
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+32)) = r
	return e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	return e
}
func Fn13302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, d, n, o, e, q, f, g, h, r, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	Fn13301(m, c+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = d
	n = *I(p.Add(a, v(u(c))+8))
	o = i(*B(p.Add(a, v(u(l0))+40)))
	if o != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		q = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, q)
		a = m.M
	}
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = n
	*I(p.Add(a, v(u(l0))+48)) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))) = b(h)
	r = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if r&4096 != 0 {
		j = h
	} else {
		j = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = j
	m.G0 = c + 16
	return
}
func Fn13860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, o, g, q, d, h, k, r i
	var e, l, c j
	_ = n
	switch l1 {
	case 0:
		goto b
	case 1:
		goto a
	default:
	}
c:
	l = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8))) = l
	c = 0
	*J(p.Add(a, v(u(l0))+328)) = c
	*J(p.Add(a, v(u(l0))+320)) = l
	r = 0
	*B(p.Add(a, v(u(l0))+288)) = b(r)
	*J(p.Add(a, v(u(l0))+216)) = c
	*J(p.Add(a, v(u(l0))+256)) = c
	*J(p.Add(a, v(u(l0))+192)) = c
	return
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if g == 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+128))
	d = q + 8
	h = g << 4
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = -1
	k = h + -16
	if k != 0 {
		d = d + 16
		h = k
		goto e
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = -1
	goto c
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if f == 0 {
		goto f
	}
	n = Fn28206(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = e
	goto a
g:
	return
}
func Fn14671(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, g, c, e, r, h, j, s, t, w, x, y, f, b, d, z i
	var A, l, n, B, o i
	_, _ = w, A
	q = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17821004, 4)))
	c = *I(p.Add(a, k[17]))
	if c < q {
		goto a
	}
	e = c
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17821008, 4)))
	if -1 < c {
		goto c
	}
	h = r
d:
	if e != h {
		f = g
		b = c
		goto e
	}
	j = 1
	s = Fn14670(m, e<<(uint(j)%32))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	if s != 0 {
		o = j
		goto g
	}
	w = 0
	x = *I(p.Add(a, k[19]))
	y = *I(p.Add(a, k[17]))
	f = x
	b = y
e:
	d = 0
	z = *I(p.Add(a, k[18]))
	A = base.B2i32(b < d)
	if b < d {
		goto h
	}
	l = 17821000
i:
	if b < d {
		goto j
	}
	n = b
k:
	if b < d {
		goto l
	}
	*I(p.Add(a, k[17])) = b + 1
m:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+n<<2)), 0, 4))) = B
	o = 0
g:
	return o
a:
	e = g
	goto b
c:
	h = 15
	goto d
f:
	return 0
h:
	l = z
	goto i
j:
	n = f
	goto k
l:
	*I(p.Add(a, k[19])) = f + 1
	goto m
}
func Fn14696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, l, n, c, o, b, d, q, e, r, f, s, t, w i
	var x i
	_, _ = r, w
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if g != 2 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if h&4 != 0 {
		goto a
	}
	j = 0
	l = *I(p.Add(a, k[20]))
	n = *I(p.Add(a, k[21]))
	c = j
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+c<<2)), 0, 4)))
	b = 0
c:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+b)), 0, 1))))
	if d == 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 1))))
	if q == d {
		b = b + 1
		goto c
	}
	e = c + 1
	if u(e) <= u(n) {
		c = e
		goto b
	}
	if l2 != l1 {
		r = Fn9465(m, l2, l1)
		a = m.M
	}
	f = *I(p.Add(a, k[22]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, f, l2+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	return l2
a:
	return l1
d:
	return 0
}
func Fn15006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, D, E, d, k, l, n, b, o, e, F, f, g, h, q, r i
	var s, t, w, j, x, G, J, K, y, z, A, C i
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 2))))
	D = *I(p.Add(a, v(u(l2))+4))
	E = *I(p.Add(a, u(l2)))
	d = 0
c:
	k = 3
	l = base.I32_rem_s(d+D, k)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l<<(uint(k)%32))), 0, 4)))
	if n == 0 {
		goto d
	}
	b = n
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	if c != F {
		goto a
	}
	f = 0
	if c == f {
		j = f
		goto b
	}
	g = l2 + 26
	h = e + 6
	q = c
f:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r != s {
		goto g
	}
	t = 1
	w = q + -1
	if w != 0 {
		g = g + t
		h = h + t
		q = w
		goto f
	}
	j = f
b:
	if j != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 536, 4)))
	G = *I(p.Add(a, v(u(b))+20))
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+G<<1)), 0, 2))))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+E<<1)), 0, 2))))
	if (J^-1)&K == 0 {
		A = l
		C = b
		goto h
	}
a:
	if o != 0 {
		b = o
		goto e
	}
d:
	y = 3
	z = d + 1
	if z != y {
		d = z
		goto c
	}
	A = y
	C = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = C
	*I(p.Add(a, u(l0))) = A
	return
g:
	j = r - s
	goto b
}
func Fn15423(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, e, f, o, d, q, r, s, t i
	var w j
	_ = s
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		goto b
	}
	e = 9707648
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == 9963204 {
		goto a
	}
	o = Fn9471(m, f, 9963204)
	a = m.M
	if o == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9707204
	*I(p.Add(a, u(d))) = 9962960
	Fn15426(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = l
		goto c
	}
e:
	return 0
a:
	t = *I(p.Add(a, u(l0)))
	m.G0 = b + 16
	return t + 4
d:
	r = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto e
}
func Fn15456(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, e, f, o, d, q, r, s, t i
	var w j
	_ = s
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		goto b
	}
	e = 9707648
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == 9963952 {
		goto a
	}
	o = Fn9471(m, f, 9963952)
	a = m.M
	if o == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9707204
	*I(p.Add(a, u(d))) = 9962960
	Fn15426(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = l
		goto c
	}
e:
	return 0
a:
	t = *I(p.Add(a, u(l0)))
	m.G0 = b + 16
	return t + 4
d:
	r = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn8959(m, d)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto e
}
func Fn15762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var F, h, n, G, H, J, K, d, L, N, O, P, e, j, o, Q i
	var R, S, T, f, U, V, W, X, g, k, Y, c, Z, q, r, aa i
	var s, t, l, ab, w, x, ac, y, z, A, C, ad, ae, D, E, af i
	F = l6
	h = 0
	if l2 == h {
		d = h
		goto b
	}
	n = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if G == n {
		d = n
		goto b
	}
	H = Fn9478(m, l2)
	a = m.M
	J = Fn52155(m, l1, l2, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
b:
	if l3 == 0 {
		e = h
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if L == 0 {
		e = h
		goto c
	}
	N = Fn9478(m, l3)
	a = m.M
	O = Fn52155(m, l1, l3, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = O
c:
	j = 0
	if l4 == j {
		f = j
		goto d
	}
	o = 0
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if Q == o {
		f = o
		goto d
	}
	R = Fn9478(m, l4)
	a = m.M
	S = Fn52155(m, l1, l4, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
d:
	if l5 == 0 {
		g = j
		goto e
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if U == 0 {
		g = j
		goto e
	}
	V = Fn9478(m, l5)
	a = m.M
	W = Fn52155(m, l1, l5, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = W
e:
	k = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	if e == k {
		r = k
		goto f
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if Z != 0 {
		goto g
	}
	q = 0
h:
	r = q
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = r
	if d == 0 {
		t = k
		goto i
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aa != 0 {
		goto j
	}
	s = 0
k:
	t = s
i:
	Fn15751(m, l0, t)
	a = m.M
	l = 0
	if g == l {
		x = l
		goto l
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ab != 0 {
		goto m
	}
	w = 0
n:
	x = w
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = x
	if f == 0 {
		z = l
		goto o
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ac != 0 {
		goto p
	}
	y = 0
q:
	z = y
o:
	Fn15751(m, l0+32, z)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))) = b(F)
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+32))
	ad = *I(p.Add(a, v(u(l0))+28))
	ae = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ae
	*I(p.Add(a, v(u(c))+4)) = ad
	if C != 0 {
		goto r
	}
	D = 9359917
s:
	*I(p.Add(a, v(u(c))+8)) = D
	if A != 0 {
		goto t
	}
	E = 9359917
u:
	*I(p.Add(a, u(c))) = E
	af = Fn15761(m, 4, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+20)) = af
	m.G0 = c + 16
	return
a:
	return
g:
	q = e
	goto h
j:
	s = d
	goto k
m:
	w = g
	goto n
p:
	y = f
	goto q
r:
	D = C
	goto s
t:
	E = A
	goto u
}
func Fn15766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, c, o, e, f, g, q, r, s, t, d, w, h, j i
	var k, x, y, z, A, C i
	_, _, _ = l, s, A
	l = Fn28764(m, l2, 1531803, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if c == b {
		e = b
		goto b
	}
	o = Fn9478(m, c)
	a = m.M
	e = o
b:
	f = *I(p.Add(a, v(u(l0))+32))
	if f != 0 {
		goto c
	}
	g = 9359917
d:
	q = *I(p.Add(a, v(u(l0))+36))
	Fn15767(m, l1, c, e, g, q, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn28764(m, l2, 1531695, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+28))
	if d == 0 {
		h = b
		goto e
	}
	w = Fn9478(m, d)
	a = m.M
	h = w
e:
	j = *I(p.Add(a, u(l0)))
	if j != 0 {
		goto f
	}
	k = 9359917
g:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn15767(m, l1, d, h, k, x, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if z != 1 {
		goto h
	}
	A = Fn28764(m, l2, 846785, 18)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	return
a:
	return
c:
	g = f
	goto d
f:
	k = j
	goto g
}
func Fn15958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var Y u
	a := m.M
	var c, Z, B, b, C, D, k, l, aa, n, ab, E, ac, o, ad, F i
	var ae, d, af, e, G, H, J, q, K, L, f, N, r, s, ag, t i
	var ah, O, ai, w, aj, P, ak, g, al, h, Q, R, T, x, V, am i
	var y, j, an, W, z, X, A, ao, ap i
	_, _, _, _, _ = ab, ad, ah, aj, ap
	c = l0 + 12
	Z = Fn9559(m, c, 0)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if B == 0 {
		goto b
	}
	b = l1 + 24
	C = l0 + 4
	D = C
	k = B
f:
	l = k + 40
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	ab = base.B2i32(n < 0)
	if n < 0 {
		goto g
	}
	E = l
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	ad = base.B2i32(o < 0)
	if o < 0 {
		goto i
	}
	F = b
j:
	ae = *I(p.Add(a, v(u(b))+4))
	if o < 0 {
		goto k
	}
	d = o
l:
	af = *I(p.Add(a, v(u(l))+4))
	if n < 0 {
		goto m
	}
	e = n
n:
	if u(d) < u(e) {
		goto o
	}
	G = e
p:
	H = Fn9463(m, E, F, G)
	a = m.M
	if H != 0 {
		q = H
		goto c
	}
	if e == d {
		q = 0
		goto c
	}
	if u(e) < u(d) {
		goto q
	}
	J = 1
r:
	q = J
c:
	K = 0
	L = base.I32_extend8_s(base.B2i32(K < q) - base.B2i32(q < K))
	if L < 0 {
		goto s
	}
	f = k
t:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(L)>>29)&4)), 0, 4)))
	if N != 0 {
		D = f
		k = N
		goto f
	}
	if f == C {
		goto b
	}
	r = 0
	s = f + 40
	ag = *I(p.Add(a, u(b)))
	t = i(*S(p.Add(a, v(u(b))+11)))
	ah = base.B2i32(t < r)
	if t < r {
		goto u
	}
	O = b
v:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	aj = base.B2i32(w < 0)
	if w < 0 {
		goto w
	}
	P = s
x:
	ak = *I(p.Add(a, v(u(s))+4))
	if w < 0 {
		goto y
	}
	g = w
z:
	al = *I(p.Add(a, v(u(b))+4))
	if t < r {
		goto A
	}
	h = t
B:
	if u(g) < u(h) {
		goto C
	}
	Q = h
D:
	R = Fn9463(m, O, P, Q)
	a = m.M
	if R != 0 {
		x = R
		goto d
	}
	if h == g {
		x = 0
		goto d
	}
	if u(h) < u(g) {
		goto E
	}
	T = 1
F:
	x = T
d:
	V = 0
	if base.I32_extend8_s(base.B2i32(V < x)-base.B2i32(x < V)) < 0 {
		y = r
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = am
	y = 1
e:
	if Z != 0 {
		goto a
	}
G:
	Y++
	if Y&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	W = 0
	z = j & 2147483647
	if z == 1 {
		goto H
	}
	X = j + -1
I:
	if z == 2147483647 {
		goto J
	}
	A = X
K:
	ao = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(j), base.Ui32(A)))
	if j != ao {
		goto G
	}
	if A != 0 {
		goto a
	}
	if an != 0 {
		goto L
	}
	if -1 < j {
		goto a
	}
L:
	ap = Fn9368(m, c, z)
	a = m.M
a:
	return y
b:
	y = 0
	goto e
g:
	E = aa
	goto h
i:
	F = ac
	goto j
k:
	d = ae
	goto l
m:
	e = af
	goto n
o:
	G = d
	goto p
q:
	J = -1
	goto r
s:
	f = D
	goto t
u:
	O = ag
	goto v
w:
	P = ai
	goto x
y:
	g = ak
	goto z
A:
	h = al
	goto B
C:
	Q = g
	goto D
E:
	T = -1
	goto F
H:
	X = W
	goto I
J:
	A = W
	goto K
}
func Fn16127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, c, e, h, l, n, f, o, q, r, s, t, w, x i
	var y, z j
	_, _, _, _ = h, o, r, w
	d = 0
	g = m.G0
	c = g - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(d)
	*I(p.Add(a, v(u(c))+40)) = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+36)) = e
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+28)) = y
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = e
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = z
	if l3 == d {
		f = e
		goto b
	}
	h = Fn9813(m, l1, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, k[23]))
	f = n
b:
	o = Fn44023(m, l0, f, c+28, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28764(m, l1, 1015363, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, k[23]))
	w = Fn44023(m, l0, t, c+8, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = c + 48
		return
	}
a:
	return
}
func Fn16297(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, s, e, f, t, g, c, h, l, n, o, w i
	var q, d, x, y, z, A j
	*I(p.Add(a, base.MemoryEA(m, 0, 17823768, 4))) = l0
	b = Fn9012(m, 72)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = q
	*J(p.Add(a, v(u(b))+8)) = 2
	*I(p.Add(a, u(b))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 1065353216
	s = 0
	*I(p.Add(a, v(u(b))+48)) = s
	e = *I(p.Add(a, k[24]))
	*I(p.Add(a, v(u(b))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = q
	f = 16
	t = m.G0
	g = 32
	c = t - g
	h = c + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
	l = c + f
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d
	n = 24
	o = c + n
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	x = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = x
	y = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = y
	z = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = z
	A = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = A
	if 4290877294 < u(e+-4095001) {
	} else {
		*I(p.Add(a, v(u(b))+4)) = 5000
	}
	w = 0
	*I(p.Add(a, k[25])) = b
	return w
}
func Fn16374(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, g, h, k, l, n, o, c i
	var q, d, e, f j
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if 9 < u(a) {
		goto e
	}
	if i(1)<<(uint(a)%32)&831 != 0 {
		goto a
	}
e:
	if a == 246 {
		goto a
	}
	if u(a+-17) < 3 {
		goto a
	}
	if 16 < u(a) {
		goto b
	}
	if i(1)<<(uint(a)%32)&97408 == 0 {
		goto b
	}
a:
	g = Fn16373(m, l0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
	switch a + -245 {
	case 0, 6, 10:
		goto f
	default:
	case 4:
		c = 255
		goto d
	case 5:
		goto g
	case 7:
		goto h
	}
i:
	l = Fn16373(m, l0)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 60, 4)))
	q = j(*U(p.Add(b, base.MemoryEA(m, v(u(o)), 88, 4))))
	d = q * base.I64_extend_i32_u(l)
	e = 4294967295
	if v(d) < v(e) {
		goto j
	}
	f = e
k:
	return base.I32_wrap_i64(f)
c:
	return 0
d:
	return c
g:
	c = 16777215
	goto d
f:
	return -1
h:
	k = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 132, 1))))
	if k != 0 {
		goto i
	}
	return 65535
j:
	f = d
	goto k
}
func Fn16435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, k, l, n, o, q, d, e, f, g i
	var r j
	h = m.G0
	b = h - 16
	m.G0 = b
	c = Fn52206(m, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c + l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l0))+44)) = l + n
	Fn16437(m, l0+8, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(b))+12))
	g = 0
	*I(p.Add(a, v(u(b))+12)) = g
	if f == g {
		goto b
	}
	Fn9058(m, f)
	a = m.M
b:
	m.G0 = b + 16
	return base.B2i32(c == 0)
a:
	return 0
c:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = 0
	*I(p.Add(a, v(u(b))+12)) = e
	if d == e {
		goto d
	}
	Fn9058(m, d)
	a = m.M
d:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn16480(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, r, s, e, t, w, x, y, z, f, g, A, c, h, j, k i
	var C, D, E, F, l, n, o, G, q i
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	e = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(6288), 4)))))
	if x == 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 1
c:
	return f
e:
	q = 0
	*B(p.Add(a, v(u(l0))+20)) = b(q)
	return q
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g != 0 {
		goto f
	}
	o = 0
g:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if G != 0 {
		goto h
	}
	if o&1 == 0 {
		goto b
	}
h:
	goto e
a:
	return 0
f:
	A = *I(p.Add(a, v(u(l0))+12))
	c = A
	h = 0
	j = g << 2
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = h | E
	n = j + -4
	if n != 0 {
		c = c + 4
		h = l
		j = n
		goto i
	}
	o = l
	goto g
}
func Fn16693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn16835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, e, d, f, q, c, r, s, t, w, x, b, y, z, A i
	var B, C, D, g, E, F, h, G, k, H, l i
	var J j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	if n == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	e = 0
	d = e
	f = e
d:
	q = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 188, 4)))
	J = m.T0[s].(func(*base.Module, i) j)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 176, 4)))
	b = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 356, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	g = z - (B + D)
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 184, 4)))
	h = m.T0[F].(func(*base.Module, i, i, i) i)(m, b, l1+g, l2+g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h != 0 {
		l = h
		goto e
	}
b:
	k = f + 1
	H = *I(p.Add(a, v(u(l0))+216))
	if u(k) < u(H) {
		d = d + 4
		f = k
		goto d
	}
c:
	l = 0
e:
	return l
a:
	return 0
}
func Fn16932(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, g, h, j, k, l, n, o, q, r, s, e, t, w, x, f i
	var y, z, A, C i
	var D, E d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if g != 0 {
		goto c
	}
	h = i(*B(p.Add(a, v(u(c))+272)))
	if h != 1 {
		goto b
	}
	j = i(*B(p.Add(a, v(u(c))+57)))
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 776, 4)))
	m.T0[l].(func(*base.Module, i))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = Fn16931(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	r = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	return d(0)
c:
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	return d(0)
a:
	return d(0)
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 245, 1))))
	if s != 1 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+240))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 128, 4)))
	D = m.T0[w].(func(*base.Module, i) d)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return D
e:
	f = *I(p.Add(a, v(u(l0))+236))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 128, 4)))
	E = m.T0[z].(func(*base.Module, i) d)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return E
}
func Fn17219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, h, j, k, l, c, n, e, o, q, r, b i
	f = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if d == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	m.T0[h].(func(*base.Module, i))(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(n-e) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = e + 8
	b = e
d:
	if b == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9987584
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
e:
	*I(p.Add(a, v(u(l0))+160)) = b
	return base.B2i32(b == 0)
a:
	return 0
c:
	o = Fn52150(m, c, 8)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto d
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17271(m *base.Module, l0 int32) {
	a := m.M
	var n, c, y, o, k, q, r, g, h, d, j, z, A, l, C, D i
	var E, F, G, H, e, b, f, s, J, t, w, x i
	_, _ = y, J
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	y = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	o = c
c:
	if o == 0 {
		x = c
		goto d
	}
	k = l0 + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if c < 0 {
		goto e
	}
	r = k
f:
	g = n
	h = c
	d = r
	j = q
g:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 1))))
	if z != 1 {
		e = g
		b = h
		f = j
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	if A&1 != 0 {
		e = g
		b = h
		f = j
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l == 0 {
		e = g
		b = h
		f = j
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i))(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	F = *I(p.Add(a, v(u(l0))+12))
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	e = F
	b = H
	f = G
a:
	s = d + 32
	J = base.B2i32(b < 0)
	if b < 0 {
		goto i
	}
	t = k
j:
	if b < 0 {
		goto k
	}
	w = b
l:
	if s != t+w<<5 {
		g = e
		h = b
		d = s
		j = f
		goto g
	}
	x = b
d:
	if x < 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
b:
	o = n
	goto c
e:
	r = q
	goto f
h:
	return
i:
	t = f
	goto j
k:
	w = e
	goto l
m:
	*I(p.Add(a, v(u(l0))+12)) = 0
	return
}
func Fn17334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, j, k, l, c, f, b, n, o, e, q, r, s i
	var t, w d
	_ = k
	g = m.G0
	if l0 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l0
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = t
	*I(p.Add(a, u(c))) = 10035608
	return
b:
	f = 16
	b = Fn52206(m, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	*I(p.Add(a, u(b))) = 10035608
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = b
	if e == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	m.T0[r].(func(*base.Module, i))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	return
a:
	return
c:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, A, B, C, D, E, F, G, H, J, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 732, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		d = 0
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 13 {
		c = b
		goto c
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 664, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		c = b
		goto c
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 280, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 1 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	return base.B2i32(E == l1)
b:
	return d
a:
	return 0
d:
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 648, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = H
	goto b
}
func Fn17911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, o, q, r, h, c i
	if l1 == l2 {
		c = l1
		goto a
	}
	d = l1 + 1
	if d == l2 {
		c = l1
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if j != 92 {
		c = l1
		goto a
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = base.I32_extend8_s(b)
	f = b + -36
	if 27 < u(f) {
		goto d
	}
	if i(1)<<(uint(f)%32)&134218993 != 0 {
		goto b
	}
d:
	g = b + -94
	if 31 < u(g) {
		goto e
	}
	if i(1)<<(uint(g)%32)&-536870911 != 0 {
		goto b
	}
e:
	if u(b+-91) < 2 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k&1008 != 64 {
		goto f
	}
	l = Fn17864(m, l0, d, l2, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	return l
a:
	return c
f:
	q = Fn17902(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto g
	}
	h = 0
h:
	c = l1 + h
	goto a
b:
	Fn17829(m, l0, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l1 + 2
	}
c:
	return 0
g:
	h = 2
	goto h
}
func Fn17962(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.M
	var g, a, k, d, e, f, l, n, o, q, r, s i
	var c, t j
	_, _ = o, r
	g = m.G0
	a = g - 32
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*J(p.Add(b, v(u(a))+8)) = l1
	k = 150
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(k)
	if l1 < c {
		goto b
	}
	if v(l1) < 4294967296 {
		goto c
	}
	d = 406
d:
	if v(l1) < 2147483648 {
		goto e
	}
	e = d
f:
	f = e
g:
	*H(p.Add(b, v(u(a))+30)) = h(f)
h:
	Fn17963(m, l0, 1, a+8, l2, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	if v(l1) < 18446744071562067968 {
		goto h
	}
	f = 182
	goto g
c:
	d = 470
	goto d
e:
	e = 502
	goto f
i:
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
	return
}
func Fn18248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, j, f, k, l, n, o, q, g, r, d, s, t, w, x i
	var e i
	c = 1
	h = Fn12006(m, l0, l1, c, 2, c, 8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		e = c
		goto b
	}
	f = 1
	k = Fn12006(m, l0, l1, 0, -1, f, 15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = f
		goto b
	}
	n = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(n)
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
	d = r * 36
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto d
	}
	s = 15
	*B(p.Add(a, v(u(l0))+98)) = b(s)
c:
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(x)
	e = 0
b:
	return e
a:
	return 0
d:
	if !(16777215 < u(d)) {
		t = 250
		*B(p.Add(a, v(u(l0))+98)) = b(t)
		goto c
	}
	w = 251
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	goto c
}
func Fn18323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, n, g, o, q, r, s, t, h, w, x, y, z, A, k i
	var C, D, E, F, l, G, H, J, K, L, N, O, c, d i
	var P, Q j
	_ = N
	e = 0
	f = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 244, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = e
		d = f
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 244, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = e
		d = f
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 132, 4)))
	P = m.T0[D].(func(*base.Module, i) j)(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 132, 4)))
	Q = m.T0[H].(func(*base.Module, i) j)(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn46317(m, base.I32_wrap_i64(Q))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	N = Fn29053(m, l1, K, P)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = l1
	d = 0
b:
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	return c
a:
	return 0
}
func Fn18432(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10075608
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9822900
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, c, d, o, q, e, f, r, s, g, h, t i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Fn27414(m, j, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	if l1 == 0 {
	} else {
		l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1195, 1))))
		if -1 < l {
			d = 0
			*B(p.Add(a, v(u(l0))+1195)) = b(d)
			*B(p.Add(a, v(u(l0))+1184)) = b(d)
		} else {
			n = *I(p.Add(a, v(u(l0))+1184))
			c = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(c)
			*I(p.Add(a, v(u(l0))+1188)) = c
		}
		o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1207, 1))))
		if -1 < o {
			f = 0
			*B(p.Add(a, v(u(l0))+1207)) = b(f)
			*B(p.Add(a, v(u(l0))+1196)) = b(f)
		} else {
			q = *I(p.Add(a, v(u(l0))+1196))
			e = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(e)
			*I(p.Add(a, v(u(l0))+1200)) = e
		}
		r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1339, 1))))
		if -1 < r {
			h = 0
			*B(p.Add(a, v(u(l0))+1339)) = b(h)
			*B(p.Add(a, v(u(l0))+1328)) = b(h)
		} else {
			s = *I(p.Add(a, v(u(l0))+1328))
			g = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(g)
			*I(p.Add(a, v(u(l0))+1332)) = g
		}
		t = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1340, 1))) = b(t)
	}
	return
}
func Fn18903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, k, c, l, n, f, g, o, e, x, y, q, z, A, r, s i
	var t, w, C d
	var E j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l1 + 4
	f = k
	g = k
a:
	o = 1
	e = Fn18919(m, l1+8, o, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = E
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, v(u(e))+8)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = e
	y = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	z = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, z, e)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = A + 1
	r = e
	s = o
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	*I(p.Add(a, u(l0))) = r
	return
c:
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = h
b:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_lt(t, w) == 0 {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	f = c
	g = c
	goto a
h:
	f = c
	g = c + 4
	goto a
g:
	if base.F64_lt(w, t) == 0 {
		r = c
		s = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn18907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, c, k, l, e, f, n, d, w, x, o, y, z, q, r i
	var s, t, A, C j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	n = 1
	d = Fn18921(m, l1+8, n, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = C
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	q = d
	r = n
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	*I(p.Add(a, u(l0))) = q
	return
c:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = g
b:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if v(t) <= v(s) {
		goto g
	}
	k = *I(p.Add(a, u(c)))
	if k != 0 {
		c = k
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(v(t) < v(s)) {
		q = c
		r = 0
		goto f
	}
	l = *I(p.Add(a, v(u(c))+4))
	if l != 0 {
		c = l
		goto b
	}
	goto h
d:
	return
}
func Fn18910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, c, k, l, e, f, n, d, w, x, o, y, z, q, r i
	var s, t, A, C j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	n = 1
	d = Fn18923(m, l1+8, n, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = C
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	q = d
	r = n
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	*I(p.Add(a, u(l0))) = q
	return
c:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = g
b:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if t <= s {
		goto g
	}
	k = *I(p.Add(a, u(c)))
	if k != 0 {
		c = k
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(t < s) {
		q = c
		r = 0
		goto f
	}
	l = *I(p.Add(a, v(u(c))+4))
	if l != 0 {
		c = l
		goto b
	}
	goto h
d:
	return
}
func Fn18937(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, o, q, k, l, b i
	var t, w, r, x, y, z, A, B, s, n d
	var C j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
	} else {
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		f = c
		g = e
		for {
			h = i(u(g) >> 1)
			o = f + h<<5
			w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			q = base.F64_lt(w, t)
			if q != 0 {
				k = o + 32
			} else {
				k = f
			}
			if q != 0 {
				l = g + (h ^ -1)
			} else {
				l = h
			}
			if l != 0 {
				f = k
				g = l
				continue
			}
			break
			break
		}
		b = k
	}
	r = d(0)
	if b == c+e<<5 {
		n = r
	} else {
		x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		if base.F64_lt(x, y) != 0 {
			n = r
		} else {
			if b != c {
				A = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				B = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
				s = base.F64_sub(A, B)
			} else {
				z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
				s = z
			}
			C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			n = base.F64_div(s, base.F64_convert_i64_u(C))
		}
	}
	return n
}
func Fn18950(m *base.Module, l0 int32) {
	a := m.M
	var o, f, e, g, q, c, h, r, j, k, s, l, t, d, w, n i
	var x i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o == 0 {
	} else {
		f = 0
		e = f
		g = f
		for {
			q = *I(p.Add(a, v(u(l0))+4))
			c = q + e
			h = c + 36
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
			if r != 1 {
			} else {
				j = 0
				*B(p.Add(a, u(h))) = b(j)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = j
				k = c + 20
				s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				Fn9058(m, s)
				a = m.M
				*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 0
			}
			l = c + 16
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			if t != 1 {
			} else {
				d = 0
				*B(p.Add(a, u(l))) = b(d)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = d
				w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, w)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = d
				*I(p.Add(a, u(c))) = d
			}
			n = g + 1
			x = *I(p.Add(a, v(u(l0))+8))
			if u(n) < u(x) {
				e = e + 56
				g = n
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	return
}
func Fn18967(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, r, w, k, l, b i
	var n, o, x, y, z j
	var s, A, B, C, t, q d
	_ = w
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
	} else {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		f = c
		g = e
		for {
			h = i(u(g) >> 1)
			r = f + h<<5
			o = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
			w = base.B2i32(v(o) < v(n))
			if v(o) < v(n) {
				k = r + 32
			} else {
				k = f
			}
			if v(o) < v(n) {
				l = g + (h ^ -1)
			} else {
				l = h
			}
			if l != 0 {
				f = k
				g = l
				continue
			}
			break
			break
		}
		b = k
	}
	s = d(0)
	if b == c+e<<5 {
		q = s
	} else {
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		if v(x) < v(y) {
			q = s
		} else {
			if b != c {
				B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				C = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
				t = base.F64_sub(B, C)
			} else {
				A = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
				t = A
			}
			z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			q = base.F64_div(t, base.F64_convert_i64_u(z))
		}
	}
	return q
}
func Fn18981(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, r, w, k, l, b i
	var n, o, x, y, z j
	var s, A, B, C, t, q d
	_ = w
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
	} else {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		f = c
		g = e
		for {
			h = i(u(g) >> 1)
			r = f + h<<5
			o = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
			w = base.B2i32(o < n)
			if o < n {
				k = r + 32
			} else {
				k = f
			}
			if o < n {
				l = g + (h ^ -1)
			} else {
				l = h
			}
			if l != 0 {
				f = k
				g = l
				continue
			}
			break
			break
		}
		b = k
	}
	s = d(0)
	if b == c+e<<5 {
		q = s
	} else {
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		if x < y {
			q = s
		} else {
			if b != c {
				B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				C = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
				t = base.F64_sub(B, C)
			} else {
				A = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
				t = A
			}
			z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			q = base.F64_div(t, base.F64_convert_i64_u(z))
		}
	}
	return q
}
func Fn19080(m *base.Module, l0 int32) {
	a := m.M
	var f, c, k, l, n, d, o, q, r, s, e, g, t, w, x, y i
	var h, z, A, C, j, D, E i
	_, _ = r, w
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))) = b(f)
	c = *I(p.Add(a, v(u(l0))+4))
	if c == f {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	m.T0[l].(func(*base.Module, i))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 8))) = 0
	if d == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	e = *I(p.Add(a, v(u(l0))+8))
	if e == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 4)))
	if t == 0 {
		h = e
		goto e
	}
	w = Fn14703(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+8))
	h = y
e:
	Fn27324(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+8))
	Fn27325(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
d:
	j = *I(p.Add(a, v(u(l0))+120))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 26, 1))))
	if D != 1 {
		goto f
	}
	E = 0
	*B(p.Add(a, v(u(j))+26)) = b(E)
f:
	return
a:
	return
}
func Fn19338(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h j
	var k, l, d, e, n, o, q, r, s, t, w, x, y, z, c i
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	k = *I(p.Add(a, v(u(l0))+1412))
	l = *I(p.Add(a, v(u(l0))+1424))
	d = k + l*1120
	g = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 352, 8)))
	if v(f) < v(g) {
		goto e
	}
	e = 1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 1))))
	if n != e {
		goto f
	}
	o = Fn18642(m, l0+2056, l0+1496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1493, 1))) = b(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2616, 8))) = 0
	s = Fn18645(m, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	c = e
c:
	return c
d:
	c = 0
	goto c
e:
	x = Fn18649(m, d, l0+1456, l0+2628, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = 1
		goto c
	}
	h = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = h + 1
	Fn19336(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
b:
	*I(p.Add(a, v(u(l0))+8)) = 3
	goto d
f:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1493, 1))) = b(w)
	goto b
a:
	return 0
}
func Fn20786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, e, f, l, g, n, h i
	var d j
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	if d&512 == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto a
	}
	if c == l1 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = Fn9471(m, e, f)
	a = m.M
	if l == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = 1529782
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = g
	Fn52178(m, 1302, 0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = 1
c:
	m.G0 = b + 16
	return h
a:
	if d&268435456 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
d:
	*J(p.Add(a, v(u(l0))+112)) = d | 512
	h = 0
	goto c
b:
	return 0
}
func Fn20797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, w, k, g, x, y, e, l, z, A, C, d, D, E, F, G i
	var n, c, H, f, o, q, r, K i
	var L, s, t j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if h == 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+32))
	k = h << 2
	g = w
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	if l == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	A = *I(p.Add(a, u(e)))
	C = *I(p.Add(a, v(u(e))+4))
	d = l
e:
	if C == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	E = Fn9471(m, A, D)
	a = m.M
	if E != 0 {
		goto c
	}
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	G = Fn9471(m, z, F)
	a = m.M
	if G != 0 {
		goto c
	}
	c = d
g:
	if c != 0 {
		goto h
	}
	r = 3568
i:
	Fn20798(m, x, e, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	return 1
a:
	return 0
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 4)))
	if H == 1 {
		goto k
	}
	r = 3569
	goto i
b:
	c = 0
	goto g
c:
	n = *I(p.Add(a, u(d)))
	if n != 0 {
		d = n
		goto e
	}
	goto b
k:
	f = *I(p.Add(a, v(u(l0))+20))
	if f != 0 {
		goto l
	}
	o = 4
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4))) = o
	*B(p.Add(a, v(u(c))+495)) = b(base.B2i32(f == 0))
	L = j(*U(p.Add(a, v(u(l0))+24)))
	if f == 1 {
		goto n
	}
	s = 4294967295
o:
	if f != 0 {
		goto p
	}
	t = 11
q:
	*J(p.Add(a, v(u(c))+436)) = L<<32 | t
	q = k + -4
	if q != 0 {
		k = q
		g = g + 4
		goto d
	}
	goto a
l:
	o = 3
	goto m
n:
	s = 3
	goto o
p:
	t = s
	goto q
j:
	return 0
}
func Fn20798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var d, g, a, h, k, l, n, o, e, q, r, f, s i
	var t j
	d = 0
	g = m.G0
	a = g - 32
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(d)
	*I(p.Add(c, v(u(a))+24)) = d
	*I(p.Add(c, v(u(a))+20)) = 15060140
	*J(p.Add(c, v(u(a))+12)) = 0
	Fn20799(m, l0, l1, a+12)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(c, v(u(a))+12))
	*I(p.Add(c, u(a))) = k
	Fn52178(m, l2, 0, a)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = i(*B(p.Add(c, v(u(a))+28)))
	if r != 1 {
		goto b
	}
	f = 0
	*I(p.Add(c, v(u(a))+24)) = f
	*B(p.Add(c, v(u(a))+28)) = b(f)
	s = *I(p.Add(c, v(u(a))+12))
	Fn9058(m, s)
	c = m.M
b:
	m.G0 = a + 32
	return
a:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))))
	if o != 1 {
		goto c
	}
	e = 0
	*I(p.Add(c, v(u(a))+24)) = e
	*B(p.Add(c, v(u(a))+28)) = b(e)
	q = *I(p.Add(c, v(u(a))+12))
	Fn9058(m, q)
	c = m.M
c:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	return
}
func Fn20872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, s, k, t, g, w, l, x, n, y, e, o, q, z, A i
	var c, r, f j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		l = g
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = r
	x = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = y
	*I(p.Add(a, v(u(n))+8)) = l0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = f
	e = 0
	*B(p.Add(a, v(u(l0))+111)) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = f
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(o)
	q = 1
	*I(p.Add(a, v(u(l0))+136)) = q
	*B(p.Add(a, v(u(l0))+132)) = b(q)
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = e
	*I(p.Add(a, v(u(l0))+124)) = l2
	*I(p.Add(a, v(u(l0))+120)) = l1
	*I(p.Add(a, u(l0))) = 9796956
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+180)) = e
	*I(p.Add(a, v(u(l0))+176)) = 15060140
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*J(p.Add(a, v(u(l0))+160)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = f
	A = z | o
	*B(p.Add(a, v(u(l0))+111)) = b(A)
	return l0
}
func Fn21437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, k, l, c, n, o, q, r, s, t, w, x i
	var d, e j
	_ = w
	f = m.G0
	b = f - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if k != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	d = 4294967756
	*J(p.Add(a, v(u(b))+36)) = d
	e = 4294967760
	*J(p.Add(a, v(u(b))+28)) = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 308, 4)))
	*J(p.Add(a, v(u(b))+8)) = e
	*J(p.Add(a, v(u(b))+16)) = d
	w = m.T0[t].(func(*base.Module, i, i, i, i, i) i)(m, l1, b+16, b+44, b+8, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
}
func Fn21464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, J, f, o, e, q, K, g, r, k, L, N, s i
	var O, P, t, Q, R, S, T, w, U, V, W, x, X, Y, Z, aa i
	var ab, ac, l i
	var d, y, z, A, n, C, D j
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 160, 4)))
	d = base.I64_extend_i32_u(l2)
	J = m.G0
	f = J - 16
	m.G0 = f
	if !(-1 < d) {
	}
	o = Fn65655(m, f+15, d)
	a = m.M
	e = c + o
	if o&1 != 0 {
		goto c
	}
	g = e
	A = d
d:
	if u(g) <= u(c) {
		goto e
	}
	r = g
	n = A
f:
	k = r + -2
	C = 100
	D = base.I64_div_u_s(n, C)
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(n-D*C)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(L)
	if u(c) < u(k) {
		r = k
		n = D
		goto f
	}
e:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(N)
	m.G0 = f + 16
	s = 1
	O = Fn21474(m, l0, l1, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		l = s
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G+l1*112)), 56, 4)))
	U = Fn9478(m, w)
	a = m.M
	V = Fn21516(m, S+68, w, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		l = s
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+20))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn21516(m, Z+80, c, e-c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = ab
b:
	m.G0 = c + 32
	return l
c:
	q = e + -1
	y = 10
	z = base.I64_div_u_s(d, y)
	K = base.I32_wrap_i64(d-z*y) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(K)
	g = q
	A = z
	goto d
a:
	return 0
}
func Fn21566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, f, g, y, z, o, A, C, l, n, q, r, s, t, D i
	var E, F, G, K, w, L, x, N, O, P i
	var e j
	_ = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = l3
	*I(p.Add(a, v(u(l0))+160)) = l2
	*I(p.Add(a, v(u(l0))+152)) = 10233016
	*I(p.Add(a, v(u(l0))+156)) = l1
	c = l0 + 168
	d = 0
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
	*I(p.Add(a, v(u(c))+36)) = l0 + 200
	*I(p.Add(a, v(u(c))+60)) = l0 + 224
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+244)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+252)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = d
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*I(p.Add(a, v(u(c))+96)) = l0 + 260
	*I(p.Add(a, v(u(c))+92)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, v(u(c))+116)) = l0 + 280
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+300)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+308)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = d
	*J(p.Add(a, v(u(c))+232)) = e
	*B(p.Add(a, v(u(c))+216)) = b(f)
	*B(p.Add(a, v(u(c))+200)) = b(f)
	*B(p.Add(a, v(u(c))+184)) = b(f)
	*B(p.Add(a, v(u(c))+168)) = b(f)
	*B(p.Add(a, v(u(c))+152)) = b(f)
	*I(p.Add(a, v(u(c))+244)) = g
	*I(p.Add(a, v(u(c))+248)) = l0 + 412
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = d
	*I(p.Add(a, v(u(c))+268)) = d
	y = 256
	*I(p.Add(a, v(u(c))+260)) = l0 + 424
	*I(p.Add(a, v(u(c))+256)) = g
	*I(p.Add(a, v(u(c))+272)) = g
	*I(p.Add(a, v(u(c))+276)) = l0 + 440
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = g
	*I(p.Add(a, v(u(c))+288)) = l0 + 452
	*I(p.Add(a, v(u(c))+300)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = e
	*H(p.Add(a, v(u(c))+296)) = h(y)
	z = 10233400
	o = *I(p.Add(a, base.MemoryEA(m, 10233400, 4, 4)))
	*I(p.Add(a, u(l0))) = o
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 10233400, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4))) = C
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
	t = *I(p.Add(a, k[26]))
	*I(p.Add(a, u(l0))) = t
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 10233400, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+D)), 0, 4))) = E
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+-16)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 10233400, 16, 4)))
	*I(p.Add(a, v(u(l0))+120)) = 0
	*J(p.Add(a, v(u(l0))+124)) = 0
	*I(p.Add(a, v(u(l0))+116)) = l0 + 112
	*I(p.Add(a, v(u(l0))+112)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 0, 4))) = K
	w = l5 + l6
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	x = 1
	N = i(u(L)>>3) & x
	*B(p.Add(a, v(u(l0))+132)) = b(N)
	*I(p.Add(a, u(l0))) = 10233120
	*I(p.Add(a, v(u(l0))+152)) = 10233276
	*I(p.Add(a, u(c))) = 10233380
	O = i(*B(p.Add(a, u(w))))
	*I(p.Add(a, v(u(l0))+148)) = 0
	*I(p.Add(a, v(u(l0))+136)) = l4
	*I(p.Add(a, v(u(l0))+144)) = l0 + 140
	*I(p.Add(a, v(u(l0))+140)) = 14814388
	P = i(u(O)>>2) & x
	*B(p.Add(a, v(u(l0))+133)) = b(P)
	return l0
}
func Fn21643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	*I(p.Add(a, v(u(l0))+116)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = q + 1
	goto d
}
func Fn21869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	*I(p.Add(a, v(u(l0))+124)) = q + 1
	goto d
}
func Fn21888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = q + 1
	goto d
}
func Fn22591(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, j, c, k, l, n, o, q, d, e, r, s, t i
	var w, x, y i
	_, _ = n, t
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10270860
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if g != 1 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4)))
	if j == 0 {
		goto b
	}
	c = 0
	*I(p.Add(a, v(u(b))+260)) = c
	*I(p.Add(a, v(u(b))+288)) = c
	*I(p.Add(a, v(u(b))+220)) = c
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 480, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	d = *I(p.Add(a, v(u(l0))+28))
	e = 0
	*I(p.Add(a, v(u(l0))+28)) = e
	if d == e {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = *I(p.Add(a, v(u(l0))+20))
	if x == 0 {
		goto e
	}
	Fn22475(m, l0+12, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	return l0
c:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn22603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, h, j, e, f, k, l, y, z, A, B, n, d, o, q i
	var C, D, E, F, r, c, s, t, w, G, x, H i
	b = l1
	g = l1
b:
	h = 1
	j = b << (uint(h) % 32)
	e = j + 2
	f = j | h
	if u(l2) <= u(f) {
		d = g
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k+b<<(uint(l)%32))), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k+f<<(uint(l)%32))), 0, 4)))
	A = Fn22605(m, l0, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	n = b
e:
	d = n
c:
	if u(l2) <= u(e) {
		c = d
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = 2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+d<<(uint(q)%32))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o+e<<(uint(q)%32))), 0, 4)))
	E = Fn22605(m, l0, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	r = d
h:
	c = r
f:
	if c != b {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		t = 2
		w = s + b<<(uint(t)%32)
		G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
		x = s + c<<(uint(t)%32)
		H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
		*I(p.Add(a, u(w))) = H
		*I(p.Add(a, u(x))) = G
		b = c
		g = c
		goto b
	}
i:
	return
a:
	return
d:
	n = f
	goto e
g:
	r = e
	goto h
	goto i
}
func Fn22635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn22763(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, k, t, e, l, n, w, x, c, o, q, r, y, f i
	var s, z, A, B i
	var d j
	_ = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10271304
	b = l0 + 116
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		k = 18399584
		*I(p.Add(a, v(u(b))+8)) = k
		*I(p.Add(a, v(u(b))+4)) = k
		t = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = t
		e = g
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
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 8))) = d
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = n
	*J(p.Add(a, v(u(l0))+80)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 4))) = n
	w = Fn22768(m, l0+104)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	c = l0 + 16
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == 0 {
	} else {
		q = 0
		*I(p.Add(a, u(c))) = q
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = q
		r = 18399584
		*I(p.Add(a, v(u(c))+8)) = r
		*I(p.Add(a, v(u(c))+4)) = r
		y = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(c))+12)) = y
		f = o
		for {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			Fn9058(m, f)
			a = m.M
			if s != 0 {
				f = s
				continue
			}
			break
			break
		}
	}
	z = i(*S(p.Add(a, v(u(l0))+15)))
	if -1 < z {
	} else {
		A = *I(p.Add(a, v(u(l0))+4))
		B = *I(p.Add(a, v(u(l0))+12))
		Fn9018(m, A, B&2147483647)
		a = m.M
	}
	return l0
}
func Fn22821(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, b, k, l, n, t, w, x, f, o, y, q, d, r, z i
	var c, A, B, C, D, E, e, F i
	var g, G j
	h = 0
	s = m.G0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = g
	*I(p.Add(a, u(l0))) = 10271828
	*J(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+10)), 0, 8))) = g
	b = l0 + 32
	*I(p.Add(a, v(u(l0))+36)) = b
	*I(p.Add(a, v(u(l0))+32)) = b
	k = l0 + 24
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+43)), 0, 4))) = h
	l = l0 + 20
	n = l0 + 4
	Fn22822(m, n, 12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		w = i(m.ExcTag)
		G = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = s
		x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		if x == 0 {
		} else {
			*I(p.Add(a, v(u(b))+8)) = 0
			f = *I(p.Add(a, v(u(b))+4))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			y = *I(p.Add(a, u(b)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = q
			*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = o
			if f == b {
			} else {
				d = f
				for {
					r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
					Fn22824(m, d+8, z)
					a = m.M
					Fn9018(m, d, 20)
					a = m.M
					if r != b {
						d = r
						continue
					}
					break
					break
				}
			}
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		if c == 0 {
		} else {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn22824(m, l, A)
			a = m.M
			B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn22824(m, l, B)
			a = m.M
			C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < C {
			} else {
				D = *I(p.Add(a, v(u(c))+16))
				E = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, D, E&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		if e == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
			F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			Fn9018(m, e, F-e)
			a = m.M
		}
		{
			m.ExcTag = u(w)
			m.ExcVals[0] = v(G)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn23220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, h, j, f, k, l, n, o, q, r, s, t, w i
	var x, y, c i
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 0 {
		goto d
	}
	e = 0
	Fn52178(m, 6001, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 16
	return c
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 4)))
	if j != 0 {
		goto c
	}
	f = l0 + 1432
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, 0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+216))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = q
	Fn52178(m, 6002, 0, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*I(p.Add(a, v(u(l0))+1432)) = 0
		c = 1
		goto b
	}
a:
	return 0
c:
	c = 0
	goto b
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, s, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = 1
		goto b
	}
	goto c
	goto c
}
func Fn23290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, n, o, K, L, N, q, O, r, P, s, Q, R, t, S, e i
	var T, f, w, c, x, V, g, y, k, W, X, Y, Z, aa, z, ab i
	var ac, ad i
	var ae, d, A, C, D, l, E, F j
	_ = P
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = *I(p.Add(a, v(u(l2))+4))
	o = n + 1064
	if u(o) <= u(G) {
		q = n
		goto b
	}
	K = Fn28751(m, l2, o, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(l2))+4))
	q = N
b:
	O = *I(p.Add(a, u(l2)))
	r = O + q
	P = 0
	ae = *J(p.Add(a, base.MemoryEA(m, 0, 1516301, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = ae
	s = 8
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 1516309, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(Q)
	R = *I(p.Add(a, v(u(l2))+4))
	t = R + s
	*I(p.Add(a, v(u(l2))+4)) = t
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))))
	S = *I(p.Add(a, u(l2)))
	e = S + t
	T = m.G0
	f = T - 16
	m.G0 = f
	if !(-1 < d) {
	}
	w = Fn65655(m, f+15, d)
	a = m.M
	c = e + w
	if w&1 != 0 {
		goto d
	}
	g = c
	D = d
e:
	if u(g) <= u(e) {
		goto f
	}
	y = g
	l = D
g:
	k = y + -2
	E = 100
	F = base.I64_div_u_s(l, E)
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(l-F*E)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(W)
	if u(e) < u(k) {
		y = k
		l = F
		goto g
	}
f:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(X)
	m.G0 = f + 16
	Y = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = c - Y
	Z = 32
	*B(p.Add(a, u(c))) = b(Z)
	aa = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = aa + 1
	z = *I(p.Add(a, v(u(l0))+104))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 220, 4)))
	m.T0[ac].(func(*base.Module, i, i, i, i))(m, z, l1, l2, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	x = c + -1
	A = 10
	C = base.I64_div_u_s(d, A)
	V = base.I32_wrap_i64(d-C*A) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(V)
	g = x
	D = C
	goto e
}
func Fn23467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, d, z, h, l, n, e, o, b, A, B, q, C, D, f, E i
	var F, c, r, s, t, G, g, w i
	var x j
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, v(u(l0))+112))
	z = base.B2i32(d < 0)
	if d < 0 {
		h = y
	} else {
		h = l0 + 116
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if d < 0 {
		n = l
	} else {
		n = d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+n<<2+-4)), 0, 4)))
	if d < 0 {
		*I(p.Add(a, v(u(l0))+120)) = l + -1
	} else {
		*I(p.Add(a, v(u(l0))+112)) = d + -1
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = 0
	*I(p.Add(a, v(u(l1))+v(k[27]))) = b
	A = *I(p.Add(a, v(u(l1))+1024))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1096, 4)))
	if B != 2 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 4))) = q
		C = *I(p.Add(a, v(u(b))+632))
		D = *I(p.Add(a, v(u(b))+636))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 652, 4))) = q + C + D
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = f
	*I(p.Add(a, v(u(b))+44)) = f
	*I(p.Add(a, v(u(b))+52)) = f
	*I(p.Add(a, v(u(b))+56)) = 14814388
	*I(p.Add(a, v(u(b))+48)) = b + 52
	*I(p.Add(a, v(u(b))+60)) = b + 56
	Fn52153(m, b+4)
	a = m.M
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+636)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 628, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 644, 4))) = 1
	E = *I(p.Add(a, v(u(l1))+v(k[27])))
	Fn25218(m, E, l1, e+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return
	}
	c = e + 20
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r == 0 {
	} else {
		s = 0
		*I(p.Add(a, u(c))) = s
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = s
		t = 18399584
		*I(p.Add(a, v(u(c))+8)) = t
		*I(p.Add(a, v(u(c))+4)) = t
		G = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(c))+12)) = G
		g = r
		for {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			Fn9058(m, g)
			a = m.M
			if w != 0 {
				g = w
				continue
			}
			break
			break
		}
	}
	Fn9018(m, e, 672)
	a = m.M
	return
}
func Fn23490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, g, h, j, l, n, o, q, r, s, t, e, w i
	b = -4
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[28]))), 0, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if f != 7 {
		goto d
	}
	if l1 != 18 {
		goto a
	}
	d = 18
	g = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i, i, i, i) i)(m, 15078284, 850271, d, l0, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[28]))), 0, 4)))
	return w
f:
	return 0
a:
	e = b + 4
	if u(e) <= 123 {
		b = e
		goto c
	}
	goto f
d:
	n = *I(p.Add(a, v(u(c))+4))
	if n != l1 {
		goto a
	}
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i, i, i) i)(m, 15078284, o, l1, l0, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto e
	}
	goto a
b:
	return 0
}
func Fn23508(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, f, g, h, k i
	var b, l, c j
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10277592
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if b&2199023255552 == 0 {
		goto c
	}
	if b&496 == 48 {
		goto a
	}
	if b&8 != 0 {
		c = b
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 0 {
		c = b
		goto b
	}
	*J(p.Add(a, v(u(l0))+16)) = b | 8
	Fn9058(m, d+-9)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	l = *J(p.Add(a, v(u(l0))+16))
	c = l
b:
	if c&549755813376 == 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+16)) = c & -4947802324481
a:
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	return l0
d:
	m.ExcPending = 0
	m.G0 = e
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
func Fn23934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, h, l, d, g, e, j, k, n, o, q i
	c = 0
a:
	f = l3 + c
	if c == 192 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(h)
	if h != 0 {
		c = c + 1
		goto a
	}
c:
	d = 0
	g = -10 - c
d:
	e = f + d
	if d == 192 {
		goto e
	}
	j = 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+j)), 0, 1))) = b(k)
	if k != 0 {
		d = d + j
		g = g + -1
		goto d
	}
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 4))) = o
	q = *I(p.Add(a, v(u(l0))+1712))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+6)), 0, 4))) = q
	return 0 - g
b:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(l)
	goto c
e:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))) = b(n)
	goto f
}
func Fn24145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, b, k, d, l, n, o, q, r, s, e, t, w i
	var x i
	var y j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = Fn9782(m, c+4, g, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn24146(m, l0+28, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	e = 0
d:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
e:
	m.G0 = c + 16
	return e
b:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < o {
		goto f
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	e = s
	goto d
}
func Fn24868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, l, g, n, h, o, q, k, r, s, c, d, t i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = b + 1
	*I(p.Add(a, u(l1))) = f
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if l != 117 {
		d = f
		goto a
	}
	g = b + 2
	*I(p.Add(a, u(l1))) = g
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if n != 108 {
		d = g
		goto a
	}
	h = b + 3
	*I(p.Add(a, u(l1))) = h
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if o != 108 {
		d = h
		goto a
	}
	*I(p.Add(a, u(l1))) = b + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	k = *I(p.Add(a, v(u(l2))+44))
	if 23 < q-k {
		c = k
		goto b
	}
	Fn17616(m, l2+32, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l2))+44))
	c = s
b:
	*I(p.Add(a, v(u(l2))+44)) = c + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 3
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = d - t
	return
c:
	return
}
func Fn24886(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.M
	var g, a, k, d, e, f, l, n, o, q, r, s i
	var c, t j
	_, _ = o, r
	g = m.G0
	a = g - 32
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*J(p.Add(b, v(u(a))+8)) = l1
	k = 150
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(k)
	if l1 < c {
		goto b
	}
	if v(l1) < 4294967296 {
		goto c
	}
	d = 406
d:
	if v(l1) < 2147483648 {
		goto e
	}
	e = d
f:
	f = e
g:
	*H(p.Add(b, v(u(a))+30)) = h(f)
h:
	Fn24887(m, l0, 1, a+8, l2, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	if v(l1) < 18446744071562067968 {
		goto h
	}
	f = 182
	goto g
c:
	d = 470
	goto d
e:
	e = 502
	goto f
i:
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
	return
}
func Fn25021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, g, h, o, d, e, q, r, s, t, j, c, k, w, x, l i
	var f i
	n = m.G0
	g = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if h == 0 {
		f = g
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, v(u(l0))+16))
	e = l2&-8 + 8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = d + e
	j = h
	c = d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = c
	if c == 0 {
		f = g
		goto a
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, c, l1, l2)
d:
	k = 0
	w = *I(p.Add(a, v(u(l0))+64))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(x+l2+1)), 0, 1))) = b(k)
	l = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = l2
	*I(p.Add(a, v(u(l0))+64)) = l + 8
	f = k
a:
	return f
b:
	q = Fn52150(m, l0+12, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		t = *I(p.Add(a, v(u(l0))+64))
		j = t
		c = q
		goto c
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn25089(m *base.Module, l0 int32) {
	a := m.M
	var s, t, c, g, w, x, y, z, A, C, D, k, d, h, E, F i
	var G, H, l, e, f, n, o, q, J, j, r i
	_ = y
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 1))))
	if s != 1 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+224))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = g
	*I(p.Add(a, v(u(c))+260)) = g
	*I(p.Add(a, v(u(c))+220)) = g
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 480, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(l0))+268)) = b(A)
c:
	C = *I(p.Add(a, v(u(l0))+224))
	Fn27324(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+48))
	if k == 0 {
		goto d
	}
	d = k
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	m.T0[F].(func(*base.Module, i))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+48)) = h
	if h != 0 {
		d = h
		goto e
	}
d:
	H = *I(p.Add(a, v(u(l0))+240))
	l = i(u(H) >> 1)
	*I(p.Add(a, v(u(l0))+236)) = l
	*I(p.Add(a, v(u(l0))+232)) = l
	e = l0 + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto b
	}
	n = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = 0
	*I(p.Add(a, u(f))) = q
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = J - n
	if o == q {
		goto b
	}
	j = o
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn9058(m, j)
	a = m.M
	if r != 0 {
		j = r
		goto f
	}
b:
	return
a:
	return
}
func Fn25217(m *base.Module, l0 int32) {
	a := m.M
	var g, e, c, f, h, d, j, k, l, b, n, o, q i
	g = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if e == 0 {
		goto a
	}
	c = e
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4)))
	h = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+8))
	if u(h-d) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = d + 8
	b = d
d:
	if b != 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
f:
	if f != 0 {
		c = f
		goto b
	}
a:
	return
c:
	j = Fn52150(m, l0+4, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l0))+60)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(l0))+64)) = q + 1
	goto f
}
func Fn25501(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, o, c, d, j, e, k, q, l, n, f, r, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto c
	}
	b = g
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	if h == 0 {
		goto e
	}
	Fn26708(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+300)) = 0
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 536, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(b))+532))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4))) = c
b:
	j = *I(p.Add(a, v(u(b))+528))
	if j == 0 {
		goto f
	}
	e = j
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn25501(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto g
	}
f:
	l = *I(p.Add(a, v(u(b))+520))
	if l != 0 {
		b = l
		goto d
	}
c:
	n = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = f
	if f == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = n
h:
	Fn27414(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn27415(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn25524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, d, e, c, f, q, r, g, s, h, t, w i
	var x, y, z, j, A, B i
	_, _, _ = n, t, A
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 932, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if l == 0 {
		goto b
	}
	n = Fn28764(m, l2, 1476966, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+32))
	e = *I(p.Add(a, v(u(b))+36))
	if d == e {
		goto c
	}
	c = d
	f = 1
d:
	q = *I(p.Add(a, v(u(b))+28))
	r = *I(p.Add(a, v(u(b))+48))
	g = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(g)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s+c&255<<(uint(g)%32))), 0, 4)))
	if f&1 != 0 {
		goto e
	}
	t = Fn9813(m, l2, 44)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 220, 4)))
	m.T0[y].(func(*base.Module, i, i, i, i))(m, h, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = c + 1
	if e != j {
		c = j
		f = 0
		goto d
	}
c:
	A = Fn9813(m, l2, 41)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn25564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, l, n, g, o, c, h, q, r, d, s, t, w, x i
	var j, y, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e == f {
		goto d
	}
	b = e
e:
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	g = 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+n<<(uint(g)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+b&255<<(uint(g)%32))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	if h == 0 {
		goto f
	}
	q = Fn25564(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
f:
	d = *I(p.Add(a, v(u(c))+56))
	if d == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if t == 3 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 276, 4)))
	j = m.T0[x].(func(*base.Module, i, i) i)(m, d, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1060, 4))) = j
	if j == 0 {
		goto b
	}
g:
	k = b + 1
	if f != k {
		b = k
		goto e
	}
d:
	return 0
b:
	return 1
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1060, 4))) = d
	goto g
}
func Fn25591(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, n, d, o, e, q, w, x, r, f, g, h, j, y, s i
	var t, k, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	l = 1
	*I(p.Add(a, v(u(l0))+48)) = c + l
	n = *I(p.Add(a, v(u(l0))+28))
	d = n + l
	*I(p.Add(a, v(u(l0))+28)) = d
	o = 1038
	e = *I(p.Add(a, v(u(l0))+24))
	if u(e) <= u(d) {
		b = o
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+16))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+w)), 0, 1))))
	if x != 4 {
		b = o
		goto a
	}
	r = 2
	f = n + r
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+48)) = c + r
	g = 1049
	if u(e) <= u(f) {
		b = g
		goto a
	}
	h = c + 3
	j = f
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+y)), 0, 1))))
	if s == 4 {
		goto d
	}
	if 2 <= u(s+-8) {
		b = g
		goto a
	}
	return 1038
a:
	return b
b:
	b = g
	goto a
d:
	*I(p.Add(a, v(u(l0))+48)) = h
	t = 1
	k = j + t
	*I(p.Add(a, v(u(l0))+28)) = k
	if k != e {
		h = h + t
		j = k
		goto c
	}
	goto b
	goto b
}
func Fn25828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, e, f, s, t, c, w, g, d, h, k, x, l, n i
	var y, o, z i
	var A j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(q) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = (l1*12 + 7) & -8
	if u(r-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = e + f
	c = e
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	s = Fn52150(m, b, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto c
	}
	return 0
d:
	w = *I(p.Add(a, v(u(l0))+8))
	if w == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	k = c + d
	x = *I(p.Add(a, v(u(l0))+4))
	l = x + d
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = A
	n = 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 4))) = y
	o = h + 1
	z = *I(p.Add(a, v(u(l0))+8))
	if u(o) < u(z) {
		d = d + 12
		h = o
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn25907(m *base.Module, l0 int32) {
	a := m.M
	var E, c, F, l, d, e, G, H, n, o, g, K, q, r, s, L i
	var h, t, w, N, O, P, x, Q, R, S, T, U, y, V i
	var z, f, W, X, A, k, C, D, Y j
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if E == 100 {
		goto e
	}
	c = l0
i:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))))
	if F != 0 {
		goto b
	}
	z = 0
	l = *I(p.Add(a, u(c)))
	if l == 100 {
		k = z
		goto c
	}
	d = c
	f = z
	e = l
f:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 1))))
	if G != 1 {
		goto d
	}
	if e == 2 {
		goto j
	}
	switch e {
	case 0, 3, 4:
		g = d
		goto g
	case 1:
		goto k
	case 2:
		goto d
	default:
	}
	if e != 101 {
		goto d
	}
	g = d
g:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	C = f
	D = W
l:
	s = *I(p.Add(a, v(u(c))+80))
	if s == 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+76))
	h = L
	t = s << 2
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 192, 4)))
	Y = m.T0[O].(func(*base.Module, i) j)(m, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	if base.B2i32(Y&(D|C) == 0) == 0 {
		goto n
	}
	x = t + -4
	if x == 0 {
		goto o
	}
	h = h + 4
	t = x
	goto m
e:
	return
a:
	T = *I(p.Add(a, v(u(c))+32))
	Fn25907(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
	y = *I(p.Add(a, v(u(c))+36))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if V != 100 {
		c = y
		goto i
	}
	goto e
b:
	S = *I(p.Add(a, v(u(c))+80))
	if S == 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+80)) = 0
	goto a
c:
	C = k
	D = 0
	goto l
p:
	k = A
	goto c
d:
	K = *I(p.Add(a, v(u(d))+32))
	X = Fn25934(m, K)
	a = m.M
	A = X | f
	q = *I(p.Add(a, v(u(d))+36))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r != 100 {
		d = q
		f = A
		e = r
		goto f
	}
	goto p
j:
	n = *I(p.Add(a, v(u(d))+32))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o != 100 {
		d = n
		e = o
		goto f
	}
	k = f
	goto c
k:
	H = *I(p.Add(a, v(u(d))+36))
	g = H
	goto g
o:
	R = i(*B(p.Add(a, v(u(c))+120)))
	if R != 1 {
		goto a
	}
	goto b
n:
	Q = 1
	*B(p.Add(a, v(u(c))+120)) = b(Q)
	goto b
h:
	return
}
func Fn25944(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var e, o, b, f, g, q, r, s, h, k, t, c, d, l, w, x i
	var y, z i
	var A, n j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if e == 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+60))
	b = o
	f = e << 2
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	A = m.T0[r].(func(*base.Module, i) j)(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(A&l1 == 0) == 0 {
		goto d
	}
	h = f + -4
	if h != 0 {
		b = b + 4
		f = h
		goto c
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if k != 0 {
		goto e
	}
	return 0
d:
	return 1
a:
	return 0
e:
	t = *I(p.Add(a, v(u(l0))+76))
	c = t
	d = k<<2 + -4
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 192, 4)))
	n = m.T0[x].(func(*base.Module, i) j)(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = base.B2i32(n&l1 != 0)
	if n&l1 != 0 {
		goto g
	}
	if d != 0 {
		c = c + 4
		d = d + -4
		goto f
	}
g:
	return z
}
func Fn26033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, e, f, s, t, c, w, g, d, h, k, x, l, n i
	var y, o, z i
	var A j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(q) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = (l1*12 + 7) & -8
	if u(r-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = e + f
	c = e
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	s = Fn52150(m, b, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto c
	}
	return 0
d:
	w = *I(p.Add(a, v(u(l0))+8))
	if w == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	k = c + d
	x = *I(p.Add(a, v(u(l0))+4))
	l = x + d
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = A
	n = 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 4))) = y
	o = h + 1
	z = *I(p.Add(a, v(u(l0))+8))
	if u(o) < u(z) {
		d = d + 12
		h = o
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn26244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j, k, l, b, n, o, q i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(h-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	j = Fn52150(m, c, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q + 1
	goto d
}
func Fn26637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, c, e, h, l, n, f, o, q, r, s, t, w, x i
	var y, z j
	_, _, _, _ = h, o, r, w
	d = 0
	g = m.G0
	c = g - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(d)
	*I(p.Add(a, v(u(c))+40)) = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+36)) = e
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+28)) = y
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = e
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = z
	if l2 == d {
		f = e
		goto b
	}
	h = Fn9813(m, l3, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, k[23]))
	f = n
b:
	o = Fn44023(m, l0, f, c+28, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28764(m, l3, 1015363, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, k[23]))
	w = Fn44023(m, l0, t, c+8, l3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = c + 48
		return
	}
a:
	return
}
func Fn26903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, k, s, t, w, f, l, x, n, y, d, z, c, A, C i
	var D, E, g, F, G, K, L, N, O, P, Q, R, S, o, T i
	var q j
	_ = P
	r = m.G0
	e = r - 16
	m.G0 = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if s == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 68, 4)))
	f = k
e:
	l = f + 20
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if x == 0 {
		goto b
	}
	n = Fn9798(m, 212)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	d = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = Fn13123(m, n, w+256, d, d, z)
	a = m.M
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = q
	*I(p.Add(a, u(c))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(d)
	*I(p.Add(a, v(u(c))+204)) = d
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*I(p.Add(a, v(u(c))+196)) = d
	A = 65535
	*H(p.Add(a, v(u(c))+192)) = h(A)
	*I(p.Add(a, v(u(c))+188)) = d
	*B(p.Add(a, v(u(c))+184)) = b(d)
	*I(p.Add(a, v(u(c))+180)) = d
	*J(p.Add(a, v(u(c))+172)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+48)) = 2
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 76, 4)))
	if g == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 384, 4)))
	if u(F+-15) < 2 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 400, 4)))
	*I(p.Add(a, v(u(g))+400)) = G + 1
c:
	K = *I(p.Add(a, u(l)))
	Fn26898(m, c+56, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+1024))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	P = Fn12335(m, O+32, e+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(e))+12))
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 109, 1))) = b(S)
b:
	o = f + 28
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if T != 0 {
		f = o
		goto e
	}
d:
	m.G0 = e + 16
	return 0
a:
	return 0
}
func Fn27013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, c, e, j, l, n, o, q, r, f, g, s, t, w, x i
	_, _, _ = n, q, w
	d = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = Fn9478(m, e)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = j
	*I(p.Add(a, v(u(c))+16)) = l
	n = Fn28763(m, l0, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9813(m, l0, 46)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(c))+12)) = f
	g = 0
	s = *I(p.Add(a, k[23]))
	t = Fn9478(m, f)
	a = m.M
	*B(p.Add(a, v(u(c))+28)) = b(g)
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+20)) = s
	*I(p.Add(a, v(u(c))+16)) = t
	w = Fn28763(m, l0, c+12)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = c + 32
		return
	}
a:
	return
}
func Fn27170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, b, o, g, q, r, f, h, j, k, l, s, t, w, x i
	var y, z, A, C, d, D, c i
	e = 0
	if l1 == e {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if n == 0 {
		c = e
		goto a
	}
	b = 0
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	g = o + b*24
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 18, 1))))
	if q&4 != 0 {
		c = b
		goto a
	}
	r = i(*H(p.Add(a, v(u(g))+16)))
	f = 0
	h = l0 + 112
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == 0 {
		goto d
	}
	if u(f) < u(r) {
		f = f + 1
		h = j
		goto c
	}
d:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+b<<3)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, l, s, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if A != 0 {
		c = b
		goto a
	}
	d = b + 1
	if d == l1 {
		c = d
		goto a
	}
	D = *I(p.Add(a, v(u(l3))+12))
	if u(d) < u(D) {
		b = d
		goto b
	}
	c = d
a:
	return c
e:
	return 0
}
func Fn27530(m *base.Module) int32 {
	a := m.M
	var l, e, f, b, n, o, q, g, r, s, t, w, h, j, c, x i
	var y, z, k, A, B, C, d i
	_, _, _, _, _, _, _, _, _, _ = n, o, q, r, t, x, y, z, A, C
	l = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17907324, 4)))
	if e == l {
		goto b
	}
	f = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(132), 4))), base.Ui32(f)))
	o = 0
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if g != 0 {
		goto d
	}
	r = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(132), 4))), base.Ui32(i(1))))
b:
	w = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17907328, 4)))
	if h == w {
		goto a
	}
	j = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(132), 4))), base.Ui32(j)))
	y = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if k != 0 {
		goto e
	}
	A = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(132), 4))), base.Ui32(i(1))))
a:
	d = 0
c:
	return d
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	t = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(132), 4))), base.Ui32(i(1))))
	if s != 0 {
		d = f
		goto c
	}
	goto b
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(132), 4))), base.Ui32(i(1))))
	if B != 0 {
		d = j
		goto c
	}
	goto a
	goto a
}
func Fn28206(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, l, n, o, q, g, r, s, t, w, c, x, y, z, A i
	var C, D, j, d, E, e i
	f = 0
	k = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1689, 2))) = h(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1707, 1))) = b(f)
	l = i(*B(p.Add(a, v(u(l0))+1706)))
	if l != 1 {
		e = f
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn13846(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 260, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, g, 24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+4))
	Fn14698(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 572, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		e = 1
		goto b
	}
	Fn23914(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1784, 4)))
	d = 0
	*I(p.Add(a, v(u(l0))+1784)) = d
	if j == d {
		goto d
	}
	Fn9058(m, j)
	a = m.M
d:
	E = 0
	*B(p.Add(a, v(u(l0))+1780)) = b(E)
	e = d
b:
	return e
c:
	return 1
a:
	return 0
}
func Fn28405(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, e, n, o, q, r, f, g, s, t, w, x, y, h i
	var z, c i
	var d j
	k = m.G0
	b = k - 64
	m.G0 = b
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1464, 4)))
	e = *I(p.Add(a, v(u(l0))+1380))
	*I(p.Add(a, v(u(l0))+1464)) = l + e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = d
	*J(p.Add(a, v(u(b))+24)) = d
	*I(p.Add(a, v(u(b))+8)) = 0
	*J(p.Add(a, v(u(b))+40)) = base.I64_extend_i32_u(e)
	n = *I(p.Add(a, v(u(l0))+968))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, v(u(l0))+920))
	r = *I(p.Add(a, v(u(l0))+948))
	*J(p.Add(a, v(u(b))+16)) = base.I64_extend_i32_s(o + q - r)
	f = 1
	g = l0 + 1104
	s = *I(p.Add(a, v(u(l0))+1104))
	t = Fn52318(m, g, s, 15915, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = f
		goto b
	}
	x = Fn28406(m, l0, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = f
		goto b
	}
	h = 0
	Fn52310(m, g, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = h
b:
	m.G0 = b + 64
	return c
a:
	return 0
}
func Fn28488(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, n, o, q, c, r, s, t, w, x i
	var y, b, d, z, A, C, D, E, F i
	_ = l
	e = m.G0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if h != 0 {
		goto c
	}
	c = 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn45884(m, s, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if x != 1 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A != 0 {
		goto e
	}
	Fn28456(m, b, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn44974(m, d, b, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = Fn14683(m, k, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = base.B2i32(q != 0)
	goto d
e:
	Fn44975(m, d, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	return 0
}
func Fn28490(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, t, w, l, x, d, y, n, z, A, e, f, C, c, D i
	var g, o, E, F i
	var G, q j
	r = m.G0
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 172, 4))) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 1440, 8)))
	*J(p.Add(a, v(u(d))+1440)) = G & -1048577
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6216, 4)))
	*I(p.Add(a, v(u(d))+v(k[29]))) = y & -8194
	n = *I(p.Add(a, v(u(d))+v(k[30])))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+36)), 0, 4))) = l
	Fn28517(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 4))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 176, 1))) = b(f)
	*B(p.Add(a, v(u(e))+168)) = b(f)
	*I(p.Add(a, u(e))) = -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if D != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+40)) = -1
c:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = q
	g = 0
	*I(p.Add(a, v(u(c))+308)) = g
	*J(p.Add(a, v(u(c))+296)) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 2))) = h(g)
	Fn22830(m, c+320)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 1))) = b(g)
	Fn52153(m, c+220)
	a = m.M
	o = 0
	Fn52178(m, 1402, o, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn28905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, w, e, k, c, f, x, y, l, g, q, r, z, n, h, A i
	var C, d, D, E, F, G, o, s, j i
	t = l2
	w = m.G0
	e = w - 16
	m.G0 = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k == c {
		g = k
		goto b
	}
	f = k
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == 5 {
		g = f
		goto b
	}
	l = f + 4
	if l != c {
		f = l
		goto e
	}
	g = l
b:
	if g != c {
		goto f
	}
	j = 0
a:
	m.G0 = e + 16
	return j
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(t)
	q = 0
	r = g + 4
	if r == c {
		j = q
		goto a
	}
	z = i(*B(p.Add(a, v(u(e))+15)))
	n = r
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A == 5 {
		goto c
	}
	if z&1 == 0 {
		goto h
	}
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *I(p.Add(a, u(h)))
	switch D + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		o = 0
	}
d:
	m.G0 = d + 16
	if o != 0 {
		goto c
	}
h:
	s = n + 4
	if s != c {
		n = s
		goto g
	}
	j = q
	goto a
c:
	j = 1
	goto a
j:
	Fn28990(m, d+8, h, 1)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	o = base.B2i32(u(F) < u(G))
	goto d
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	o = base.B2i32(E == 0)
	goto d
}
func Fn28960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, o, J, K, L, q, N, O, r, P, Q, s, R, t, e i
	var c, w, S, x, f, j, y, z, T, A, C, k, l, D, U, E i
	var V, g, F, W, n, X, d i
	G = m.G0
	h = G - 32
	m.G0 = h
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	q = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, o, l0, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = *I(p.Add(a, u(l1)))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		d = r
		goto a
	}
	P = *I(p.Add(a, v(u(l1))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 10, 1))))
	if Q != 0 {
		d = r
		goto a
	}
	s = 0
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if 1 < u(R) {
		d = s
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+8))
	if t == 0 {
		d = s
		goto a
	}
	e = 0
f:
	c = h + 8
	w = *I(p.Add(a, v(u(l0))+8))
	if u(e) < u(w) {
		goto g
	}
	S = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(S)
	*I(p.Add(a, u(c))) = 0
b:
	n = Fn28960(m, h+8, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if n != 0 {
		d = n
		goto a
	}
	if t+-1 != e {
		e = e + 1
		goto f
	}
	d = n
a:
	m.G0 = h + 32
	return d
c:
	return 0
g:
	x = *I(p.Add(a, u(l0)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if f != 0 {
		goto h
	}
	j = 3
i:
	if f != 0 {
		goto j
	}
	y = 4
k:
	if f != 0 {
		goto l
	}
	z = 4
m:
	T = i(*B(p.Add(a, v(u(l0))+20)))
	if T != 0 {
		goto n
	}
	A = z * w
o:
	C = j*e + y + A
	k = x + C
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	switch l + -4 {
	case 0, 1, 2:
		goto d
	case 3, 4:
		goto p
	default:
	}
	D = k + 1
	if f == 0 {
		E = D
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	g = U
q:
	F = *I(p.Add(a, v(u(l0))+12))
	if u(F) < u(g) {
		goto r
	}
	if u(C+j) <= u(g) {
		goto s
	}
r:
	W = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(W)
	*I(p.Add(a, u(c))) = 0
	goto b
e:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	g = V
	goto q
d:
	Fn28795(m, c, l, k+1, j+-1)
	a = m.M
	goto b
p:
	if f != 0 {
		goto d
	}
	E = k + 1
	goto e
h:
	j = 5
	goto i
j:
	y = 8
	goto k
l:
	z = 6
	goto m
n:
	A = 0
	goto o
s:
	Fn28796(m, c, l, x+g, F-g)
	a = m.M
	goto b
}
func Fn29131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, k, l, e, c, n, d, o, f i
	var q, r j
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	k = Fn24124(m, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.B2i32(q == 0) == 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	c = Fn28744(m, e+5216)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	switch c + 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 5232, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d + c
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(o)
	f = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = f
	r = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = r + base.I64_extend_i32_u(c)
	*I(p.Add(a, v(u(l0))+16)) = f + 1
	return 0
d:
	*J(p.Add(a, v(u(l0))+8)) = 0
	return 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = -1
	return 1
}
func Fn29155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, j, k, l, n, o, q, d i
	e = m.G0
	b = e - 48
	m.G0 = b
	f = Fn24184(m, l0, 4, l1, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
	if l3 != 0 {
		goto c
	}
	c = 9359917
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = c
	j = *I(p.Add(a, v(u(l0))+1024))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 10835456, 4)))
	*I(p.Add(a, v(u(b))+28)) = l
	n = Fn9478(m, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l5
	*I(p.Add(a, v(u(b))+40)) = l4
	*I(p.Add(a, v(u(b))+36)) = n
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+8)) = 4
	*I(p.Add(a, v(u(b))+12)) = b + 20
	o = Fn29150(m, l0, l2, b+8)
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
c:
	c = l3
	goto d
}
func Fn29162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, g, h, c, j, k, d, l, n, o, e i
	f = m.G0
	b = f - 48
	m.G0 = b
	g = Fn24184(m, l0, 10, l1, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		e = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	if l3 != 0 {
		goto c
	}
	c = 9359917
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(a, v(u(b))+24)) = j
	k = Fn9478(m, c)
	a = m.M
	if l4 != 0 {
		goto e
	}
	d = 9359917
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = d
	*I(p.Add(a, v(u(b))+32)) = k
	l = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l5
	*I(p.Add(a, v(u(b))+40)) = l
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+8)) = 10
	*I(p.Add(a, v(u(b))+12)) = b + 20
	n = Fn29150(m, l0, l2, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	m.G0 = b + 48
	return e
a:
	return 0
c:
	c = l3
	goto d
e:
	d = l4
	goto f
}
func Fn29194(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, d, x, f, y, z, A, C, D, E, F i
	var g, h, G, b, j, l, n, H, e, o i
	_, _ = z, E
	q = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 1))))
	if r != 1 {
		goto c
	}
	if c == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	b = l0 + 4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, u(b))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l
	n = 18399584
	*I(p.Add(a, v(u(b))+8)) = n
	*I(p.Add(a, v(u(b))+4)) = n
	H = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = H
	e = j
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	if o != 0 {
		e = o
		goto e
	}
d:
	return l0
c:
	d = c + 3212
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if x&15 != 0 {
		goto f
	}
	f = 0
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if y == f {
		goto g
	}
f:
	z = Fn9547(m, d, 0)
	a = m.M
g:
	A = *I(p.Add(a, v(u(l0))+780))
	Fn24177(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(l0))+780))
	E = Fn9550(m, D+3212)
	a = m.M
	g = *I(p.Add(a, v(u(l0))+780))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = 0
	*I(p.Add(a, v(u(g))+v(k[27]))) = G
	goto a
b:
	return 0
h:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 36
	q = l1 + -124
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 36
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn29685(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn29685(m, k, a)
	l = D
	goto c
}
func Fn29731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 100
	q = l1 + -60
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 100
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn29723(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn29723(m, k, a)
	l = D
	goto c
}
func Fn30135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 36
	q = l1 + -124
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 36
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn30126(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn30126(m, k, a)
	l = D
	goto c
}
func Fn30169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 100
	q = l1 + -60
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 100
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn30161(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn30161(m, k, a)
	l = D
	goto c
}
func Fn30226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, c, f, h, k, d, e, l, n, o i
	var q, r j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = l4 + 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	Fn30227(m, l0+4, l1, l2, l3, b+16, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = k
	e = 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != l {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
c:
	n = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = n
	r = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(b))) = r
	Fn30227(m, d, l1, l2, l3, b, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = e
	d = d + 24
	e = e + 1
	goto b
}
func Fn30265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, s, e, t, w, x, y, c, f, g, z, A, B, C i
	var h, D, E, F, G, d, k, l, H, K, L, N, n, o i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	_, _ = B, L
	q = m.G0
	b = q - 144
	m.G0 = b
	base.MemoryCopy(m, b, l2, i(144))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	s = *I(p.Add(a, v(u(l4))+244))
	if s != 1 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	x = Fn30271(m, l5)
	a = m.M
	y = Fn30039(m, l5, t, w, x)
	a = m.M
	c = l4 + 56
	switch y + 1 {
	case 0:
		goto f
	case 1:
		g = 0
		goto g
	case 2:
		f = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = 3
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, u(b))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	*J(p.Add(a, v(u(b))+56)) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = V
	g = 1
g:
	if g == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	B = Fn30240(m, A, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	if r != 1 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	F = Fn30270(m, l5)
	a = m.M
	G = Fn30039(m, l5, D, E, F)
	a = m.M
	d = l4 + 56
	switch G + 1 {
	case 0:
		goto i
	case 1:
		l = 0
		goto j
	case 2:
		k = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 3
	n = 72
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, u(b))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = ab
	o = 128
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l4+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = ad
	l = 1
j:
	if l == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	L = Fn30240(m, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = b + 144
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = f
	goto h
f:
	f = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = k
	goto k
i:
	k = 1
	goto e
}
func Fn30325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 144
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*144
	d = l1 + -144
	o = c + 36
	q = l1 + -108
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(144))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(144))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*144
	t = 36
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(144))
a:
	m.G0 = a + 144
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn30315(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn30315(m, k, a)
	l = D
	goto c
}
func Fn30356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 144
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*144
	d = l1 + -144
	o = c + 92
	q = l1 + -52
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(144))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(144))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*144
	t = 92
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(144))
a:
	m.G0 = a + 144
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn30348(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn30348(m, k, a)
	l = D
	goto c
}
func Fn30425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, q, r, s, t, c, w, e, x, y, z i
	var A, B, C, E, F, G, H, g, f, J, h i
	var K, L, N, O d
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = K
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = L
	c = 16
	w = m.G0
	e = w - c
	m.G0 = e
	x = Fn29441(m, b+24, b+c, e+15)
	a = m.M
	m.G0 = e + c
	if x == 0 {
		h = 0
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = N
	C = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	*D(p.Add(a, u(b))) = O
	H = m.G0
	g = 16
	f = H - g
	m.G0 = f
	J = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + g
	h = J
b:
	m.G0 = b + 32
	return h
a:
	return 0
}
func Fn30427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, q, r, s, t, c, w, e, x, y, z i
	var A, B, C, E, F, G, H, g, f, J, h i
	var K, L, N, O d
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = K
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = L
	c = 16
	w = m.G0
	e = w - c
	m.G0 = e
	x = Fn29441(m, b+24, b+c, e+15)
	a = m.M
	m.G0 = e + c
	if x == 0 {
		h = 0
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = N
	C = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	*D(p.Add(a, u(b))) = O
	H = m.G0
	g = 16
	f = H - g
	m.G0 = f
	J = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + g
	h = J
b:
	m.G0 = b + 32
	return h
a:
	return 0
}
func Fn30699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, f, r, g, s, t, j, h, k, w, l, x i
	var y, z, A, n, o, e d
	q = m.G0
	c = q - 32
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = A
	f = 16
	r = m.G0
	g = r - f
	m.G0 = g
	s = Fn29441(m, c+f, c+24, g+15)
	a = m.M
	m.G0 = g + f
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(s)
	t = m.G0
	j = 16
	h = t - j
	m.G0 = h
	k = Fn29441(m, c+8, c+24, h+15)
	a = m.M
	m.G0 = h + j
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(k)
	w = i(*B(p.Add(a, u(l4))))
	l = k & w
	if l != 1 {
		goto a
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_le(o, e) == 0 {
		goto b
	}
	if base.F64_ge(n, e) != 0 {
		goto c
	}
b:
	if base.F64_ge(o, e) == 0 {
		goto a
	}
	if base.F64_le(n, e) == 0 {
		goto a
	}
c:
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))) = b(x)
a:
	m.G0 = c + 32
	return l
}
func Fn30771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 36
	q = l1 + -124
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 36
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn30761(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn30761(m, k, a)
	l = D
	goto c
}
func Fn30802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, c, f, h, k, d, e, l, n, o i
	var q, r j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = l4 + 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	Fn30833(m, l0+4, l1, l2, l3, b+16, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = k
	e = 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != l {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
c:
	n = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = n
	r = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(b))) = r
	Fn30833(m, d, l1, l2, l3, b, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = e
	d = d + 24
	e = e + 1
	goto b
}
func Fn30937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, e, g, h, k, q, c, r, s, l, t, w i
	var n j
	var x, y, z, A, B, C d
	o = m.G0
	b = o - 48
	m.G0 = b
	f = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	n = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = n
	*J(p.Add(a, v(u(b))+8)) = n
	*I(p.Add(a, u(b))) = f
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = x
	y = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+32)) = y
	e = 0
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		z = *D(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 8)))
		*D(p.Add(a, v(u(b))+16)) = z
		A = *D(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 8)))
		*D(p.Add(a, v(u(b))+8)) = A
		h = b + 24
		k = 0
		q = m.G0
		c = q - 16
		m.G0 = c
		B = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
		C = *D(p.Add(a, v(u(b))+8))
		*D(p.Add(a, u(c))) = C
		r = Fn29370(m, c+8, c)
		a = m.M
		if r == k {
			l = k
		} else {
			s = Fn29440(m, h, b)
			a = m.M
			l = s
		}
		m.G0 = c + 16
		if l == 0 {
			break
		}
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 84, 4)))
		if u(w) <= u(e) {
			break
		}
		Fn30981(m, l2, 1)
		a = m.M
		e = e + 1
		continue
		break
	}
	m.G0 = b + 48
	return
}
func Fn31111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, c, f, h, k, d, e, l, n, o i
	var q, r j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = l4 + 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	Fn31113(m, l0+4, l1, l2, l3, b+16, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = k
	e = 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != l {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
c:
	n = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = n
	r = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(b))) = r
	Fn31113(m, d, l1, l2, l3, b, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = e
	d = d + 24
	e = e + 1
	goto b
}
func Fn31618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, q, r, s, e, f, t, c, w, x, g, y, z, A, B, C i
	var E, F, h, G, j, b, k, H, l, n, K, L, N, O, P, Q i
	var R, S i
	var T, U, V, W d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	T = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(c))) = U
	w = Fn29370(m, c+8, c)
	a = m.M
	if w == f {
		g = f
		goto d
	}
	x = Fn29440(m, e, l1)
	a = m.M
	g = x
d:
	m.G0 = c + 16
	if g != 0 {
		goto b
	}
c:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 44, 4)))
	E = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u(E) < 3 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = m.G0
	j = 32
	b = G - j
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	k = b + 24
	V = Fn29585(m, h+-72, h+-48, l1, k)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = V
	*J(p.Add(a, v(u(b))+8)) = 0
	H = Fn29574(m, b+16, b+8, k)
	a = m.M
	W = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + j
	if base.F64_gt(W, d(0)) != 0 {
		goto f
	}
	l = -1
g:
	if H != 0 {
		goto h
	}
	n = l
i:
	if n != 0 {
		goto b
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn31621(m, l0+4, N+-2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
b:
	return
a:
	return
f:
	l = 1
	goto g
h:
	n = 0
	goto i
}
func Fn31645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, c, h, d, j, e, q, f, k, l, g, r, s i
	n = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(n)
	*I(p.Add(a, v(u(c))+8)) = j
	*I(p.Add(a, v(u(c))+4)) = d
	e = h ^ -1
	*I(p.Add(a, u(c))) = d + e*24
	if l2 <= h {
		goto a
	}
	f = l2 + e
b:
	k = -1
	if k < f {
		goto c
	}
	l = k
d:
	g = l + 1
e:
	if g != 0 {
		goto f
	}
	m.G0 = c + 16
	return
a:
	q = base.I32_div_s(j-d, i(-24))
	f = l2 + e + q
	goto b
c:
	l = f
	goto d
f:
	r = *I(p.Add(a, u(c)))
	Fn31646(m, l5, r+-24, l3, l4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		Fn30981(m, c, 1)
		a = m.M
		g = g + -1
		goto e
	}
	return
}
func Fn31649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, c, d, e, h, j, q, f, k, l, g, r, s i
	n = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(n)
	*I(p.Add(a, v(u(c))+8)) = h
	*I(p.Add(a, v(u(c))+4)) = e
	j = d + 1
	*I(p.Add(a, u(c))) = e + j*24
	if l2 <= d {
		goto a
	}
	f = l2 - j
b:
	k = -1
	if k < f {
		goto c
	}
	l = k
d:
	g = l + 1
e:
	if g != 0 {
		goto f
	}
	m.G0 = c + 16
	return
a:
	q = base.I32_div_s(h-e, i(24))
	f = l2 + (d ^ -1) + q
	goto b
c:
	l = f
	goto d
f:
	r = *I(p.Add(a, u(c)))
	Fn31646(m, l5, r, l3, l4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		Fn29670(m, c, 1)
		a = m.M
		g = g + -1
		goto e
	}
	return
}
func Fn32153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, e, f, o, q, d, r, s, c, t, g, h, w, j, k i
	var x, y, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o == q {
		goto a
	}
	d = e
b:
	if d == f {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+4))
	s = *I(p.Add(a, u(l1)))
	c = s
c:
	if c == r {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	h = 0
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	if w != 0 {
		goto e
	}
	j = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + j
	k = 8
	x = Fn32145(m, l2, t, b+k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	if x != 0 {
		c = c + k
		goto c
	}
	l = h
h:
	m.G0 = b + 16
	return l
a:
	l = 1
	goto h
d:
	d = d + 4
	goto b
e:
	j = h
	goto f
g:
	return 0
}
func Fn32237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, e, f, n, o, d, q, r, c, s, g, h, t, j, w i
	var x, k i
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n == o {
		goto a
	}
	d = e
b:
	if d == f {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+4))
	r = *I(p.Add(a, u(l1)))
	c = r
c:
	if c == q {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	h = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if t != 0 {
		goto e
	}
	j = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + j
	w = Fn32229(m, l2, s, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	if w != 0 {
		c = c + 16
		goto c
	}
	k = h
h:
	m.G0 = b + 16
	return k
a:
	k = 1
	goto h
d:
	d = d + 4
	goto b
e:
	j = h
	goto f
g:
	return 0
}
func Fn32370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n, o, q, r, s, t i
	var w j
	_, _, _ = g, q, s
	d = m.G0
	a = d - 32
	m.G0 = a
	c = l0
c:
	if c == l1 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10842864
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
	e = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = e
	f = *I(p.Add(b, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = f
	g = Fn30716(m, a+16, c+4)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l2, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = Fn30458(m, a+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = c + 20
	goto c
d:
	m.G0 = a + 32
	return l2
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn30458(m, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn32398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n, o, q, r, s, t i
	var w j
	_, _, _ = g, q, s
	d = m.G0
	a = d - 32
	m.G0 = a
	c = l0
c:
	if c == l1 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10842864
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
	e = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = e
	f = *I(p.Add(b, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = f
	g = Fn30716(m, a+16, c+4)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l2, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = Fn30458(m, a+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = c + 20
	goto c
d:
	m.G0 = a + 32
	return l2
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn30458(m, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn32808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 36
	q = l1 + -124
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 36
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn32798(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn32798(m, k, a)
	l = D
	goto c
}
func Fn32839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, c, f, h, k, d, e, l, n, o i
	var q, r j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = l4 + 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	Fn32888(m, l0+4, l1, l2, l3, b+16, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = k
	e = 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != l {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
c:
	n = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = n
	r = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(b))) = r
	Fn32888(m, d, l1, l2, l3, b, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = e
	d = d + 24
	e = e + 1
	goto b
}
func Fn32894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, e, c, f, g, k, l, n i
	var d j
	h = m.G0
	b = h - 96
	m.G0 = b
	e = 0
b:
	c = b + e
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	g = e + 48
	if g != 96 {
		e = g
		goto b
	}
	Fn32873(m, l1, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn32873(m, l0, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn32874(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 96
		return
	}
a:
	return
}
func Fn32985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, f, e, g, o, h, c, k, q, r, s i
	var l j
	var t, w, x, y d
	n = m.G0
	b = n - 48
	m.G0 = b
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	l = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*I(p.Add(a, u(b))) = f
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = t
	w = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+32)) = w
	e = 0
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		x = *D(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 8)))
		*D(p.Add(a, v(u(b))+16)) = x
		y = *D(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 8)))
		*D(p.Add(a, v(u(b))+8)) = y
		o = m.G0
		h = 32
		c = o - h
		m.G0 = c
		k = c + 16
		Fn29839(m, b+24, k)
		a = m.M
		Fn29839(m, b, c)
		a = m.M
		q = Fn29840(m, k, c)
		a = m.M
		m.G0 = c + h
		if q == 0 {
			break
		}
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 84, 4)))
		if u(s) <= u(e) {
			break
		}
		Fn30283(m, l2, 1)
		a = m.M
		e = e + 1
		continue
		break
	}
	m.G0 = b + 48
	return
}
func Fn33142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, c, f, h, k, d, e, l, n, o i
	var q, r j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = l4 + 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	Fn33144(m, l0+4, l1, l2, l3, b+16, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = k
	e = 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != l {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
c:
	n = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = n
	r = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(b))) = r
	Fn33144(m, d, l1, l2, l3, b, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = e
	d = d + 24
	e = e + 1
	goto b
}
func Fn33580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, c, h, d, j, e, q, f, k, l, g, r, s i
	n = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(n)
	*I(p.Add(a, v(u(c))+8)) = j
	*I(p.Add(a, v(u(c))+4)) = d
	e = h ^ -1
	*I(p.Add(a, u(c))) = d + e*24
	if l2 <= h {
		goto a
	}
	f = l2 + e
b:
	k = -1
	if k < f {
		goto c
	}
	l = k
d:
	g = l + 1
e:
	if g != 0 {
		goto f
	}
	m.G0 = c + 16
	return
a:
	q = base.I32_div_s(j-d, i(-24))
	f = l2 + e + q
	goto b
c:
	l = f
	goto d
f:
	r = *I(p.Add(a, u(c)))
	Fn33581(m, l5, r+-24, l3, l4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		Fn30283(m, c, 1)
		a = m.M
		g = g + -1
		goto e
	}
	return
}
func Fn33584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, c, d, e, h, j, q, f, k, l, g, r, s i
	n = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(n)
	*I(p.Add(a, v(u(c))+8)) = h
	*I(p.Add(a, v(u(c))+4)) = e
	j = d + 1
	*I(p.Add(a, u(c))) = e + j*24
	if l2 <= d {
		goto a
	}
	f = l2 - j
b:
	k = -1
	if k < f {
		goto c
	}
	l = k
d:
	g = l + 1
e:
	if g != 0 {
		goto f
	}
	m.G0 = c + 16
	return
a:
	q = base.I32_div_s(h-e, i(24))
	f = l2 + (d ^ -1) + q
	goto b
c:
	l = f
	goto d
f:
	r = *I(p.Add(a, u(c)))
	Fn33581(m, l5, r, l3, l4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		Fn30113(m, c, 1)
		a = m.M
		g = g + -1
		goto e
	}
	return
}
func Fn34104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, e, f, o, q, d, r, s, c, t, g, h, w, j, k i
	var x, y, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o == q {
		goto a
	}
	d = e
b:
	if d == f {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+4))
	s = *I(p.Add(a, u(l1)))
	c = s
c:
	if c == r {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	h = 0
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	if w != 0 {
		goto e
	}
	j = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + j
	k = 8
	x = Fn34095(m, l2, t, b+k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	if x != 0 {
		c = c + k
		goto c
	}
	l = h
h:
	m.G0 = b + 16
	return l
a:
	l = 1
	goto h
d:
	d = d + 4
	goto b
e:
	j = h
	goto f
g:
	return 0
}
func Fn34196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, e, f, n, o, d, q, r, c, s, g, h, t, j, w i
	var x, k i
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n == o {
		goto a
	}
	d = e
b:
	if d == f {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+4))
	r = *I(p.Add(a, u(l1)))
	c = r
c:
	if c == q {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	h = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if t != 0 {
		goto e
	}
	j = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + j
	w = Fn34188(m, l2, s, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	if w != 0 {
		c = c + 16
		goto c
	}
	k = h
h:
	m.G0 = b + 16
	return k
a:
	k = 1
	goto h
d:
	d = d + 4
	goto b
e:
	j = h
	goto f
g:
	return 0
}
func Fn34358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n, o, q, r, s, t i
	var w j
	_, _, _ = g, q, s
	d = m.G0
	a = d - 32
	m.G0 = a
	c = l0
c:
	if c == l1 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10843052
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
	e = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = e
	f = *I(p.Add(b, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = f
	g = Fn32755(m, a+16, c+4)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l2, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = Fn30511(m, a+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = c + 20
	goto c
d:
	m.G0 = a + 32
	return l2
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn30511(m, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn34386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n, o, q, r, s, t i
	var w j
	_, _, _ = g, q, s
	d = m.G0
	a = d - 32
	m.G0 = a
	c = l0
c:
	if c == l1 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10843052
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
	e = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = e
	f = *I(p.Add(b, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = f
	g = Fn32755(m, a+16, c+4)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l2, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = Fn30511(m, a+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = c + 20
	goto c
d:
	m.G0 = a + 32
	return l2
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn30511(m, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn35389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, c, f, h, k, d, e, l, n, o i
	var q, r j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = l4 + 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	Fn35391(m, l0+4, l1, l2, l3, b+16, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = k
	e = 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != l {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
c:
	n = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = n
	r = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(b))) = r
	Fn35391(m, d, l1, l2, l3, b, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = e
	d = d + 24
	e = e + 1
	goto b
}
func Fn35456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, f, r, g, s, t, j, h, k, w, l, x i
	var y, z, A, n, o, e d
	q = m.G0
	c = q - 32
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+16)) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = A
	f = 16
	r = m.G0
	g = r - f
	m.G0 = g
	s = Fn29441(m, c+f, c+24, g+15)
	a = m.M
	m.G0 = g + f
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(s)
	t = m.G0
	j = 16
	h = t - j
	m.G0 = h
	k = Fn29441(m, c+8, c+24, h+15)
	a = m.M
	m.G0 = h + j
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(k)
	w = i(*B(p.Add(a, u(l4))))
	l = k & w
	if l != 1 {
		goto a
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_le(o, e) == 0 {
		goto b
	}
	if base.F64_ge(n, e) != 0 {
		goto c
	}
b:
	if base.F64_ge(o, e) == 0 {
		goto a
	}
	if base.F64_le(n, e) == 0 {
		goto a
	}
c:
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))) = b(x)
a:
	m.G0 = c + 32
	return l
}
func Fn35479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, g, h, s, t, e, w, x, d, y, j, k, z, l, n i
	var o, A, C, D, E, f, q i
	r = m.G0
	c = r - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == h {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if s == t {
		goto a
	}
	e = g
c:
	if e == h {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, u(l1)))
	d = x
d:
	if d == w {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	k = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	if z != 0 {
		goto f
	}
	l = 24
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = j + l
	n = 8
	o = 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if A != 0 {
		f = o
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	D = Fn32200(m, y, c+n, C)
	a = m.M
	if D != 0 {
		f = o
		goto b
	}
	E = 1
	*B(p.Add(a, u(l2))) = b(E)
	f = 0
b:
	if f != 0 {
		d = d + n
		goto d
	}
	q = k
h:
	m.G0 = c + 16
	return q
a:
	q = 1
	goto h
e:
	e = e + 4
	goto c
f:
	l = k
	goto g
}
func Fn35666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, g, h, r, s, e, t, w, d, x, j, k, y, l, n i
	var z, A, C, D, f, o i
	q = m.G0
	c = q - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == h {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if r == s {
		goto a
	}
	e = g
c:
	if e == h {
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, u(l1)))
	d = w
d:
	if d == t {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	k = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))))
	if y != 0 {
		goto f
	}
	l = 24
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = j + l
	n = 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if z != 0 {
		f = n
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	C = Fn32200(m, x, c+8, A)
	a = m.M
	if C != 0 {
		f = n
		goto b
	}
	D = 1
	*B(p.Add(a, u(l2))) = b(D)
	f = 0
b:
	if f != 0 {
		d = d + 16
		goto d
	}
	o = k
h:
	m.G0 = c + 16
	return o
a:
	o = 1
	goto h
e:
	e = e + 4
	goto c
f:
	l = k
	goto g
}
func Fn35853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, g, h, s, t, e, w, x, d, y, j, k, z, l, n i
	var o, A, C, D, E, f, q i
	r = m.G0
	c = r - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == h {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if s == t {
		goto a
	}
	e = g
c:
	if e == h {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, u(l1)))
	d = x
d:
	if d == w {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	k = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	if z != 0 {
		goto f
	}
	l = 24
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = j + l
	n = 8
	o = 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if A != 0 {
		f = o
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	D = Fn34159(m, y, c+n, C)
	a = m.M
	if D != 0 {
		f = o
		goto b
	}
	E = 1
	*B(p.Add(a, u(l2))) = b(E)
	f = 0
b:
	if f != 0 {
		d = d + n
		goto d
	}
	q = k
h:
	m.G0 = c + 16
	return q
a:
	q = 1
	goto h
e:
	e = e + 4
	goto c
f:
	l = k
	goto g
}
func Fn36005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, g, h, r, s, e, t, w, d, x, j, k, y, l, n i
	var z, A, C, D, f, o i
	q = m.G0
	c = q - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == h {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if r == s {
		goto a
	}
	e = g
c:
	if e == h {
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, u(l1)))
	d = w
d:
	if d == t {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	k = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))))
	if y != 0 {
		goto f
	}
	l = 24
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = j + l
	n = 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if z != 0 {
		f = n
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	C = Fn34159(m, x, c+8, A)
	a = m.M
	if C != 0 {
		f = n
		goto b
	}
	D = 1
	*B(p.Add(a, u(l2))) = b(D)
	f = 0
b:
	if f != 0 {
		d = d + 16
		goto d
	}
	o = k
h:
	m.G0 = c + 16
	return o
a:
	o = 1
	goto h
e:
	e = e + 4
	goto c
f:
	l = k
	goto g
}
func Fn37040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, f, an, g, ao, b, ap, q, r, l, s, t, w, aq, h, ar i
	var c, as, x, y, n, z, A, B, at, k, au, e, av, C, E, o i
	var F, G, H, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	var aN, aO j
	var K, aP, L, aQ, N, O, aR, P, aS, Q, R, aT, S, aU, T, U d
	var aV, V, aW, W, X, aX, Y, aY, Z, aa, aZ, ab, a0, ac, ad, a1 d
	var ae, a2, af, ag, a3, ah, a4, ai, aj, a5, ak, a6, al d
	am = m.G0
	f = am - 32
	m.G0 = f
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(f))+16)) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(f))+8)) = az
	Fn37039(m, f+24, f+16, f+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = Fn36742(m, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b = Fn36742(m, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = d(0)
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, v(u(g))+16)) = aA | 2199023255552
	q = *I(p.Add(a, v(u(g))+8))
	if q == 0 {
		L = K
		goto c
	}
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	L = aP
c:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = aB | 2199023255552
	r = *I(p.Add(a, v(u(b))+8))
	if r == 0 {
		N = K
		goto d
	}
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	N = aQ
d:
	aC = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = aC | 2199023255552
	l = *I(p.Add(a, v(u(g))+8))
	if base.F64_eq(L, N) != 0 {
		goto e
	}
	O = d(0)
	if l == 0 {
		P = O
		goto f
	}
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	P = aR
f:
	aD = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = aD | 2199023255552
	s = *I(p.Add(a, v(u(b))+8))
	if s == 0 {
		Q = O
		goto g
	}
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	Q = aS
g:
	w = base.F64_lt(P, Q)
h:
	if w == 0 {
		goto b
	}
	Fn37037(m, l2, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = Fn36742(m, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = Fn36742(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	U = d(0)
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(h))+16)) = aF | 2199023255552
	x = *I(p.Add(a, v(u(h))+8))
	if x == 0 {
		V = U
		goto i
	}
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	V = aV
i:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = aG | 2199023255552
	y = *I(p.Add(a, v(u(c))+8))
	if y == 0 {
		W = U
		goto j
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	W = aW
j:
	aH = *J(p.Add(a, v(u(h))+16))
	*J(p.Add(a, v(u(h))+16)) = aH | 2199023255552
	n = *I(p.Add(a, v(u(h))+8))
	if base.F64_eq(V, W) != 0 {
		goto k
	}
	X = d(0)
	if n == 0 {
		Y = X
		goto l
	}
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	Y = aX
l:
	aI = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = aI | 2199023255552
	z = *I(p.Add(a, v(u(c))+8))
	if z == 0 {
		Z = X
		goto m
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	Z = aY
m:
	B = base.F64_lt(Y, Z)
n:
	if B == 0 {
		goto b
	}
	Fn37037(m, l1, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = Fn36742(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = Fn36742(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ad = d(0)
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*J(p.Add(a, v(u(k))+16)) = aK | 2199023255552
	C = *I(p.Add(a, v(u(k))+8))
	if C == 0 {
		ae = ad
		goto o
	}
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	ae = a1
o:
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = aL | 2199023255552
	E = *I(p.Add(a, v(u(e))+8))
	if E == 0 {
		af = ad
		goto p
	}
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	af = a2
p:
	aM = *J(p.Add(a, v(u(k))+16))
	*J(p.Add(a, v(u(k))+16)) = aM | 2199023255552
	o = *I(p.Add(a, v(u(k))+8))
	if base.F64_eq(ae, af) != 0 {
		goto q
	}
	ag = d(0)
	if o == 0 {
		ah = ag
		goto r
	}
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	ah = a3
r:
	aN = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = aN | 2199023255552
	F = *I(p.Add(a, v(u(e))+8))
	if F == 0 {
		ai = ag
		goto s
	}
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	ai = a4
s:
	H = base.F64_lt(ah, ai)
t:
	if H == 0 {
		goto b
	}
	Fn37037(m, l0, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	return
a:
	return
e:
	R = d(0)
	if l == 0 {
		S = R
		goto u
	}
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	S = aT
u:
	aE = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = aE | 2199023255552
	t = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		T = R
		goto v
	}
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	T = aU
v:
	w = base.F64_lt(S, T)
	goto h
k:
	aa = d(0)
	if n == 0 {
		ab = aa
		goto w
	}
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	ab = aZ
w:
	aJ = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = aJ | 2199023255552
	A = *I(p.Add(a, v(u(c))+8))
	if A == 0 {
		ac = aa
		goto x
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	ac = a0
x:
	B = base.F64_lt(ab, ac)
	goto n
q:
	aj = d(0)
	if o == 0 {
		ak = aj
		goto y
	}
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	ak = a5
y:
	aO = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = aO | 2199023255552
	G = *I(p.Add(a, v(u(e))+8))
	if G == 0 {
		al = aj
		goto z
	}
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	al = a6
z:
	H = base.F64_lt(ak, al)
	goto t
}
func Fn37216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, b, q, r, e, s, t, w, x, c, f, g, y, z, A, B i
	var h, C, D, E, F, d, k, l, G, H, K, L, n i
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac j
	_, _ = A, K
	o = m.G0
	b = o - 144
	m.G0 = b
	base.MemoryCopy(m, b, l2, i(144))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	r = *I(p.Add(a, v(u(l4))+220))
	if r != 1 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = Fn35580(m, l5)
	a = m.M
	x = Fn29558(m, s, t, w)
	a = m.M
	c = l4 + 32
	switch x + 1 {
	case 0:
		goto f
	case 1:
		g = 0
		goto g
	case 2:
		f = 2
		goto c
	default:
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = 3
	n = 64
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l4+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, u(b))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	*J(p.Add(a, v(u(b))+56)) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l4+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = U
	g = 1
g:
	if g == 0 {
		goto b
	}
	m.T0[l6].(func(*base.Module, i))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	A = Fn37213(m, z, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	if q != 1 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	E = Fn35579(m, l5)
	a = m.M
	F = Fn29558(m, C, D, E)
	a = m.M
	d = l4 + 32
	switch F + 1 {
	case 0:
		goto i
	case 1:
		l = 0
		goto j
	case 2:
		k = 2
		goto e
	default:
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 3
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, u(b))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = ac
	l = 1
j:
	if l == 0 {
		goto d
	}
	m.T0[l6].(func(*base.Module, i))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = Fn37213(m, H, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.G0 = b + 144
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = f
	goto h
f:
	f = 1
	goto c
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = k
	goto k
i:
	k = 1
	goto e
}
func Fn37249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 144
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*144
	d = l1 + -144
	o = c + 36
	q = l1 + -108
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(144))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(144))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*144
	t = 36
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(144))
a:
	m.G0 = a + 144
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn37239(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn37239(m, k, a)
	l = D
	goto c
}
func Fn37269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 144
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*144
	d = l1 + -144
	o = c + 92
	q = l1 + -52
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(144))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(144))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*144
	t = 92
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(144))
a:
	m.G0 = a + 144
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn37261(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn37261(m, k, a)
	l = D
	goto c
}
func Fn37996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, t, c, k, l, w, x, y, n, e, z, o, f, A, q, g i
	var C, r, h i
	var s, D j
	d = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l3
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = d
	s = 0
	*J(p.Add(a, v(u(c))+28)) = s
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = l1
	*I(p.Add(a, v(u(c))+12)) = d
	*J(p.Add(a, v(u(c))+4)) = s
	*B(p.Add(a, u(c))) = b(d)
	k = c + 4
	l = c + 28
	Fn37997(m, l0, l1, c+24, c, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		x = i(m.ExcTag)
		D = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		y = m.G0
		n = 16
		e = y - n
		m.G0 = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = k
		Fn29782(m, e+12)
		a = m.M
		m.G0 = e + n
		z = m.G0
		o = 16
		f = z - o
		m.G0 = f
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l
		Fn29782(m, f+12)
		a = m.M
		m.G0 = f + o
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		return
	}
	A = m.G0
	q = 16
	g = A - q
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = k
	Fn29782(m, g+12)
	a = m.M
	m.G0 = g + q
	C = m.G0
	r = 16
	h = C - r
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l
	Fn29782(m, h+12)
	a = m.M
	m.G0 = h + r
	m.G0 = c + 48
	return
}
func Fn38321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, t, c, k, l, w, x, y, n, e, z, o, f, A, q, g i
	var C, r, h i
	var s, D j
	d = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l3
	*I(p.Add(a, v(u(c))+40)) = l0
	*I(p.Add(a, v(u(c))+36)) = d
	s = 0
	*J(p.Add(a, v(u(c))+28)) = s
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = l1
	*I(p.Add(a, v(u(c))+12)) = d
	*J(p.Add(a, v(u(c))+4)) = s
	*B(p.Add(a, u(c))) = b(d)
	k = c + 4
	l = c + 28
	Fn38322(m, l0, l1, c+24, c, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		x = i(m.ExcTag)
		D = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		y = m.G0
		n = 16
		e = y - n
		m.G0 = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = k
		Fn30222(m, e+12)
		a = m.M
		m.G0 = e + n
		z = m.G0
		o = 16
		f = z - o
		m.G0 = f
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l
		Fn30222(m, f+12)
		a = m.M
		m.G0 = f + o
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		return
	}
	A = m.G0
	q = 16
	g = A - q
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = k
	Fn30222(m, g+12)
	a = m.M
	m.G0 = g + q
	C = m.G0
	r = 16
	h = C - r
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l
	Fn30222(m, h+12)
	a = m.M
	m.G0 = h + r
	m.G0 = c + 48
	return
}
func Fn38833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 36
	q = l1 + -124
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 36
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn38825(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn38825(m, k, a)
	l = D
	goto c
}
func Fn39083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 36
	q = l1 + -124
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 36
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn39075(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn39075(m, k, a)
	l = D
	goto c
}
func Fn39715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 36
	q = l1 + -124
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 36
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn39708(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn39708(m, k, a)
	l = D
	goto c
}
func Fn39734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x, a, n, c, d, o, q, y, z, A, e, f, g, b, h, r i
	var j, s, k, t, v, w, B, C, D, l i
	x = m.G0
	a = x - 160
	m.G0 = a
	if l3 < 2 {
		goto a
	}
	n = i(u(l3+-2) >> 1)
	c = l0 + n*160
	d = l1 + -160
	o = c + 100
	q = l1 + -60
	y = Fn29683(m, o, q)
	if y == 0 {
		goto d
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, a, d, i(160))
	g = n
	h = c
	j = d
	f = g
	b = h
	r = j
e:
	base.MemoryCopy(m, r, b, i(160))
	if f == 0 {
		goto f
	}
	s = i(u(f+-1) >> 1)
	k = l0 + s*160
	t = 100
	v = k + t
	w = a + t
	B = Fn29683(m, v, w)
	if B == 0 {
		goto g
	}
	l = 1
c:
	if l != 0 {
		g = s
		h = k
		j = b
		f = g
		b = h
		r = j
		goto e
	}
f:
	base.MemoryCopy(m, b, a, i(160))
a:
	m.G0 = a + 160
	return
d:
	z = Fn29684(m, o, q)
	if z == 0 {
		e = 0
		goto b
	}
	A = Fn39727(m, c, d)
	e = A
	goto b
g:
	C = Fn29684(m, v, w)
	if C == 0 {
		l = 0
		goto c
	}
	D = Fn39727(m, k, a)
	l = D
	goto c
}
func Fn39990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, q, r, s, e, f, t, c, w, x, g, y, z, A, B, C i
	var E, F, h, G, j, b, k, H, l, n, K, L, N, O, P, Q i
	var R, S i
	var T, U, V, W d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	T = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(c))) = U
	w = Fn29370(m, c+8, c)
	a = m.M
	if w == f {
		g = f
		goto d
	}
	x = Fn29440(m, e, l1)
	a = m.M
	g = x
d:
	m.G0 = c + 16
	if g != 0 {
		goto b
	}
c:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 44, 4)))
	E = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u(E) < 3 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = m.G0
	j = 32
	b = G - j
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	k = b + 24
	V = Fn29585(m, h+-72, h+-48, l1, k)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = V
	*J(p.Add(a, v(u(b))+8)) = 0
	H = Fn29574(m, b+16, b+8, k)
	a = m.M
	W = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + j
	if base.F64_gt(W, d(0)) != 0 {
		goto f
	}
	l = -1
g:
	if H != 0 {
		goto h
	}
	n = l
i:
	if n != 0 {
		goto b
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn31621(m, l0+4, N+-2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
b:
	return
a:
	return
f:
	l = 1
	goto g
h:
	n = 0
	goto i
}
func Fn40259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, e, w, x, R, S, g, l, f, n, T, c, h, U, V, y i
	var W, X, Y, q, z, A, o, C, Z, r, aa, ab, ac, ad, ae, E i
	var k, af, F, ag, G, ah, H, K, ai, L, N, s, O i
	var t j
	var aj, P, ak, al d
	Q = m.G0
	e = Q - 48
	m.G0 = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = *I(p.Add(a, v(u(l1))+4))
	R = base.I32_div_s(w-x, i(24))
	if u(R) < 4 {
		O = 0
		goto f
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = t
	*I(p.Add(a, u(e))) = 10841392
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aj
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 1))) = b(S)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = t
	g = w + -48
g:
	l = g + 24
	if l == x {
		goto h
	}
	f = e + 24
	n = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	*B(p.Add(a, v(u(c))+14)) = b(n)
	*B(p.Add(a, v(u(c))+13)) = b(n)
	Fn33806(m, c+4, e, l, g, f, c+15, c+14, c+13)
	a = m.M
	h = *I(p.Add(a, v(u(c))+4))
	if h == n {
		goto a
	}
	U = i(*B(p.Add(a, v(u(c))+8)))
	if U != 0 {
		goto i
	}
	switch h + 1 {
	case 0, 2:
		goto j
	default:
	}
	X = i(*B(p.Add(a, v(u(c))+13)))
	if X != 0 {
		goto k
	}
	Y = Fn33808(m, l, g, e)
	a = m.M
	o = Y
b:
	if o != 0 {
		goto l
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))) = b(Z)
	E = C
m:
	m.G0 = c + 16
	if E&1 != 0 {
		g = g + -24
		goto g
	}
h:
	k = e + 24
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if af != 0 {
		N = 0
		goto c
	}
	F = *I(p.Add(a, v(u(k))+8))
	if F == 0 {
		goto d
	}
	ag = *I(p.Add(a, v(u(k))+12))
	if ag == 0 {
		goto d
	}
	G = *I(p.Add(a, u(k)))
	if F < 1 {
		goto n
	}
	ah = *I(p.Add(a, v(u(k))+4))
	if G == 0-ah {
		goto o
	}
	H = 1
p:
	s = H
e:
	O = base.B2i32(0 < s)
f:
	m.G0 = e + 48
	return O
a:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	E = ae ^ 1
	goto m
i:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = ac - h
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, v(u(f))+12)) = ad - h
	goto a
j:
	V = i(*B(p.Add(a, v(u(c))+15)))
	if V != 0 {
		goto q
	}
	y = g
r:
	W = Fn33807(m, l2, e, y, c+4)
	a = m.M
	o = W
	goto b
q:
	y = l
	goto r
k:
	q = 0
	z = base.B2i32(q < h) - base.B2i32(h < q)
	P = d(3.141592653589793)
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(P, ak), al), P) != 0 {
		goto s
	}
	A = z
t:
	o = A
	goto b
s:
	A = q - z
	goto t
l:
	r = *I(p.Add(a, v(u(c))+4))
	if r*o < 1 {
		goto u
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = aa + r
u:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = ab + r
	goto a
c:
	s = N
	goto e
d:
	ai = *I(p.Add(a, u(k)))
	if ai != 0 {
		goto v
	}
	L = -1
w:
	N = L
	goto c
n:
	if G != 0 {
		goto x
	}
	K = -1
y:
	s = K
	goto e
o:
	H = -1
	goto p
x:
	K = 1
	goto y
v:
	L = 1
	goto w
}
func Fn40386(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var q, b, r, f, l, c, g, s, h, t i
	var w, x j
	var y, z, A, B, C, e, E, F, G, H, K, k, n, o d
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	l = 8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	C = Fn40216(m, y, z, A, B, b)
	a = m.M
	c = f + 24
	e = C
a:
	if c != r {
		goto b
	}
	o = e
c:
	m.G0 = b + 32
	return o
b:
	E = *D(p.Add(a, v(u(l0))+8))
	F = *D(p.Add(a, v(u(l0))+16))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	K = Fn40216(m, E, F, G, H, b)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = K
	g = 16
	s = m.G0
	h = s - g
	m.G0 = h
	t = Fn29441(m, b+g, b+24, h+15)
	a = m.M
	m.G0 = h + g
	k = *D(p.Add(a, v(u(b))+16))
	if t != 0 {
		o = k
		goto c
	}
	if base.F64_lt(k, e) != 0 {
		goto d
	}
	n = e
e:
	c = c + 24
	e = n
	goto a
d:
	n = k
	goto e
}
func Fn40513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, F, c, q, r, s, l, t, n, f, G, e, k, H, w, J i
	var K, o, L, N, O, x, y, z, P, g, Q, R, A, C, E, S i
	var h, T, U i
	var V, W, X, Y, Z, aa, ab, ac d
	_, _ = N, U
	j = 0
	F = m.G0
	c = F - 64
	m.G0 = c
	q = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = V
	W = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = W
	*I(p.Add(a, v(u(c))+16)) = q
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = Y
	*B(p.Add(a, v(u(c))+12)) = b(j)
	*I(p.Add(a, v(u(c))+8)) = j
	l = c + 40
	t = 16
	n = c + t
	f = c + 8
	G = m.G0
	e = G - t
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(j)
	*B(p.Add(a, v(u(e))+14)) = b(j)
	k = Fn30697(m, l0, l, n, f, e+15, e+14)
	a = m.M
	switch k + 1 {
	case 0, 2:
		goto c
	case 1:
		goto a
	default:
	}
	K = Fn29558(m, l, n, l0)
	a = m.M
	o = K
d:
	if o == 0 {
		goto e
	}
	if o*k < 1 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = L + k
a:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
f:
	m.G0 = e + 16
	x = i(*B(p.Add(a, v(u(c))+12)))
	if x != 1 {
		goto b
	}
	y = c + 40
	z = 0
	P = m.G0
	g = P - 16
	m.G0 = g
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = Z
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*D(p.Add(a, u(g))) = aa
	Q = Fn29370(m, g+8, g)
	a = m.M
	if Q == z {
		A = z
		goto g
	}
	R = Fn29440(m, l0, y)
	a = m.M
	A = R
g:
	m.G0 = g + 16
	if A != 0 {
		goto b
	}
	C = 16
	E = c + C
	S = m.G0
	h = S - C
	m.G0 = h
	ab = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = ab
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	*D(p.Add(a, u(h))) = ac
	T = Fn29370(m, h+8, h)
	a = m.M
	if T == 0 {
		goto h
	}
	U = Fn29440(m, l0, E)
	a = m.M
h:
	m.G0 = h + 16
b:
	m.G0 = c + 64
	return x ^ 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(O)
	goto f
c:
	H = i(*B(p.Add(a, v(u(e))+15)))
	if H != 0 {
		goto i
	}
	w = n
j:
	J = Fn30698(m, l0, w, k)
	a = m.M
	o = J
	goto d
i:
	w = l
	goto j
}
func Fn40568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, w, g, h, j, k, b, x, l, n, o, q, r, c i
	var y, s, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d>>31 != d {
		h = l0 + 8
		if d < 0 {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
			r = o + 8
			c = r
			for {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
				if c != r+y*40 {
					s = c + 32
					t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
					*I(p.Add(a, u(l1))) = t
					Fn40568(m, t, l1)
					a = m.M
					*I(p.Add(a, u(s))) = 0
					c = c + 40
					continue
				}
				break
				break
			}
			Fn40569(m, q)
			a = m.M
			Fn9018(m, q, 376)
			a = m.M
			return
		}
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		k = l0 + 16
		b = k
		for {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			if b != k+x*40 {
				l = b + 32
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
				*I(p.Add(a, u(l1))) = n
				Fn40568(m, n, l1)
				a = m.M
				*I(p.Add(a, u(l))) = 0
				b = b + 40
				continue
			}
			break
			break
		}
		Fn40569(m, j)
		a = m.M
		Fn9018(m, j, 376)
		a = m.M
		return
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if -1 < f {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		if f == -1 {
			g = 76
		} else {
			g = 368
		}
		Fn9018(m, w, g)
		a = m.M
	}
	Fn9018(m, e, 376)
	a = m.M
	return
}
func Fn40570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b, n, g, o, h, j, d, e, k, l, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = l1 + 8
	b = f
	for {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b != f+n*40 {
			j = b + 32
			d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			*I(p.Add(a, u(l0))) = d
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if e>>31 != e {
				l = d + 8
				if e < 0 {
					q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					Fn40570(m, l0, q)
					a = m.M
				} else {
					Fn40570(m, l0, l)
					a = m.M
				}
			} else {
				k = *I(p.Add(a, u(l0)))
				Fn40569(m, k)
				a = m.M
				Fn9018(m, k, 376)
				a = m.M
			}
			*I(p.Add(a, u(j))) = 0
			b = b + 40
			continue
		}
		break
		break
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if -1 < g {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		if g == -1 {
			h = 76
		} else {
			h = 368
		}
		Fn9018(m, o, h)
		a = m.M
	}
	Fn9018(m, c, 376)
	a = m.M
	return
}
func Fn40653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, d, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b>>31 != b {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn40654(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn9018(m, c, 376)
	a = m.M
	return
b:
	d = l0 + 8
	if b < 0 {
		goto c
	}
	Fn40655(m, l1, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn40655(m, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
}
func Fn40655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, g, h, e, f, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = l1 + 8
	b = d
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != d+g*40 {
		goto b
	}
	Fn40654(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	Fn9018(m, c, 376)
	a = m.M
	return
b:
	e = b + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(l0))) = f
	Fn40653(m, f, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*I(p.Add(a, u(e))) = 0
		b = b + 40
		goto a
	}
c:
	return
}
func Fn40808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, w, g, h, j, k, b, x, l, n, o, q, r, c i
	var y, s, t i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d>>31 != d {
		h = l0 + 8
		if d < 0 {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
			r = o + 8
			c = r
			for {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
				if c != r+y*40 {
					s = c + 32
					t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
					*I(p.Add(a, u(l1))) = t
					Fn40808(m, t, l1)
					a = m.M
					*I(p.Add(a, u(s))) = 0
					c = c + 40
					continue
				}
				break
				break
			}
			Fn40809(m, q)
			a = m.M
			Fn9018(m, q, 376)
			a = m.M
			return
		}
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		k = l0 + 16
		b = k
		for {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			if b != k+x*40 {
				l = b + 32
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
				*I(p.Add(a, u(l1))) = n
				Fn40808(m, n, l1)
				a = m.M
				*I(p.Add(a, u(l))) = 0
				b = b + 40
				continue
			}
			break
			break
		}
		Fn40809(m, j)
		a = m.M
		Fn9018(m, j, 376)
		a = m.M
		return
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if -1 < f {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		if f == -1 {
			g = 76
		} else {
			g = 368
		}
		Fn9018(m, w, g)
		a = m.M
	}
	Fn9018(m, e, 376)
	a = m.M
	return
}
func Fn40810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b, n, g, o, h, j, d, e, k, l, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = l1 + 8
	b = f
	for {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b != f+n*40 {
			j = b + 32
			d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			*I(p.Add(a, u(l0))) = d
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if e>>31 != e {
				l = d + 8
				if e < 0 {
					q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					Fn40810(m, l0, q)
					a = m.M
				} else {
					Fn40810(m, l0, l)
					a = m.M
				}
			} else {
				k = *I(p.Add(a, u(l0)))
				Fn40809(m, k)
				a = m.M
				Fn9018(m, k, 376)
				a = m.M
			}
			*I(p.Add(a, u(j))) = 0
			b = b + 40
			continue
		}
		break
		break
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if -1 < g {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		if g == -1 {
			h = 76
		} else {
			h = 368
		}
		Fn9018(m, o, h)
		a = m.M
	}
	Fn9018(m, c, 376)
	a = m.M
	return
}
func Fn40905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, d, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b>>31 != b {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn40906(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn9018(m, c, 376)
	a = m.M
	return
b:
	d = l0 + 8
	if b < 0 {
		goto c
	}
	Fn40907(m, l1, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn40907(m, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
}
func Fn40907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, g, h, e, f, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = l1 + 8
	b = d
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != d+g*40 {
		goto b
	}
	Fn40906(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	Fn9018(m, c, 376)
	a = m.M
	return
b:
	e = b + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(l0))) = f
	Fn40905(m, f, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*I(p.Add(a, u(e))) = 0
		b = b + 40
		goto a
	}
c:
	return
}
func Fn40978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, d, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b>>31 != b {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn40979(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn9018(m, c, 376)
	a = m.M
	return
b:
	d = l0 + 8
	if b < 0 {
		goto c
	}
	Fn40980(m, l1, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn40980(m, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
}
func Fn40980(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, g, h, e, f, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = l1 + 8
	b = d
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != d+g*40 {
		goto b
	}
	Fn40979(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	Fn9018(m, c, 376)
	a = m.M
	return
b:
	e = b + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(l0))) = f
	Fn40978(m, f, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*I(p.Add(a, u(e))) = 0
		b = b + 40
		goto a
	}
c:
	return
}
func Fn41067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, d, g, n, h, o, q, b, c, e, f, r, s i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	k = *I(p.Add(a, v(u(l1))+28))
	l = base.I32_div_s(j-k, i(24))
	d = l + 1
	if d == 0 {
		goto a
	}
	g = Fn9012(m, d<<3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l1))+28))
	o = *I(p.Add(a, v(u(l1))+32))
	q = base.I32_div_s(o-h, i(24))
	b = 0
	c = g
	e = h + -24
c:
	if q+1 == b {
		goto d
	}
	if b != 0 {
		goto e
	}
	f = l1 + 4
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = s
	b = b + 1
	c = c + 8
	e = e + 24
	goto c
a:
	return l0
b:
	return 0
d:
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = g
	Fn9058(m, 0)
	a = m.M
	goto a
e:
	f = e
	goto f
}
func Fn41152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, d, g, n, h, o, q, b, c, e, f, r, s i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	k = *I(p.Add(a, v(u(l1))+28))
	l = base.I32_div_s(j-k, i(24))
	d = l + 1
	if d == 0 {
		goto a
	}
	g = Fn9012(m, d<<3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l1))+28))
	o = *I(p.Add(a, v(u(l1))+32))
	q = base.I32_div_s(o-h, i(24))
	b = 0
	c = g
	e = h + -24
c:
	if q+1 == b {
		goto d
	}
	if b != 0 {
		goto e
	}
	f = l1 + 4
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = s
	b = b + 1
	c = c + 8
	e = e + 24
	goto c
a:
	return l0
b:
	return 0
d:
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = g
	Fn9058(m, 0)
	a = m.M
	goto a
e:
	f = e
	goto f
}
func Fn41264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n, o, q, r, s, t i
	var w j
	_, _, _ = g, q, s
	d = m.G0
	a = d - 32
	m.G0 = a
	c = l0
c:
	if c == l1 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10842864
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
	e = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = e
	f = *I(p.Add(b, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = f
	g = Fn30716(m, a+16, c+4)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l2, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = Fn30458(m, a+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = c + 20
	goto c
d:
	m.G0 = a + 32
	return l2
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn30458(m, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn41471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, k, l, n, o, q, r, s, t i
	var w j
	_, _, _ = g, q, s
	d = m.G0
	a = d - 32
	m.G0 = a
	c = l0
c:
	if c == l1 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10843052
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
	e = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = e
	f = *I(p.Add(b, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = f
	g = Fn32755(m, a+16, c+4)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 28, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l2, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = Fn30511(m, a+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = c + 20
	goto c
d:
	m.G0 = a + 32
	return l2
a:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn30511(m, a+12)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn42259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, l, n i
	var b, c, o, e, q, f, g, h d
	j = base.AtomicLoad32_8u(m, i(0), i(18373072))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18373072)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373064, 8))) = 4590669220166325589
	Fn8949(m, 18373072)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = base.F64_mul(b, b)
	o = *D(p.Add(a, base.MemoryEA(m, 0, 18373064, 8)))
	e = d(1)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(b, base.F64_add(base.F64_mul(c, o), e))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = base.F64_mul(base.F64_add(base.F64_mul(c, d(-0.162388)), e), q)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = f
	g = *D(p.Add(a, u(l2)))
	h = base.F64_mul(g, g)
	*D(p.Add(a, u(l4))) = base.F64_mul(f, base.F64_add(base.F64_mul(base.F64_mul(h, d(-0.000952426)), h), d(0.87)))
	return
b:
	return
}
func Fn42535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, h, e, k, l, n i
	var t, w j
	var x, f, g, y, b, o, c, q, z, A d
	r = 8
	s = l0 + r
	h = l2 + l3<<4
	t = *J(p.Add(a, base.MemoryEA(m, v(u(h+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = w
	x = *D(p.Add(a, u(s)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = *D(p.Add(a, u(l0)))
	k = h + -16
	n = l3
	o = x
	q = y
	e = k
	l = n
	b = o
	c = q
	for {
		if l < 1 {
			break
		}
		z = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		A = *D(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
		k = e + -16
		n = l + -1
		o = base.F64_add(base.F64_mul(g, c), base.F64_add(base.F64_mul(f, b), A))
		q = base.F64_add(base.F64_mul(base.F64_neg(g), b), base.F64_add(z, base.F64_mul(f, c)))
		e = k
		l = n
		b = o
		c = q
		continue
		break
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.F64_add(base.F64_mul(f, b), base.F64_mul(g, c))
	*D(p.Add(a, u(l0))) = base.F64_sub(base.F64_mul(f, c), base.F64_mul(g, b))
	return
}
func Fn43028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, h, e, k, f, l, n, o, q, r, s, t i
	var w j
	_, _ = o, s
	g = m.G0
	c = g - 16
	m.G0 = c
	d = Fn9012(m, 48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = e
	base.MemoryFill(m, d+4, i(0), i(40))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = k
	*I(p.Add(a, v(u(e))+184)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+4)) = 0
	f = Fn43026(m, c+8, l1, c+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(r != 0))
c:
	s = Fn35208(m, c+12)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 16
		return f
	}
a:
	return 0
b:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = Fn35208(m, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn43626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, t, e, w, x, f, d, b, y, z, A, C, D, E i
	var F, g, G, H, h, k, J, l, K, n, L, N, o, q, O i
	var P j
	_, _ = F, K
	r = m.G0
	c = r - 4048
	m.G0 = c
	s = Fn28426(m, l3, c+3760)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = s
	e = c + 3456
	w = Fn9424(m, e, 184852, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = 1
	d = 0
	b = Fn44047(m, c+8, l1, e, w, f, d, f, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn43607(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		l = 1
		goto d
	}
	C = Fn43606(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	l = C
d:
	K = 11010312
	n = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = n
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4))) = N
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if o == 0 {
		goto e
	}
	Fn9058(m, o)
	a = m.M
e:
	*I(p.Add(a, u(b))) = 11011844
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto f
	}
	O = i(*B(p.Add(a, v(u(b))+8)))
	if O != 1 {
		goto g
	}
	Fn9058(m, q)
	a = m.M
g:
	*I(p.Add(a, v(u(b))+4)) = 0
f:
	m.G0 = c + 4048
	return l
a:
	return 0
c:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = 11010312
	g = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+G)), 0, 4))) = H
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if h == 0 {
		goto h
	}
	Fn9058(m, h)
	a = m.M
h:
	*I(p.Add(a, u(b))) = 11011844
	k = *I(p.Add(a, v(u(b))+4))
	if k == 0 {
		goto i
	}
	J = i(*B(p.Add(a, v(u(b))+8)))
	if J != 1 {
		goto j
	}
	Fn9058(m, k)
	a = m.M
j:
	*I(p.Add(a, v(u(b))+4)) = 0
i:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
}
func Fn43669(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, l, n, o, q, r, s, t, w, x, y, z, A, c, B i
	var C, D, E, F, G, K, L, N, O, P, Q, b i
	var R, d, S, e, T, f, U, g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if h != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+432))
	if k != 2 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+384))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, v(u(l0))+336))
	q = *I(p.Add(a, v(u(l0))+364))
	d = base.I64_extend_i32_s(n + o - q)
e:
	if d == 0 {
		goto f
	}
c:
	r = i(*H(p.Add(a, v(u(l0))+312)))
	if r&448 != 192 {
		goto b
	}
f:
	s = *I(p.Add(a, v(u(l0))+264))
	if s != 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+168))
	if t != 2 {
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+120))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, v(u(l0))+72))
	z = *I(p.Add(a, v(u(l0))+100))
	e = base.I64_extend_i32_s(x + y - z)
i:
	if e == 0 {
		goto j
	}
g:
	A = i(*H(p.Add(a, v(u(l0))+48)))
	if A&448 != 192 {
		goto b
	}
j:
	c = 0
	B = *I(p.Add(a, v(u(l0))+264))
	if B != 0 {
		b = c
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+168))
	if C != 2 {
		goto k
	}
	D = *I(p.Add(a, v(u(l0))+120))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, v(u(l0))+72))
	G = *I(p.Add(a, v(u(l0))+100))
	f = base.I64_extend_i32_s(E + F - G)
l:
	if f != 0 {
		b = c
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+528))
	if K != 0 {
		b = c
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+432))
	if L != 2 {
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+384))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, v(u(l0))+336))
	Q = *I(p.Add(a, v(u(l0))+364))
	g = base.I64_extend_i32_s(O + P - Q)
n:
	b = base.B2i32(g == 0)
a:
	return b ^ 1
b:
	return 0
d:
	R = *J(p.Add(a, v(u(l0))+344))
	d = R
	goto e
h:
	S = *J(p.Add(a, v(u(l0))+80))
	e = S
	goto i
k:
	T = *J(p.Add(a, v(u(l0))+80))
	f = T
	goto l
m:
	U = *J(p.Add(a, v(u(l0))+344))
	g = U
	goto n
}
func Fn43786(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, l, f, b, g, h, j, n, d, k, o, q, r, s, t i
	var w, x, y, z i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10997688
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn14970(m, l0+140, l)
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
	*I(p.Add(a, v(u(l0))+112)) = 0
	b = l0 + 64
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
	o = i(*S(p.Add(a, v(u(l0))+63)))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(l0))+52))
		r = *I(p.Add(a, v(u(l0))+60))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(l0))+36))
		w = *I(p.Add(a, v(u(l0))+44))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	x = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(l0))+24))
		z = *I(p.Add(a, v(u(l0))+32))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	return l0
}
func Fn43943(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, k, l, n, c, g, o, q, r, d, h, s, t, w, e i
	var j, x, y, z i
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11000012
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = f
	if b == f {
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
b:
	c = *I(p.Add(a, v(u(l0))+4))
	g = 0
	*I(p.Add(a, v(u(l0))+4)) = g
	if c == g {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	m.T0[q].(func(*base.Module, i))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = *I(p.Add(a, v(u(l0))+8))
	h = 0
	*I(p.Add(a, v(u(l0))+8)) = h
	if d == h {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	m.T0[t].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	e = *I(p.Add(a, v(u(l0))+4))
	j = 0
	*I(p.Add(a, v(u(l0))+4)) = j
	if e == j {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i))(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	return l0
a:
	return 0
}
func Fn43996(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, j, k, b, d, r, s, l, t, w, x, n, e, o, f, g i
	var y, h, c, z, A i
	_ = x
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if q != 1 {
	} else {
		j = *I(p.Add(a, u(l0)))
		k = l0 + 4
		if j == k {
		} else {
			b = j
			for {
				d = *I(p.Add(a, v(u(l0))+12))
				r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
				s = *I(p.Add(a, v(u(d))+36))
				if s < 0 {
					l = r
				} else {
					l = d + 40
				}
				t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(l+t<<2)), 0, 4)))
				x = Fn9550(m, w)
				a = m.M
				n = *I(p.Add(a, v(u(b))+4))
				if n == 0 {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != y {
							f = g
							continue
						}
						break
						break
					}
					h = g
				} else {
					e = n
					for {
						o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if o != 0 {
							e = o
							continue
						}
						break
						break
					}
					h = e
				}
				if h != k {
					b = h
					continue
				}
				break
				break
			}
		}
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
	} else {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn43997(m, l0, z)
		a = m.M
		A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn43997(m, l0, A)
		a = m.M
		Fn9018(m, c, 20)
		a = m.M
	}
	return l0
}
func Fn44386(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, h, j, e, f, k, l, g, b, n, o i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 11003316
	*I(p.Add(a, u(l0))) = 11003272
	d = l0 + 144
	c = *I(p.Add(a, v(u(l0))+148))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn15228(m, d, h)
		a = m.M
		j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn15228(m, d, j)
		a = m.M
		Fn15483(m, c+16)
		a = m.M
		Fn9018(m, c, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+160)) = 11011844
	e = l0 + 148
	*I(p.Add(a, v(u(l0))+144)) = e
	*J(p.Add(a, v(u(l0))+148)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if f != 0 {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
		if k != 1 {
			g = 0
		} else {
			Fn9058(m, f)
			a = m.M
			l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			g = l
		}
		*I(p.Add(a, v(u(l0))+164)) = 0
		b = g
	} else {
		b = 0
	}
	*I(p.Add(a, u(l0))) = 11144944
	if b == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn15228(m, d, n)
		a = m.M
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn15228(m, d, o)
		a = m.M
		Fn15483(m, b+16)
		a = m.M
		Fn9018(m, b, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+144)) = e
	*J(p.Add(a, v(u(l0))+148)) = 0
	return l0
}
func Fn44412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, e, k, x, l, f, g, h, n, o, q, r, c, d, y, s i
	var t, w i
	j = l0 + 264
	e = 0
b:
	k = j + e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	*I(p.Add(a, u(k))) = 0
	l = e + 4
	if l != 64 {
		e = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, v(u(l0))+328)) = f
	if 14 < u(f+-1) {
		goto c
	}
	g = l1
	h = j
	n = f
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = Fn9478(m, o)
	a = m.M
	r = 192
	if u(q) < u(r) {
		goto e
	}
	c = r
f:
	d = Fn9055(m, c+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	if d == 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(s)
	if c == s {
		goto a
	}
	base.MemoryCopy(m, d, o, c)
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
	t = 4
	w = n + -1
	if w != 0 {
		g = g + t
		h = h + t
		n = w
		goto d
	}
c:
	return
e:
	c = q
	goto f
g:
	return
}
func Fn44723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, e, o, f, q, r, s, t, w, x, y, z, g, A, d i
	var h, l, C, D i
	var E j
	_, _, _, _, _, _ = r, x, z, A, C, D
	n = m.G0
	c = n - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 493
	*I(p.Add(a, v(u(c))+8)) = 509051
	*I(p.Add(a, v(u(c))+4)) = 18377384
	e = 18377384
	o = i(*B(p.Add(a, base.MemoryEA(m, 18377384, 0, 1))))
	if o&15 != 0 {
		goto b
	}
	f = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if q == f {
		goto c
	}
b:
	r = Fn9547(m, e, 0)
	a = m.M
c:
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	Fn44966(m, s, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	z = Fn9550(m, 18377384)
	a = m.M
	g = l0 + 240
	A = Fn9546(m, g)
	a = m.M
	if l1 == 0 {
		goto e
	}
	d = l1
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 6856, 8))) = 0
	h = 0
	*B(p.Add(a, v(u(d))+1188)) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[31]))), 0, 4))) = h
	l = *I(p.Add(a, v(u(d))+v(k[32])))
	if l != 0 {
		d = l
		goto f
	}
e:
	C = Fn9514(m, l0+188)
	a = m.M
	D = Fn9550(m, g)
	a = m.M
a:
	m.G0 = c + 16
	return
d:
	w = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = Fn12971(m, c+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
g:
	return
}
func Fn44785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, x, b, h, j, k, c, l, n, o, y, q, d, r, z, A i
	var B, C, D, s, e, t, E, w, f i
	g = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	if b < g {
		goto b
	}
	h = b
c:
	if h == 0 {
		f = g
		goto a
	}
	j = l1 + 8
	k = 0
	c = k
	l = i(u(b) >> 31)
	n = k
d:
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if l&1 != 0 {
		goto e
	}
	q = j
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, o, l2, l2+l3, r, r+z, 92, 95, 37)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	if C == 0 {
		f = d
		goto a
	}
	s = 0
	e = *I(p.Add(a, v(u(l1))+4))
	t = n + 1
	E = *I(p.Add(a, v(u(l1))+12))
	if e < s {
		goto h
	}
	w = e
i:
	if u(t) < u(w) {
		c = c + 4
		l = i(u(e) >> 31)
		n = t
		goto d
	}
	f = s
a:
	return f
b:
	h = x
	goto c
e:
	q = y
	goto f
g:
	return 0
h:
	w = E
	goto i
}
func Fn45288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, c, l, n, o, q, r, s, t, w i
	var x i
	var y, z, A j
	d = m.G0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto a
	}
	y = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	b = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
b:
	c = l0 + 12
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if l < 0 {
		goto c
	}
	z = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = n
	return l0
a:
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
d:
	return 0
c:
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto d
}
func Fn45359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, f, g, h, k, l, n, o, q, r, d, s, t, w, x i
	var y, z, A, B, e, C, D, E, F, G, H, J i
	var K, L j
	_, _, _, _ = h, o, z, H
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = Fn45983(m, c, g, l0, 15060140)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = Fn45983(m, c, n, l0+12, 15060140)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(b)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	K = m.T0[t].(func(*base.Module, i) j)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = u(K)
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	z = Fn45983(m, c, y, l0+28, 15060140)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(b)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	L = m.T0[D].(func(*base.Module, i) j)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = u(L)
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	H = Fn45983(m, c, G, l0+44, 15060140)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return
	}
a:
	return
}
func Fn45505(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, h, f, c, j, o, d, k, q, l, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11017084
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
	} else {
		g = e + -4
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		if h == 0 {
		} else {
			f = h * 20
			for {
				c = e + f
				j = c + -4
				o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
				if o != 1 {
				} else {
					d = 0
					*B(p.Add(a, u(j))) = b(d)
					*I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4))) = d
					k = c + -20
					q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
					Fn9058(m, q)
					a = m.M
					*I(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 4))) = d
					*I(p.Add(a, u(k))) = d
				}
				l = f + -20
				if l != 0 {
					f = l
					continue
				}
				break
				break
			}
		}
		Fn9019(m, g)
		a = m.M
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 0 {
	} else {
		Fn9058(m, n)
		a = m.M
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	return l0
}
func Fn45675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, l, n, o, q, r, c, s, d, t, w, x, y i
	var z, A, C, D, E, F i
	var G, H, K j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6336, 1))))
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q + -33
	if 9 < u(c) {
		goto b
	}
	if i(1)<<(uint(c)%32)&515 == 0 {
		goto b
	}
c:
	s = 1
	*B(p.Add(a, v(u(l0))+v(k[33]))) = b(s)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	H = j(*U(p.Add(a, v(u(d))+24)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6344, 8))) = G - H
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 2 {
		goto e
	}
d:
	E = 0
	*B(p.Add(a, v(u(l0))+v(k[33]))) = b(E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6352, 8))) = K
e:
	return
a:
	return
}
func Fn45867(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, N, O, d, c, r, s, t, f, g, w, x, h, y, z, A i
	var l, n, C, D, o, E, F, P, G, H, K, Q, R, S, T, U i
	var L, W, X, Y, Z, aa i
	var ab, ac, q j
	e = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	ab = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, N, i(2920), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8))) = ab
	O = *I(p.Add(a, v(u(l0))+288))
	d = O + 1892
	c = l0 + 312
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r == e {
		h = e
		goto c
	}
	s = 0
	t = r
	f = d
d:
	if t&255 == 47 {
		goto e
	}
	g = s
f:
	w = f + 1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if x != 0 {
		s = g
		t = x
		f = w
		goto d
	}
	h = g
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if y == 0 {
		o = e
		goto g
	}
	z = 0
	A = y
	l = c
h:
	if A&255 == 47 {
		goto i
	}
	n = z
j:
	C = l + 1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if D != 0 {
		z = n
		A = D
		l = C
		goto h
	}
	o = n
g:
	if h != 0 {
		goto k
	}
	E = 0
l:
	if o != 0 {
		goto m
	}
	F = 0
n:
	P = Fn9471(m, d+E, c+F)
	a = m.M
	G = base.B2i32(P == 0)
	*B(p.Add(a, v(u(l0))+296)) = b(G)
	ac = *J(p.Add(a, v(u(l0))+304))
	q = *J(p.Add(a, v(u(l0))+16))
	H = G & base.B2i32(v(ac) <= v(q))
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+288))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 6900, 1))))
	if Q != 1 {
		goto a
	}
	R = 0
	*B(p.Add(a, v(u(K))+v(k[34]))) = b(R)
	Fn43807(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = Fn43691(m, l0, c, 0, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+24))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Y = m.T0[X].(func(*base.Module, i, j) i)(m, L, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		goto o
	}
	aa = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 3
a:
	return H ^ 1
e:
	g = f
	goto f
i:
	n = l
	goto j
k:
	E = h - d + 1
	goto l
m:
	F = o - c + 1
	goto n
b:
	return 0
o:
	*J(p.Add(a, v(u(l0))+16)) = q
	goto a
}
func Fn45933(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var s, d, g, c, k, l, t, h, n, e, o, w, j, x, q, y i
	var z, r, A, f i
	s = m.G0
	d = s - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8))) = l2
	g = l0 + 12
	c = 0
b:
	k = g + c
	if c == 511 {
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(l)
	if l != 0 {
		c = c + 1
		goto b
	}
d:
	h = 1277
	n = Fn9486(m, g, 47)
	a = m.M
	if n != 0 {
		goto e
	}
	e = g
f:
	o = Fn9486(m, e, 46)
	a = m.M
	if o != 0 {
		j = o
		goto g
	}
	w = Fn9478(m, e)
	a = m.M
	j = e + w
g:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if x == 0 {
		f = h
		goto a
	}
	q = j + 1
	y = Fn9460(m, q, d+12, 10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4))) = y
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if r == q {
		f = h
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if A != 0 {
		f = h
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = -2
	f = 0
a:
	m.G0 = d + 16
	return f
c:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(t)
	goto d
e:
	e = n
	goto f
h:
	return 0
}
func Fn45979(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	_ = c
	b = m.G0
	c = Fn45980(m, l0, 1, 0)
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
		f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
		if -1 < f {
		} else {
			g = *I(p.Add(a, v(u(l0))+60))
			h = *I(p.Add(a, v(u(l0))+68))
			Fn9018(m, g, h&2147483647)
			a = m.M
		}
		j = i(*S(p.Add(a, v(u(l0))+59)))
		if -1 < j {
		} else {
			k = *I(p.Add(a, v(u(l0))+48))
			l = *I(p.Add(a, v(u(l0))+56))
			Fn9018(m, k, l&2147483647)
			a = m.M
		}
		n = i(*S(p.Add(a, v(u(l0))+43)))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(l0))+32))
			q = *I(p.Add(a, v(u(l0))+40))
			Fn9018(m, o, q&2147483647)
			a = m.M
		}
		r = i(*S(p.Add(a, v(u(l0))+31)))
		if -1 < r {
		} else {
			s = *I(p.Add(a, v(u(l0))+20))
			t = *I(p.Add(a, v(u(l0))+28))
			Fn9018(m, s, t&2147483647)
			a = m.M
		}
		return l0
	}
}
func Fn46337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, o, q, d, r, g, s, h, e, t, w, x i
	var f, y, z, A, j, B, C i
	_ = r
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	c = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	r = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	g = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	s = *I(p.Add(a, v(u(c))+4))
	if d < 0 {
		goto d
	}
	h = d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	e = Fn26321(m, l0, b+8, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 160, 4)))
	f = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if A < 0 {
		goto g
	}
	j = f
h:
	*I(p.Add(a, u(b))) = j
	Fn52178(m, 1286, 0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return base.B2i32(e == 0)
a:
	return 0
b:
	g = q
	goto c
d:
	h = s
	goto e
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = C
	goto i
g:
	j = z
	goto h
}
func Fn46430(m *base.Module) int32 {
	a := m.M
	var t, c, w, x, y, g, l, f, z, A, n, o, C, D, E, F i
	var G, K, q, L, N, O, P, Q, R, S, T, r, U, s i
	var d, e j
	_ = y
	t = m.G0
	c = Fn52206(m, 272, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		m.ExcPending = 0
		m.G0 = t
		Fn8954(m)
		a = m.M
		x = m.ExcPending
		if x != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 11072216
			y = 11070336
			g = 0
			l = *I(p.Add(a, base.MemoryEA(m, 11070336, 8, 4)))
			*I(p.Add(a, u(c))) = l
			f = -20
			z = *I(p.Add(a, base.MemoryEA(m, v(u(l+f)), 0, 4)))
			A = *I(p.Add(a, base.MemoryEA(m, 11070336, 12, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4))) = A
			n = *I(p.Add(a, k[35]))
			*I(p.Add(a, u(c))) = n
			o = -24
			C = *I(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 4)))
			D = *I(p.Add(a, base.MemoryEA(m, 11070336, 16, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 4))) = D
			E = *I(p.Add(a, u(c)))
			F = *I(p.Add(a, base.MemoryEA(m, v(u(E+f)), 0, 4)))
			G = *I(p.Add(a, base.MemoryEA(m, 11070336, 20, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 4))) = G
			*J(p.Add(a, v(u(c))+8)) = -1
			K = 1
			*B(p.Add(a, v(u(c))+28)) = b(K)
			*J(p.Add(a, v(u(c))+16)) = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
			q = *I(p.Add(a, k[36]))
			*I(p.Add(a, u(c))) = q
			L = *I(p.Add(a, base.MemoryEA(m, v(u(q+o)), 0, 4)))
			N = *I(p.Add(a, base.MemoryEA(m, 11070336, 24, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 4))) = N
			O = *I(p.Add(a, u(c)))
			P = *I(p.Add(a, base.MemoryEA(m, v(u(O+f)), 0, 4)))
			Q = *I(p.Add(a, base.MemoryEA(m, 11070336, 28, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 4))) = Q
			R = *I(p.Add(a, u(c)))
			S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-28)), 0, 4)))
			T = *I(p.Add(a, base.MemoryEA(m, 11070336, 32, 4)))
			*B(p.Add(a, v(u(c))+44)) = b(g)
			*I(p.Add(a, v(u(c))+40)) = 2
			*J(p.Add(a, v(u(c))+32)) = 4294967298
			*I(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 4))) = T
			base.MemoryFill(m, c+48, i(0), i(132))
			d = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = d
			*J(p.Add(a, v(u(c))+184)) = d
			*I(p.Add(a, v(u(c))+216)) = 11070032
			*I(p.Add(a, u(c))) = 11069460
			e = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = e
			*I(p.Add(a, v(u(c))+220)) = 4
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 8))) = e
			r = 1
			*B(p.Add(a, v(u(c))+241)) = b(r)
			U = 257
			*H(p.Add(a, v(u(c))+239)) = h(U)
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8))) = -1
			*I(p.Add(a, v(u(c))+32)) = r
			*J(p.Add(a, base.MemoryEA(m, v(u(c+231)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 8))) = e
		}
		if c != 0 {
			s = c + 216
		} else {
			s = 0
		}
		return s
	}
}
func Fn46718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, k, d, e, l, n, o, q, r, s, t, w i
	var x, f, y, g j
	h = l2
	c = 0
	k = m.G0
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = x
	d = 8
	e = l1 + d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = l
	f = 0
	*J(p.Add(a, u(l1))) = f
	*I(p.Add(a, u(e))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*B(p.Add(a, v(u(l0))+12)) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = c
	n = Fn46436(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		q = i(m.ExcTag)
		y = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = k
		r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
		if -1 < r {
		} else {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4)))
			Fn9058(m, s)
			a = m.M
		}
		t = i(*S(p.Add(a, v(u(l0))+11)))
		if -1 < t {
		} else {
			w = *I(p.Add(a, u(l0)))
			Fn9058(m, w)
			a = m.M
		}
		{
			m.ExcTag = u(q)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		return 0
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = g
	*I(p.Add(a, v(u(l0))+28)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 4))) = 0
	return l0
}
func Fn46799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, k, b, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A j
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-48)), 0, 4)))
	c = l1 + f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn9013(m, 24, 9685386)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = z
	*J(p.Add(a, v(u(b))+4)) = 4294967297
	*I(p.Add(a, u(b))) = 11027352
b:
	n = Fn46800(m, l0, l2, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	m.T0[x].(func(*base.Module, i))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	return n
a:
	return 0
c:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if b == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	m.T0[s].(func(*base.Module, i))(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn46803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, k, b, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A j
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-48)), 0, 4)))
	c = l1 + f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn9013(m, 24, 9685386)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = z
	*J(p.Add(a, v(u(b))+4)) = 4294967297
	*I(p.Add(a, u(b))) = 11027352
b:
	n = Fn46804(m, l0, l2, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	m.T0[x].(func(*base.Module, i))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	return n
a:
	return 0
c:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if b == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	m.T0[s].(func(*base.Module, i))(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn46807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, k, b, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A j
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-48)), 0, 4)))
	c = l1 + f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn9013(m, 24, 9685386)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = z
	*J(p.Add(a, v(u(b))+4)) = 4294967297
	*I(p.Add(a, u(b))) = 11027352
b:
	n = Fn46808(m, l0, l2, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	m.T0[x].(func(*base.Module, i))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	return n
a:
	return 0
c:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if b == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	m.T0[s].(func(*base.Module, i))(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn47034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, d, e, f, l, n, o, g, q, r i
	var h j
	c = Fn9012(m, 104)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	d = 1
	*B(p.Add(a, v(u(c))+8)) = b(d)
	e = 0
	*I(p.Add(a, v(u(c))+4)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(d)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	base.MemoryFill(m, c+40, i(0), i(56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027920
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 11026808
	l = 1
	*B(p.Add(a, v(u(c))+96)) = b(l)
	if l1 == f {
		g = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-220)), 0, 4)))
	g = l1 + o
b:
	*I(p.Add(a, u(c))) = g
	Fn47035(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47027(m, l0+52, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn47040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, d, e, f, l, n, o, g, q, r i
	var h j
	c = Fn9012(m, 104)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	d = 1
	*B(p.Add(a, v(u(c))+8)) = b(d)
	e = 0
	*I(p.Add(a, v(u(c))+4)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(d)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	base.MemoryFill(m, c+40, i(0), i(56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027920
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 11026808
	l = 1
	*B(p.Add(a, v(u(c))+96)) = b(l)
	if l1 == f {
		g = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-220)), 0, 4)))
	g = l1 + o
b:
	*I(p.Add(a, u(c))) = g
	Fn47035(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47027(m, l0+52, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn47510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, c, k, l, e, f, n, d, w, x, o, y, z, q, r i
	var s, t, A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	n = 1
	d = Fn47771(m, l1+8, n, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 11027292
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	q = d
	r = n
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	*I(p.Add(a, u(l0))) = q
	return
c:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	c = g
b:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(t) <= v(s) {
		goto g
	}
	k = *I(p.Add(a, u(c)))
	if k != 0 {
		c = k
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(v(t) < v(s)) {
		q = c
		r = 0
		goto f
	}
	l = *I(p.Add(a, v(u(c))+4))
	if l != 0 {
		c = l
		goto b
	}
	goto h
d:
	return
}
func Fn48016(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, D, o, j, e, q, f, E, F, r, G, l, s, H i
	var t, k, g, w, h, J, K, x, L, n, y, N, z, c, O, P i
	var Q, R, A, d, T, U, V, W, X, Y i
	B = m.G0
	b = B - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11028624
	*I(p.Add(a, u(l0))) = 11028376
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(l0))+68))
		Fn9058(m, D)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 56
	o = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		if e == q {
			l = e
			s = j
		} else {
			f = q + -12
			for {
				E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
				if -1 < E {
				} else {
					F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					Fn9058(m, F)
					a = m.M
				}
				if f != e {
					f = f + -12
					continue
				}
				break
				break
			}
			r = *I(p.Add(a, u(o)))
			G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			l = G
			s = r
		}
		*I(p.Add(a, v(u(j))+4)) = e
		H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		Fn9018(m, l, H-l)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 44
	t = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if g == 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		if g == w {
			n = g
			y = k
		} else {
			h = w + -12
			for {
				J = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+11)), 0, 1))))
				if -1 < J {
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					Fn9058(m, K)
					a = m.M
				}
				if h != g {
					h = h + -12
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, u(t)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			n = L
			y = x
		}
		*I(p.Add(a, v(u(k))+4)) = g
		N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
		Fn9018(m, n, N-n)
		a = m.M
	}
	z = l0 + 32
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
	} else {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46651(m, z, O)
		a = m.M
		P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46651(m, z, P)
		a = m.M
		Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
		if -1 < Q {
		} else {
			R = *I(p.Add(a, v(u(c))+20))
			Fn9058(m, R)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	A = l0 + 20
	d = *I(p.Add(a, v(u(l0))+24))
	if d == 0 {
	} else {
		T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46652(m, A, T)
		a = m.M
		U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46652(m, A, U)
		a = m.M
		V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < V {
		} else {
			W = *I(p.Add(a, v(u(d))+16))
			Fn9058(m, W)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+4)) = 11028864
	X = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < X {
	} else {
		Y = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, Y)
		a = m.M
	}
	m.G0 = b + 16
	return l0
}
func Fn48034(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, D, o, j, e, q, f, E, F, r, G, l, s, H i
	var t, k, g, w, h, J, K, x, L, n, y, N, z, c, O, P i
	var Q, R, A, d, T, U, V, W, X, Y i
	B = m.G0
	b = B - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11028624
	*I(p.Add(a, u(l0))) = 11028960
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(l0))+68))
		Fn9058(m, D)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 56
	o = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		if e == q {
			l = e
			s = j
		} else {
			f = q + -12
			for {
				E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
				if -1 < E {
				} else {
					F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					Fn9058(m, F)
					a = m.M
				}
				if f != e {
					f = f + -12
					continue
				}
				break
				break
			}
			r = *I(p.Add(a, u(o)))
			G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			l = G
			s = r
		}
		*I(p.Add(a, v(u(j))+4)) = e
		H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		Fn9018(m, l, H-l)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 44
	t = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if g == 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		if g == w {
			n = g
			y = k
		} else {
			h = w + -12
			for {
				J = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+11)), 0, 1))))
				if -1 < J {
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					Fn9058(m, K)
					a = m.M
				}
				if h != g {
					h = h + -12
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, u(t)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			n = L
			y = x
		}
		*I(p.Add(a, v(u(k))+4)) = g
		N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
		Fn9018(m, n, N-n)
		a = m.M
	}
	z = l0 + 32
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
	} else {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46651(m, z, O)
		a = m.M
		P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46651(m, z, P)
		a = m.M
		Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
		if -1 < Q {
		} else {
			R = *I(p.Add(a, v(u(c))+20))
			Fn9058(m, R)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	A = l0 + 20
	d = *I(p.Add(a, v(u(l0))+24))
	if d == 0 {
	} else {
		T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46652(m, A, T)
		a = m.M
		U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46652(m, A, U)
		a = m.M
		V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < V {
		} else {
			W = *I(p.Add(a, v(u(d))+16))
			Fn9058(m, W)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+4)) = 11028864
	X = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < X {
	} else {
		Y = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, Y)
		a = m.M
	}
	m.G0 = b + 16
	return l0
}
func Fn48041(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, D, o, j, e, q, f, E, F, r, G, l, s, H i
	var t, k, g, w, h, J, K, x, L, n, y, N, z, c, O, P i
	var Q, R, A, d, T, U, V, W, X, Y i
	B = m.G0
	b = B - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11028624
	*I(p.Add(a, u(l0))) = 11029108
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(l0))+68))
		Fn9058(m, D)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 56
	o = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		if e == q {
			l = e
			s = j
		} else {
			f = q + -12
			for {
				E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
				if -1 < E {
				} else {
					F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					Fn9058(m, F)
					a = m.M
				}
				if f != e {
					f = f + -12
					continue
				}
				break
				break
			}
			r = *I(p.Add(a, u(o)))
			G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			l = G
			s = r
		}
		*I(p.Add(a, v(u(j))+4)) = e
		H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		Fn9018(m, l, H-l)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 44
	t = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if g == 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		if g == w {
			n = g
			y = k
		} else {
			h = w + -12
			for {
				J = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+11)), 0, 1))))
				if -1 < J {
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					Fn9058(m, K)
					a = m.M
				}
				if h != g {
					h = h + -12
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, u(t)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			n = L
			y = x
		}
		*I(p.Add(a, v(u(k))+4)) = g
		N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
		Fn9018(m, n, N-n)
		a = m.M
	}
	z = l0 + 32
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
	} else {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46651(m, z, O)
		a = m.M
		P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46651(m, z, P)
		a = m.M
		Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
		if -1 < Q {
		} else {
			R = *I(p.Add(a, v(u(c))+20))
			Fn9058(m, R)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	A = l0 + 20
	d = *I(p.Add(a, v(u(l0))+24))
	if d == 0 {
	} else {
		T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46652(m, A, T)
		a = m.M
		U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46652(m, A, U)
		a = m.M
		V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < V {
		} else {
			W = *I(p.Add(a, v(u(d))+16))
			Fn9058(m, W)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+4)) = 11028864
	X = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < X {
	} else {
		Y = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, Y)
		a = m.M
	}
	m.G0 = b + 16
	return l0
}
func Fn48050(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, D, o, j, e, q, f, E, F, r, G, l, s, H i
	var t, k, g, w, h, J, K, x, L, n, y, N, z, c, O, P i
	var Q, R, A, d, T, U, V, W, X, Y i
	B = m.G0
	b = B - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11028624
	*I(p.Add(a, u(l0))) = 11029252
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(l0))+68))
		Fn9058(m, D)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 56
	o = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		if e == q {
			l = e
			s = j
		} else {
			f = q + -12
			for {
				E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
				if -1 < E {
				} else {
					F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					Fn9058(m, F)
					a = m.M
				}
				if f != e {
					f = f + -12
					continue
				}
				break
				break
			}
			r = *I(p.Add(a, u(o)))
			G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			l = G
			s = r
		}
		*I(p.Add(a, v(u(j))+4)) = e
		H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		Fn9018(m, l, H-l)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 44
	t = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if g == 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		if g == w {
			n = g
			y = k
		} else {
			h = w + -12
			for {
				J = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+11)), 0, 1))))
				if -1 < J {
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					Fn9058(m, K)
					a = m.M
				}
				if h != g {
					h = h + -12
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, u(t)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			n = L
			y = x
		}
		*I(p.Add(a, v(u(k))+4)) = g
		N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
		Fn9018(m, n, N-n)
		a = m.M
	}
	z = l0 + 32
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
	} else {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46651(m, z, O)
		a = m.M
		P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46651(m, z, P)
		a = m.M
		Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
		if -1 < Q {
		} else {
			R = *I(p.Add(a, v(u(c))+20))
			Fn9058(m, R)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	A = l0 + 20
	d = *I(p.Add(a, v(u(l0))+24))
	if d == 0 {
	} else {
		T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46652(m, A, T)
		a = m.M
		U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46652(m, A, U)
		a = m.M
		V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < V {
		} else {
			W = *I(p.Add(a, v(u(d))+16))
			Fn9058(m, W)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+4)) = 11028864
	X = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < X {
	} else {
		Y = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, Y)
		a = m.M
	}
	m.G0 = b + 16
	return l0
}
func Fn48057(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, D, o, j, e, q, f, E, F, r, G, l, s, H i
	var t, k, g, w, h, J, K, x, L, n, y, N, z, c, O, P i
	var Q, R, A, d, T, U, V, W, X, Y i
	B = m.G0
	b = B - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11028624
	*I(p.Add(a, u(l0))) = 11029400
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(l0))+68))
		Fn9058(m, D)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 56
	o = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		if e == q {
			l = e
			s = j
		} else {
			f = q + -12
			for {
				E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
				if -1 < E {
				} else {
					F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					Fn9058(m, F)
					a = m.M
				}
				if f != e {
					f = f + -12
					continue
				}
				break
				break
			}
			r = *I(p.Add(a, u(o)))
			G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			l = G
			s = r
		}
		*I(p.Add(a, v(u(j))+4)) = e
		H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		Fn9018(m, l, H-l)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 44
	t = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if g == 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		if g == w {
			n = g
			y = k
		} else {
			h = w + -12
			for {
				J = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+11)), 0, 1))))
				if -1 < J {
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					Fn9058(m, K)
					a = m.M
				}
				if h != g {
					h = h + -12
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, u(t)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			n = L
			y = x
		}
		*I(p.Add(a, v(u(k))+4)) = g
		N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
		Fn9018(m, n, N-n)
		a = m.M
	}
	z = l0 + 32
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
	} else {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46651(m, z, O)
		a = m.M
		P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46651(m, z, P)
		a = m.M
		Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
		if -1 < Q {
		} else {
			R = *I(p.Add(a, v(u(c))+20))
			Fn9058(m, R)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	A = l0 + 20
	d = *I(p.Add(a, v(u(l0))+24))
	if d == 0 {
	} else {
		T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46652(m, A, T)
		a = m.M
		U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46652(m, A, U)
		a = m.M
		V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < V {
		} else {
			W = *I(p.Add(a, v(u(d))+16))
			Fn9058(m, W)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+4)) = 11028864
	X = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < X {
	} else {
		Y = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, Y)
		a = m.M
	}
	m.G0 = b + 16
	return l0
}
func Fn49238(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, n, o, q, b, d, e, f, r, c, g, h, s, t i
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 79, 1))))
	if -1 < j {
	} else {
		k = *I(p.Add(a, v(u(l0))+68))
		Fn9058(m, k)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+67)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, v(u(l0))+56))
		Fn9058(m, n)
		a = m.M
	}
	o = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(l0))+44))
		Fn9058(m, q)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11065520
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
		r = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = r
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
	*I(p.Add(a, u(l0))) = 11065328
	h = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11065200
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < s {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, t)
		a = m.M
	}
	Fn9058(m, h)
	a = m.M
	return
}
func Fn49437(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, e, q, f, g, c, h, r, s, t, d, w, x i
	var y, j, z, k i
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n != 0 {
		goto c
	}
	c = 1124963
b:
	h = Fn48430(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	d = m.T0[t].(func(*base.Module, i) i)(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	if y < 0 {
		goto d
	}
	j = d
e:
	*I(p.Add(a, u(b))) = j
	Fn52178(m, 3506, 0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 1
f:
	m.G0 = b + 16
	return k
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if o == 0 {
		c = 1124869
		goto b
	}
	e = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if f < e {
		goto g
	}
	g = f
h:
	if g != 0 {
		k = e
		goto f
	}
	c = 1133481
	goto b
g:
	g = q
	goto h
a:
	return 0
d:
	j = x
	goto e
}
func Fn49797(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, b, F, G, H, J, K, j, L, e, N, O, P, Q, g i
	var R, S, c, T, U, V, f, W, X, Y, Z, aa, l, n, o, q i
	var r, s, t, w, x, y, z, A, h, ab, B, ac, ad, C, d, ae i
	var af, ag, ah i
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 76, 4)))
	b = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 60, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = J + -1
	if 30 < u(j) {
		e = 3
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 9975628, 4)))
	e = L
c:
	if 1 < u(e+-247) {
		g = 0
		goto d
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 332, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
d:
	R = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 104, 4)))
	c = m.T0[S].(func(*base.Module, i) i)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 128, 4)))
	f = m.T0[V].(func(*base.Module, i) i)(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(b)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 84, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	switch e + -245 {
	case 0, 4, 5, 6, 7, 10:
		C = 0
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 8, 9:
		goto i
	default:
	}
	switch e + -15 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
i:
	ad = Fn11093(m, e, c)
	a = m.M
	C = ad
e:
	d = C
b:
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 88, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		return base.B2i32(d != ag)
	}
a:
	return 0
f:
	r = 0
	s = c - base.B2i32(f != r) - base.B2i32(c != r)&(Z^1)
	t = 65
	if u(s) < u(t) {
		goto l
	}
	w = t
m:
	x = w - f
	y = 9
	z = base.I32_div_s(x, y)
	A = -9
	h = 2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u((z*A+x)<<(uint(h)%32)+i(k[37]))), 0, 4)))
	B = base.I32_div_s(f, y)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u((B*A+f)<<(uint(h)%32)+i(k[37]))), 0, 4)))
	d = ab + (z+B)<<(uint(h)%32) + ac
	goto b
k:
	d = i(u(c)>>3) + base.B2i32(c&7 != 0)
	goto b
h:
	n = 8
	o = base.I32_div_s(g+7, n)
	if 4 < u(o) {
		goto n
	}
	q = o
o:
	d = q
	goto b
g:
	if g < 256 {
		goto p
	}
	l = 2
q:
	d = l
	goto b
j:
	d = c
	goto b
p:
	l = 1
	goto q
n:
	q = n
	goto o
l:
	w = s
	goto m
}
func Fn50237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, c, k, l, n, o, q, r, s, t, w i
	var x j
	_, _ = e, t
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn46689(m, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn48767(m, l2, l0+8, 125390, 7)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn48767(m, l2, l0+40, 537621, 15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if c == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 176, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n + -1
	Fn48765(m, l2, b+12, 34222, 9)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	Fn49853(m, l1, l2, x, 358378, 14)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = s + -8
	t = Fn48911(m, l2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn50604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, k, l, d, n, e, o, q, r, f, g, s, t i
	var w, x j
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if c != h {
		goto b
	}
	if c == 0 {
		goto a
	}
	k = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < k {
		goto c
	}
	l = *I(p.Add(a, u(l0)))
	Fn9058(m, l)
	a = m.M
c:
	w = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = w
	d = 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = n
	e = 0
	*B(p.Add(a, v(u(l1))+11)) = b(e)
	*B(p.Add(a, u(l1))) = b(e)
	return
a:
	return
b:
	if c == 0 {
		goto d
	}
	o = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < o {
		goto e
	}
	q = *I(p.Add(a, u(l0)))
	Fn9058(m, q)
	a = m.M
e:
	r = 0
	*B(p.Add(a, v(u(l0))+12)) = b(r)
	return
d:
	x = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = x
	f = 8
	g = l1 + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = s
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, u(g))) = 0
	t = 1
	*B(p.Add(a, v(u(l0))+12)) = b(t)
	goto a
}
func Fn51269(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, q, e, r, f, g, h, k, s, t, w, c, x, y i
	var z, l, A, d i
	var B j
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn48756(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = 1
		goto b
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8)))
	if B != -1 {
		goto c
	}
	h = 1133799
d:
	k = Fn48549(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	c = m.T0[w].(func(*base.Module, i) i)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = h
	if z < 0 {
		goto e
	}
	l = c
f:
	*I(p.Add(a, u(b))) = l
	Fn52178(m, 3506, 0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	e = 0
	r = *I(p.Add(a, v(u(l0))+140))
	f = i(*S(p.Add(a, v(u(l0))+147)))
	if f < e {
		goto g
	}
	g = f
h:
	if g != 0 {
		d = e
		goto b
	}
	h = 1133558
	goto d
g:
	g = r
	goto h
e:
	l = y
	goto f
}
func Fn51679(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11106768
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4))) = 11107032
	e = i(*S(p.Add(a, v(u(b))+111)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+100))
		Fn9058(m, f)
		a = m.M
	}
	g = i(*S(p.Add(a, v(u(b))+99)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+88))
		Fn9058(m, h)
		a = m.M
	}
	j = i(*S(p.Add(a, v(u(b))+87)))
	if -1 < j {
	} else {
		k = *I(p.Add(a, v(u(b))+76))
		Fn9058(m, k)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, v(u(b))+64))
		Fn9058(m, n)
		a = m.M
	}
	*I(p.Add(a, u(b))) = 11107400
	*I(p.Add(a, v(u(b))+144)) = 11107272
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(b))+160))
		Fn9058(m, q)
		a = m.M
	}
	return b
}
func Fn51879(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var h, b, k, l, n, d, o, q, e, r, s, t, c, w, x, y i
	var f, z, g i
	var A j
	h = m.G0
	b = h - 16
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	d = 1387300
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	c = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	if y < 0 {
		goto d
	}
	f = c
e:
	*I(p.Add(a, u(b))) = f
	Fn52178(m, 3506, 0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 1
f:
	m.G0 = b + 16
	return g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	A = m.T0[l].(func(*base.Module, i) j)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if A == l2 {
		g = 0
		goto f
	}
	d = 970646
	goto c
a:
	return 0
d:
	f = x
	goto e
}
func Fn51980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, f, d, l, s, e, t, c, w, x, y, n, z, A, g, C i
	var o, q j
	r = m.G0
	f = r - 16
	m.G0 = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4)))
	if l != 1062 {
		goto a
	}
	s = *I(p.Add(a, v(u(d))+72))
	if s != 3 {
		c = d
		goto b
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = o
	e = 0
	*B(p.Add(a, v(u(d))+76)) = b(e)
	*H(p.Add(a, v(u(d))+68)) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+600)) = e
	*I(p.Add(a, v(u(d))+588)) = e
	*I(p.Add(a, v(u(d))+72)) = e
	t = *I(p.Add(a, v(u(l0))+v(k[27])))
	c = t
b:
	w = 0
	*B(p.Add(a, v(u(l0))+v(k[38]))) = b(w)
	x = *I(p.Add(a, v(u(l0))+1024))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1096, 4)))
	if y != 2 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = n
	z = *I(p.Add(a, v(u(c))+632))
	A = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = n + z + A
c:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = g
	*I(p.Add(a, v(u(c))+44)) = g
	*I(p.Add(a, v(u(c))+52)) = g
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
d:
	m.G0 = f + 16
	return base.B2i32(l != 1062)
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l1
	Fn52178(m, 3551, 0, f)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto d
	}
	return 0
}
func Fn52298(m *base.Module, l0 int32) {
	a := m.M
	var n, b, f, g, h, o, l, q, r, s, c, d, t i
	var e, w, x, y j
	_, _ = r, t
	base.MemoryFill(m, l0, i(0), i(100))
	n = m.G0
	b = n - 32
	f = b + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = e
	g = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	w = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = w
	x = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = x
	y = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = l0 + 64
	*I(p.Add(a, v(u(l0))+60)) = l0 + 56
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	*I(p.Add(a, v(u(l0))+52)) = l0 + 48
	h = 18400844
	o = i(*B(p.Add(a, base.MemoryEA(m, 18400844, 0, 1))))
	if o&15 != 0 {
		goto a
	}
	l = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if q == l {
		goto b
	}
a:
	r = Fn9547(m, h, 0)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+8)) = l0
	s = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18400988, 4)))
	if c == s {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
d:
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, u(c))) = l0
e:
	*I(p.Add(a, k[39])) = l0
	*I(p.Add(a, v(u(l0))+4)) = c
	t = Fn9550(m, 18400844)
	a = m.M
	return
c:
	*I(p.Add(a, u(l0))) = 0
	goto e
}
func Fn52663(m *base.Module, l0 int32) int64 {
	a := m.M
	var t, f, d, l, g, n, o, h, c, b, q i
	var r, s, w, x, y, z, A, e, k j
	t = m.G0
	f = t - 16
	m.G0 = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, u(l0)))
	if u(d) < u(l) {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	s = base.I64_extend_i32_s(d - l)
	if r != s {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 163899
	k = 0
b:
	m.G0 = f + 16
	return k
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = d
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g == 253 {
		goto e
	}
	n = 9
f:
	if g == 252 {
		goto g
	}
	o = n
h:
	if u(g) < 252 {
		goto i
	}
	h = o
j:
	if !(v(base.I64_extend_i32_u(h)) <= v(r-s)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 163899
		k = 0
		goto b
	}
	c = f + 12
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(q) {
		goto k
	}
	*I(p.Add(a, u(c))) = b + 1
	w = j(*B(p.Add(a, u(b))))
	e = w
a:
	*I(p.Add(a, v(u(l0))+4)) = d + h
	k = e
	goto b
e:
	n = 4
	goto f
g:
	o = 3
	goto h
i:
	h = 1
	goto j
k:
	switch q + -251 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	*I(p.Add(a, u(c))) = b + 9
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 8)))
	e = A
	goto a
n:
	*I(p.Add(a, u(c))) = b + 4
	y = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	z = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	e = y | z<<16
	goto a
m:
	*I(p.Add(a, u(c))) = b + 3
	x = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	e = x
	goto a
l:
	*I(p.Add(a, u(c))) = b + 1
	e = 4294967295
	goto a
}
func Fn52728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, e, z, g, S, T, c, A, n, C, h, o, E, q, r, F i
	var G, H, j, J, K, L, N, s, O, t, w, U, x, k, P, y i
	var V, W, X, Q, Y, Z, f i
	var l d
	R = m.G0
	e = R - 16
	m.G0 = e
	z = e + 8
	g = l0 + 32
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	T = *I(p.Add(a, v(u(l0))+12))
	c = S + T
	if u(l1) < u(c) {
		goto f
	}
	A = l1
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if u(A) <= u(n) {
		goto h
	}
	t = 0
	w = 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = t
	*B(p.Add(a, u(z))) = b(w)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if U == 0 {
		goto i
	}
	f = 1
a:
	m.G0 = e + 16
	return f
h:
	if u(c) < u(l1) {
		goto j
	}
	t = c
	w = 0
	goto c
f:
	A = c
	goto g
j:
	C = 0
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_le(l, d(0)) != 0 {
		h = C
		goto d
	}
	if base.F64_gt(l, d(1)) == 0 {
		goto k
	}
	if u(base.I32_trunc_sat_f64_u(base.F64_div(d(4.294967295e+09), l))) < u(c) {
		h = -1
		goto d
	}
k:
	h = base.I32_trunc_sat_f64_u(base.F64_mul(l, base.F64_convert_i32_u(c)))
d:
	o = -1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if u(h) < u(l1) {
		goto l
	}
	q = h
m:
	r = *I(p.Add(a, v(u(g))+16))
	F = r + c
	if u(F) < u(q) {
		goto n
	}
	G = F
o:
	if u(r^-1) < u(c) {
		goto p
	}
	H = G
q:
	if r == -1 {
		goto r
	}
	j = H
s:
	J = base.I32_rem_u_s(j, E)
	K = E - J
	L = K + j
	if u(L) < u(K) {
		goto t
	}
	N = L
u:
	if J != 0 {
		goto v
	}
	s = j
w:
	if u(n) < u(s) {
		goto x
	}
	O = s
y:
	t = O
	w = C
	goto c
l:
	q = l1
	goto m
n:
	G = q
	goto o
p:
	H = o
	goto q
r:
	j = o
	goto s
t:
	N = o
	goto u
v:
	s = N
	goto w
x:
	O = n
	goto y
i:
	x = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if u(k) <= u(c) {
		f = x
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if u(P) < u(k) {
		goto z
	}
	y = Fn52731(m, l0, P)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+88)) = y
	if y == 0 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+92))
	Fn52732(m, l0, y, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	f = x
	goto a
e:
	f = 2
	goto a
z:
	Q = Fn52731(m, l0, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if Q == 0 {
		goto e
	}
	Fn52732(m, l0, Q, k)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		f = x
		goto a
	}
b:
	return 0
}
func Fn52869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, h, b, r, f, j, d, k, s, l, c, n, t, g, w i
	var x, y, z, A, o i
	q = m.G0
	e = q - 16
	m.G0 = e
	h = 4
	b = Fn9646(m, e+h, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = l0 + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 4, 4)))
	if j == 0 {
		goto a
	}
	d = j
	k = f
c:
	s = Fn15126(m, d+16, b)
	a = m.M
	l = base.I32_extend8_s(s)
	if l < 0 {
		goto d
	}
	c = d
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(l)>>29)&4)), 0, 4)))
	if n != 0 {
		d = n
		k = c
		goto c
	}
	if c == f {
		goto a
	}
	t = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(t) {
		g = c
		goto f
	}
a:
	g = f
f:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	if g != l0+8 {
		goto h
	}
	o = 0
i:
	m.G0 = e + 16
	return o
b:
	return 0
d:
	c = k
	goto e
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	o = A
	goto i
}
func Fn53141(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, h, c, j, e, k, l, n, o, q, r, s, t, f, w i
	var x, y i
	_ = j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 239, 1))))
	if g != 1 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if d == 0 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6321, 1))))
	if h != 0 {
		goto b
	}
e:
	c = 0
	*B(p.Add(a, v(u(l0))+239)) = b(c)
	*I(p.Add(a, v(u(l0))+240)) = c
	j = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(18426988), 4))), base.Ui32(i(1))))
b:
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if e == 0 {
		goto f
	}
	if e == 1 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k&1 != 0 {
		goto c
	}
f:
	Fn57027(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if r == 0 {
		goto g
	}
a:
	s = Fn58780(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	f = s
h:
	w = *I(p.Add(a, v(u(l0))+264))
	x = Fn52799(m, f, 0, w)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
d:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 4))) = 0
	f = 10
	goto h
}
func Fn53293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, j, c, d, E, k, l, n, o, F, q, f, r, G, g, s i
	var t, w, J, K, x, e, y, z, A, L, N, C i
	D = m.G0
	j = 16
	c = D - j
	m.G0 = c
	d = c + 8
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	k = i(u(l0)>>6) & 15
	if k != 0 {
		goto a
	}
	l = 16384
b:
	n = l & 130560
	o = E<<(uint(j)%32)&-131072 | n
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = i(u(l0)>>1) & 15
	if q != 0 {
		goto c
	}
	f = o & 16645632
	r = n
d:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(f)
	G = i(u(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(G)
	*I(p.Add(a, u(d))) = r | F&-131072
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(g) < 32769 {
		goto e
	}
	s = 4194304
f:
	if u(g) < 16385 {
		goto g
	}
	t = s
h:
	w = base.I32_div_u_s(t, g)
	J = *I(p.Add(a, u(d)))
	K = base.I32_div_u_s(J&131071, w)
	x = (i(u(w<<1+7)>>3)+24)*K + 150
	if x == 0 {
		C = 0
		goto i
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 34, 4)))
	y = 24
	z = 65280
	A = 8
	L = Fn57669(m, e<<(uint(y)%32)|e&z<<(uint(A)%32)|(i(u(e)>>(uint(A)%32))&z|i(u(e)>>(uint(y)%32))), l1, l2+x, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto j
	}
	C = L
i:
	m.G0 = c + 16
	return C
a:
	l = i(512) << (uint(k) % 32)
	goto b
c:
	f = o | 131072
	r = i(512) << (uint(q) % 32) & 130048
	goto d
e:
	s = 2097152
	goto f
g:
	t = 1048576
	goto h
j:
	return 0
}
func Fn54272(m *base.Module, l0 int32) {
	a := m.M
	var s, c, b, t, n, o, d, w, x, y, e, z, A, q, g, r i
	var h, k, B, l, f, C, D i
	var E j
	s = m.G0
	c = s - 16
	m.G0 = c
	b = Fn54273(m, c+4, l0+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = b + 4
	if n == o {
		goto b
	}
	d = n
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Fn54270(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(d))+4))
	if q == 0 {
		goto e
	}
	g = q
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if r != 0 {
		g = r
		goto f
	}
	l = g
g:
	if l != o {
		d = l
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn53921(m, b, C)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn53921(m, b, D)
	a = m.M
	Fn9058(m, f)
	a = m.M
h:
	m.G0 = c + 16
	return
a:
	return
d:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e == 0 {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn53921(m, b, z)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn53921(m, b, A)
	a = m.M
	Fn9058(m, e)
	a = m.M
i:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
e:
	h = d
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != B {
		h = k
		goto j
	}
	l = k
	goto g
}
func Fn54754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, l, f, n, g, h, o, j, q, r, d, k, s, b, t i
	var w, x, y, z i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(e) <= u(c) {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+4))
	d = c
	k = l
c:
	*I(p.Add(a, v(u(l0))+8)) = d + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = k + s*d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	if l1 == 0 {
		goto d
	}
	t = Fn9478(m, l1)
	a = m.M
	w = Fn59051(m, l2, l1, t+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = w
d:
	y = Fn58997(m, 4, 23254)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = y
	return b
b:
	f = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = e << 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	j = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, f, n, g*c, g*h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*I(p.Add(a, v(u(l0))+12)) = h
		*I(p.Add(a, v(u(l0))+4)) = j
		r = *I(p.Add(a, v(u(l0))+8))
		d = r
		k = j
		goto c
	}
a:
	return 0
}
func Fn54956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, l, n, o, q, r, s, t, d, w, e, f, c, x, g, y i
	var h, z i
	j = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	n = Fn54957(m, l0+12, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, k[40]))
	r = Fn54957(m, l0+24, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	w = *I(p.Add(a, k[40]))
	if w == d {
		goto b
	}
	e = 0
	f = e
	c = e
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	g = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x+c, i(0), 4))), u(g))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y+c, i(0), 4))), u(g))
	h = f + 1
	z = *I(p.Add(a, k[40]))
	if u(h) < u(z) {
		f = h
		c = c + 4
		goto c
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn54975(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, l, c, n, o, d, q, r, e, f, g, s, t, w i
	var x, y i
	var z j
	_, _, _, _ = k, n, q, x
	h = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if b == -1 {
		goto c
	}
	k = Fn57604(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+112)) = -1
c:
	c = *I(p.Add(a, v(u(l0))+8))
	if c == -1 {
		goto d
	}
	n = Fn57604(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	d = *I(p.Add(a, v(u(l0))+16))
	if d == -1 {
		goto e
	}
	q = Fn57604(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
		goto f
	}
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+12))
	if f == 0 {
		goto g
	}
	Fn9058(m, f)
	a = m.M
g:
	g = l0 + 88
	s = *I(p.Add(a, v(u(l0))+24))
	if s != 0 {
		goto h
	}
	z = *J(p.Add(a, v(u(l0))+32))
	Fn55074(m, g, z)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
h:
	x = Fn54977(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return l0
a:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn55300(m *base.Module, l0 int32) {
	a := m.M
	var k, c, l, e, f, g, d, n, h, o, b, q, j, r, s, t i
	var w i
	k = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = c + l
	f = 0
	g = *I(p.Add(a, v(u(c))+20))
	if g == 0 {
		b = f
		goto c
	}
	d = g
f:
	if u(e) < u(d) {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if u(d+n) < u(e) {
		goto d
	}
	b = d
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if e == b+q {
		goto a
	}
	j = e - b
	*I(p.Add(a, v(u(b))+40)) = j
	if c == b {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if j != r {
		goto a
	}
	Fn59057(m, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	Fn59059(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
e:
	return
b:
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = f
	goto c
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h != 0 {
		d = h
		goto f
	}
	goto h
g:
	return
}
func Fn55518(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, n, o, b, f, q, g, t, c, h, w, d, r, j, s i
	var k i
	e = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l == e {
		k = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 0 {
		k = e
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	b = 1
	f = o
	q = 0
	g = 32
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != 0 {
		goto c
	}
	c = q
d:
	if u(l) <= u(b) {
		goto e
	}
	if u(g) < u(n) {
		b = b + 1
		f = f + 4
		q = c
		g = g + 32
		goto b
	}
e:
	if c != 0 {
		goto f
	}
	return 0
a:
	return k
c:
	c = b
	goto d
f:
	h = c + -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o+h<<2)), 0, 4)))
	d = 0
	r = h
g:
	if i(u(w)>>(uint(d)%32))&1 != 0 {
		goto h
	}
	j = r
i:
	s = d + 1
	if s != 32 {
		d = s
		r = j
		goto g
	}
	k = j + h<<5 + 1
	goto a
h:
	j = d
	goto i
}
func Fn55546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, f, g, o, h, k, l, c, q, r, s, t, w, x i
	var y, z, d i
	var A j
	_, _, _ = r, w, y
	n = m.G0
	b = n - 160
	m.G0 = b
	e = 0
	f = 1
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e<<2)), 0, 4)))
	if g == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if o == 1 {
		goto e
	}
d:
	h = 1
	k = 0
	if f&h != 0 {
		e = h
		f = k
		goto c
	}
	d = k
b:
	m.G0 = b + 160
	return d
e:
	l = 1
	if l1 == 0 {
		d = l
		goto b
	}
	c = Fn52838(m, b+8, 3, 11975)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	r = Fn9639(m, c+4, 67984, 30)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	y = Fn59015(m, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = l
		goto b
	}
a:
	return 0
f:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn59015(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn55688(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, l, n, o, q, r, s i
	var t, w j
	_ = r
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 779
	*I(p.Add(a, v(u(b))+8)) = 338043
	t = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = t
	Fn52839(m, c+2688, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	g = *I(p.Add(a, k[41]))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 1720, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2688), 4))), u(f))
	h = base.AtomicLoad32_8u(m, c, i(2716))
	if h != 1 {
		goto b
	}
	l = 0
	base.AtomicStore32_8(m, c, i(2716), l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2692, 4)))
	Fn57688(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[42])) = s + 1
b:
	m.G0 = b + 16
	return
a:
	return
c:
	m.ExcPending = 0
	m.G0 = b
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
func Fn56233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, l, n, c, o, q, r, s, t, w, x i
	var y j
	_ = t
	d = m.G0
	b = d - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 8339
	*I(p.Add(a, v(u(b))+8)) = 508076
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, e, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn56231(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
d:
	n = 0
	c = *I(p.Add(a, k[43]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(n))
	o = base.AtomicLoad32_8u(m, c, i(28))
	if o != 1 {
		goto b
	}
	q = 0
	base.AtomicStore32_8(m, c, i(28), q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[42])) = w + 1
b:
	m.G0 = b + 16
	return
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 0
	goto b
a:
	return
}
func Fn56355(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, g, e, h, j, k, c, l, f, n, o, q i
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 312, 4))) = 18245
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4)))
	*I(p.Add(a, v(u(b))+316)) = 9916788
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if e == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(b))+304))
	m.T0[e].(func(*base.Module, i))(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	c = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 4))) = 18245
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4)))
	*I(p.Add(a, v(u(c))+332)) = 9916788
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if f == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(c))+320))
	m.T0[f].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	return l0
c:
	m.ExcPending = 0
	m.G0 = d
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
e:
	m.ExcPending = 0
	m.G0 = d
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
func Fn56365(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, e, g, h, j, d, k, l, n, o, q, b, r, s, t, w i
	var x, c, y i
	_, _, _ = o, s, w
	f = m.G0
	e = l0 + 104
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if g == 0 {
		goto c
	}
	h = 1
	base.AtomicStore32_8(m, l0, i(84), h)
	Fn8049(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	d = l0 + 12
	Fn8039(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn8040(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn8048(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+92))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = b
	r = *I(p.Add(a, v(u(l0))+100))
	Fn9018(m, b, r-b)
	a = m.M
d:
	s = Fn8004(m, l0+36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn8038(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, c, y-c)
	a = m.M
e:
	return l0
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn56683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, c, d, D, E, F i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = Fn56804(m, e, f, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	if b != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, j+24, 26, 2, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, o+38, 0, 1, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, t+12, -1, 4, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, z+39, 0, 4, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 4))) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(c+47)), 0, 2))) = h(d)
	D = *I(p.Add(a, v(u(l0))+4))
	Fn57544(m, c+43, 6, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	return F
}
func Fn56722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, q, r, d, s, e, f, g, h, j, c, k, t, w i
	var x, y, z, A, l i
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	d = i(u(r)>>1) & 15
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if d != 0 {
		goto b
	}
	e = s & 131071
c:
	f = e + -47
	if u(f) < 66 {
		goto d
	}
	g = base.I32_div_u_s(f, i(66))
	h = 1
	if u(h) < u(g) {
		goto e
	}
	j = h
f:
	c = 39
	k = j
g:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	*I(p.Add(a, v(u(b))+12)) = w + c
	Fn56723(m, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, v(u(b))+16))
	Fn54500(m, l1, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = k + -1
	if l != 0 {
		c = c + 66
		k = l
		goto g
	}
d:
	m.G0 = b + 32
	return
b:
	e = i(512) << (uint(d) % 32) & 130048
	goto c
e:
	j = g
	goto f
a:
	return
}
func Fn57116(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, e, b, f, d, g, h j
	var k, l, n, o, q i
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < c {
		b = c
		goto c
	}
	e = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	b = e
c:
	f = base.I64_div_u_s(b, j(496))
	if v(b+f<<4+12) < v(l1) {
		goto d
	}
	d = l1 & 511
	if v(d) <= 11 {
		goto e
	}
	if 508 <= v(d) {
		goto f
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2728, 8)))
	if v(l1) <= v(g) {
		goto b
	}
	*J(p.Add(a, v(u(l0))+2728)) = l1
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	if v(l1) <= v(h) {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2816, 4)))
	Fn57688(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
f:
	Fn58989(m, 908159, 510257, 542)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 906999, 510257, 539)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1429628, 510257, 536)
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
func Fn57671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, f, c, g, d, n, o, h, q, r, s, j, k, e, t i
	var w i
	_ = r
	l = m.G0
	b = l - 160
	m.G0 = b
	if l1 == l3 {
		goto c
	}
	f = 1
	if l2 == 0 {
		e = f
		goto b
	}
	c = l1
	g = l2
	d = l3
d:
	n = Fn57670(m, l0, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	h = Fn52838(m, b+8, 1, 12668)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	r = Fn59015(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 160
	return e
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 66536, 517944, 909)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
h:
	e = f
	goto b
e:
	j = 512
	k = g + -512
	if k != 0 {
		c = c + j
		g = k
		d = d + j
		goto d
	}
	goto h
g:
	return 0
}
func Fn57816(m *base.Module) int32 {
	a := m.M
	var l, c, r, n, e, s, t, w, f, o, g, x, y, h, k, d i
	var z i
	var q, A j
	l = 0
	c = Fn59055(m, l, 512, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = c + 16
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = q
	e = c + 24
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = s
	*I(p.Add(a, u(n))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	w = t + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(w))
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	A = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(o)+24) <= v(A) {
		h = o
		k = f
		goto b
	}
	g = Fn59052(m, c, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	d = 0
e:
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))) = b(z)
	*I(p.Add(a, v(u(d))+12)) = 0
	*J(p.Add(a, v(u(d))+4)) = 0
	*I(p.Add(a, u(d))) = c
	return d
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = h + 24
	d = k + h
	goto e
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = y
	k = g
	goto b
}
func Fn57961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, d, o, e, q, f, c, r, s, g, t, w, h i
	var x j
	k = m.G0
	b = k - 16
	m.G0 = b
	if l0 == 0 {
		c = l2
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if l&4 == 0 {
			c = l2
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			d = n + l2*12
			o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
			q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))))
			if q&4095 != 0 {
				f = i(u(e) >> 16)
			} else {
				f = e & 32767
			}
			c = f
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 150
	*I(p.Add(a, v(u(b))+8)) = 517987
	x = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = x
	Fn57954(m, l0, l1, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	if c != 0 {
		g = l1 + c<<2
		t = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
		h = t - w
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		h = s
	}
	m.G0 = b + 16
	return h & 268435455
}
func Fn58048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, b, l, n, o, q, r, d, s, t, w, e, g, x, h i
	var y, j, z, f i
	_ = o
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	o = Fn57923(m, l1, l0, l2, l3, n, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+12))
	d = i(u(l)>>13) & 1023
	if u(r) < u(d) {
		f = c
		goto b
	}
	s = i(*B(p.Add(a, v(u(l2))+32)))
	if s&64 != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(l2))+37)))
	if t&8 != 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = w + 8
	g = d
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if x == -1 {
		f = c
		goto b
	}
	h = g + -1
	if h != 0 {
		e = e + 20
		g = h
		goto d
	}
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if y < 0 {
		goto e
	}
	j = -6
f:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+j)), 0, 1))))
	f = base.B2i32(z&32 == 0)
b:
	m.G0 = b + 16
	return f
c:
	return 0
e:
	j = -5
	goto f
}
func Fn58154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, k, e, c, l, f, g, n, o, q, h, r, s i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if k != 10 {
		goto b
	}
	e = *I(p.Add(a, v(u(d))+36))
	if e != 0 {
		f = e
		goto c
	}
	c = Fn9055(m, 12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = 0
	*I(p.Add(a, v(u(d))+36)) = c
	*I(p.Add(a, u(c))) = c + 4
	f = c
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = -1
	*I(p.Add(a, v(u(b))+8)) = l1
	g = b + 8
	Fn58155(m, b+24, f, g, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(b))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = -1
b:
	m.G0 = b + 32
	return
d:
	h = Fn9036(m, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 9706628
	Fn9040(m, h, 9706744, 3542)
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
func Fn58678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, a, d, e, c, f, k, l, n, o, g, h i
	j = m.G0
	a = j - 48
	m.G0 = a
	d = 16
	e = l1 + d
	*I(p.Add(b, base.MemoryEA(m, v(u(a+36)), 0, 4))) = e
	c = 32
	*I(p.Add(b, base.MemoryEA(m, v(u(a+c)), 0, 4))) = l1 + c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1 + 28
	*I(p.Add(b, v(u(a))+24)) = l1 + 24
	f = l1 + 8
	*I(p.Add(b, v(u(a))+20)) = f
	k = Fn9425(m, l0, 45804, a+d)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 6 {
		h = c
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = e
	*I(p.Add(b, v(u(a))+4)) = f
	*I(p.Add(b, u(a))) = l1
	*I(p.Add(b, v(u(a))+8)) = l1 + 40
	n = Fn9425(m, l0, 45784, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 4 {
		goto c
	}
	g = 0
d:
	h = g
b:
	m.G0 = a + 48
	return h
a:
	return 0
c:
	g = 16
	goto d
}
func Fn58701(m *base.Module, l0 int32) {
	a := m.M
	var h, b, k, l, n, c, o, q, d, r, e, s, f, g, t i
	var w j
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 401
	*I(p.Add(a, v(u(b))+8)) = 338445
	w = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = w
	Fn58611(m, l, 0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+28))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	switch o + -3 {
	case 0:
		goto c
	case 1:
		g = 1
		goto a
	default:
	}
d:
	Fn52833(m, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 16
		return
	}
b:
	return
a:
	*I(p.Add(a, v(u(c))+16)) = g
	goto d
c:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 360, 4)))
	if 50799999 < u(d+50800016) {
		e = d
		goto e
	}
	r = base.I32_rem_u_s(-17-d, i(127))
	e = r + 1
e:
	s = *I(p.Add(a, v(u(l0))+4))
	if e == s {
		goto f
	}
	f = 1
g:
	g = f
	goto a
f:
	f = 2
	goto g
}
func Fn58726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, q, d, e, r, f, s, g, t, k, w, l, x, y i
	var z i
	var n j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	if 50799999 < u(b+50800016) {
		c = b
		goto b
	}
	o = base.I32_rem_u_s(-17-b, i(127))
	c = o + 1
b:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 2))))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = 0
	*H(p.Add(a, v(u(l0))+8)) = h(q)
	*I(p.Add(a, v(u(l0))+4)) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d != 0 {
		f = d
		goto c
	}
	e = Fn58696(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+12)) = e
	f = e
c:
	Fn58698(m, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if g != 0 {
		l = g
		goto d
	}
	t = *I(p.Add(a, u(l1)))
	k = Fn58697(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+16)) = k
	l = k
d:
	Fn58699(m, l0, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn58734(m, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = y
		return l0
	}
a:
	return 0
}
func Fn59002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, k, b, e, f, l, n, o, q, r, s, c, g, h, t i
	var w, x i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	if d == k {
		goto a
	}
	b = d
c:
	e = b + 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+16))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, f, l1, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = n
e:
	if 0 <= c {
		goto f
	}
	g = 4
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4)))
	t = *I(p.Add(a, u(l0)))
	if h != t {
		b = h
		goto c
	}
a:
	return 0
h:
	w = *I(p.Add(a, u(l0)))
	if b == w {
		goto a
	}
	Fn59003(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn9058(m, b)
	a = m.M
	return 1
d:
	q = *I(p.Add(a, v(u(l0))+12))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l1, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto e
	}
b:
	return 0
f:
	if c == 0 {
		goto h
	}
	g = 8
	goto g
}
func Fn59105(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var f, n, g, o, q, r, d, c, k, s, t, w, x, y, l i
	var e j
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if f < n {
		l = f
		goto a
	}
	g = 1
	if l0 == 0 {
		d = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o != 1919252592 {
		d = g
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q != 0 {
		goto c
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if r != 0 {
		goto c
	}
	d = 66306
b:
	*I(p.Add(a, u(l2))) = d
	return 0
a:
	return l
c:
	c = *I(p.Add(a, v(u(l0))+20))
	if l1 != -1 {
		goto d
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = e
	*J(p.Add(a, v(u(c))+128)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 8))) = 42949672960000
	k = 0
	*H(p.Add(a, v(u(c))+144)) = h(k)
	*B(p.Add(a, v(u(c))+106)) = b(k)
	s = *I(p.Add(a, v(u(l0))+20))
	t = Fn59132(m, s, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	return t
d:
	x = Fn59142(m, c, l1, l2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		l = x
		goto a
	}
e:
	return 0
}
func Fn59485(m *base.Module, l0 int32, l1 int32) {
	d := m.M
	var r, c, k, l, e, n, a, s, t, f, g, o, w, h, j, q i
	r = m.G0
	c = r - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	k = 0
	if l1 == k {
		j = k
		goto b
	}
	l = 0
	e = l1
	n = l
	a = l
c:
	s = Fn9460(m, e, c+12, 10)
	d = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*B(p.Add(d, base.MemoryEA(m, v(u(l0+a)), 0, 1))) = b(s)
	f = *I(p.Add(d, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f == e {
		goto e
	}
	if a == 3 {
		goto a
	}
	g = 1
	o = n + g
	w = i(*B(p.Add(d, base.MemoryEA(m, v(u(f)), 0, 1))))
	if w == 46 {
		e = f + g
		n = o
		a = a + g
		goto c
	}
	h = o
f:
	if 3 < u(h&65535) {
		goto a
	}
	j = h
b:
	q = (4 - j) & 65535
	if q == 0 {
		goto a
	}
	base.MemoryFill(m, l0+j&65535, i(0), q)
a:
	m.G0 = c + 16
	return
e:
	h = a
	goto f
d:
	return
}
func Fn59507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, k, l, n, o, c, q, d, r, s, t, w, x, y, z i
	var A, e, f i
	var C, D, g j
	h = m.G0
	b = h - 16
	m.G0 = b
	if -1 < l1 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
c:
	m.G0 = b + 16
	return f
b:
	c = l0 + 16
	Fn60583(m, c, base.I64_extend_i32_u(l1))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	r = *I(p.Add(a, v(u(l0))+44))
	if r < d {
		goto d
	}
	C = *J(p.Add(a, v(u(l0))+48))
	g = C + base.I64_extend_i32_u(d)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	Fn59525(m, x, base.I32_wrap_i64(g), b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+136))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if A != 0 {
		goto f
	}
	e = z
g:
	f = e
	goto c
a:
	return 0
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	D = m.T0[t].(func(*base.Module, i) j)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = D
	goto e
f:
	e = -1
	goto g
}
func Fn59637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, s, t, w, x, y, z, e, A, C, l, f, g, D, E, n i
	var F, G, o, j, q, J, k, d, K, L, r, N i
	c = l2
	if 65535 < l1 {
		goto e
	}
	s = Fn59638(m, l0, l1&65535, c, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return s
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if 1 < w {
		goto c
	}
	x = Fn59632(m, l0, 2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto c
	}
	return 0
b:
	return 0
c:
	if c == 0 {
		goto f
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if u(c) < u(z&255) {
		goto g
	}
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(c)
	e = *I(p.Add(a, v(u(l0))+16))
	A = l1&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))) = h(A)
	C = i(u(l1)>>10) + -10304
	*H(p.Add(a, u(e))) = h(C)
	l = e + 4
	*I(p.Add(a, v(u(l0))+16)) = l
	if 1 < u(c) {
		goto d
	}
	*I(p.Add(a, v(u(l0))+12)) = l
d:
	N = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = N + -2
	return 1
g:
	f = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	g = f + -2
	*I(p.Add(a, v(u(l0))+28)) = g
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if D&64512 != 56320 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+8))
	if u(g) <= u(E) {
		goto a
	}
	n = f + -4
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if F&64512 != 55296 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = n
a:
	G = Fn59629(m, l0)
	a = m.M
	if u(c) < u(G) {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if u(l1) < 65536 {
		goto h
	}
	j = 2
i:
	q = j << 1
	*I(p.Add(a, v(u(l0))+16)) = o + q
	J = *I(p.Add(a, v(u(l0))+32))
	k = o
j:
	d = k + -2
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 2))) = h(K)
	if d != J {
		k = d
		goto j
	}
	if l1 <= 65535 {
		r = l1
		goto k
	}
	L = l1&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(k+0)), 0, 2))) = h(L)
	r = i(u(l1)>>10) + -10304
k:
	*H(p.Add(a, u(d))) = h(r)
	if 1 < u(c) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+12)) = d + j<<1
l:
	goto d
h:
	j = 1
	goto i
}
func Fn59901(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 4876
			} else {
				f = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
				g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+f<<1)), 11355840, 2))))
				b = g<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11355840, 2))))
			b = e<<2 + l0&31
		}
	} else {
		d = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
		b = d<<2 + l0&31
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11355840, 2))))
	return base.B2i32(h&31 == 9)
}
func Fn59907(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, j i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 4876
			} else {
				g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+g<<1)), 11355840, 2))))
				b = h<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11355840, 2))))
			b = f<<2 + l0&31
		}
	} else {
		e = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
		b = e<<2 + l0&31
	}
	d = 1
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<(uint(d)%32))), 11355840, 2))))
	return i(base.Ui32(i(-323586))>>(uint(j)%32)) & d
}
func Fn59939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, c, j, k, l, n, d, e, o, q, r, f i
	b = l2
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 60, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	f = l
d:
	m.G0 = c + 16
	return f
b:
	if u(b) < 16646144 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = base.I32_rotr(b, i(16))
	d = 32704
	e = 3
a:
	o = d | l3
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 2))) = h(o)
	q = Fn59933(m, l0, c+10, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = q
		goto d
	}
c:
	return 0
e:
	if !(255 < u(b)) {
		d = b<<6 + 64
		e = 1
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(b)
	d = i(u(b)>>10)&16320 + 16448
	e = 2
	goto a
}
func Fn60147(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, e, f, g, b, h, q, j, r, s, c, l, t, d, w, n i
	var x, y, z i
	o = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e < 1 {
		goto c
	}
	f = 0
	g = e
	b = f
	h = f
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4)))
	if j == 0 {
		c = g
		goto e
	}
	Fn60393(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	c = s
e:
	l = h + 1
	if l < c {
		g = c
		b = b + 4
		h = l
		goto d
	}
c:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if t == 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 11206224 {
		goto a
	}
	w = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == w {
		goto f
	}
	x = *I(p.Add(a, k[44]))
	m.T0[n].(func(*base.Module, i, i))(m, x, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
a:
	return l0
b:
	return 0
f:
	Fn9058(m, d)
	a = m.M
	goto a
g:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60148(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, e, f, g, b, h, q, j, r, s, c, l, t, d, w, n i
	var x, y, z i
	o = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e < 1 {
		goto c
	}
	f = 0
	g = e
	b = f
	h = f
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4)))
	if j == 0 {
		c = g
		goto e
	}
	Fn60393(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	c = s
e:
	l = h + 1
	if l < c {
		g = c
		b = b + 4
		h = l
		goto d
	}
c:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if t == 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 11206224 {
		goto a
	}
	w = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == w {
		goto f
	}
	x = *I(p.Add(a, k[44]))
	m.T0[n].(func(*base.Module, i, i))(m, x, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
a:
	return l0
b:
	return 0
f:
	Fn9058(m, d)
	a = m.M
	goto a
g:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60216(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, j i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 3796
			} else {
				g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11492368, 2))))
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+g<<1)), 11488208, 2))))
				b = h<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11488208, 2))))
			b = f<<2 + l0&31
		}
	} else {
		e = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11488208, 2))))
		b = e<<2 + l0&31
	}
	d = 1
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<(uint(d)%32))), 11488208, 2))))
	return i(u(j)>>12) & d
}
func Fn60217(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, j i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 3796
			} else {
				g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11492368, 2))))
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+g<<1)), 11488208, 2))))
				b = h<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11488208, 2))))
			b = f<<2 + l0&31
		}
	} else {
		e = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11488208, 2))))
		b = e<<2 + l0&31
	}
	d = 1
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<(uint(d)%32))), 11488208, 2))))
	return i(u(j)>>11) & d
}
func Fn60218(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, j i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 3796
			} else {
				g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11492368, 2))))
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+g<<1)), 11488208, 2))))
				b = h<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11488208, 2))))
			b = f<<2 + l0&31
		}
	} else {
		e = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11488208, 2))))
		b = e<<2 + l0&31
	}
	d = 1
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<(uint(d)%32))), 11488208, 2))))
	return i(u(j)>>10) & d
}
func Fn60219(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 3796
			} else {
				f = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11492368, 2))))
				g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+f<<1)), 11488208, 2))))
				b = g<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11488208, 2))))
			b = e<<2 + l0&31
		}
	} else {
		d = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11488208, 2))))
		b = d<<2 + l0&31
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11488208, 2))))
	return i(u(h)>>5) & 7
}
func Fn60634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, l, b, d, c, n, e, f, o, g, q, r, s, h, t i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = Fn60626(m, l0, j+1, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	if l2 < 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+4))
	if b < l2 {
		goto b
	}
	if b <= l2 {
		goto e
	}
	d = b
	c = b << 2
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = n + c
	f = -4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = o
	g = d + -1
	if u(l2) < u(g) {
		d = g
		c = c + f
		goto f
	}
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+l2<<2)), 0, 4))) = l1
	r = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = r + 1
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if s < 1 {
		goto c
	}
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if h == 0 {
		goto c
	}
	m.T0[h].(func(*base.Module, i))(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 1
	goto g
a:
	return
}
func Fn60637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, G, f, l, g, n, H, o, q, b, J, h, j, r, K i
	var s, L, t, w, k, N, x, y, O, z, P, A, B, e, C, Q i
	var d, D, R, E i
	F = m.G0
	c = F - 16
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if 1 <= G {
		goto d
	}
	E = 0
e:
	m.G0 = c + 16
	return base.I32_extend8_s(E)
d:
	f = 0
	l = f
	g = f
	n = f
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(H+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o
	*I(p.Add(a, v(u(c))+8)) = o
	q = 0
	b = Fn60636(m, l0, c+8, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if b < 0 {
		d = l
		goto a
	}
	h = 1
	j = 0
	if b < j {
		e = j
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r <= b {
		e = j
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = b << 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+s)), 0, 4)))
	t = r + -1
	if u(t) <= u(b) {
		B = t
		goto g
	}
	w = b
	k = s
h:
	N = *I(p.Add(a, v(u(l0))+12))
	x = N + k
	y = 4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = O
	z = w + 1
	P = *I(p.Add(a, v(u(l0))+4))
	A = P + -1
	if z < A {
		w = z
		k = k + y
		goto h
	}
	B = A
g:
	*I(p.Add(a, v(u(l0))+4)) = B
	e = L
c:
	if e == 0 {
		d = h
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if C == 0 {
		d = h
		goto a
	}
	m.T0[C].(func(*base.Module, i))(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = h
a:
	D = n + 1
	R = *I(p.Add(a, v(u(l1))+4))
	if D < R {
		l = d
		g = g + 4
		n = D
		goto f
	}
	E = d
	goto e
b:
	return 0
}
func Fn61031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	var g u
	a := m.M
	var h, z, A, C, b, D, q, E, e, c, F, r, k, s, l, G i
	var H, K, t, L, f, d, N, w, n, x, o, O, P, Q, R, S i
	var y i
	var T j
	_, _, _ = A, H, P
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 602, 1))))
	if z != 1 {
		b = h
		goto d
	}
	A = Fn9559(m, h+748, 0)
	a = m.M
	C = *I(p.Add(a, u(l0)))
	b = C
d:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 8)))
	if v(T) < v(l3+base.I64_extend_i32_u(l2)) {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(b))+460))
	base.MemoryCopy(m, D+base.I32_wrap_i64(l3), l1, l2)
f:
	q = *I(p.Add(a, u(l0)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 602, 1))))
	if E != 1 {
		y = 0
		goto b
	}
	e = q + 748
g:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = 0
	k = c & 2147483647
	if k == 1 {
		goto h
	}
	s = c + -1
i:
	if k == 2147483647 {
		goto j
	}
	l = s
k:
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(c), base.Ui32(l)))
	if c != G {
		goto g
	}
	if l != 0 {
		goto c
	}
	if F != 0 {
		goto l
	}
	if -1 < c {
		goto c
	}
l:
	H = Fn9368(m, e, k)
	a = m.M
c:
	return 0
b:
	return y
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 744, 4)))
	t = 1
	*I(p.Add(a, v(u(b))+744)) = K + t
	L = i(*B(p.Add(a, v(u(b))+602)))
	if L != t {
		goto a
	}
	f = b + 748
m:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = 0
	n = d & 2147483647
	if n == 1 {
		goto n
	}
	x = d + -1
o:
	if n == 2147483647 {
		goto p
	}
	o = x
q:
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(o)))
	if d != O {
		goto m
	}
	if o != 0 {
		goto a
	}
	if N != 0 {
		goto r
	}
	if -1 < d {
		goto a
	}
r:
	P = Fn9368(m, f, n)
	a = m.M
a:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	R = Fn52217(m, Q, l1, l2, l3, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto s
	}
	y = R
	goto b
h:
	s = r
	goto i
j:
	l = r
	goto k
n:
	x = w
	goto o
p:
	o = w
	goto q
s:
	return 0
}
func Fn61148(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var e, f, g, c j
	var h, d, k, l, n, o, q, r, s, t, w, x, y i
	if l2 != -1 {
		c = l2
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	if e != -1 {
		goto c
	}
	h = *I(p.Add(a, u(l0)))
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(h)), 428, 4))))
	c = f
a:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 565, 1))))
	if d&2 == 0 {
		goto d
	}
	k = d & 253
	*B(p.Add(a, v(u(l0))+565)) = b(k)
e:
	l = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = l & 1025
	n = i(*B(p.Add(a, v(u(l0))+296)))
	if n&16 == 0 {
		goto b
	}
	o = Fn52085(m, l0+368, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if o == 0 {
		goto b
	}
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+496)), 0, 4)))
	return s
c:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	c = g
	goto a
d:
	*I(p.Add(a, v(u(l0))+304)) = -1
	goto e
b:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 492, 4)))
	x = m.T0[w].(func(*base.Module, i, i, j, i) i)(m, l0, l1, c, base.B2i32(l2 == -1))
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
f:
	return 0
}
func Fn61729(m *base.Module) {
	var e u
	a := m.M
	var f, c, s, h, t, w, k, d, x, y, l, n, b, o, q, r i
	var g j
	_ = s
	f = 0
	for {
		e++
		if e&4095 == 0 {
			base.SpinRelax()
		}
		c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18541796), 4)))))
		if c == 0 {
		} else {
			s = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
			k = t + w*576
			if u(k) <= u(h) {
			} else {
				d = h
				for {
					e++
					if e&4095 == 0 {
						base.SpinRelax()
					}
					x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
					if x&3 != 2 {
					} else {
						y = 0
						l = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
						if l == y {
						} else {
							n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
							b = n
							for {
								g = 0
								*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
								*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
								*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
								*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
								o = b + 32
								if u(o) < u(n+l<<5) {
									b = o
									continue
								}
								break
								break
							}
						}
					}
					q = d + 576
					if u(q) < u(k) {
						d = q
						continue
					}
					break
					break
				}
			}
		}
		r = f + 1
		if r != 128 {
			f = r
			continue
		}
		break
		break
	}
	return
}
func Fn61759(m *base.Module) {
	var e u
	a := m.M
	var f, c, s, h, t, w, k, d, x, y, l, n, b, o, q, r i
	var g j
	_ = s
	f = 0
	for {
		e++
		if e&4095 == 0 {
			base.SpinRelax()
		}
		c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18541796), 4)))))
		if c == 0 {
		} else {
			s = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
			k = t + w*576
			if u(k) <= u(h) {
			} else {
				d = h
				for {
					e++
					if e&4095 == 0 {
						base.SpinRelax()
					}
					x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
					if x&3 != 2 {
					} else {
						y = 0
						l = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
						if l == y {
						} else {
							n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
							b = n
							for {
								g = 0
								*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
								*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
								*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
								*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
								o = b + 32
								if u(o) < u(n+l<<5) {
									b = o
									continue
								}
								break
								break
							}
						}
					}
					q = d + 576
					if u(q) < u(k) {
						d = q
						continue
					}
					break
					break
				}
			}
		}
		r = f + 1
		if r != 128 {
			f = r
			continue
		}
		break
		break
	}
	return
}
func Fn61760(m *base.Module) {
	var e u
	a := m.M
	var f, c, s, h, t, w, k, d, x, y, l, n, b, o, q, r i
	var g j
	_ = s
	f = 0
	for {
		e++
		if e&4095 == 0 {
			base.SpinRelax()
		}
		c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18542488), 4)))))
		if c == 0 {
		} else {
			s = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
			k = t + w*768
			if u(k) <= u(h) {
			} else {
				d = h
				for {
					e++
					if e&4095 == 0 {
						base.SpinRelax()
					}
					x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
					if x&3 != 2 {
					} else {
						y = 0
						l = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
						if l == y {
						} else {
							n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
							b = n
							for {
								g = 0
								*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
								*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
								*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
								*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
								o = b + 32
								if u(o) < u(n+l<<5) {
									b = o
									continue
								}
								break
								break
							}
						}
					}
					q = d + 768
					if u(q) < u(k) {
						d = q
						continue
					}
					break
					break
				}
			}
		}
		r = f + 1
		if r != 128 {
			f = r
			continue
		}
		break
		break
	}
	return
}
func Fn62121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, c, n, d, o, e, q, r, s, t i
	var w j
	_ = n
	f = m.G0
	b = f - 16
	m.G0 = b
	w = j(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
	*J(p.Add(a, u(b))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 112, 15996320, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i, i))(m, 15996320, l1+4, g, b+8, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = i(*B(p.Add(a, u(l1))))
	n = base.B2i32(c&253 == 4)
	if c&253 == 4 {
		goto b
	}
	d = 16005200
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 392, 4)))
	if c&253 == 4 {
		goto d
	}
	e = 16005312
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i, i))(m, d, l1+200, o, b+8, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *I(p.Add(a, v(u(b))+8))
		m.G0 = b + 16
		return t
	}
a:
	return 0
b:
	d = 15996320
	goto c
d:
	e = 15996432
	goto e
}
func Fn62126(m *base.Module) int32 {
	a := m.M
	var j, b, d, l, e, g, n, o, f, q, h, r, s, t, c i
	j = m.G0
	b = j - 16
	m.G0 = b
	d = 128
	l = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l+544)), 0, 4)))
	if e == 0 {
		c = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 480, 4)))
	if g != 0 {
		h = g
		goto c
	}
	n = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711252, 1))))
	if o == n {
		c = d
		goto a
	}
	f = Fn52043(m, 18711148)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(e))+480)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*I(p.Add(a, v(u(b))+8)) = 11543708
	Fn62127(m, 18532376, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18711124, 4)))
	*I(p.Add(a, k[45])) = t + 1
	c = s
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn62681(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var r, a, s, d, t, e, f, o, g, q, h, j, k, l, n, w i
	var b i
	r = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto a
	}
	a = 0
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if s == a {
		goto d
	}
	d = 0
	h = d
	j = 1
	k = d
	l = 1
	n = d
c:
	w = *I(p.Add(c, v(u(l0))+44))
	switch w {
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
		b = a
	}
b:
	return b
a:
	b = 1
	goto b
d:
	t = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = t + 1
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if !(f <= e) {
		o = 1
		g = 0
		h = o
		j = g
		k = o
		l = g
		n = g
		goto c
	}
	q = base.B2i32(e <= f)
	h = 0
	j = base.B2i32(f < e)
	k = q
	l = 1
	n = q
	goto c
e:
	if n == 0 {
		b = a
		goto b
	}
	goto a
h:
	if j != 0 {
		goto a
	}
	b = a
	goto b
i:
	if h != 0 {
		goto a
	}
	b = a
	goto b
g:
	if k != 0 {
		goto a
	}
	b = a
	goto b
f:
	if l != 0 {
		goto a
	}
	b = a
	goto b
}
func Fn63035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d i
	var e j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))) = c
	*B(p.Add(a, v(u(l0))+188)) = b(c)
	*I(p.Add(a, v(u(l0))+184)) = c
	d = 15060140
	*I(p.Add(a, v(u(l0))+180)) = d
	e = 0
	*J(p.Add(a, v(u(l0))+172)) = e
	*I(p.Add(a, u(l0))) = 11556612
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 672, 4))) = c
	*B(p.Add(a, v(u(l0))+476)) = b(c)
	*I(p.Add(a, v(u(l0))+472)) = c
	*I(p.Add(a, v(u(l0))+468)) = d
	*I(p.Add(a, v(u(l0))+464)) = c
	*J(p.Add(a, v(u(l0))+456)) = e
	*B(p.Add(a, v(u(l0))+192)) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4))) = c
	*B(p.Add(a, v(u(l0))+480)) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1068, 4))) = c
	*B(p.Add(a, v(u(l0))+680)) = b(c)
	*B(p.Add(a, v(u(l0))+876)) = b(c)
	*I(p.Add(a, v(u(l0))+12)) = 18718720
	return l0
}
func Fn63084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, c, x, l, f, y, n, z, A, C, D, E, g, d, o, e i
	var F, G, q, J, K, r, s, j, L, t, N, O, P, Q i
	_, _ = C, P
	w = m.G0
	c = w - 272
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if x == -1 {
		goto a
	}
	l = l1 + l2 + 12
	f = 0
b:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+f)), 0, 1))))
	if y < 32 {
		goto a
	}
	n = f + 1
	if l3 != n {
		f = n
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, l, l3, 15060140)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
d:
	m.G0 = c + 272
	return
a:
	E = 30768
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(E)
	g = c | 2
	if 257 <= u(l3<<1) {
		t = 0
		goto e
	}
	if l3 == 0 {
		j = g
		goto f
	}
	d = l1 + l2 + 12
	o = l3
	e = g
g:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(F)>>4))), 10836856, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(G)
	q = 1
	J = i(*B(p.Add(a, u(d))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J&15+i(k[46]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 1))) = b(K)
	r = e + 2
	s = o + -1
	if s != 0 {
		d = d + q
		o = s
		e = r
		goto g
	}
	j = r
f:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(L)
	t = j - g
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, l0, c, t+2, 15060140)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto d
	}
c:
	return
}
func Fn63087(m *base.Module, l0 int32) int32 {
	var h u
	a := m.M
	var b, j, c, d, f, k, l, g, n, o, q, r, s, e, t, w i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	*I(p.Add(a, v(u(l0))+456)) = b
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(j) <= u(b) {
		goto a
	}
	c = b
b:
	h++
	if h&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		goto a
	}
	f = c & 255
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(k) <= u(f) {
		goto a
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	g = l + f*3904
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(464), 4)))))
	if n&3 != 2 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+456))
	*I(p.Add(a, v(u(l0))+460)) = o + 1
	q = Fn63082(m, l0, g+3352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return q
a:
	w = *I(p.Add(a, v(u(l0))+456))
	*I(p.Add(a, v(u(l0))+456)) = w + 1
	return 137
c:
	s = *I(p.Add(a, v(u(l0))+456))
	e = s + 1
	*I(p.Add(a, v(u(l0))+456)) = e
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(e) < u(t) {
		c = e
		goto b
	}
	goto a
d:
	return 0
}
func Fn63311(m *base.Module) int32 {
	var c u
	a := m.M
	var O, g, r, P, s, Q, R, S, T, n, h, V, t, W, X, w i
	var d, Y, Z, aa, ab, ac, x, y, o, j, ad, z, ae, af, A, e i
	var ag, ah, C, D, q, k, ai, E, aj, ak, F, f, al, am, G, H i
	var an, J, K, l, L, ao, N, ap i
	_, _, _, _, _, _ = R, V, ad, ai, an, ap
	O = m.G0
	g = O - 16
	m.G0 = g
	r = 17820884
	P = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if P&15 != 0 {
		goto d
	}
	s = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if Q == s {
		goto e
	}
d:
	R = Fn9547(m, r, 0)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 9722668
	S = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, S, g+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	n = 0
g:
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n<<2, i(18541104), 4)))))
	if h == 0 {
		goto a
	}
	V = 68
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	w = W + X*896
	if u(w) <= u(t) {
		goto a
	}
	d = t
h:
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+436, i(0), 4)))))
	if Y&3 != 2 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d+804)), 0, 4)))
	aa = Fn62157(m, 18541648, Z)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+808)), 0, 4)))
	ac = Fn61787(m, 18542340, ab)
	a = m.M
	Fn61621(m, d, aa, ac)
	a = m.M
i:
	x = d + 896
	if u(x) < u(w) {
		d = x
		goto h
	}
a:
	y = n + 1
	if y != 128 {
		n = y
		goto g
	}
	o = 0
j:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o<<2, i(18541796), 4)))))
	if j == 0 {
		goto b
	}
	ad = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	A = ae + af*576
	if u(A) <= u(z) {
		goto b
	}
	e = z
k:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+436, i(0), 4)))))
	if ag&3 != 2 {
		goto l
	}
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 1))) = b(ah)
	base.MemoryFill(m, e+40, i(0), i(392))
l:
	C = e + 576
	if u(C) < u(A) {
		e = C
		goto k
	}
b:
	D = o + 1
	if D != 128 {
		o = D
		goto j
	}
	q = 0
m:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q<<2, i(18542488), 4)))))
	if k == 0 {
		goto c
	}
	ai = 68
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(68), 4)))))
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(68), 4)))))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(72), 4)))))
	F = aj + ak*768
	if u(F) <= u(E) {
		goto c
	}
	f = E
n:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f+436, i(0), 4)))))
	if al&3 != 2 {
		goto o
	}
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 1))) = b(am)
	base.MemoryFill(m, f+40, i(0), i(392))
o:
	G = f + 768
	if u(G) < u(F) {
		f = G
		goto n
	}
c:
	H = q + 1
	if H != 128 {
		q = H
		goto m
	}
	an = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17906800, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17906804, 4)))
	if u(K) <= u(J) {
		goto p
	}
	l = J
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	if L == 22 {
		goto r
	}
	if L != 3 {
		goto s
	}
r:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 0
s:
	N = l + 16
	if u(N) < u(K) {
		l = N
		goto q
	}
p:
	ap = Fn9550(m, 17820884)
	a = m.M
	m.G0 = g + 16
	return 0
f:
	return 0
}
func Fn63621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, o, c, f, d, b, q, r, s, e, t, g, w, x, y i
	var h, z, j, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if n == 0 {
		return 131
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 356, 4)))
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryFill(m, l2, i(0), c)
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f == 0 {
		goto b
	}
	d = l3 + 4
	b = f
c:
	if l4 == 0 {
		goto d
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	g = q
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	x = *I(p.Add(a, v(u(l0))+24))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	h = m.T0[y].(func(*base.Module, i, i, i) i)(m, w, b, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	if h != 0 {
		k = h
		goto g
	}
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j != 0 {
		d = d + 4
		b = j
		goto c
	}
b:
	k = 0
g:
	return k
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(e)>>3))), 0, 1))))
	if i(u(t)>>(uint(e&7)%32))&1 == 0 {
		goto h
	}
	g = e
	goto e
f:
	return 0
}
func Fn64007(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var aa, c, x, y, z, d, A, l, B, e, ab, f, ac, ad, C, D i
	var E, ae, af, F, n, g, ag, ah, G, H, J, K, ai, L, o, q i
	var N, aj, ak, al, am, an, ao, ap, O, r, P, h, aq, j, ar, as i
	var Q, R, S, at, au, T, s, k, av, aw, V, W, X, Y, ax, Z i
	var t, w i
	_, _ = ac, ar
	aa = m.G0
	c = aa - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	*I(p.Add(a, v(u(l0))+120)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 18569360
	*I(p.Add(a, v(u(c))+8)) = y
	z = 137
	d = c + 12
	A = l0 + 120
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 65535 < u(l) {
		goto a
	}
	B = l & 255
	e = i(u(l) >> 8)
h:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	ab = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+e<<2, i(0), 4)))))
	if f == ab {
		goto a
	}
	ac = 68
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	C = 224
	D = B * C
	E = ad + D
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	F = ae + af*C
	if u(F) <= u(E) {
		goto d
	}
	n = D
	g = E
i:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+4, i(0), 4)))))
	if ag&3 != 2 {
		goto j
	}
	ah = base.I32_div_s(n, i(224))
	G = ah + e<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = G
	L = G + 1
	o = g
k:
	*I(p.Add(a, u(d))) = L
	if o == 0 {
		w = z
		goto e
	}
	q = o
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, N, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if al == 0 {
		goto g
	}
	an = Fn64004(m, l0, q)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
	if an != 0 {
		goto g
	}
	ap = *I(p.Add(a, v(u(l0))+120))
	*I(p.Add(a, v(u(l0))+124)) = ap + 1
	w = 0
e:
	m.G0 = c + 16
	return w
a:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(8), 4)))))
	L = ai
	o = 0
	goto k
d:
	K = e + 1
	if K != 256 {
		B = 0
		e = K
		goto h
	}
	goto a
j:
	H = 224
	J = g + H
	if u(J) < u(F) {
		n = n + H
		g = J
		goto i
	}
	goto d
m:
	w = z
	goto e
g:
	O = *I(p.Add(a, v(u(c))+8))
	r = *I(p.Add(a, u(d)))
	if 65535 < u(r) {
		goto b
	}
	P = r & 255
	h = i(u(r) >> 8)
n:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aq = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O+148+h<<2, i(0), 4)))))
	if j == aq {
		goto b
	}
	ar = 68
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	Q = 224
	R = P * Q
	S = as + R
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	T = at + au*Q
	if u(T) <= u(S) {
		goto c
	}
	s = R
	k = S
o:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+4, i(0), 4)))))
	if av&3 != 2 {
		goto p
	}
	aw = base.I32_div_s(s, i(224))
	V = aw + h<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = V
	Z = V + 1
	t = k
q:
	*I(p.Add(a, u(d))) = Z
	if t != 0 {
		q = t
		goto l
	}
	goto m
f:
	return 0
b:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(8), 4)))))
	Z = ax
	t = 0
	goto q
c:
	Y = h + 1
	if Y != 256 {
		P = 0
		h = Y
		goto n
	}
	goto b
p:
	W = 224
	X = k + W
	if u(X) < u(T) {
		s = s + W
		k = X
		goto o
	}
	goto c
	goto c
}
func Fn64505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, d, e, b, n, f, g, h, o, j, q, r, k, s i
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	d = l1 + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = d - e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = n + -1
	*I(p.Add(a, v(u(b))+8)) = f
	if f == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e+28 != g {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = g + -28
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(k))+4)) = s + -24
b:
	m.G0 = c + 16
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 16
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if b == o {
		goto a
	}
d:
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if b == q {
		goto a
	}
	Fn64412(m, j, c+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
	return
}
func Fn64555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, d, b, l, n, o, q, c i
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	Fn64554(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4276, 1))))
	if h != 0 {
		goto c
	}
	j = Fn16277(m, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = 1
		goto b
	}
c:
	if l3 != 0 {
		goto d
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	return d
a:
	return 0
b:
	return c
d:
	b = Fn52206(m, 42, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		c = 1
		goto b
	}
	Fn29274(m, b, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = Fn9478(m, b)
	a = m.M
	if !(u(q) <= u(o)) {
		Fn9058(m, b)
		a = m.M
		return 1
	}
	*I(p.Add(a, u(l1))) = 41
	base.MemoryCopy(m, l0, b, i(41))
	Fn9058(m, b)
	a = m.M
	c = 0
	goto b
}
func Fn64721(m *base.Module, l0 int32) {
	a := m.M
	var n, f, o, g, h, e, c, j, q, d, k, r, l i
	if l0 == 0 {
	} else {
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
		if n != 1 {
		} else {
			f = 0
			*I(p.Add(a, v(u(l0))+12)) = f
			*B(p.Add(a, v(u(l0))+16)) = b(f)
			o = *I(p.Add(a, u(l0)))
			Fn9058(m, o)
			a = m.M
			*J(p.Add(a, u(l0))) = 0
		}
		g = l0 + -4
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		if h == 0 {
		} else {
			e = h * 20
			for {
				c = l0 + e
				j = c + -4
				q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
				if q != 1 {
				} else {
					d = 0
					*B(p.Add(a, u(j))) = b(d)
					*I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4))) = d
					k = c + -20
					r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
					Fn9058(m, r)
					a = m.M
					*I(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 4))) = d
					*I(p.Add(a, u(k))) = d
				}
				l = e + -20
				if l != 0 {
					e = l
					continue
				}
				break
				break
			}
		}
		Fn9019(m, g)
		a = m.M
	}
	return
}
func Fn64919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var q u
	a := m.M
	var r, g, s, h, t, w, x, y, z, d, A, C, D, E, F, G i
	var j, H, J, l, b, K, n, e, o, f, L, N, c i
	_, _, _ = w, z, N
	r = m.G0
	g = 17708308
	s = i(*B(p.Add(a, base.MemoryEA(m, 17708308, 0, 1))))
	if s&15 != 0 {
		goto d
	}
	h = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if t == h {
		goto e
	}
d:
	w = Fn9547(m, g, 0)
	a = m.M
e:
	x = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 14770598, 1))))
	z = Fn9550(m, 17708308)
	a = m.M
	d = 1
	if y&d == x {
		c = d
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, 0, 23988140, 4)))
	C = Fn64897(m, A, 7)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		c = d
		goto a
	}
	E = Fn9563(m, 23988144, 0)
	a = m.M
	F = *I(p.Add(a, k[47]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	j = m.T0[G].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if E != 0 {
		c = j
		goto a
	}
	l = 23988144
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	n = 0
	e = b & 2147483647
	if e == 1 {
		goto g
	}
	o = b + -1
h:
	if e == 2147483647 {
		goto i
	}
	f = o
j:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(b), base.Ui32(f)))
	if b != L {
		goto f
	}
	if f != 0 {
		goto c
	}
	if K != 0 {
		goto k
	}
	if -1 < b {
		goto c
	}
k:
	N = Fn9368(m, l, e)
	a = m.M
c:
	c = j
a:
	return c
b:
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	return 0
g:
	o = n
	goto h
i:
	f = n
	goto j
}
func Fn64948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, n, g, h, k, o, q, r, s, t, w, x, y i
	var z, A, l i
	var C j
	_ = w
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 896, 4)))
	if e != 0 {
		h = c
		k = e
		goto e
	}
	f = Fn28607(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 896, 4))) = f
	h = g
	k = f
e:
	if l2 == 0 {
		goto c
	}
	if l1 != 1041 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(q)
g:
	return 0
d:
	return l
c:
	l = 1
	goto d
h:
	if r != 0 {
		goto c
	}
	goto g
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto h
b:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	if t == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
f:
	r = Fn28681(m, h, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto j
k:
	m.G0 = d
	w = Fn9042(m, i(C))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn52473(m, 95242)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 1
	goto d
i:
	return 0
}
func Fn65076(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, r, c, s, d i
	var t, w j
	_ = o
	e = m.G0
	b = e - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	d = 0
c:
	m.G0 = b + 16
	return d
b:
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1
d:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	k = Fn65069(m, g, 6, b+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	c = k
f:
	d = c
	goto c
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if n != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	o = Fn9042(m, i(w))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 1
	goto f
g:
	return 0
}
func Fn65195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, n, g, C, f, D, E, d, F, o, q, r, G, K, b i
	var s, t, k, L, w, N, l, O, e, x, y, z i
	var P, Q j
	A = m.G0
	c = A - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = Fn303(m, n, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 0 < g {
		e = g
		goto a
	}
	f = g
d:
	D = Fn65196(m, l0, f, c+8, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		e = f
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 1))))
	if F != 0 {
		goto e
	}
	if d == 1 {
		goto f
	}
	o = -1
g:
	if d != 0 {
		goto h
	}
	q = -2
i:
	z = q
j:
	m.G0 = c + 16
	return z
a:
	x = -1
	if x < e {
		goto k
	}
	y = x
l:
	z = y
	goto j
b:
	return 0
m:
	e = l
	goto a
e:
	if d != 0 {
		goto n
	}
	r = 16
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4)))
	K = m.G0
	b = K - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	P = *J(p.Add(a, u(l0)))
	*U(p.Add(a, v(u(b))+8)) = u(P)
	if 2 < u(d) {
		goto p
	}
	Q = j(base.Ui64(j(8590065665)) >> (uint(base.I64_extend_i32_u(d<<4)) % 64))
	*H(p.Add(a, v(u(b))+12)) = h(Q)
p:
	s = m.G4
	t = -1
q:
	k = Fn9072(m, b+8, 1, G)
	a = m.M
	if -1 < k {
		goto r
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if L != 27 {
		goto c
	}
	w = t + 1
	N = *I(p.Add(a, v(u(l0))+24))
	if w < N {
		t = w
		goto q
	}
c:
	m.G0 = b + 16
	if 4294967293 < u(k+-1) {
		e = f
		goto a
	}
	l = Fn303(m, n, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if l < 1 {
		f = l
		goto d
	}
	goto m
f:
	o = -3
	goto g
h:
	q = o
	goto i
n:
	r = 20
	goto o
r:
	if k != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 73
	goto c
k:
	y = e
	goto l
}
func Fn65197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, n, g, C, f, D, E, d, F, o, q, r, G, K, b i
	var s, t, k, L, w, N, l, O, e, x, y, z i
	var P, Q j
	A = m.G0
	c = A - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = Fn305(m, n, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 0 < g {
		e = g
		goto a
	}
	f = g
d:
	D = Fn65196(m, l0, f, c+8, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		e = f
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 1))))
	if F != 0 {
		goto e
	}
	if d == 1 {
		goto f
	}
	o = -1
g:
	if d != 0 {
		goto h
	}
	q = -2
i:
	z = q
j:
	m.G0 = c + 16
	return z
a:
	x = -1
	if x < e {
		goto k
	}
	y = x
l:
	z = y
	goto j
b:
	return 0
m:
	e = l
	goto a
e:
	if d != 0 {
		goto n
	}
	r = 16
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4)))
	K = m.G0
	b = K - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	P = *J(p.Add(a, u(l0)))
	*U(p.Add(a, v(u(b))+8)) = u(P)
	if 2 < u(d) {
		goto p
	}
	Q = j(base.Ui64(j(8590065665)) >> (uint(base.I64_extend_i32_u(d<<4)) % 64))
	*H(p.Add(a, v(u(b))+12)) = h(Q)
p:
	s = m.G4
	t = -1
q:
	k = Fn9072(m, b+8, 1, G)
	a = m.M
	if -1 < k {
		goto r
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if L != 27 {
		goto c
	}
	w = t + 1
	N = *I(p.Add(a, v(u(l0))+24))
	if w < N {
		t = w
		goto q
	}
c:
	m.G0 = b + 16
	if 4294967293 < u(k+-1) {
		e = f
		goto a
	}
	l = Fn305(m, n, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if l < 1 {
		f = l
		goto d
	}
	goto m
f:
	o = -3
	goto g
h:
	q = o
	goto i
n:
	r = 20
	goto o
r:
	if k != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 73
	goto c
k:
	y = e
	goto l
}
func Fn65517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, q, r, s, g, h, d, t, w, j, x, c, k, l i
	var n, o i
	if u(l2) < 4 {
		goto a
	}
	e = l1 + l2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	b = l1
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	g = q<<16 | r<<24 | s<<8
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	d = g | h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if u(t) < u(d) {
		c = d
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(g)>>6))), 0, 4)))
	if j == 0 {
		c = d
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j+h*12)), 0, 4)))
	c = x
b:
	k = 24
	l = 65280
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c<<(uint(k)%32) | c&l<<(uint(n)%32) | (i(u(c)>>(uint(n)%32))&l | i(u(c)>>(uint(k)%32)))
	o = b + 4
	if u(e) <= u(o) {
		goto a
	}
	if u(b+8) <= u(e) {
		b = o
		goto c
	}
a:
	return l2
}
func Fn65619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, b, e, q, f, g, h, d, r, s, j, k, l, t, w i
	var x, y, n i
	_ = t
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1668, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1676, 4)))
	f = *I(p.Add(a, v(u(b))+1672))
	g = f + l2
	if u(g+64) < u(q) {
		j = e
		k = f
		goto a
	}
	h = g + 32832
	*I(p.Add(a, v(u(b))+1676)) = h
	d = Fn9061(m, e, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+1668)) = d
	if d != 0 {
		goto c
	}
	n = 1
d:
	m.G0 = c + 16
	return n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l3
	*I(p.Add(a, u(c))) = l2
	l = j + k
	t = Fn9424(m, l, l1, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *I(p.Add(a, v(u(b))+1672))
		y = Fn9478(m, l)
		a = m.M
		*I(p.Add(a, v(u(b))+1672)) = x + y
		n = 0
		goto d
	}
b:
	return 0
c:
	s = *I(p.Add(a, v(u(b))+1672))
	j = d
	k = s
	goto a
}
func Fn65670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, q, r, e, g, j, s, d, f, t, l, w, n, o, a, c i
	if l1 == 0 {
		goto c
	}
	if l2&17 == 1 {
		goto d
	}
	h = 32
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q == 0 {
		a = h
		goto a
	}
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 0 {
		a = h
		goto a
	}
d:
	e = 0
	if l2&64 != 0 {
		c = e
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		c = e
		goto b
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = i(*B(p.Add(b, base.MemoryEA(m, v(u(g+i(k[48]))), 0, 1))))
	if u(j) <= u(s) {
		c = e
		goto b
	}
	d = 2
	if g != d {
		a = d
		goto a
	}
	f = *I(p.Add(b, u(l0)))
	if f&3 != 0 {
		a = d
		goto a
	}
	t = base.I32_rem_u_s(f, i(100))
	if t != 0 {
		n = 1
		goto e
	}
	l = 0
	w = base.I32_rem_u_s(f, i(400))
	n = base.B2i32(f != l) & base.B2i32(w == l)
e:
	if j != 29 {
		a = d
		goto a
	}
	if n == 0 {
		a = d
		goto a
	}
	c = e
b:
	return c
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = a
	c = 1
	goto b
c:
	o = 0
	if l2&32 == o {
		c = o
		goto b
	}
	a = 8
	goto a
}
func Fn65683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, j, d, k, l, n, o, c, q, r, A, e, s, f, g i
	var t, w, C, x i
	y = 0
	z = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(z)
	j = 1
	d = l2 + j
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 1))) = b(y)
	if 6-l2 < j {
		c = l1
	} else {
		k = l1
		l = 7 - l2
		for {
			n = base.I32_div_u_s(k, i(10))
			o = l + -1
			if 1 < u(o) {
				k = n
				l = o
				continue
			}
			break
			break
		}
		c = n
	}
	if l2&1 != 0 {
		q = 10
		r = base.I32_div_u_s(c, q)
		A = c - r*q | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+l2)), 0, 1))) = b(A)
		e = l2
		s = r
	} else {
		e = d
		s = c
	}
	if e < 2 {
	} else {
		f = e + 2
		g = s
		for {
			t = 100
			w = base.I32_div_u_s(g, t)
			C = i(*H(p.Add(a, base.MemoryEA(m, v(u((g-w*t)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0+f+-4)), 0, 2))) = h(C)
			x = f + -2
			if 3 < u(x) {
				f = x
				g = w
				continue
			}
			break
			break
		}
	}
	return d
}
func Fn65703(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, l, n, o, q, r, b j
	var d, e, s, t, f, g, h, k i
	c = 0
	l = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	n = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	o = j(*B(p.Add(a, v(u(l1))+1)))
	q = j(*B(p.Add(a, u(l1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l<<8 | n | o<<16 | q<<24
	if 6 < u(l2) {
		b = c
	} else {
		d = i(1) << (uint(l2) % 32)
		if d&6 != 0 {
			r = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
			b = r * 10000
		} else {
			if d&24 != 0 {
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
				k = 8
				b = base.I64_extend16_s(base.I64_extend_i32_u(h<<(uint(k)%32)|i(u(h)>>(uint(k)%32)))) * 100
			} else {
				if i(1)<<(uint(l2)%32)&96 == 0 {
					b = c
				} else {
					e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
					s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
					t = i(*B(p.Add(a, v(u(l1))+5)))
					f = e&255<<16 | s | t<<8
					if e < 0 {
						g = f | -16777216
					} else {
						g = f
					}
					b = base.I64_extend_i32_s(g)
				}
			}
		}
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	return
}
func Fn65742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, F, b, f, g, G, H, J, l, n, K, L, r, N, s, O i
	var c, o, t, d, e, h, w, x, y, z, P, Q, A, R, C, D i
	var E, j i
	q = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	if l0 != 0 {
		goto e
	}
	f = q
f:
	g = 1
	switch i(4) {
	case 0:
		goto g
	default:
		c = g
	case 4:
		goto c
	case 6:
		goto h
	}
a:
	m.G0 = b + 16
	if c != 0 {
		j = q
		goto b
	}
	o = 35
i:
	t = 1
	d = o + t
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+o+t)), 0, 1))))
	if base.B2i32(e == 32)|base.B2i32(u(e+-9) < 5) != 0 {
		o = d
		goto i
	}
	if e == 0 {
		j = d
		goto b
	}
	if e == 58 {
		goto j
	}
	if e == 44 {
		j = d
		goto b
	}
	return 0
b:
	return j
e:
	f = b + 8
	goto f
d:
	c = 0
	goto a
c:
	l = 1
	n = -16
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[49]))), 0, 4)))
	L = Fn65746(m, K, b+12, f)
	a = m.M
	if L != 0 {
		c = l
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if N != 45 {
		c = l
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = r + 1
	s = n + 4
	if s != 0 {
		n = s
		goto k
	}
	O = Fn65746(m, 6, b+12, f)
	a = m.M
	if O != 0 {
		c = l
		goto a
	}
	goto d
h:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if H != 123 {
		c = g
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 37, 1))))
	if J != 125 {
		c = g
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = l1 + 1
	goto c
g:
	G = Fn65746(m, 16, b+12, f)
	a = m.M
	if G == 0 {
		goto d
	}
	c = g
	goto a
j:
	h = l1 + d + -35
	w = 0
l:
	x = 1
	y = w + x
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+36)), 0, 1))))
	if base.B2i32(z == 32)|base.B2i32(u(z+-9) < 5) != 0 {
		h = h + x
		w = y
		goto l
	}
	P = Fn65734(m, l0+16, h+36)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto m
	}
	A = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if C < A {
		goto n
	}
	D = C
o:
	if D != 0 {
		goto p
	}
	E = A
q:
	j = P + E + d
	goto b
m:
	return 0
n:
	D = R
	goto o
p:
	E = y
	goto q
}
func Fn65987(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f, g, h, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 27304, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30112, 4))) = d
	b = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+v(k[50]))) = b
	*I(p.Add(a, v(u(l0))+v(k[51]))) = b
	e = *I(p.Add(a, v(u(l1))+8))
	c = b + e
	*I(p.Add(a, v(u(l0))+v(k[52]))) = c
	*I(p.Add(a, v(u(l0))+v(k[53]))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 27308, 4)))
	if f == 0 {
		*J(p.Add(a, v(u(l0))+v(k[54]))) = 0
		return
	}
	*J(p.Add(a, v(u(l0))+v(k[54]))) = 4294967297
	g = *I(p.Add(a, v(u(l1))+v(k[55])))
	*I(p.Add(a, v(u(l0))+v(k[56]))) = g
	h = *I(p.Add(a, v(u(l1))+v(k[56])))
	*I(p.Add(a, v(u(l0))+v(k[57]))) = h
	*I(p.Add(a, v(u(l0))+12)) = l1 + 10276
	*I(p.Add(a, v(u(l0))+8)) = l1 + 4116
	*I(p.Add(a, v(u(l0))+4)) = l1 + 6172
	*I(p.Add(a, u(l0))) = l1 + 12
	j = *I(p.Add(a, v(u(l1))+v(k[57])))
	*I(p.Add(a, v(u(l0))+v(k[58]))) = j
	return
}
func Fn66131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, H, b, n, o, q, r, d, f, s, t, g, w, x, y, e i
	var K, z, A, h, k, C, L, D, E, N, O, P, Q, c, F, R i
	var T, G i
	_ = K
	l = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	o = n & 255
	if n < l {
		goto c
	}
	D = l1 + 1
	E = o
d:
	if l3 != 0 {
		goto e
	}
	N = Fn9012(m, 12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	F = 2
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = F | c
	R = Fn66132(m, l0, D, E, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = R
g:
	m.G0 = b + 16
	return G
c:
	q = b + 8
	r = o
	d = l1 + 2
	f = 7
h:
	s = -1
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 1))))
	g = i(j((t&255+s)<<(uint(f)%32)) + j(r))
	if 0 <= t {
		h = g
		k = d
		goto b
	}
	w = f + 7
	if w != 28 {
		r = g
		d = d + 1
		f = w
		goto h
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if u(x) <= 7 {
		goto i
	}
	y = 0
	h = y
	k = y
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = h
	*I(p.Add(a, u(q))) = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if C == 0 {
		G = l
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	D = C
	E = L
	goto d
i:
	e = g + x<<28 + -268435456
	K = base.B2i32(2147483631 < u(e))
	if 2147483631 < u(e) {
		goto j
	}
	z = e
k:
	if 2147483631 < u(e) {
		goto l
	}
	A = l1 + 5
m:
	h = z
	k = A
	goto b
j:
	z = 0
	goto k
l:
	A = 0
	goto m
e:
	P = Fn66125(m, l3)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = P
		F = 3
		goto f
	}
a:
	return 0
}
func Fn66170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, F, G, K, o, k, l, q, L, w, N, O, P, Q, h i
	var x, R, r, T, ak, U, s, f, d, y, al, g, n, am, t, an i
	var z, ao, e, V, c, ap, aq, W, X, ar, as, Y, Z, aa, at, au i
	var A, av, aw, C, ax, ab, D, ac, ad, ay, ae, af, ag, az, ah, aA i
	var E i
	var ai, aB, aC, aD j
	aj = m.G0
	b = aj - 48
	m.G0 = b
	F = 1
	if l3 != 1024 {
		E = F
		goto c
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ai
	*J(p.Add(a, v(u(b))+16)) = ai
	G = b + 16
	K = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if o == 0 {
		c = K
		goto a
	}
	k = *I(p.Add(a, u(G)))
	l = k + o
	if 8 <= o {
		goto g
	}
	h = k
	x = k
d:
	if u(l) <= u(h) {
		s = h
		goto e
	}
	R = l - x
	r = h
	T = R
h:
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ak < 0 {
		s = r
		goto e
	}
	U = T + -1
	if U != 0 {
		r = r + 1
		T = U
		goto h
	}
	s = h + R
e:
	if u(l) <= u(s) {
		c = K
		goto a
	}
	f = s
i:
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if -1 < d {
		e = 1
		goto b
	}
	y = l - f
	if u(y) < 2 {
		goto f
	}
	if 29 < u((d+62)&255) {
		goto f
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if al < -64 {
		e = 2
		goto b
	}
f:
	g = 0
	if u(y) < 3 {
		c = g
		goto a
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if -65 < n {
		c = g
		goto a
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	if -65 < am {
		c = g
		goto a
	}
	t = 3
	if u((d+31)&255) < 12 {
		e = t
		goto b
	}
	if base.B2i32(d == -32)&base.B2i32(4294967199 < u(n)) != 0 {
		e = t
		goto b
	}
	if d&-2 == -18 {
		e = t
		goto b
	}
	if base.B2i32(d == -19)&base.B2i32(u(n) < 4294967200) != 0 {
		e = t
		goto b
	}
	if y == 3 {
		c = g
		goto a
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	if -65 < an {
		c = g
		goto a
	}
	z = 4
	if u((d+15)&255) < 3 {
		e = z
		goto b
	}
	ao = base.B2i32(4294967183 < u(n))
	if base.B2i32(d == -16)&ao != 0 {
		e = z
		goto b
	}
	if d != -12 {
		c = g
		goto a
	}
	if 4294967183 < u(n) {
		c = g
		goto a
	}
	e = z
b:
	V = f + e
	if u(V) < u(l) {
		f = V
		goto i
	}
	c = 1
a:
	if c != 0 {
		E = F
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aq = i(*H(p.Add(a, v(u(l1))+22)))
	W = 3
	X = ap + l1 + aq<<(uint(W)%32)
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	*I(p.Add(a, v(u(b))+36)) = ar
	as = i(*H(p.Add(a, v(u(l1))+20)))
	Y = 8
	Z = 131064
	*I(p.Add(a, v(u(b))+32)) = X + (as+Y)&Z
	aa = b + 24
	at = *I(p.Add(a, v(u(l1))+24))
	au = i(*H(p.Add(a, v(u(l1))+22)))
	A = at + l1 + au<<(uint(W)%32)
	av = *I(p.Add(a, v(u(l1))+16))
	aw = base.I32_div_s(l2-(av+l1), i(12))
	C = aw + 1
	ax = i(*H(p.Add(a, v(u(l1))+20)))
	ab = (ax + Y) & Z
	if C == 0 {
		ag = ab
		goto j
	}
	D = A
	ac = C
	ad = ab
k:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ae = ad + ay
	af = ac + -1
	if af != 0 {
		D = D + 1
		ac = af
		ad = ae
		goto k
	}
	ag = ae
j:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(A+C)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = az
	*I(p.Add(a, u(aa))) = A + ag
	aC = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = aC
	aD = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = aD
	ah = 0
	Fn66322(m, b+8, b, 348287, ah)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto l
	}
	E = ah
c:
	m.G0 = b + 48
	return E
g:
	q = k
	L = o
	w = k
m:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if aB&-9187201950435737472 != 0 {
		h = q
		x = w
		goto d
	}
	N = 8
	O = w + N
	P = q + N
	Q = L + -8
	if 7 < Q {
		q = P
		L = Q
		w = O
		goto m
	}
	h = P
	x = O
	goto d
l:
	return 0
}
