package p264

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p263"
	"sync/atomic"
	p "unsafe"
)

func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, d, g, c, b, h, o, j, k, q, r, s, t, w, x, l i
	var y, z, e, A, n i
	f = 1
	d = l1
	g = l2 + f
	c = l4
	b = l5
b:
	h = g + -1
	if h == 0 {
		n = f
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = o
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = j&7 ^ 3
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = k
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	r = Fn3778(m, c, j, q, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	l = 1600
e:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 525115, l, 84198)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn654(m, l0, 80, 786691, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = e
c:
	return n
f:
	l = 1605
	goto e
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	*I(p.Add(a, u(l6))) = t + 1
	w = Fn3770(m, c, k, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = d + 16
		g = h
		c = c + 28
		b = b + 28
		goto b
	}
	goto f
a:
	return 0
}
func Fn798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, b, g, o, h, q, j, k, c, e, l, r, s, t, w i
	var x, y, f i
	d = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == d {
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	h = Fn3750(m, o, g*36, 522018, 308)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	if h == 0 {
		f = d
		goto b
	}
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = j
	k = 0
	c = k
	e = k
	l = j
d:
	if u(l) <= u(e) {
		goto e
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn799(m, r+c, s+c, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+4))
	c = c + 36
	e = e + 1
	l = w
	goto d
b:
	m.G0 = b + 16
	return f
c:
	f = 1
	goto b
a:
	return 0
e:
	x = *I(p.Add(a, v(u(b))+12))
	if x == 0 {
		goto c
	}
	Fn800(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	goto b
}
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, q, b, k, l, d, r, s, e, n, f, t, w, x, g, y i
	var z, A, o, C, D, E, F, h, G, c i
	j = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(l) < 2 {
		f = j
		goto c
	}
	d = *I(p.Add(a, u(l1)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	e = r<<8 | s
	if l+-2 != e {
		f = j
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	n = d + 2
	*I(p.Add(a, u(l1))) = n + e
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = e
	*I(p.Add(a, u(k))) = n
	f = 1
c:
	if f == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if t != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 523925, 285, 68546)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 50, 110, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 16
	return c
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if z == 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if A != 0 {
		c = 1
		goto b
	}
f:
	o = 1
	C = Fn547(m, l0, b+8, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		c = o
		goto b
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 523925, 296, 68546)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 50, 110, h, h)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = h
		goto b
	}
a:
	return 0
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, q, b, j, k, c, r, s, d, l, e, t, w, x, f, y i
	var z, A, n, C, D, E, F, o, G, g i
	h = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	j = b + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(k) < 2 {
		e = h
		goto b
	}
	c = *I(p.Add(a, u(l1)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	d = r<<8 | s
	if k+-2 != d {
		e = h
		goto b
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	l = c + 2
	*I(p.Add(a, u(l1))) = l + d
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = d
	*I(p.Add(a, u(j))) = l
	e = 1
b:
	if e == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if t != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 523925, 310, 140613)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 50, 110, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = f
c:
	m.G0 = b + 16
	return g
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if z == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if A != 0 {
		goto d
	}
g:
	n = 0
	C = Fn547(m, l0, b+8, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 523925, 321, 140613)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 50, 110, o, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		g = n
		goto c
	}
a:
	return 0
d:
	g = 1
	goto c
}
func Fn1258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, h, j, e, k, l, n, o, f, q, r, s, t i
	b = Fn3731(m, 80, 531277, 83)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	c = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = l0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(52), 4))), u(c))
	d = b + 72
	h = Fn3573(m, 12, b, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if e == 0 {
		goto b
	}
	k = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531277, 99, 37503)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 32, 786693, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn3576(m, 12, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	Fn3734(m, b, 531277, 110)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	return 0
c:
	return b
b:
	*I(p.Add(a, v(u(b))+20)) = 1
	goto c
f:
	t = *I(p.Add(a, v(u(l1))+36))
	if t != 0 {
		goto c
	}
	goto b
a:
	return 0
}
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, g, f, d, h, k, l, n i
	var o, q, x, r, s, t, w j
	if l2 < 1 {
	} else {
		b = l0
		c = l1
		e = l2
		for {
			if 3 < u(e) {
				r = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = r * r
				l = 8
				s = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = s * s
				n = 16
				t = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = t * t
				w = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = w * w
				b = b + 32
				c = c + n
				e = e + -4
				continue
			}
			break
			break
		}
		g = 3
		f = c
		d = 0
		for {
			if l2&g<<(uint(g)%32) == d {
				break
			}
			h = b + d
			o = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))))
			q = o * o
			*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = u(q)
			k = 4
			x = j(v(q) >> 32)
			*U(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 4))) = u(x)
			f = f + k
			d = d + 8
			continue
			break
		}
	}
	return
}
func Fn1598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, n, g, c, d, o, q, r, h, s, t, w, e i
	var x, f i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 < k {
		f = 0
		goto a
	}
	l = Fn1370(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto c
	}
	g = 0
	c = g
	d = g
d:
	if l1 == c {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = (c - o) >> 31
	q = *I(p.Add(a, v(u(b))+12))
	r = *I(p.Add(a, u(l0)))
	h = r + d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = q & s
	c = c + 1
	d = d + 4
	goto d
a:
	m.G0 = b + 16
	return f
c:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn2573(m, 524995, 180, 460617)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = 0
	Fn2574(m, 3, 524291, e, e)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = e
		goto a
	}
b:
	return 0
e:
	*I(p.Add(a, v(u(l0))+4)) = l1
	f = 1
	goto a
}
func Fn1633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, x, c, e, f, g, d, b, y, z, h i
	var j, k, A, B, l, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if o == 0 {
		goto d
	}
	q = Fn1274(m, l0, 1409390, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		goto b
	}
d:
	s = *I(p.Add(a, v(u(l1))+4))
	if base.B2i32(s == 0) == 0 {
		goto e
	}
	t = Fn1274(m, l0, 1089314, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 1 {
		goto b
	}
e:
	x = *I(p.Add(a, v(u(l1))+4))
	c = x
	e = 0
f:
	f = 1
	if c < f {
		n = f
		goto c
	}
	g = c + -1
	d = e
	b = 28
g:
	if b < 0 {
		c = g
		e = d
		goto f
	}
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+g<<2)), 0, 4)))
	h = i(u(z)>>(uint(b)%32)) & 15
	j = 0
	if d|h == j {
		l = j
		goto h
	}
	k = 1
	A = Fn1274(m, l0, h+9393648, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 1 {
		goto b
	}
	l = k
h:
	d = l
	b = b + -4
	goto g
c:
	return n
b:
	n = 0
	goto c
a:
	return 0
}
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, e, f, j, k, l, n, o, g, q, r, s, t, w i
	var x, y, d i
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	if l0 == c {
		d = c
		goto b
	}
	e = Fn3819(m, l1, 43428)
	a = m.M
	f = Fn3819(m, l1, 532576)
	a = m.M
	if l2 == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	j = Fn3853(m, e, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
c:
	if f != 0 {
		goto e
	}
	g = 0
f:
	q = *I(p.Add(a, v(u(b))+12))
	r = Fn1733(m, l0, g, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = 1
		goto b
	}
d:
	t = *I(p.Add(a, v(u(b))+12))
	Fn1360(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(b))+8))
	Fn1363(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 16
	return d
a:
	return 0
e:
	l = Fn3853(m, f, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(b))+8))
	g = o
	goto f
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, j, b, k, l, d, n, e, o, q, r, s, t, w, c, h i
	var f i
	g = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*I(p.Add(a, v(u(b))+8)) = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	d = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if d < 1 {
		f = d
	} else {
		e = g
		for {
			if d == e {
				break
			}
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
			q = *I(p.Add(a, v(u(b))+8))
			*I(p.Add(a, v(u(b))+8)) = base.B2i32(o == 0) & q
			r = *I(p.Add(a, v(u(b))+8))
			s = *I(p.Add(a, v(u(b))+12))
			*I(p.Add(a, v(u(b))+12)) = r + s
			e = e + 1
			continue
			break
		}
		t = *I(p.Add(a, v(u(b))+12))
		w = *I(p.Add(a, v(u(b))+12))
		c = d - t
		if c == 0 {
		} else {
			base.MemoryCopy(m, l0, l0+w, c)
		}
		h = *I(p.Add(a, v(u(b))+12))
		if h == 0 {
			f = c
		} else {
			base.MemoryFill(m, l0+c, i(0), h)
			f = c
		}
	}
	m.G0 = b + 16
	return f
}
func Fn1965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, z, A, j, B, b, C, l, g, c, D, d, n, o, e i
	var q, r, E, s, F, t, f, h, G, H, w, J, K, L, N, O i
	var P, Q i
	_ = C
	x = Fn2069(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 526315, 326, 144736)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, 106, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	C = 9391864
	if b == 0 {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if g != 0 {
		goto h
	}
	c = 1
i:
	D = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if g != D {
		f = c
		goto b
	}
	d = *I(p.Add(a, v(u(b))+4))
	n = *I(p.Add(a, k[0]))
	if n < d {
		f = c
		goto b
	}
	if g != 0 {
		goto j
	}
	o = -1
k:
	if d < n {
		goto c
	}
	e = d<<2 + -4
	q = d + 1
l:
	r = q + -1
	if 1 <= r {
		goto m
	}
	h = 0
d:
	if h == 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 526315, 331, 144736)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 16, 786689, w, w)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return 0
	}
a:
	return 0
n:
	if l2 == 0 {
		goto o
	}
	K = *I(p.Add(a, v(u(l1))+8))
	L = Fn1369(m, l2, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = 0
o:
	if l3 == 0 {
		goto p
	}
	O = *I(p.Add(a, v(u(l1))+12))
	P = Fn1369(m, l3, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4))) = 0
p:
	return 1
g:
	if b != 0 {
		goto q
	}
	l = 1
r:
	h = l
	goto d
q:
	l = -1
	goto r
h:
	c = -1
	goto i
b:
	h = f
	goto d
j:
	o = 1
	goto k
c:
	f = o
	goto b
m:
	E = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(E+e)), 0, 4)))
	F = *I(p.Add(a, k[1]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F+e)), 0, 4)))
	if u(t) < u(s) {
		f = c
		goto b
	}
	if u(t) <= u(s) {
		e = e + -4
		q = r
		goto l
	}
	goto c
e:
	return 0
}
func Fn2036(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, j, k, l, n, d, o, b, q, e, r, s, t i
	var w, x i
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531602, 728, 41887)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786690, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	if k != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531602, 732, 41887)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 786689, d, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
d:
	b = Fn3731(m, 24, 531602, 736)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	return b
b:
	return 0
e:
	Fn3734(m, b, 531602, 744)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, o, q, c, r, l, g, s, d, t, w, x, y, z, A, C i
	var D, n, e, E, h i
	var F j
	f = l4
	o = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 1034526, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(r)
	F = *J(p.Add(a, k[2]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = F
	if 255 < u(f) {
		h = o
		goto c
	}
	*B(p.Add(a, v(u(c))+15)) = b(f)
	l = 0
	*B(p.Add(a, v(u(c))+14)) = b(base.B2i32(l2 != l))
	g = Fn2612(m, l0, 1041545, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		h = l
		goto c
	}
	d = 0
	t = Fn2614(m, l1, g, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		e = d
		goto b
	}
	x = Fn2615(m, l1, c+16, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = d
		goto b
	}
	z = Fn2615(m, l1, c+14, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = d
		goto b
	}
	C = Fn2615(m, l1, l3, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	n = 0
e:
	e = n
b:
	Fn2603(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = e
c:
	m.G0 = c + 32
	return h
a:
	return 0
d:
	n = -1
	goto e
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, s, d, k, e, f, l, t, n, w, b, o, g, q, r, c i
	var h i
	if l1 != 0 {
		goto f
	}
	j = 32
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if d == 1034 {
		e = j
		goto a
	}
	if d == 1087 {
		e = j
		goto a
	}
	if d == 1035 {
		goto g
	}
	k = 57
h:
	e = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
b:
	h = 1
c:
	return h
f:
	f = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l == f {
		h = f
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = 32
	w = *I(p.Add(a, v(u(l0))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if b == 1034 {
		g = n
		goto d
	}
	if b == 1087 {
		g = n
		goto d
	}
	if b == 1035 {
		goto i
	}
	o = 57
j:
	g = o
d:
	if u(t) < u(g) {
		h = f
		goto c
	}
	q = 32
	if b == 1034 {
		c = q
		goto e
	}
	if b == 1087 {
		c = q
		goto e
	}
	if b == 1035 {
		goto k
	}
	r = 57
l:
	c = r
e:
	*I(p.Add(a, u(l2))) = c
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, l+9, c)
	goto b
g:
	k = 56
	goto h
i:
	o = 56
	goto j
k:
	r = 56
	goto l
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, e, l, f, n, o, d, q, r, g, h, j, s, t, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3, 4, 5, 6, 7, 8:
		goto b
	case 9:
		goto f
	case 10, 11:
		c = 1
		goto a
	default:
	}
	if l1 == 128 {
		goto c
	}
	if l1 != 133 {
		goto b
	}
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	return k
a:
	return c
b:
	c = 0
	goto a
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h != 0 {
		c = h
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if j == 0 {
		goto b
	}
	s = Fn1277(m, j, 10, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	return s
c:
	d = 0
	if l2 < d {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	g = q + r
	if g < l2 {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = l2
	*I(p.Add(a, v(u(b))+12)) = g - l2
	return 1
d:
	e = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e < l {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if f == 0 {
		c = 1
		goto a
	}
	n = Fn1277(m, f, 2, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
g:
	return 0
}
func Fn2408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, k, c, l, n, d, o, e, q, r, s, t, w, f, g i
	var x, y, z, A, C, D, E i
	_ = y
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if h == 0 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 25, 1))))
	if j != 0 {
		goto e
	}
	k = *I(p.Add(a, u(l1)))
	c = Fn3537(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+8))
	d = Fn3536(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+12)) = d
	if d == 0 {
		goto d
	}
	e = *I(p.Add(a, v(u(l1))+8))
	q = Fn9471(m, e, 30369)
	a = m.M
	if q == 0 {
		goto f
	}
	r = Fn9471(m, e, 1075424)
	a = m.M
	if r != 0 {
		goto d
	}
f:
	s = Fn3536(m, c, 1063683)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+16)) = s
d:
	w = 1
	*B(p.Add(a, v(u(l1))+25)) = b(w)
e:
	f = *I(p.Add(a, v(u(l1))+12))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == f {
		goto c
	}
	x = *I(p.Add(a, v(u(l1))+16))
	if g != x {
		goto b
	}
c:
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), base.Ui32(i(1))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	A = Fn4792(m, z, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < A {
		goto b
	}
	Fn2977(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 1
	*B(p.Add(a, v(u(l1))+24)) = b(E)
b:
	return
a:
	return
}
func Fn2600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, d, n, c, o, q, r, e i
	var f, s, t j
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	if l0 == 0 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if h&8 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 526185, 166, 487952)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 6, 147, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = -2
d:
	m.G0 = b + 80
	return e
c:
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 28
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 488056
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = o
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = s
	t = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = t
	q = Fn3365(m, l0, b+32)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = q
		goto d
	}
a:
	return 0
}
func Fn3279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, c, n, d, o, q, r, e, s, t, f, g, w, x i
	var y, z, h, A, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 526690, 53, 474993)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 154, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
d:
	d = Fn3280(m, l0, 2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != -1 {
		j = d
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+64))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 120, 4)))
	if e == 0 {
		goto e
	}
	s = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
a:
	return 0
c:
	return j
b:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 526690, 78, 474993)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 150, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = -2
	goto c
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 4)))
	if g == 0 {
		goto b
	}
	w = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
}
func Fn3380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, d, k, b, l, n, o, q, r, c, s, t, e, f, w i
	var x, g, y, z, A, B, C, D i
	if l0 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 531420, 1381, 77326)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 6, 147, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return -2
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		goto e
	}
	c = 0
c:
	if c != 2 {
		goto f
	}
	s = Fn3149(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
a:
	return 0
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if e == 0 {
		goto g
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	if f != 0 {
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 531420, 1391, 77326)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 147, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return -2
e:
	if b&2048 == 0 {
		goto i
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l != 0 {
		goto b
	}
i:
	if b&49648 == 0 {
		goto j
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if n != 0 {
		goto b
	}
j:
	if b&1536 == 0 {
		goto k
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if o != 0 {
		goto b
	}
k:
	if b&6 == 0 {
		goto l
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q != 0 {
		goto b
	}
l:
	if b&12288 == 0 {
		goto m
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if r != 0 {
		goto b
	}
m:
	c = 1
	goto c
b:
	c = 2
	goto c
h:
	z = Fn9471(m, l1, 66308)
	a = m.M
	if z != 0 {
		goto n
	}
	A = Fn3381(m, l0, 51184, 1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return A
n:
	C = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
}
func Fn4122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, l, n, g, o, q, f, r, c, s, t, w, x, h i
	var y, z, d i
	_ = z
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 == e {
		d = e
		goto a
	}
	l = Fn4114(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = e
		goto a
	}
	g = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17638404, 4)))
	q = Fn9558(m, o)
	a = m.M
	if base.B2i32(q == g) == 0 {
		d = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	*I(p.Add(a, u(b))) = l1 & -32769
	f = 10
f:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17638412, 4)))
	c = Fn3458(m, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	if l1&32768 != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if t == 0 {
		goto d
	}
	if f == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(b))+8)) = w
	f = f + -1
	goto f
a:
	m.G0 = b + 16
	return d
b:
	return 0
e:
	y = *I(p.Add(a, k[3]))
	z = Fn9562(m, y)
	a = m.M
	d = h
	goto a
c:
	h = 0
	goto e
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = x
	goto e
d:
	goto g
}
func Fn4196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, k, l, n, e, s, o, q, f, c, g, d, t, j, w i
	var x i
	r = m.G0
	b = r - 32
	m.G0 = b
	k = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	l = l0 + k
	n = 1024 - k
	e = Fn1308(m, l, n, 1409460, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if e < 1 {
		goto a
	}
	o = 0
	if o < l2 {
		goto c
	}
	q = o
d:
	f = q
	c = l + e
	g = l3
	d = n - e
e:
	if f == 0 {
		goto f
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*I(p.Add(a, u(b))) = t
	j = Fn1308(m, c, d, 763970, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if !(j < 1) {
		f = f + -1
		c = c + j
		g = g + 1
		d = d - j
		goto e
	}
a:
	m.G0 = b + 32
	return
b:
	return
c:
	q = l2
	goto d
f:
	if d < 2 {
		goto a
	}
	x = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(x)
	goto a
}
func Fn4486(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, j, k, c, l, d, e, n, f, o, q, r, s, t, w i
	var x, y, z, g, A, B i
	_, _ = j, w
	b = Fn3731(m, 52, 531579, 524)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	j = Fn3692(m, 262144, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn3747(m, 9586208, 531579, 537)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	d = 0
	if c == d {
		g = d
		goto c
	}
	e = Fn4025(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = e
	if e == 0 {
		goto b
	}
	f = b + 24
	o = Fn3713(m, f, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = Fn3713(m, b+20, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	return b
a:
	return 0
c:
	Fn3734(m, g, 531579, 560)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn3734(m, b, 531579, 562)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
b:
	x = *I(p.Add(a, u(b)))
	Fn4029(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(b))+16))
	g = z
	goto c
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = Fn9541(m, t)
	a = m.M
	goto b
	goto b
}
func Fn4695(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var b, c, j, d, k, l, e, f, n, o, h, q, a i
	b = 1
	if l0 == 0 {
		a = b
		goto a
	}
	c = *I(p.Add(g, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch l1 + -3 {
	case 0:
		e = 141
		f = 405
		goto b
	default:
	case 2:
		goto e
	}
	if u(c+-1094) < 6 {
		a = b
		goto a
	}
	if u(c+-672) < 4 {
		a = b
		goto a
	}
	if u(c+-3) < 2 {
		a = b
		goto a
	}
	k = 157
	l = 437
	switch c + -114 {
	case 0, 3:
		a = b
		goto a
	case 1, 2:
		e = k
		f = l
		goto b
	default:
	}
	if c == 64 {
		a = b
		goto a
	}
	if c == 95 {
		a = b
		goto a
	}
	if c == 257 {
		a = b
		goto a
	}
	e = k
	f = l
b:
	Fn2571(m)
	g = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	Fn2573(m, 527191, f, 447864)
	g = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	h = 0
	Fn2574(m, 4, e, h, h)
	g = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	a = h
a:
	return a
e:
	switch c + -672 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	if c == 64 {
		j = 51
		goto i
	}
	j = -1
i:
	d = j
d:
	if d != -1 {
		a = b
		goto a
	}
	e = 142
	f = 411
	goto b
h:
	d = 53
	goto d
g:
	d = 54
	goto d
f:
	d = 52
	goto d
c:
	return 0
}
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, k, l, n, o, d, c, q, f, r, s, t, w, e i
	var g, x, y j
	h = m.G0
	b = h - 80
	m.G0 = b
	if l2 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = b + 80
	return e
a:
	if l3 == 0 {
		goto d
	}
	o = Fn3819(m, l2, 155499)
	a = m.M
	if o != 0 {
		goto d
	}
	d = 0
	c = b + 32
	if l3 == d {
		f = d
		goto e
	}
	q = Fn9478(m, l3)
	a = m.M
	f = q
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = f
	*I(p.Add(a, v(u(c))+8)) = l3
	*I(p.Add(a, v(u(c))+4)) = 4
	*I(p.Add(a, u(c))) = 155499
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = r
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = y
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, l1, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		e = d
		goto c
	}
d:
	e = 1
	goto c
b:
	return 0
}
func Fn5309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, b, o, q, h, r, A, d, e, s, t, j, C, D, k, l i
	var n, c, f, w, x, y, g i
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	o = b + 12
	q = b + 8
	if l4&32768 == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if u(h) < u(l3) {
		goto e
	}
	r = l3
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	d = h
	e = A
g:
	if u(d) <= u(l3) {
		t = r
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if s == 0 {
		goto d
	}
	if base.B2i32(l4&16 != 0)&base.B2i32(s == 46) != 0 {
		goto d
	}
	d = d + -1
	e = e + 1
	goto g
h:
	j = 0
	C = *I(p.Add(a, v(u(b))+8))
	if C != l3 {
		g = j
		goto b
	}
	D = *I(p.Add(a, v(u(b))+12))
	k = D
	l = l2
	n = l3
i:
	if n != 0 {
		goto j
	}
	g = 1
b:
	m.G0 = b + 16
	return g
a:
	goto h
e:
	r = h
	goto f
c:
	if t != l3 {
		goto a
	}
	*I(p.Add(a, u(q))) = l3
	*I(p.Add(a, u(o))) = e
	goto a
k:
	t = d
	goto c
d:
	goto k
j:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if c == 0 {
		g = j
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if c == f&255 {
		goto l
	}
	if u((c+-65)&255) < 26 {
		goto m
	}
	w = c
n:
	if u((f+-65)&255) < 26 {
		goto o
	}
	x = f
p:
	if w != x&255 {
		g = j
		goto b
	}
l:
	y = 1
	k = k + y
	l = l + y
	n = n + -1
	goto i
m:
	w = c | 32
	goto n
o:
	x = f | 32
	goto p
}
func Fn5317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, U, c, k, V, W, A, C, X, l, Y, f, n, D, E, Z i
	var F, o, aa, ab, G, H, ac, q, ad, g, r, J, K, ae, s, af i
	var ag, L, N, ah, t, ai, h, w, O, P, aj, x, ak, al, Q, R i
	var am, y, an, j, z, T, ao, ap, e i
	d = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	k = c + 12
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	A = W
	C = d
f:
	X = Fn3554(m, base.I32_extend8_s(A))
	a = m.M
	if X == 0 {
		goto c
	}
	l = *I(p.Add(a, u(k)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	f = C*10 + Y + -48
	if 255 < u(f) {
		goto c
	}
	*I(p.Add(a, u(k))) = l + 1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if n == 46 {
		goto g
	}
	if n != 0 {
		goto h
	}
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(f)
	D = 1
i:
	if D == 0 {
		e = d
		goto a
	}
	E = *I(p.Add(a, v(u(c))+12))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if Z != 46 {
		e = d
		goto a
	}
	F = 1
	*I(p.Add(a, v(u(c))+12)) = E + F
	o = c + 12
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	G = ab
	H = 0
j:
	ac = Fn3554(m, base.I32_extend8_s(G))
	a = m.M
	if ac == 0 {
		goto d
	}
	q = *I(p.Add(a, u(o)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	g = H*10 + ad + -48
	if 255 < u(g) {
		goto d
	}
	*I(p.Add(a, u(o))) = q + 1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	if r == 46 {
		goto k
	}
	if r != 0 {
		goto l
	}
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+F)), 0, 1))) = b(g)
	J = 1
m:
	if J == 0 {
		e = d
		goto a
	}
	K = *I(p.Add(a, v(u(c))+12))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ae != 46 {
		e = d
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = K + 1
	s = c + 12
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	L = ag
	N = 0
n:
	ah = Fn3554(m, base.I32_extend8_s(L))
	a = m.M
	if ah == 0 {
		goto e
	}
	t = *I(p.Add(a, u(s)))
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	h = N*10 + ai + -48
	if 255 < u(h) {
		goto e
	}
	*I(p.Add(a, u(s))) = t + 1
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	if w == 46 {
		goto o
	}
	if w != 0 {
		goto p
	}
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+2)), 0, 1))) = b(h)
	O = 1
q:
	if O == 0 {
		e = d
		goto a
	}
	P = *I(p.Add(a, v(u(c))+12))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if aj != 46 {
		e = d
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = P + 1
	x = c + 12
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	Q = al
	R = 0
r:
	am = Fn3554(m, base.I32_extend8_s(Q))
	a = m.M
	if am == 0 {
		goto b
	}
	y = *I(p.Add(a, u(x)))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	j = R*10 + an + -48
	if 255 < u(j) {
		goto b
	}
	*I(p.Add(a, u(x))) = y + 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	if z == 46 {
		goto s
	}
	if z != 0 {
		goto t
	}
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+3)), 0, 1))) = b(j)
	T = 1
u:
	if T == 0 {
		e = d
		goto a
	}
	ao = *I(p.Add(a, v(u(c))+12))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	e = base.B2i32(ap == 0)
a:
	m.G0 = c + 16
	return e
c:
	D = 0
	goto i
h:
	if f != 0 {
		A = n
		C = f
		goto f
	}
	goto c
d:
	J = 0
	goto m
l:
	if g != 0 {
		G = r
		H = g
		goto j
	}
	goto d
e:
	O = 0
	goto q
p:
	if h != 0 {
		L = w
		N = h
		goto n
	}
	goto e
b:
	T = 0
	goto u
t:
	if j != 0 {
		Q = z
		R = j
		goto r
	}
	goto b
	goto b
}
func Fn5550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, y, t, b, k, z, A, c, B, g, l, n, C, D, E i
	var h, F, G, w, o, H, J, K, j, L, x, d, q, N, O, P i
	var f, Q, e i
	if l0 != 0 {
		r = 0
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if s != 0 {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			t = y
		} else {
			t = -1
		}
		if l1 < 0 {
			e = r
		} else {
			if t <= l1 {
				e = r
			} else {
				b = *I(p.Add(a, u(l0)))
				k = 0
				if b == k {
					c = k
				} else {
					if l1 < 0 {
						c = k
					} else {
						z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
						if z <= l1 {
							c = 0
						} else {
							A = Fn4787(m, b, l1)
							a = m.M
							c = A
						}
					}
				}
				if b != 0 {
					B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					g = B
				} else {
					g = -1
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 1
				if l1 == g {
					e = c
				} else {
					if l1 == 0 {
						G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
						w = G
					} else {
						l = l1 + -1
						n = 0
						if b == n {
							h = n
						} else {
							if l < 0 {
								h = n
							} else {
								C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
								if C <= l {
									h = 0
								} else {
									D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
									E = *I(p.Add(a, base.MemoryEA(m, v(u(D+l<<2)), 0, 4)))
									h = E
								}
							}
						}
						F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
						w = F + 1
					}
					o = 0
					if b == o {
						j = o
					} else {
						if l1 < 0 {
							j = o
						} else {
							H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
							if H <= l1 {
								j = 0
							} else {
								J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
								K = *I(p.Add(a, base.MemoryEA(m, v(u(J+l1<<2)), 0, 4)))
								j = K
							}
						}
					}
					L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
					if L <= w {
						e = c
					} else {
						if l1 < g {
							x = g
						} else {
							x = l1
						}
						d = l1
						for {
							if x == d {
								e = c
								break
							}
							q = 0
							if b == q {
								f = q
							} else {
								if d < 0 {
									f = q
								} else {
									N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
									if N <= d {
										f = 0
									} else {
										O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
										P = *I(p.Add(a, base.MemoryEA(m, v(u(O+d<<2)), 0, 4)))
										f = P
									}
								}
							}
							Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
							*I(p.Add(a, v(u(f))+8)) = Q + -1
							d = d + 1
							continue
							break
						}
					}
				}
			}
		}
	} else {
		e = 0
	}
	return e
}
func Fn7000(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = l0 + 4
	Fn5714(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3736(m, e, f, 529037, 358)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3736(m, h, j, 529037, 359)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn3736(m, l, n, 529037, 360)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+36))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn3736(m, q, r, 529037, 361)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+40))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn3736(m, t, w, 529037, 362)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+44))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn3736(m, y, z, 529037, 363)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		base.MemoryFill(m, b, i(0), i(72))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = 1
		*I(p.Add(a, u(l0))) = c
		return
	}
a:
	return
}
func Fn7082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, z, s, g, T, h, A, B, j, C, D, U, E, V, F i
	var k, t, l, e, f, G, w, n, W, o, H, J, q, K, L, X i
	var N, Y, O, r, x, b, P, Q, R, Z, aa, ab, ac, ad, ae, y i
	var S i
	if l2&3 != 0 {
		goto k
	}
	b = 1
a:
	if l2&4 != 0 {
		goto l
	}
	return b
e:
	return S
k:
	if l2&2 == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if c == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	if c == 0 {
		goto m
	}
	if d != 0 {
		goto n
	}
m:
	if c != 0 {
		goto o
	}
	z = base.B2i32(d != 0)
p:
	t = z
f:
	b = base.B2i32(t == 0)
	goto a
d:
	l = 0
	if l2&1 == l {
		b = l
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	if e == 0 {
		b = l
		goto a
	}
	if f == 0 {
		b = l
		goto a
	}
	if e == 0 {
		goto q
	}
	if f != 0 {
		goto r
	}
q:
	if e != 0 {
		goto s
	}
	G = base.B2i32(f != 0)
t:
	x = G
g:
	b = base.B2i32(x == 0)
	goto a
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if s != 0 {
		goto u
	}
	g = 1
v:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if s != T {
		k = g
		goto b
	}
	h = *I(p.Add(a, v(u(c))+4))
	A = *I(p.Add(a, v(u(d))+4))
	if A < h {
		k = g
		goto b
	}
	if s != 0 {
		goto w
	}
	B = -1
x:
	if h < A {
		goto h
	}
	j = h<<2 + -4
	C = h + 1
y:
	D = C + -1
	if 1 <= D {
		goto z
	}
	t = 0
	goto f
o:
	z = -1
	goto p
u:
	g = -1
	goto v
b:
	t = k
	goto f
w:
	B = 1
	goto x
h:
	k = B
	goto b
z:
	U = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(U+j)), 0, 4)))
	V = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(V+j)), 0, 4)))
	if u(F) < u(E) {
		k = g
		goto b
	}
	if u(F) <= u(E) {
		j = j + -4
		C = D
		goto y
	}
	goto h
r:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if w != 0 {
		goto A
	}
	n = 1
B:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if w != W {
		r = n
		goto c
	}
	o = *I(p.Add(a, v(u(e))+4))
	H = *I(p.Add(a, v(u(f))+4))
	if H < o {
		r = n
		goto c
	}
	if w != 0 {
		goto C
	}
	J = -1
D:
	if o < H {
		goto i
	}
	q = o<<2 + -4
	K = o + 1
E:
	L = K + -1
	if 1 <= L {
		goto F
	}
	x = 0
	goto g
s:
	G = -1
	goto t
A:
	n = -1
	goto B
c:
	x = r
	goto g
C:
	J = 1
	goto D
i:
	r = J
	goto c
F:
	X = *I(p.Add(a, u(e)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(X+q)), 0, 4)))
	Y = *I(p.Add(a, u(f)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(Y+q)), 0, 4)))
	if u(O) < u(N) {
		r = n
		goto c
	}
	if u(O) <= u(N) {
		q = q + -4
		K = L
		goto E
	}
	goto i
l:
	P = l0 + 8
	Q = l1 + 8
	if b == 0 {
		S = 0
		goto e
	}
	R = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ab = Fn1390(m, Z, aa)
	a = m.M
	if ab != 0 {
		y = R
		goto j
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ae = Fn1390(m, ac, ad)
	a = m.M
	if ae != 0 {
		y = R
		goto j
	}
	y = 1
j:
	S = base.B2i32(y != 0)
	goto e
}
func Fn7117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, z, s, g, T, h, A, B, j, C, D, U, E, V, F i
	var k, t, l, e, f, G, w, n, W, o, H, J, q, K, L, X i
	var N, Y, O, r, x, b, P, Q, R, Z, aa, ab, ac, ad, ae, y i
	var S i
	if l2&3 != 0 {
		goto k
	}
	b = 1
a:
	if l2&4 != 0 {
		goto l
	}
	return b
e:
	return S
k:
	if l2&2 == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if c == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	if c == 0 {
		goto m
	}
	if d != 0 {
		goto n
	}
m:
	if c != 0 {
		goto o
	}
	z = base.B2i32(d != 0)
p:
	t = z
f:
	b = base.B2i32(t == 0)
	goto a
d:
	l = 0
	if l2&1 == l {
		b = l
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if e == 0 {
		b = l
		goto a
	}
	if f == 0 {
		b = l
		goto a
	}
	if e == 0 {
		goto q
	}
	if f != 0 {
		goto r
	}
q:
	if e != 0 {
		goto s
	}
	G = base.B2i32(f != 0)
t:
	x = G
g:
	b = base.B2i32(x == 0)
	goto a
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if s != 0 {
		goto u
	}
	g = 1
v:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if s != T {
		k = g
		goto b
	}
	h = *I(p.Add(a, v(u(c))+4))
	A = *I(p.Add(a, v(u(d))+4))
	if A < h {
		k = g
		goto b
	}
	if s != 0 {
		goto w
	}
	B = -1
x:
	if h < A {
		goto h
	}
	j = h<<2 + -4
	C = h + 1
y:
	D = C + -1
	if 1 <= D {
		goto z
	}
	t = 0
	goto f
o:
	z = -1
	goto p
u:
	g = -1
	goto v
b:
	t = k
	goto f
w:
	B = 1
	goto x
h:
	k = B
	goto b
z:
	U = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(U+j)), 0, 4)))
	V = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(V+j)), 0, 4)))
	if u(F) < u(E) {
		k = g
		goto b
	}
	if u(F) <= u(E) {
		j = j + -4
		C = D
		goto y
	}
	goto h
r:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if w != 0 {
		goto A
	}
	n = 1
B:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if w != W {
		r = n
		goto c
	}
	o = *I(p.Add(a, v(u(e))+4))
	H = *I(p.Add(a, v(u(f))+4))
	if H < o {
		r = n
		goto c
	}
	if w != 0 {
		goto C
	}
	J = -1
D:
	if o < H {
		goto i
	}
	q = o<<2 + -4
	K = o + 1
E:
	L = K + -1
	if 1 <= L {
		goto F
	}
	x = 0
	goto g
s:
	G = -1
	goto t
A:
	n = -1
	goto B
c:
	x = r
	goto g
C:
	J = 1
	goto D
i:
	r = J
	goto c
F:
	X = *I(p.Add(a, u(e)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(X+q)), 0, 4)))
	Y = *I(p.Add(a, u(f)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(Y+q)), 0, 4)))
	if u(O) < u(N) {
		r = n
		goto c
	}
	if u(O) <= u(N) {
		q = q + -4
		K = L
		goto E
	}
	goto i
l:
	P = l0 + 8
	Q = l1 + 8
	if b == 0 {
		S = 0
		goto e
	}
	R = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ab = Fn1390(m, Z, aa)
	a = m.M
	if ab != 0 {
		y = R
		goto j
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	ae = Fn1390(m, ac, ad)
	a = m.M
	if ae != 0 {
		y = R
		goto j
	}
	y = 1
j:
	S = base.B2i32(y != 0)
	goto e
}
func Fn7122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var c, a, j, f, g, k, h, l, n, e, o, q, r, s, b, t i
	var d i
	c = 0
	if l1&7 == c {
		d = c
		goto c
	}
	if l0 == 0 {
		d = c
		goto c
	}
	a = Fn3798(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if a == 0 {
		d = c
		goto c
	}
	if l1&132 == 0 {
		goto e
	}
	f = 0
	g = Fn3427(m, l0+8, a, 0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1&3 == 0 {
		goto f
	}
	if g == 0 {
		b = f
		goto b
	}
g:
	h = 0
	l = Fn7114(m, l0, a, h, l1&1)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = h
		goto b
	}
d:
	e = Fn3811(m, a)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	b = 0
b:
	Fn3799(m, a)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = b
c:
	return d
a:
	return 0
e:
	if l1&3 == 0 {
		goto d
	}
	goto g
f:
	if g == 0 {
		b = f
		goto b
	}
	goto d
h:
	q = m.T0[l2].(func(*base.Module, i, i) i)(m, e, l3)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn3882(m, e)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = q
	goto b
}
func Fn7255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, f, a, n, j, o, k, q, r, b, s, t, l, g, h, u i
	var v, w, x, c, y, d i
	e = 0
	f = l0 + 52
	if l1&131 == 0 {
		d = e
		goto b
	}
	if l0 == 0 {
		d = e
		goto b
	}
	a = Fn3798(m)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if a == 0 {
		d = e
		goto b
	}
	j = 1
	if l1&128 == 0 {
		b = j
		goto d
	}
	if f != 0 {
		goto f
	}
	k = 1
g:
	if k != 0 {
		b = j
		goto d
	}
	q = Fn4565(m, f, a, 0)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = base.B2i32(q != 0)
d:
	if l1&3 == 0 {
		l = b
		goto e
	}
	if b != 0 {
		goto h
	}
	c = 0
c:
	Fn3799(m, a)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = c
b:
	return d
a:
	return 0
f:
	o = Fn9463(m, f, 17638484, 20)
	k = base.B2i32(o == 0)
	goto g
e:
	g = 0
	if l == g {
		c = g
		goto c
	}
	h = Fn3811(m, a)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		c = g
		goto c
	}
	v = m.T0[l2].(func(*base.Module, i, i) i)(m, h, l3)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3882(m, h)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = v
	goto c
h:
	s = Fn4564(m, l0, a, 0, l1&1)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = base.B2i32(s != 0)
	goto e
}
func Fn8112(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, k, l, b, n, o, q, r, s, e, t, w, f, x, y i
	var z, A, g, C, D, h, E, F, G, H, J, K, L i
	var N j
	_ = H
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	b = d + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if n == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+16))
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(b))+5)))
	if q&32 == 0 {
		goto a
	}
	r = Fn8009(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 24, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z != -1 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-12)), 0, 4)))
	h = g + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Fn8069(m, h, E|1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
a:
	return l0
c:
	return 0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	if G != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = c
	H = Fn9042(m, i(N))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9190(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, c, b, j, d, k, g, l, n, e i
	f = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	b = Fn9055(m, 40)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if b == 0 {
		e = f
		goto a
	}
	d = Fn9055(m, 4096)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	if d != 0 {
		goto c
	}
	Fn9058(m, b)
	a = m.M
	e = f
a:
	m.G0 = c + 16
	return e
b:
	return 0
c:
	g = Fn9129(m, l0, d, 4096, 0, c+12)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l
	if g != 0 {
		n = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = g
		Fn9058(m, d)
		a = m.M
		Fn9058(m, b)
		a = m.M
		e = 0
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 4294967296
	*J(p.Add(a, v(u(b))+20)) = 17592186044416
	*J(p.Add(a, v(u(b))+8)) = 0
	*I(p.Add(a, u(b))) = l0
	e = b
	goto a
}
func Fn9218(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, h, j, d, s, t, k, e, w, l, x, f, y, n, z i
	var g, A, o, q, b i
	r = m.G0
	c = r - 16
	m.G0 = c
	h = m.G1
	j = h + 32
	d = Fn9200(m, l0, c+12, j, h+36, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d != -1 {
		goto c
	}
	t = m.G1
	o = -1
	q = t + 28
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 44
	b = o
a:
	m.G0 = c + 16
	return b
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e = Fn9141(m, d, k)
	a = m.M
	if e != 0 {
		goto e
	}
	l = 0
f:
	if e != 0 {
		goto g
	}
	b = 0
	goto a
b:
	return 0
g:
	x = m.G1
	f = x + 28
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch y + -31 {
	case 0, 13:
		goto h
	default:
		b = l
		goto a
	}
e:
	w = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 4))) = e
	l = -1
	goto f
h:
	n = Fn9138(m, d, k)
	a = m.M
	if n != 0 {
		goto i
	}
	g = 0
j:
	A = *I(p.Add(a, u(f)))
	if A != 54 {
		b = g
		goto a
	}
	o = g
	q = f
	goto d
i:
	z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(z+28)), 0, 4))) = n
	g = -1
	goto j
}
func Fn9229(m *base.Module) {
	a := m.M
	var h, c, j, d, f, l, g, e, n, o, q, r, s, t, w, x i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17643160, 4)))
	if j != 0 {
		goto d
	}
	*I(p.Add(a, k[4])) = 1
	d = 3
e:
	f = Fn9125(m, d, c+8)
	a = m.M
	if f == 0 {
		goto f
	}
	if f != 8 {
		goto b
	}
d:
	m.G0 = c + 16
	return
c:
	Fn9074(m, 70)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9074(m, 71)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if l != 0 {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = Fn9055(m, g+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	o = Fn9126(m, d, e, g)
	a = m.M
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(c))+12))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 1))) = b(r)
	s = Fn9227(m, d, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	Fn9058(m, e)
	a = m.M
g:
	d = d + 1
	goto e
a:
	return
}
func Fn9478(m *base.Module, l0 int32) int32 {
	b := m.M
	var y, d, z, e, A, k, f, C, g, a, l, n, o, q, h, r i
	var s, t, j, w, x, D, c i
	if l0&3 == 0 {
		a = l0
		goto a
	}
	y = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if y != 0 {
		goto c
	}
	return l0 - l0
b:
	return c - l0
a:
	l = a + -5
	n = a + -4
d:
	o = 4
	q = l + o
	h = n + o
	r = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		l = q
		n = h
		goto d
	}
	t = q
	j = h
e:
	w = 1
	x = t + w
	D = i(*B(p.Add(b, base.MemoryEA(m, v(u(j)), 0, 1))))
	if D != 0 {
		t = x
		j = j + w
		goto e
	}
	c = x
	goto b
c:
	d = l0 + 1
	if d&3 == 0 {
		a = d
		goto a
	}
	z = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	if z == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		a = e
		goto a
	}
	A = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 1))))
	if A == 0 {
		c = e
		goto b
	}
	k = 3
	f = l0 + k
	if f&k == 0 {
		a = f
		goto a
	}
	C = i(*B(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 1))))
	if C == 0 {
		c = f
		goto b
	}
	g = l0 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	a = g
	goto a
}
func Fn9969(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, q, r, s, c, f, g, h, t, w, x, y, z, A, k, C i
	var D, l, n, E, F, d i
	var G, o j
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(e)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if q != 0 {
		goto c
	}
	d = 1
a:
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	o = 0
d:
	return o
c:
	r = m.G1
	s = *I(p.Add(a, v(u(l0))+116))
	c = e
	f = s
	g = 0
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 132, 4)))
	G = m.T0[w].(func(*base.Module, i) j)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8964, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 4)))
	if A == 3 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k+c)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))))
	if D == 0 {
		o = G
		goto d
	}
	l = 1
	n = g + l
	E = *I(p.Add(a, v(u(l0))+128))
	if u(E) <= u(n) {
		d = l
		goto a
	}
	c = c + 4
	f = k
	g = n
	goto e
b:
	F = i(*B(p.Add(a, v(u(l0))+105)))
	d = F
	goto a
f:
	return 0
	goto b
}
func Fn10042(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, h, k, l, n, o, q, r, s i
	var t, w, c j
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	e = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 1))))
	*I(p.Add(b, v(u(a))+4)) = a + 12
	if e != 1 {
		goto b
	}
	f = m.G1
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	h = *I(p.Add(b, v(u(l0))+16))
	t = Fn9826(m, g, a+4, a, h, a+11)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = t
c:
	*J(p.Add(b, v(u(l0))+8)) = c
	n = *I(p.Add(b, v(u(a))+12))
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(n)), 106, 1))))
	q = *I(p.Add(b, u(l0)))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 32, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l0, o)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = a + 16
	return
b:
	w = Fn9828(m, a, a+4, a, a, a+11)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		c = w
		goto c
	}
a:
	return
}
func Fn10149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, o, b, q, r, s, t, d, e, w, f, c, g, h i
	var x, y, z, A, B, j, C, D i
	_, _, _, _ = k, n, x, C
	k = Fn28764(m, l2, 312448, 14)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9813(m, l2, 40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if b != 0 {
		goto b
	}
	d = 1
c:
	e = *I(p.Add(a, v(u(l0))+164))
	w = *I(p.Add(a, v(u(l0))+168))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if e == f {
		goto d
	}
	c = e
	g = d
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g&1 != 0 {
		goto f
	}
	x = Fn28764(m, l2, 1553880, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 220, 4)))
	m.T0[A].(func(*base.Module, i, i, i, i))(m, h, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *I(p.Add(a, u(c)))
	if j != f {
		c = j
		g = 0
		goto e
	}
d:
	C = Fn9813(m, l2, 41)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 220, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+176))
	d = base.B2i32(t == 0)
	goto c
}
func Fn10571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, w, g, x, e, y, k, z, l, A, f, n, o, C, D, E i
	var q i
	var c, r, s, F, t j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	w = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	x = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(x)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = r
	z = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = A
	*I(p.Add(a, v(u(l))+8)) = l0
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = s
	f = 0
	*B(p.Add(a, v(u(l0))+111)) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = s
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(n)
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = f
	*I(p.Add(a, v(u(l0))+124)) = l2
	*I(p.Add(a, v(u(l0))+120)) = l1
	C = 8
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	*I(p.Add(a, u(l0))) = 9918340
	*B(p.Add(a, v(u(l0))+104)) = b(f)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	E = n | D
	*B(p.Add(a, v(u(l0))+111)) = b(E)
	F = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = F * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		q = -1
	} else {
		q = base.I32_wrap_i64(t)
	}
	*I(p.Add(a, v(u(l0))+80)) = q
	return l0
}
func Fn10978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, k, l, n, o, q, b, d, r, s, e, t, w, x, y i
	var z, g, A, h, j, C, D, E, F, G i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch f + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		b = 0
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4)))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 308, 4)))
	e = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	x = base.I32_div_u_s(l2, w)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	g = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, e, d, d+b, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+144))
	if u(g) < u(b) {
		goto g
	}
	j = b
h:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i, i, i) i)(m, h, d, j, l1+2, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return F
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	b = q
	goto a
e:
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	b = n | o<<16
	goto a
d:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	b = l
	goto a
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	b = k
	goto a
b:
	return 0
g:
	j = g
	goto h
}
func Fn11622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, q, e, r, d, s, t, w, x, f, y, z, A, g, h i
	var C, D i
	var E, F, G, k, l, n j
	_ = s
	o = m.G0
	c = o - 16
	m.G0 = c
	q = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	r = m.G0
	d = r - 16
	m.G0 = d
	if c == 0 {
	} else {
		s = Fn9092(m, 0, d)
		a = m.M
		E = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = E
		t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		w = base.I32_div_s(t, i(1000))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_s(w)
	}
	m.G0 = d + 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	G = *J(p.Add(a, u(c)))
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6328, 1))) = b(x)
	f = *I(p.Add(a, v(u(e))+1764))
	k = 1000000
	l = F + G*k
	n = base.I64_div_u_s(l, k)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i, i, j))(m, f, l1, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return 0
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if g == 0 {
	} else {
		h = base.I32_wrap_i64(l - n*1000000)
		C = *I(p.Add(a, base.MemoryEA(m, v(u((6-g)<<3)), 14720976, 4)))
		D = base.I32_rem_s(h, C)
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = h - D
	}
	m.G0 = c + 16
	return 0
}
func Fn11909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, n, g, c, h, o, j, q, r, s, t, w, x, y i
	var k, l, z, A, C, b, D, E i
	e = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if 19 < u(d) {
		b = e
		goto a
	}
	f = i(1) << (uint(d) % 32)
	if f&975328 != 0 {
		goto d
	}
	if f&535 != 0 {
		goto e
	}
	if i(1)<<(uint(d)%32)&72704 == 0 {
		b = e
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+128))
	if n == 0 {
		b = 1
		goto a
	}
	g = 0
	c = g
	h = g
f:
	o = *I(p.Add(a, v(u(l0))+116))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o+c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 1 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+c)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 98, 1))))
	if y != 12 {
		goto c
	}
	return 0
e:
	D = Fn11687(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return D ^ 1
a:
	return b
d:
	A = Fn11729(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = A ^ 1
	goto a
c:
	k = 1
	l = h + k
	z = *I(p.Add(a, v(u(l0))+128))
	if u(l) < u(z) {
		c = c + 4
		h = l
		goto f
	}
	b = k
	goto a
b:
	return 0
}
func Fn12097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, g, s, t, h, f, j, w, k, l, x, c, d, y, e, n i
	var z, A, o, q, C, D, E i
	_ = y
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1596, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = r
	g = Fn12051(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+160))
	switch t + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto c
	}
a:
	E = 1
	*B(p.Add(a, v(u(l0))+105)) = b(E)
d:
	return g
b:
	return 0
c:
	Fn12095(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
f:
	*I(p.Add(a, v(u(l0))+160)) = 4
	C = 246
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	goto c
e:
	h = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 1))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 1))))
	if u(k) < u(j) {
		goto g
	}
	l = k
h:
	x = i(*B(p.Add(a, v(u(l0))+164)))
	c = (l + x) & 255
	d = 31
	y = base.B2i32(u(c) < u(d))
	if u(c) < u(d) {
		goto i
	}
	e = d
j:
	*B(p.Add(a, v(u(l0))+104)) = b(e)
	if u(c) < u(d) {
		goto k
	}
	*I(p.Add(a, v(u(l0))+80)) = 23
	goto a
g:
	l = j
	goto h
i:
	e = c
	goto j
k:
	n = e + 17
	z = *I(p.Add(a, v(u(f))+80))
	A = i(*B(p.Add(a, v(u(f))+104)))
	o = z + e - A
	if u(n) < u(o) {
		goto l
	}
	q = o
m:
	*I(p.Add(a, v(u(l0))+80)) = q
	goto a
l:
	q = n
	goto m
}
func Fn12297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, l, s, f, t, n, w, o, x, g, c, y i
	var d, q, k, z j
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	r = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = d
	t = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if t&4096 != 0 {
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = q
	w = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x
	*I(p.Add(a, v(u(o))+8)) = l0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	g = 1
	*I(p.Add(a, v(u(l0))+136)) = g
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	*I(p.Add(a, v(u(l0))+128)) = g
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = c
	*I(p.Add(a, v(u(l0))+196)) = 9
	*B(p.Add(a, v(u(l0))+184)) = b(c)
	*I(p.Add(a, v(u(l0))+180)) = c
	*I(p.Add(a, v(u(l0))+176)) = 15060140
	*I(p.Add(a, v(u(l0))+172)) = c
	*J(p.Add(a, v(u(l0))+164)) = k
	*I(p.Add(a, u(l0))) = 9916812
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*I(p.Add(a, v(u(l0))+204)) = l0 + 208
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(y)
	*J(p.Add(a, v(u(l0))+188)) = 1
	*B(p.Add(a, v(u(l0))+200)) = b(c)
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8))) = z
	return l0
}
func Fn12995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, s, t, w, g, x, y, z, A, h, C, D, E i
	var j, F, G, k, H, e, f, l i
	var n d
	o = m.G0
	c = o - 368
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4)))
	n = m.T0[r].(func(*base.Module, i) d)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if t != 0 {
		l = 0
		goto c
	}
	w = i(*B(p.Add(a, v(u(l0))+98)))
	if w != 4 {
		goto d
	}
	g = 0
	x = Fn65639(m, n, g, 12, c+16, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
e:
	C = *I(p.Add(a, v(u(l0))+44))
	D = Fn28755(m, l1, c+16, h, 15078284, C, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		f = l1
		goto b
	}
	j = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		f = 0
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+44))
	G = i(*B(p.Add(a, v(u(l0))+40)))
	if G != 1 {
		goto f
	}
	k = 0
	*I(p.Add(a, v(u(l0))+36)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(k)
	H = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, H)
	a = m.M
f:
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = F
	f = l0 + 24
b:
	l = f
c:
	m.G0 = c + 368
	return l
a:
	return 0
d:
	z = Fn65639(m, n, 1, 22, c+16, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
	goto e
}
func Fn13120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, d, g, k, l, n, o, q, e, r, s, t, w, x, c i
	var h, y, z, A, C, D, E, F i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = f
	*I(p.Add(a, v(u(l1))+4)) = f
	j = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, u(l1))) = j
	d = *I(p.Add(a, v(u(l0))+112))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = g
	*I(p.Add(a, v(u(l1))+12)) = g
	k = *I(p.Add(a, u(d)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 308, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = q
	e = *I(p.Add(a, v(u(l0))+112))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	*I(p.Add(a, v(u(l1))+20)) = r
	s = *I(p.Add(a, u(e)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 168, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = w
	c = *I(p.Add(a, v(u(l0))+112))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	*I(p.Add(a, v(u(l1))+28)) = h
	y = *I(p.Add(a, v(u(c))+24))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1688, 1))))
	if z != 1 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+28)) = h & -2
b:
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 208, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 1))) = b(F)
		*I(p.Add(a, v(u(l1))+32)) = D
		return
	}
a:
	return
}
func Fn13176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, d, g, h, j, k, l, n, o, q, r, s, t, e, w i
	var x i
	_ = r
	f = m.G0
	c = f - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == l2 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	j = Fn9471(m, g, h)
	a = m.M
	if j != 0 {
		goto c
	}
b:
	Fn28778(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	return
c:
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	r = Fn24136(m, n, c+24, l2, o, q, d, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(t)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+12)) = l2
	*I(p.Add(a, v(u(c))+8)) = e
	w = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+4)) = w
	Fn28778(m, c+4, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto d
	}
a:
	return
}
func Fn13290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, e, n, o, f, q, g, r, h, d, s, j i
	k = m.G0
	c = k - 16
	m.G0 = c
	Fn13291(m, c+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, v(u(c))+8))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if o != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		q = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, q)
		a = m.M
	}
	g = 0
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, v(u(l0))+24)) = n
	r = 15
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	h = 15060140
	*I(p.Add(a, v(u(l0))+32)) = h
	*I(p.Add(a, v(u(l0))+80)) = e
	*I(p.Add(a, v(u(l0))+48)) = 4
	*I(p.Add(a, v(u(l0))+44)) = h
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+103)) = b(d)
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		j = d
	} else {
		j = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = j
	m.G0 = c + 16
	return
}
func Fn13309(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, b, g, h, k, l, n, c, o, q, r, s, e, t, w, x i
	var y d
	var z j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 9780968
	*I(p.Add(a, v(u(b))+8)) = 5071
	h = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, u(b))) = h
	y = Fn28920(m, g, b, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if e == 0 {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	m.G0 = b + 16
	return y
b:
	l = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if c == 0 {
		goto e
	}
	o = *I(p.Add(a, u(b)))
	m.T0[c].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return d(0)
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13310(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, b, g, h, c, k, l, n, d, o, q, r, s, e, t, w i
	var x i
	var y, z j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 9780968
	*I(p.Add(a, v(u(b))+8)) = 5071
	h = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, u(b))) = h
	c = 0
	y = Fn28919(m, g, b, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if e == 0 {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	m.G0 = b + 16
	return y
b:
	l = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if d == 0 {
		goto e
	}
	o = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return 0
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, c, o, q, r, s, d, t, w i
	var x i
	var y j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 9780968
	*I(p.Add(a, v(u(b))+8)) = 5071
	g = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, u(b))) = g
	h = Fn28921(m, f, b, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if d == 0 {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	m.G0 = b + 16
	return h
b:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if c == 0 {
		goto e
	}
	o = *I(p.Add(a, u(b)))
	m.T0[c].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13411(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, b, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var C i
	var d, D, e, f, E, c j
	g = m.G0
	b = g - 48
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if h != 0 {
		goto d
	}
	d = 0
	k = Fn13402(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = d
		goto a
	}
	n = i(*B(p.Add(a, v(u(l0))+106)))
	if n&1 == 0 {
		goto c
	}
	c = d
a:
	m.G0 = b + 48
	return c
c:
	q = i(*B(p.Add(a, v(u(l0))+98)))
	if q != 11 {
		goto e
	}
	r = Fn13070(m, l0, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		c = 0
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	w = *I(p.Add(a, v(u(b))+20))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, v(u(b))+12))
	A = *I(p.Add(a, v(u(b))+16))
	D = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))))
	e = base.I64_extend_i32_u(t<<6|w<<12|x)<<24 | base.I64_extend_i32_u((y*13+z)<<5|A)<<41 + D
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	if C != 0 {
		goto f
	}
	f = e
g:
	c = f
	goto a
d:
	o = i(*B(p.Add(a, v(u(l0))+106)))
	if o != 0 {
		c = 0
		goto a
	}
	goto c
b:
	return 0
e:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	c = E
	goto a
f:
	f = 0 - e
	goto g
}
func Fn13846(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	switch d + -1 {
	case 0:
		goto a
	case 1:
		goto b
	default:
		c = 0
	}
c:
	return c
b:
	b = 0
	*I(p.Add(a, v(u(l0))+260)) = b
	*I(p.Add(a, v(u(l0))+288)) = b
	*I(p.Add(a, v(u(l0))+220)) = b
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 480, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = j
	goto c
a:
	e = Fn14703(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
d:
	return 0
}
func Fn13851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == g {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn14701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, f, j, k, b, l, n, o, q, r, s, t, c, w, d, x i
	var y, e, g, z, A, B, C, D, E, F i
	_ = E
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 508, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = Fn14665(m, f, base.B2i32(j != 0), l2, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 620, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, b, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	c = *I(p.Add(a, v(u(l2))+4))
	w = *I(p.Add(a, v(u(l0))+280))
	d = (w<<1 + 14) & -16
	if u(t-c) < u(d) {
		goto d
	}
	*I(p.Add(a, v(u(l2))+4)) = c + d
	e = c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = e
	if e == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1676, 4)))
	A = Fn14702(m, b, g, l1, z, 2, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	x = Fn52150(m, l2, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto e
}
func Fn14703(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, j, d, k, l, n, o, q, r, s, t i
	var w i
	_, _ = g, o
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = b
	*I(p.Add(a, v(u(l0))+220)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if c == b {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	g = Fn13846(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(c))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	Fn14698(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 572, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 472, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return t
	}
a:
	return 0
}
func Fn14758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, c, e, l, n, f, o, q, r, d i
	var s, g, t j
	_ = t
	h = m.G0
	b = h - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l4
	*I(p.Add(a, v(u(b))+16)) = l3
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	c = 0
b:
	e = -1
	if c == 4 {
		d = e
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 1))))
	if l == n {
		c = c + 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+24)) = 8479
	f = 8
	o = Fn26360(m, l0, b+24, 1, f, b+f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o == 0 {
		d = e
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2152, 8)))
	g = 1
	*J(p.Add(a, v(u(l0))+2152)) = s + g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	t = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, r&63*1680, i(17712768), 8))), base.Ui64(g)))
	d = 0
a:
	m.G0 = b + 32
	return d
c:
	return 0
}
func Fn15459(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, z, e, f, o, q, g, r, s, d, t, h, w, A, x i
	var y, k, c i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+12))
	if u(l) < u(n) {
		goto b
	}
	z = i(*B(p.Add(a, u(l0))))
	e = *I(p.Add(a, v(u(l0))+8))
	f = l
	o = z
c:
	q = *I(p.Add(a, v(u(l0))+4))
	g = q * 10
	*I(p.Add(a, v(u(l0))+4)) = g
	r = o | base.B2i32(429496729 < u(q))
	s = r & 1
	*B(p.Add(a, u(l0))) = b(s)
	d = 0
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if u((t+-58)&255) < 246 {
		c = d
		goto a
	}
	h = t + -48
	w = h * g
	if h != 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = A
e:
	k = f + -1
	*I(p.Add(a, v(u(l0))+16)) = k
	*I(p.Add(a, u(e))) = y + w
	if u(n) <= u(k) {
		f = k
		o = r
		goto c
	}
b:
	c = 1
a:
	return c
d:
	if s != 0 {
		c = d
		goto a
	}
	if base.I32_wrap_i64(j(v(base.I64_extend_i32_u(h)*base.I64_extend_i32_u(g))>>32)) != 0 {
		c = d
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if u(w^-1) < u(x) {
		c = d
		goto a
	}
	y = x
	goto e
}
func Fn15518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, e, l, c, n, g, o, h, q, r, f, s, t, w i
	var x, y, z, A i
	_ = n
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	if l1 == 0 {
		goto c
	}
	if d != l0+3384 {
		goto a
	}
c:
	e = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17821796, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, 0, 17821807, 1))))
	n = base.B2i32(c < e)
	if c < e {
		goto d
	}
	g = 17821796
e:
	o = *I(p.Add(a, k[6]))
	if c < e {
		goto f
	}
	h = c
g:
	Fn15659(m, b+14, d, g, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	if r != 0 {
		goto h
	}
	f = Fn9646(m, b, 9359917)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 824, 4)))
	w = i(u(t)>>15) & 1
	base.AtomicStore32_8(m, l0, i(9082), w)
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < x {
		goto a
	}
	y = *I(p.Add(a, u(f)))
	z = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
a:
	m.G0 = b + 16
	return
d:
	g = l
	goto e
f:
	h = o
	goto g
b:
	return
h:
	A = 1
	base.AtomicStore32_8(m, l0, i(9082), A)
	goto a
}
func Fn15886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, b, k, l, e, n, o, q, r, s, t, w, x, g, y i
	var d, z, f, A, C, D, E, F, G, H, J, K, L, N, O, P i
	var Q, R, T, U, V, W, X i
	var Y, Z j
	_ = z
	h = m.G0
	c = h - 48
	m.G0 = c
	b = Fn15511(m, c+12, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn15515(m, c, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = Fn15858(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
d:
	if e == 0 {
		goto e
	}
	g = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15940(m, d+4, l0, e)
	a = m.M
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = g
	if f == g {
		goto f
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if A != 1 {
		goto g
	}
	Fn15922(m, f+8)
	a = m.M
g:
	Fn9058(m, f)
	a = m.M
f:
	m.G0 = d + 16
e:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < O {
		goto h
	}
	P = *I(p.Add(a, v(u(b))+24))
	Q = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, P, Q&2147483647)
	a = m.M
h:
	R = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < R {
		goto i
	}
	T = *I(p.Add(a, v(u(b))+12))
	U = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, T, U&2147483647)
	a = m.M
i:
	V = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
j:
	m.G0 = c + 48
	return
a:
	C = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < D {
		goto k
	}
	E = *I(p.Add(a, v(u(b))+24))
	F = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, E, F&2147483647)
	a = m.M
k:
	G = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < G {
		goto l
	}
	H = *I(p.Add(a, v(u(b))+12))
	J = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, H, J&2147483647)
	a = m.M
l:
	K = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < K {
		goto m
	}
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
b:
	return
c:
	o = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto n
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn15906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, d, o, q, e, b, c, g, r, s, h, j, t, k i
	var w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	if -1 < n {
		goto b
	}
	f = l
c:
	if u(l1) <= u(f) {
		goto a
	}
	d = Fn52206(m, l1*36, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	f = 10
	goto c
e:
	q = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		k = e
		goto h
	}
	c = 0
	g = b
i:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto j
	}
	h = l0 + 8
k:
	base.MemoryCopy(m, d+c, h+c, i(36))
	j = g + -1
	if j != 0 {
		c = c + 36
		g = j
		goto i
	}
	t = *I(p.Add(a, v(u(l0))+4))
	k = t
h:
	if -1 < k {
		goto l
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = q
	goto g
j:
	h = r
	goto k
}
func Fn15909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, d, o, q, e, b, c, g, r, s, h, j, t, k i
	var w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	if -1 < n {
		goto b
	}
	f = l
c:
	if u(l1) <= u(f) {
		goto a
	}
	d = Fn52206(m, l1*60, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	f = 10
	goto c
e:
	q = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		k = e
		goto h
	}
	c = 0
	g = b
i:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto j
	}
	h = l0 + 8
k:
	base.MemoryCopy(m, d+c, h+c, i(60))
	j = g + -1
	if j != 0 {
		c = c + 60
		g = j
		goto i
	}
	t = *I(p.Add(a, v(u(l0))+4))
	k = t
h:
	if -1 < k {
		goto l
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = q
	goto g
j:
	h = r
	goto k
}
func Fn16010(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, g, q, r, s, t, w, d, x, h, y, e, l, n, z i
	var A i
	var C, f, D, E, F j
	o = m.G0
	c = o - 16
	m.G0 = c
	g = Fn9012(m, 28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901676, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = r
	s = Fn16011(m, g, 10, c+15, c+14, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, k[7])) = s
	d = Fn9012(m, 12)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		h = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = h
		*I(p.Add(a, k[8])) = d
		*I(p.Add(a, k[9])) = l0
		*I(p.Add(a, v(u(d))+4)) = d
		*I(p.Add(a, u(d))) = d
		*I(p.Add(a, k[10])) = h
		y = m.G0
		e = y - 32
		l = e + 16
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = f
		n = e + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = f
		D = *J(p.Add(a, v(u(e))+8))
		*J(p.Add(a, base.MemoryEA(m, 17822468, 0, 8))) = D
		E = *J(p.Add(a, u(l)))
		*J(p.Add(a, base.MemoryEA(m, 17822476, 0, 8))) = E
		F = *J(p.Add(a, u(n)))
		*J(p.Add(a, base.MemoryEA(m, 17822484, 0, 8))) = F
		z = 0
		A = 1
		*B(p.Add(a, k[11])) = b(A)
		m.G0 = c + 16
		return z
	}
a:
	return 0
b:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, g, 28)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
}
func Fn16381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, e, q, r, s, f, g, c, t, w, h, x, y i
	var z, A, C, d i
	var k j
	_, _ = t, y
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	e = m.T0[o].(func(*base.Module, i, i) i)(m, l2, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		d = 1
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	*I(p.Add(a, u(b))) = l1
	Fn16382(m, b+8, r, b, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	d = C ^ 1
b:
	m.G0 = b + 16
	return d & 1
a:
	return 0
c:
	f = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	if f != 0 {
		m.ExcPending = 1
		goto a
	}
	g = i(k)
	m.G0 = b
	c = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9975800
	*I(p.Add(a, u(c))) = 0
	t = Fn9026(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if x != h {
		goto d
	}
	y = Fn9042(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = h
	goto b
d:
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
}
func Fn16383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn16589(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, g, h, k, c, l, d i
	var n, o, f, q, r, s, e, t j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = b + 1
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	n = base.I64_extend_i32_u(h)
	if h < 0 {
		goto b
	}
	d = g
	e = n & 255
a:
	t = Fn16590(m, d, base.I32_wrap_i64(e))
	a = m.M
	return t
b:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	o = base.I64_extend_i32_u(k)&255<<7 | n&127
	if -1 < k {
		goto c
	}
	c = b + 3
	f = 14
	q = o
d:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	r = (base.I64_extend_i32_u(l)&255+-1)<<(uint(f)%64) + q
	if 0 <= l {
		d = c
		e = r
		goto a
	}
	s = f + 7
	if s != 70 {
		c = c + 1
		f = s
		q = r
		goto d
	}
	d = 0
	e = 0
	goto a
c:
	d = b + 2
	e = o
	goto a
}
func Fn16836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, n, c, o, d, q, r, s, t, w, b, x, y, z, A i
	var B, C, h, D, E, e, F, G, k, l i
	var H j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 4)))
	if f == 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+620))
	n = *I(p.Add(a, v(u(l0))+612))
	c = g
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 188, 4)))
	H = m.T0[r].(func(*base.Module, i) j)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	t = *I(p.Add(a, u(d)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 176, 4)))
	b = m.T0[w].(func(*base.Module, i) i)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 356, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 56, 4)))
	h = y - (A + C)
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	e = m.T0[E].(func(*base.Module, i, i, i) i)(m, b, l1+h, l2+h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	if G == 2 {
		goto e
	}
	k = 0 - e
f:
	return k
c:
	return 1
b:
	l = c + 64
	if u(l) < u(g+f<<6) {
		c = l
		goto d
	}
	goto c
a:
	return 0
e:
	k = e
	goto f
}
func Fn16965(m *base.Module, l0 int32) {
	a := m.M
	var j, c, k, e, l, n, g, h, o, q, r, s, t, w, f, x i
	var y, z, d, A, C, D, E, F i
	_ = r
	j = m.G0
	c = j - 32
	m.G0 = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(k)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn15689(m, e+8, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, v(u(e))+12)) = g
	*I(p.Add(a, v(u(e))+8)) = e + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = g
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(h)
	*B(p.Add(a, v(u(c))+4)) = b(h)
	o = *I(p.Add(a, v(u(l0))+256))
	*I(p.Add(a, u(c))) = o
	q = *I(p.Add(a, v(u(l0))+252))
	r = Fn28887(m, q, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(c))+24)))
	if t != 1 {
		goto b
	}
	w = i(*B(p.Add(a, v(u(c))+4)))
	if w&1 != 0 {
		goto b
	}
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i))(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if d == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn16963(m, A)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn16963(m, C)
	a = m.M
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < D {
		goto d
	}
	E = *I(p.Add(a, v(u(d))+16))
	F = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, E, F&2147483647)
	a = m.M
d:
	Fn9018(m, d, 32)
	a = m.M
c:
	*I(p.Add(a, v(u(l0))+280)) = l0 + 284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 8))) = 0
	m.G0 = c + 32
	return
a:
	return
}
func Fn17415(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, d, h, n, o, q, e, j, f, k, r, s, t, w, x i
	var y, l, z i
	_ = w
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	*I(p.Add(a, v(u(l0))+252)) = g
	if c == g {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	if d == h {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	e = *I(p.Add(a, v(u(l0))+248))
	j = 0
	*I(p.Add(a, v(u(l0))+248)) = j
	if e == j {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	k = 0
	*I(p.Add(a, v(u(e))+24)) = k
	if f == k {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	m.T0[s].(func(*base.Module, i))(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	w = Fn17281(m, l0+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 9948048
	y = i(*B(p.Add(a, v(u(l0))+40)))
	if y != 1 {
		goto d
	}
	l = 0
	*I(p.Add(a, v(u(l0))+36)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	z = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, z)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
d:
	return l0
a:
	return 0
}
func Fn17423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c, o, q, r, s, t i
	var w, x, y, z, A, C, D, E, F, G, J, K i
	_, _, _, _ = d, k, s, J
	d = Fn28764(m, l2, 1475978, 11)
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
	k = Fn28764(m, l2, 1553880, 2)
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
	s = Fn28764(m, l2, 1520081, 11)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	Fn17397(m, w, l0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*H(p.Add(a, v(u(l0))+244)))
	z = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn28252(m, l1, l2, l3, 1, y, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*H(p.Add(a, v(u(l0))+246)))
	E = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	Fn28252(m, l1, l2, l3, 0, D, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	J = Fn9813(m, l2, 41)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return
	}
a:
	return
}
func Fn17577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, c, h, b, n, o, q, k, r, s, d, t, w, x, y, z i
	var A, B, C, D, E, e, F i
	var G, H, f, g j
	_, _ = z, D
	l = m.G0
	c = l - 272
	m.G0 = c
	h = 0
	b = Fn17578(m, c+208, h, 1024, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn17579(m, l2, l3, l4, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = 1
	if o != 0 {
		e = k
		goto c
	}
	r = Fn17580(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = k
		goto c
	}
	d = Fn17581(m, c+8, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn17582(m, d, l0, l1, l4, l5, l6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	D = Fn17294(m, d+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = w
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if F == 0 {
		goto e
	}
	g = 0
	*J(p.Add(a, u(b))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
e:
	Fn17598(m, b)
	a = m.M
	Fn17563(m, b+32)
	a = m.M
	m.G0 = c + 272
	return e
a:
	B = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if C == 0 {
		goto f
	}
	f = 0
	*J(p.Add(a, u(b))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
f:
	Fn17598(m, b)
	a = m.M
	Fn17563(m, b+32)
	a = m.M
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
b:
	return 0
d:
	y = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn17294(m, d+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn17966(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var l, a, n, c, d, e, f, g, o, q, r, s, t, w i
	var k, x j
	_, _ = r, t
	l = m.G0
	a = l - 32
	m.G0 = a
	k = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = k
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = k
	*J(p.Add(b, v(u(a))+8)) = l1
	n = 150
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(n)
	if l3 != 0 {
		goto b
	}
	c = 2
c:
	if l1 < 0 {
		goto d
	}
	if v(l1) < 4294967296 {
		goto e
	}
	d = 406
f:
	if v(l1) < 2147483648 {
		goto g
	}
	e = d
h:
	f = e
i:
	*H(p.Add(b, v(u(a))+30)) = h(f)
j:
	if l3 != 0 {
		goto k
	}
	g = 0
l:
	Fn17963(m, l0, c, a+8, l2, g)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto m
	}
	t = Fn17561(m, a+8)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	c = 3
	goto c
d:
	if v(l1) < 18446744071562067968 {
		goto j
	}
	f = 182
	goto i
e:
	d = 470
	goto f
g:
	e = 502
	goto h
m:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
k:
	g = 10001
	goto l
}
func Fn17969(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var l, a, n, c, d, e, f, g, o, q, r, s, t, w i
	var k, x j
	_, _ = r, t
	l = m.G0
	a = l - 32
	m.G0 = a
	k = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = k
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = k
	*J(p.Add(b, v(u(a))+8)) = l1
	n = 150
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(n)
	if l3 != 0 {
		goto b
	}
	c = 4
c:
	if l1 < 0 {
		goto d
	}
	if v(l1) < 4294967296 {
		goto e
	}
	d = 406
f:
	if v(l1) < 2147483648 {
		goto g
	}
	e = d
h:
	f = e
i:
	*H(p.Add(b, v(u(a))+30)) = h(f)
j:
	if l3 != 0 {
		goto k
	}
	g = 0
l:
	Fn17963(m, l0, c, a+8, l2, g)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto m
	}
	t = Fn17561(m, a+8)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	c = 5
	goto c
d:
	if v(l1) < 18446744071562067968 {
		goto j
	}
	f = 182
	goto i
e:
	d = 470
	goto f
g:
	e = 502
	goto h
m:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
k:
	g = 10002
	goto l
}
func Fn18658(m *base.Module, l0 int32) int64 {
	b := m.M
	var a, g, h, c, k, d i
	var l, n, f, o, q, r, e, s j
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	l = base.I64_extend_i32_u(g)
	if g < 0 {
		goto b
	}
	d = a + 1
	e = l & 255
a:
	s = Fn16590(m, d, base.I32_wrap_i64(e))
	b = m.M
	return s
b:
	h = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	n = base.I64_extend_i32_u(h)&255<<7 | l&127
	if -1 < h {
		goto c
	}
	c = a + 3
	f = 14
	o = n
d:
	k = i(*S(p.Add(b, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	q = (base.I64_extend_i32_u(k)&255+-1)<<(uint(f)%64) + o
	if 0 <= k {
		d = c
		e = q
		goto a
	}
	r = f + 7
	if r != 70 {
		c = c + 1
		f = r
		o = q
		goto d
	}
	d = 0
	e = 0
	goto a
c:
	d = a + 2
	e = n
	goto a
}
func Fn19044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int64) int32 {
	a := m.M
	var l, n, o, q j
	var d, r, e, f, b, s, g, t, c, h, w, k i
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l
	d = 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = r
	e = 8
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = n
	f = 20
	b = f
	for {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = s
		g = b + 4
		if g != 56 {
			b = g
			continue
		}
		break
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l0 + f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = q
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 4))) = t
	c = 20
	for {
		h = 56
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+c+h)), 0, 4))) = w
		k = c + 4
		if k != h {
			c = k
			continue
		}
		break
		break
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = l4
	*D(p.Add(a, v(u(l0))+112)) = l3
	*I(p.Add(a, v(u(l0))+72)) = l0 + 76
	return l0
}
func Fn19327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, d, o, q, e, b, c, g, r, s, h, j, t, k i
	var w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	if -1 < n {
		goto b
	}
	f = l
c:
	if u(l1) <= u(f) {
		goto a
	}
	d = Fn52206(m, l1*40, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	f = 4
	goto c
e:
	q = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		k = e
		goto h
	}
	c = 0
	g = b
i:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto j
	}
	h = l0 + 8
k:
	base.MemoryCopy(m, d+c, h+c, i(40))
	j = g + -1
	if j != 0 {
		c = c + 40
		g = j
		goto i
	}
	t = *I(p.Add(a, v(u(l0))+4))
	k = t
h:
	if -1 < k {
		goto l
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = q
	goto g
j:
	h = r
	goto k
}
func Fn19440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, o, q, h, r, s, e, t, d, w, f, x, g i
	var k j
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o != q {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	h = 0
	Fn52178(m, 1582, h, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = h
b:
	m.G0 = c + 32
	return g
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		g = e
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	d = Fn11999(m, e, c+16, l3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10053140
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(f)
		*I(p.Add(a, v(u(d))+172)) = f
		*I(p.Add(a, v(u(d))+164)) = f
		*I(p.Add(a, v(u(d))+160)) = 9359917
		x = *I(p.Add(a, v(u(d))+44))
		*I(p.Add(a, v(u(d))+168)) = x
		g = e
		goto b
	}
a:
	return 0
}
func Fn19785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, l, n, o, g, q, r, e, s, d, t, w, x, f i
	var h j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if (n-o)&-2 == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l
	g = 0
	Fn52178(m, 1582, g, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	return f
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, r, 9685386)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	d = Fn11999(m, e, c+16, l3)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		w = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(w)
		x = 5
		*B(p.Add(a, v(u(d))+98)) = b(x)
		*I(p.Add(a, v(u(d))+80)) = 23
		*J(p.Add(a, v(u(d))+48)) = 4294967301
		*I(p.Add(a, v(u(d))+44)) = 15078284
		*I(p.Add(a, u(d))) = 10880656
		f = e
		goto b
	}
a:
	return 0
}
func Fn19795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, l, n, o, g, q, r, e, s, d, t, w, x, f i
	var h j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if (n-o)&-2 == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l
	g = 0
	Fn52178(m, 1582, g, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	return f
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, r, 9685386)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	d = Fn11999(m, e, c+16, l3)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		w = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(w)
		x = 5
		*B(p.Add(a, v(u(d))+98)) = b(x)
		*I(p.Add(a, v(u(d))+80)) = 23
		*J(p.Add(a, v(u(d))+48)) = 4294967301
		*I(p.Add(a, v(u(d))+44)) = 15078284
		*I(p.Add(a, u(d))) = 10879084
		f = e
		goto b
	}
a:
	return 0
}
func Fn19823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, l, n, o, g, q, r, e, s, d, t, w, x, f i
	var h j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if (n-o)&-2 == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l
	g = 0
	Fn52178(m, 1582, g, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	return f
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, r, 9685386)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	d = Fn11999(m, e, c+16, l3)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		w = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(w)
		x = 5
		*B(p.Add(a, v(u(d))+98)) = b(x)
		*I(p.Add(a, v(u(d))+80)) = 23
		*J(p.Add(a, v(u(d))+48)) = 4294967301
		*I(p.Add(a, v(u(d))+44)) = 15078284
		*I(p.Add(a, u(d))) = 10879868
		f = e
		goto b
	}
a:
	return 0
}
func Fn20308(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, b, l, e, n, o, q, r, d, s, t, c, w, x i
	var y, f, g, h j
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 732, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, e, b+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+8))
	c = *I(p.Add(a, v(u(b))+4))
	if t-c != 12 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = base.I64_extend_i32_u(w + 1)
c:
	*I(p.Add(a, v(u(b))+8)) = c
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, c, x-c)
	a = m.M
	h = g
d:
	m.G0 = b + 16
	return h
a:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, d, s-d)
	a = m.M
e:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	f = 0
	if c == 0 {
		h = f
		goto d
	}
	g = f
	goto c
}
func Fn20766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, k, l, c, d, n, o, q, e, f, g, r, s, t, w i
	var x, y j
	_, _ = o, r
	h = l5
	k = l6
	l = m.G0
	c = l - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = 10222796
	base.MemoryCopy(m, l0+8, l4, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = 0
	*J(p.Add(a, v(u(l0))+60)) = 0
	*I(p.Add(a, v(u(l0))+56)) = l1
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 81, 1))) = b(k)
	*B(p.Add(a, v(u(l0))+80)) = b(h)
	d = l0 + 56
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	o = Fn20771(m, d, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = l7
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	if g == 0 {
		goto c
	}
	r = Fn20772(m, d, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = f
	goto b
c:
	m.G0 = c + 16
	return l0
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if w == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+64)) = 0
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn20835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var d i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if h == 0 {
		goto d
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	*J(p.Add(a, u(b))) = e
	k = Fn25571(m, c, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch n + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	d = l0 + 36
g:
	m.G0 = b + 16
	return d
b:
	d = 0
	goto g
a:
	return 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	w = *I(p.Add(a, v(u(l0))+32))
	x = Fn26960(m, l0+4, l1, 16, 10817684, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	goto c
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	q = *I(p.Add(a, v(u(l0))+32))
	r = Fn26960(m, l0+4, l1, 16, 10817676, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var d i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if h == 0 {
		goto d
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	*J(p.Add(a, u(b))) = e
	k = Fn25571(m, c, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch n + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	d = l0 + 36
g:
	m.G0 = b + 16
	return d
b:
	d = 0
	goto g
a:
	return 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	w = *I(p.Add(a, v(u(l0))+32))
	x = Fn26960(m, l0+4, l1, 15, 10817700, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	goto c
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	q = *I(p.Add(a, v(u(l0))+32))
	r = Fn26960(m, l0+4, l1, 15, 10817692, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, f, n, o, q, r, s, t, j, k, d, w, g, x, y i
	var z, c, h i
	e = 0
	l = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 45
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1029, 1))) = b(n)
	o = *I(p.Add(a, v(u(f))+76))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	r = Fn25499(m, o, l1, q, 1, e, 3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		h = e
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+1024))
	j = 24
	k = l0 + j
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 1048, 4))) = k
	d = *I(p.Add(a, v(u(l1))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	if u(w-g) < u(j) {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = g + 24
	c = g
d:
	if c == 0 {
		h = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = k
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 281474976710656
	*I(p.Add(a, u(c))) = 10280708
	h = c
b:
	return h
a:
	return 0
c:
	x = Fn52150(m, d, 24)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21486(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, o, c, q, r, s, t, d, w i
	var x, y i
	var z j
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 10230272
	*I(p.Add(a, v(u(b))+8)) = 12615
	*I(p.Add(a, u(b))) = l0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	h = *I(p.Add(a, v(u(l0))+20))
	k = Fn21488(m, g, h, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(b))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if d == 0 {
		goto c
	}
	w = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
c:
	m.G0 = b + 16
	return k
b:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if c == 0 {
		goto e
	}
	q = *I(p.Add(a, u(b)))
	m.T0[c].(func(*base.Module, i))(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return 0
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d, k, x, y, z, c, A, f, C, l, D, g, E, n, F i
	var o, G, q, r, K, L, s i
	var N, e, t j
	_, _ = y, K
	w = m.G0
	d = w - 16
	m.G0 = d
	k = 1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if x != k {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	y = Fn12334(m, l0, d+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	s = 0
d:
	m.G0 = d + 16
	return s
b:
	c = Fn9798(m, 128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		s = k
		goto d
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	f = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	C = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(c))+44)) = l
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	D = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(D)
	*H(p.Add(a, v(u(c))+96)) = h(f)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	E = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if E&4096 != 0 {
		goto e
	}
	n = 3
f:
	*I(p.Add(a, v(u(c))+52)) = n
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = t
	F = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = G
	*I(p.Add(a, v(u(o))+8)) = c
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = N
	*I(p.Add(a, u(c))) = 9948728
	q = 1
	*B(p.Add(a, v(u(c))+107)) = b(q)
	r = 8
	*B(p.Add(a, v(u(c))+98)) = b(r)
	*B(p.Add(a, v(u(c))+103)) = b(q)
	*I(p.Add(a, v(u(c))+80)) = 21
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	K = Fn12334(m, l0, d+r)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto c
	}
a:
	return 0
e:
	n = g
	goto f
}
func Fn21741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, j, c, k, d, l, n, o, b, q, r, s, e i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g != l1 {
		e = 1
		goto a
	}
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(k-d) < 8 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
c:
	if b != 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 0
	return 1
a:
	return e
b:
	l = Fn52150(m, c, 8)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = s + 1
	e = 0
	goto a
}
func Fn22981(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, l, d, n, o, q, r, s, t, w, x, y i
	var z, e, A i
	var B, C j
	_, _ = o, A
	f = m.G0
	b = f - 16
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	c = l0
c:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = Fn9782(m, b+4, h, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn22948(m, g, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < x {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, y, z&2147483647)
	a = m.M
e:
	e = *I(p.Add(a, v(u(c))+4))
	if e != 0 {
		c = e
		goto c
	}
b:
	A = 0
	C = *J(p.Add(a, base.MemoryEA(m, 0, 17902160, 8)))
	*J(p.Add(a, k[12])) = C + 1
	m.G0 = b + 16
	return
d:
	r = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, w&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn22983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, h, f, y, z, g, d, e, k, c, A, B, l, b, C i
	var n, D, E, F, o, q, r, s, G, t, H i
	var K j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	x = *I(p.Add(a, v(u(l0))+4))
	if -1 < x {
		goto c
	}
	h = w
d:
	if u(l1) <= u(h) {
		goto b
	}
	f = Fn52206(m, l1*408, 16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
	return 1
b:
	return 0
c:
	h = 200
	goto d
f:
	z = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+4))
	if g < 0 {
		goto g
	}
	d = g
h:
	if d == 0 {
		t = g
		goto i
	}
	e = 0
	k = d
j:
	c = f + e
	A = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, v(u(l0))+4))
	if B < 0 {
		goto k
	}
	l = l0 + 8
l:
	b = l + e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	n = 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 4))) = D
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = K
	E = *I(p.Add(a, u(b)))
	switch E {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
a:
	s = k + -1
	if s != 0 {
		e = e + 408
		k = s
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+4))
	t = G
i:
	if -1 < t {
		goto q
	}
	H = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, H)
	a = m.M
q:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	goto b
e:
	return 0
g:
	d = z
	goto h
k:
	l = A
	goto l
p:
	r = 16
	base.MemoryCopy(m, c+r, b+r, i(392))
	goto a
o:
	q = 16
	base.MemoryCopy(m, c+q, b+q, i(200))
	goto a
n:
	o = 16
	base.MemoryCopy(m, c+o, b+o, i(228))
	goto a
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = F
	goto a
}
func Fn23160(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	_, _ = d, f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = 10274716
	*I(p.Add(a, u(l0))) = 10274676
	*I(p.Add(a, v(u(l0))+12)) = 10275044
	*I(p.Add(a, v(u(l0))+8)) = 10274696
	b = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < b {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+44))
	Fn9058(m, c)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+12)) = 9686480
	d = Fn8423(m, l0+16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = Fn8075(m, l0+64)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return l0
	}
b:
	return 0
}
func Fn23224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, b, n, o, f, q, r, s, t, g, w, x, y, z, A i
	var d, B, h, C, D, c i
	var E, F j
	_, _ = C, D
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 8)))
	*J(p.Add(a, u(b))) = F
	n = *I(p.Add(a, v(u(l0))+216))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == 1 {
		c = e
		goto a
	}
	f = 0
	q = *I(p.Add(a, v(u(l0))+252))
	r = Fn15644(m, l0+376, l1, b+8, b, q, l2, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto d
	}
	t = *I(p.Add(a, u(l2)))
	if t == 0 {
		c = f
		goto a
	}
	g = 0
	w = *I(p.Add(a, v(u(l0))+252))
	x = *I(p.Add(a, v(u(l0))+260))
	y = *I(p.Add(a, u(l0)))
	z = Fn15145(m, l1, 262144, w, x, base.B2i32(y == 2), g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		c = g
		goto a
	}
	d = *I(p.Add(a, u(l2)))
	if d == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	if d == B {
		goto c
	}
	h = l1 + 3240
	C = Fn9546(m, h)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[13]))) = d
	D = Fn9550(m, h)
	a = m.M
c:
	*I(p.Add(a, u(l2))) = 0
d:
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn23298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, e, q, r, d, s, t, w, x, h, f, y, z i
	var A, C, j, D, g, E, k, F, G i
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(l)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1352, 4)))
	if u(n) <= u(c) {
		f = c
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+1348))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o+c<<2)), 0, 4)))
	if e == 0 {
		f = c
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	d = m.T0[r].(func(*base.Module, i, i, i) i)(m, e, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = d
	t = *I(p.Add(a, v(u(l1))+1352))
	if u(t) <= u(d) {
		h = 0
		goto d
	}
	w = *I(p.Add(a, v(u(l1))+1348))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+d<<2)), 0, 4)))
	h = x
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = h
	f = d
b:
	Fn23242(m, l1, f, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A != 1 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+40))
	j = C + 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if u(D) < u(j) {
		goto c
	}
	g = j
e:
	Fn23242(m, l1, g, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = g + 1
	F = *I(p.Add(a, v(u(l0))+52))
	if u(k) <= u(F) {
		g = k
		goto e
	}
c:
	G = *I(p.Add(a, v(u(l0))+28))
	return G + 1
a:
	return 0
}
func Fn23429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	var c, d i
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = c
	*J(p.Add(a, v(u(l0))+100)) = b
	*I(p.Add(a, v(u(l0))+92)) = c
	*J(p.Add(a, v(u(l0))+84)) = b
	*I(p.Add(a, v(u(l0))+76)) = c
	*J(p.Add(a, v(u(l0))+68)) = b
	*I(p.Add(a, v(u(l0))+60)) = c
	*J(p.Add(a, v(u(l0))+52)) = b
	*I(p.Add(a, v(u(l0))+44)) = c
	*J(p.Add(a, v(u(l0))+36)) = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = d
	*I(p.Add(a, v(u(l0))+96)) = d
	*I(p.Add(a, v(u(l0))+80)) = d
	*I(p.Add(a, v(u(l0))+64)) = d
	*I(p.Add(a, v(u(l0))+48)) = d
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+120)) = c
	*I(p.Add(a, v(u(l0))+28)) = c
	*J(p.Add(a, v(u(l0))+16)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = b
	*I(p.Add(a, v(u(l0))+116)) = l0 + 112
	*I(p.Add(a, v(u(l0))+112)) = 14814388
	return l0
}
func Fn23471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, h, j, e, c, k, l, n, o, q, r, s, t, w, x, f i
	var y, z, d, A, B, C, D, g, E, F, G, H i
	_ = G
	b = Fn23119(m, l1, l2, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	e = l3 << 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j+e)), 0, 4)))
	if c == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 84, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 84, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if n != s {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+192))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+l3<<2)), 0, 4)))
	d = x
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 668, 4)))
	m.T0[B].(func(*base.Module, i, i))(m, d, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+192))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D+l3<<2)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 672, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	return base.B2i32(b == 0)
a:
	return 0
b:
	f = Fn23470(m, b, l1, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+192))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 4))) = f
	d = f
	goto d
}
func Fn23516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, f, j, k, h, b i
	var c, e, l, n, o, q d
	g = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = f + 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(k) < u(j) {
		b = g
	} else {
		c = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		*I(p.Add(a, u(l2))) = f + 8
		e = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
		*I(p.Add(a, u(l2))) = j
		if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
			b = g
		} else {
			if 9218868437227405312 <= base.I64_reinterpret_f64(e)&9223372036854775807 {
				b = g
			} else {
				l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				if base.F64_lt(c, l) == 0 {
				} else {
					*D(p.Add(a, u(l1))) = c
				}
				n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
				if base.F64_gt(c, n) == 0 {
				} else {
					*D(p.Add(a, v(u(l1))+16)) = c
				}
				o = *D(p.Add(a, v(u(l1))+8))
				if base.F64_lt(e, o) == 0 {
				} else {
					*D(p.Add(a, v(u(l1))+8)) = e
				}
				h = 0
				q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
				if base.F64_gt(e, q) == h {
					b = h
				} else {
					*D(p.Add(a, v(u(l1))+24)) = e
					b = h
				}
			}
		}
	}
	return b
}
func Fn23890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, c, h, j, o, e, f, g, k, l, q, r, s, t i
	_ = s
	n = m.G0
	d = n - 400
	m.G0 = d
	c = 0
a:
	h = d + c
	if c == 192 {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(j)
	if j != 0 {
		c = c + 1
		goto a
	}
c:
	e = 0
	f = c + 3
d:
	g = d + f
	if e == 192 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+-2)), 0, 1))) = b(k)
	l = 1
	if k != 0 {
		e = e + l
		f = f + l
		goto d
	}
f:
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g+-1)), 0, 1))) = b(r)
	s = Fn9782(m, l0, d, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	m.G0 = d + 400
	return
b:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(o)
	goto c
e:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+-2)), 0, 1))) = b(q)
	goto f
g:
	return
}
func Fn24067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, d, o, q, e, b, c, g, r, s, h, j, t, k i
	var w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	if -1 < n {
		goto b
	}
	f = l
c:
	if u(l1) <= u(f) {
		goto a
	}
	d = Fn52206(m, l1*36, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	f = 15
	goto c
e:
	q = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		k = e
		goto h
	}
	c = 0
	g = b
i:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto j
	}
	h = l0 + 8
k:
	base.MemoryCopy(m, d+c, h+c, i(36))
	j = g + -1
	if j != 0 {
		c = c + 36
		g = j
		goto i
	}
	t = *I(p.Add(a, v(u(l0))+4))
	k = t
h:
	if -1 < k {
		goto l
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = q
	goto g
j:
	h = r
	goto k
}
func Fn24074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, f, c, k, l, n, o, q, r, s, t, w, x, y i
	var g, e i
	var z j
	h = m.G0
	b = h - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4320, 4)))
	if d == 0 {
		e = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 632, 4)))
	if f == 0 {
		e = d
		goto a
	}
	c = Fn9646(m, b+12, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn61392(m, b+24, 6, c, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto d
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if y < f {
		goto e
	}
	g = x
f:
	e = g
a:
	m.G0 = b + 32
	return e
c:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < o {
		goto g
	}
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
b:
	return 0
e:
	g = d
	goto f
}
func Fn24148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == g {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn24183(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn24242(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn24328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, d, k, e j
	var w, l, f, x, y, g, z, n, o, q, c, r i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	w = 12
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = f
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	x = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(x)
	y = 256
	*H(p.Add(a, v(u(l0))+96)) = h(y)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = d
	z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if z&4096 != 0 {
		n = g
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = e
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	q = 2
	*I(p.Add(a, v(u(l0))+128)) = q
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 205, 1))) = b(base.B2i32(l4 != q))
	*B(p.Add(a, v(u(l0))+204)) = b(base.B2i32(l4 != 3))
	*I(p.Add(a, v(u(l0))+200)) = l4
	*B(p.Add(a, v(u(l0))+196)) = b(c)
	*I(p.Add(a, v(u(l0))+192)) = c
	r = 15060140
	*I(p.Add(a, v(u(l0))+188)) = r
	*J(p.Add(a, v(u(l0))+180)) = e
	*B(p.Add(a, v(u(l0))+176)) = b(c)
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = r
	*J(p.Add(a, v(u(l0))+160)) = e
	*I(p.Add(a, u(l0))) = 10061672
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = e
	return l0
}
func Fn24831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, n, z, c, A, e, o, B, C, q, r, D, d, E, s i
	var f, F, G, g, t, K, L, k, w, x i
	var l j
	_ = A
	y = m.G0
	b = y - 32
	m.G0 = b
	n = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	A = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	e = l1
c:
	if e != 0 {
		goto d
	}
	o = 10036784
e:
	*I(p.Add(a, u(n))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	B = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(B)
	C = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		goto f
	}
	q = c
g:
	*J(p.Add(a, u(b))) = base.I64_extend_i32_u(q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	D = *I(p.Add(a, u(l0)))
	if D == 0 {
		g = r
		goto a
	}
	d = r
h:
	E = Fn17640(m, b, d)
	a = m.M
	if E != 0 {
		g = d
		goto a
	}
	s = 48
	f = d + s
	F = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, u(l0)))
	if f != F+G*s {
		d = f
		goto h
	}
	g = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = g
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	K = *I(p.Add(a, v(u(l0))+16))
	L = *I(p.Add(a, u(l0)))
	if t == K+L*48 {
		goto i
	}
	x = t + 24
j:
	m.G0 = b + 32
	return x
b:
	e = z
	goto c
d:
	o = e
	goto e
f:
	q = C
	goto g
i:
	k = m.G1
	w = k + 400
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(k+416)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(k+408)), 0, 8))) = l
	x = w
	goto j
}
func Fn24890(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var l, a, n, c, d, e, f, g, o, q, r, s, t, w i
	var k, x j
	_, _ = r, t
	l = m.G0
	a = l - 32
	m.G0 = a
	k = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = k
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = k
	*J(p.Add(b, v(u(a))+8)) = l1
	n = 150
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(n)
	if l3 != 0 {
		goto b
	}
	c = 2
c:
	if l1 < 0 {
		goto d
	}
	if v(l1) < 4294967296 {
		goto e
	}
	d = 406
f:
	if v(l1) < 2147483648 {
		goto g
	}
	e = d
h:
	f = e
i:
	*H(p.Add(b, v(u(a))+30)) = h(f)
j:
	if l3 != 0 {
		goto k
	}
	g = 0
l:
	Fn24887(m, l0, c, a+8, l2, g)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto m
	}
	t = Fn17561(m, a+8)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	c = 3
	goto c
d:
	if v(l1) < 18446744071562067968 {
		goto j
	}
	f = 182
	goto i
e:
	d = 470
	goto f
g:
	e = 502
	goto h
m:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
k:
	g = 10001
	goto l
}
func Fn24893(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var l, a, n, c, d, e, f, g, o, q, r, s, t, w i
	var k, x j
	_, _ = r, t
	l = m.G0
	a = l - 32
	m.G0 = a
	k = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = k
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = k
	*J(p.Add(b, v(u(a))+8)) = l1
	n = 150
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(n)
	if l3 != 0 {
		goto b
	}
	c = 4
c:
	if l1 < 0 {
		goto d
	}
	if v(l1) < 4294967296 {
		goto e
	}
	d = 406
f:
	if v(l1) < 2147483648 {
		goto g
	}
	e = d
h:
	f = e
i:
	*H(p.Add(b, v(u(a))+30)) = h(f)
j:
	if l3 != 0 {
		goto k
	}
	g = 0
l:
	Fn24887(m, l0, c, a+8, l2, g)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto m
	}
	t = Fn17561(m, a+8)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	c = 5
	goto c
d:
	if v(l1) < 18446744071562067968 {
		goto j
	}
	f = 182
	goto i
e:
	d = 470
	goto f
g:
	e = 502
	goto h
m:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
k:
	g = 10002
	goto l
}
func Fn24989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, g, h, j, k, r, s, l, n, f, o, t, w, x, y i
	var z, A, C, D, d, E, F, G, H, J, K, L, N, O, c i
	_ = r
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 428, 4)))
	if q == 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l1))+420))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == 0 {
		goto c
	}
	j = g
	k = h
d:
	r = Fn12267(m, k, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n != 0 {
		j = l
		k = n
		goto d
	}
c:
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1105, 1))) = b(f)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, o, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = f
		goto b
	}
	z = *I(p.Add(a, v(u(l1))+8))
	A = *I(p.Add(a, v(u(l1))+48))
	C = Fn23975(m, l0, z, A, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		c = f
		goto b
	}
	d = 1
	E = Fn27396(m, e, l0, 0, d, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = d
		goto b
	}
	Fn26690(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn26691(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		c = d
		goto b
	}
	K = Fn27413(m, e, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = d
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+932))
	Fn26692(m, l0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 0
b:
	return c
a:
	return 0
}
func Fn25427(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, b, k, l, n, e, o i
	_ = l
	f = m.G1
	c = f + 384
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 312, 4)))
	if d != 0 {
		goto b
	}
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = 0
	k = *I(p.Add(a, v(u(b))+4))
	l = Fn14819(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
c:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = e
	*I(p.Add(a, v(u(l0))+68)) = e
	o = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 6244, 4))) = 0
	return
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	goto a
d:
	return
}
func Fn25553(m *base.Module, l0 int32) {
	c := m.M
	var f, d, a, l, g, h, j, e, n, k i
	f = 0
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 29 < d {
		goto g
	}
	switch d + -1 {
	case 0, 4, 5:
		goto b
	default:
		a = f
	case 3:
		goto c
	case 6:
		goto d
	}
a:
	l = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 972, 4)))
	switch l + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		g = a
	}
e:
	h = *I(p.Add(c, v(u(l0))+68))
	if h == 0 {
		goto f
	}
	j = *I(p.Add(c, base.MemoryEA(m, v(u(h)), 132, 4)))
	if j == 0 {
		goto f
	}
	e = j
j:
	n = *I(p.Add(c, base.MemoryEA(m, v(u(e)), 436, 4)))
	if n < 6 {
		goto k
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(e)), 624, 1))) = b(g)
k:
	k = *I(p.Add(c, u(e)))
	if k != 0 {
		e = k
		goto j
	}
f:
	return
d:
	a = 4
	goto a
c:
	a = 2
	goto a
b:
	a = 1
	goto a
g:
	switch d + -30 {
	case 0:
		goto b
	case 1:
		a = f
		goto a
	case 2:
		goto l
	default:
	}
	if u(d+-40) < 2 {
		goto b
	}
	switch d + -74 {
	case 0:
		goto d
	case 1:
		goto c
	default:
		a = f
		goto a
	}
l:
	a = 7
	goto a
h:
	g = a | 4
	goto e
i:
	g = a | 2
	goto e
}
func Fn25623(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, q, r, s, d, e, f, c, g, t, h, w, x, j, y i
	var k, l i
	_ = q
	n = m.G0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
	if o != 1 {
		goto a
	}
	q = Fn52094(m, l0+72)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
		goto c
	}
	Fn9058(m, d)
	a = m.M
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == 0 {
		goto d
	}
	c = f
	g = e
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if t != 1 {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(c))+36)) = h
	*B(p.Add(a, v(u(c))+40)) = b(h)
	w = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, w)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
f:
	x = i(*B(p.Add(a, v(u(c))+20)))
	if x != 1 {
		goto g
	}
	j = 0
	*I(p.Add(a, v(u(c))+16)) = j
	*B(p.Add(a, v(u(c))+20)) = b(j)
	y = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, y)
	a = m.M
g:
	Fn9018(m, c, 44)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l != 0 {
		c = l
		g = k
		goto e
	}
d:
	return l0
b:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return 0
}
func Fn25878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, e, E, b, o, F, q, c, f, r, g, G, H, K, L i
	var s, N, O, t, P, w, x, Q, h, k, y, R, l, z i
	var A, d, C j
	n = Fn25869(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if A == 0 {
		z = n
		goto b
	}
	e = n
	d = A
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(E+base.I32_wrap_i64(base.I64_ctz(d))*48)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 364, 4)))
	if F == 0 {
		l = e
		goto d
	}
	q = 0
	c = q
	f = e
	r = o
	g = q
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 340, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+i(u(c)>>3))), 0, 1))))
	if i(u(K)>>(uint(c&7)%32))&1 == 0 {
		h = f
		k = r
		goto f
	}
	L = *I(p.Add(a, v(u(b))+48))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(L+g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 132, 4)))
	t = m.T0[O].(func(*base.Module, i) i)(m, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = 4096
	if u(t) < u(w) {
		goto g
	}
	x = w
h:
	Q = *I(p.Add(a, u(b)))
	h = x + f
	k = Q
f:
	y = c + 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 364, 4)))
	if u(y) < u(R) {
		c = y
		f = h
		r = k
		g = g + 4
		goto e
	}
	l = h
d:
	C = (d + -1) & d
	if base.B2i32(C == 0) == 0 {
		e = l
		d = C
		goto c
	}
	z = l
b:
	return z + 20
a:
	return 0
g:
	x = t
	goto h
}
func Fn26079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn26108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, c, s, h, t, j, w, l, n, x, o, y i
	var q, z, r i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9124, 4))) = l2
	*I(p.Add(a, v(u(l0))+v(k[14]))) = l1
	if l2 == 0 {
		goto d
	}
	d = l0 + 4
	b = l1 + 12
	e = l2
e:
	f = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto a
	}
	c = b + 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s == 0 {
		goto a
	}
	h = Fn13858(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	j = *I(p.Add(a, u(f)))
	if j == 0 {
		goto f
	}
	w = *I(p.Add(a, u(c)))
	base.MemoryCopy(m, h, w, j)
f:
	*I(p.Add(a, u(c))) = h
a:
	l = b + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x == 0 {
		goto c
	}
	o = Fn13858(m, d, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = *I(p.Add(a, u(l)))
	if q == 0 {
		goto g
	}
	z = *I(p.Add(a, u(b)))
	base.MemoryCopy(m, o, z, q)
g:
	*I(p.Add(a, u(b))) = o
c:
	r = e + -1
	if r != 0 {
		b = b + 28
		e = r
		goto e
	}
d:
	return
b:
	return
}
func Fn26155(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, l, y, z, c, n, A, d, C, D, o, E, F, G, H i
	var e, f, g, q, r, s, t, w, h, j i
	_ = y
	x = m.G0
	b = x - 512
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	l = 9359917
	y = Fn52070(m, b, l0, l, l, 48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17704436, 4)))
	n = Fn9478(m, b)
	a = m.M
	if u(n) < u(c) {
		goto a
	}
	if u(n) <= u(c) {
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 1))))
	if A != 47 {
		goto a
	}
e:
	d = 1
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706336, 1))))
	if C != d {
		goto f
	}
	D = 0
	o = *I(p.Add(a, k[15]))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i, i, i) i)(m, o, b, c, 17705504, c, D)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto a
	}
	j = d
c:
	m.G0 = b + 512
	return j
a:
	j = 0
	goto c
b:
	return 0
f:
	e = 0
	if c == e {
		h = e
		goto d
	}
	f = b
	g = 17705504
	q = c
g:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if r != s {
		goto h
	}
	t = 1
	w = q + -1
	if w != 0 {
		f = f + t
		g = g + t
		q = w
		goto g
	}
	h = e
d:
	if h == 0 {
		j = d
		goto c
	}
	goto a
h:
	h = r - s
	goto d
}
func Fn26180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, l, n, c, o, q, d, r, e, s, f, g, t, w, x i
	var y, h i
	j = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4324, 4)))
	n = *I(p.Add(a, v(u(b))+1024))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 596, 4)))
	d = m.T0[q].(func(*base.Module, i, i, i) i)(m, l0, b, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	e = 0
	f = e
	g = e
c:
	*I(p.Add(a, v(u(b))+v(k[16]))) = 83545
	if d == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, d, b, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		h = d
		goto e
	}
d:
	h = 0
e:
	*I(p.Add(a, v(u(b))+v(k[16]))) = l
	if c == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = g
f:
	return h
a:
	return 0
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	*I(p.Add(a, v(u(c))+264)) = 0
	f = c + 256
	g = s
	goto c
}
func Fn26464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, f, s, g j
	var t, e, w, x, y, z, h, l, d, A, C, n, D, o, E, F i
	var c, G, q, H i
	_, _ = s, E
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2344, 8)))
	f = 1
	*J(p.Add(a, v(u(l0))+2344)) = r + f
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	s = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, t&63*1680, i(17711256), 8))), base.Ui64(f)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if e == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	m.T0[x].(func(*base.Module, i))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 576, 1))) = b(z)
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if h == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l1))+24))
	d = l
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn13198(m, A)
	a = m.M
	C = *I(p.Add(a, u(d)))
	Fn13192(m, C)
	a = m.M
	n = d + 4
	if u(n) < u(l+h<<2) {
		d = n
		goto d
	}
c:
	*I(p.Add(a, v(u(l1))+20)) = 2
	D = *I(p.Add(a, v(u(l0))+v(k[17])))
	o = 0
	E = Fn16042(m, 17823484, l0, D, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+v(k[18]))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(G+-3) < 2 {
		goto e
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = g
	q = 0
	*I(p.Add(a, v(u(c))+588)) = q
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*I(p.Add(a, v(u(c))+72)) = 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = g
e:
	return
a:
	return
}
func Fn26872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, e, l, n, o, q, f, c, g, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, K, L i
	var N j
	_, _ = w, K
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = d
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	e = k & 4
	if e == d {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 10 < u(n) {
		goto c
	}
	o = Fn28750(m, l1, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
c:
	*I(p.Add(a, v(u(l1))+4)) = 10
	f = *I(p.Add(a, u(l1)))
	if l2 != 0 {
		goto e
	}
	c = 1534362
f:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = N
	g = 8
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 2))) = h(r)
	s = *I(p.Add(a, u(l1)))
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 10, 1))) = b(t)
	*I(p.Add(a, v(u(l1))+8)) = l
d:
	w = Fn28764(m, l1, 836491, 17)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 208, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 208, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = Fn28768(m, l1, base.I64_extend_i32_u(F))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	return base.B2i32(e != 0)
a:
	return 0
e:
	c = 1521601
	goto f
}
func Fn26962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, e, s, D, d, E, F, t, l, G, K, n, L, w, N, c i
	var O, P, x, o, Q, R, q, S, y, T, U, r i
	var V, W, f, z, X, Y, Z, aa, g, A, ab, ac j
	_ = T
	C = m.G0
	e = C - 16
	m.G0 = e
	s = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 128, D, 9685386)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		r = s
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9941168
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = V
	F = 12
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	t = 15060140
	*I(p.Add(a, v(u(d))+44)) = t
	l = 0
	*B(p.Add(a, v(u(d))+40)) = b(l)
	*I(p.Add(a, v(u(d))+36)) = l
	*I(p.Add(a, v(u(d))+32)) = t
	*I(p.Add(a, v(u(d))+28)) = l
	f = 0
	*J(p.Add(a, v(u(d))+20)) = f
	*I(p.Add(a, u(d))) = 9948048
	G = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(G)
	K = 256
	*H(p.Add(a, v(u(d))+96)) = h(K)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = f
	n = 1
	*B(p.Add(a, v(u(d))+76)) = b(n)
	*J(p.Add(a, v(u(d))+68)) = f
	*B(p.Add(a, v(u(d))+64)) = b(n)
	*J(p.Add(a, v(u(d))+56)) = f
	L = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if L&4096 != 0 {
		goto c
	}
	w = 3
d:
	*I(p.Add(a, v(u(d))+52)) = w
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = z
	*I(p.Add(a, u(d))) = 10245848
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = Y
	N = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 132, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		r = s
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	P = 12
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	x = 15060140
	*I(p.Add(a, v(u(c))+44)) = x
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = x
	*I(p.Add(a, v(u(c))+28)) = o
	g = 0
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = g
	S = *I(p.Add(a, k[19]))
	if S&4096 != 0 {
		goto e
	}
	y = 3
f:
	*I(p.Add(a, v(u(c))+52)) = y
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = d
	*I(p.Add(a, u(c))) = 10261836
	ab = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	T = Fn12335(m, l2+20, e+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
b:
	m.G0 = e + 16
	return r
a:
	return 0
c:
	w = n
	goto d
e:
	y = q
	goto f
}
func Fn26993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, x, c, g, d, l, y, e, n, o, q, r, s, z, A, t i
	var w j
	f = 0
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(18379848), 4)))))
	if x == 1 {
		t = f
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if l1 == 0 {
		goto b
	}
	if g != 3 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = d
	*I(p.Add(a, v(u(c))+588)) = d
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*H(p.Add(a, v(u(c))+68)) = h(d)
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = w
	*I(p.Add(a, v(u(c))+72)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = d
c:
	l = 0
	*B(p.Add(a, v(u(l0))+v(k[20]))) = b(l)
	r = l
d:
	s = 0
	z = Fn43746(m, l0, 1, l2, l3, l4, s, s, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	t = z
a:
	return t
b:
	if g != 3 {
		e = 0
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4)))
	e = y
f:
	n = 0
	if e == 1317 {
		goto g
	}
	o = e
h:
	if e == 1053 {
		goto i
	}
	q = o
j:
	r = q
	goto d
g:
	o = n
	goto h
i:
	q = n
	goto j
e:
	return 0
}
func Fn27222(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, c, q, e, r, s, f, t, d, w, g, x, h, j, k i
	var l, y, z, A, C, D i
	_, _ = s, D
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = o + 3128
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
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != 0 {
		goto e
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(t)
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 764, 4)))
	*I(p.Add(a, v(u(d))+760)) = w
	g = *I(p.Add(a, v(u(l0))+4))
	if g != 0 {
		k = g
		l = d
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+12))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(6288), 4))), u(x))
b:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 6296, 4))) = C
	D = Fn9550(m, c)
	a = m.M
	return l0
a:
	Fn24131(m, l, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	goto b
e:
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 6296, 4))) = f
	j = *I(p.Add(a, v(u(l0))+4))
	if j == 0 {
		goto b
	}
	k = j
	l = h
	goto a
f:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return 0
}
func Fn27255(m *base.Module) int32 {
	a := m.M
	var Q, e, A, R, d, S, T, c, C, D, V, W, E, X, f, o i
	var F, q, r, s, g, G, H, Y, J, t, K, w, x, y, h, L i
	var N, Z, O, aa, z, ab, P, ac, ad, ae, af, ag, ah, l, n i
	var ai j
	Q = m.G0
	e = Q - 16
	m.G0 = e
	A = Fn9012(m, 9272)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	d = Fn24075(m, A, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6224, 4))) = 256
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = d
	c = *I(p.Add(a, v(u(d))+v(k[13])))
	C = 228328
	D = 61366
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if W != 1 {
		goto f
	}
	E = 0
	*I(p.Add(a, v(u(c))+72)) = E
	*B(p.Add(a, v(u(c))+76)) = b(E)
	X = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, X)
	a = m.M
f:
	f = 0
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = f
	*I(p.Add(a, v(u(c))+64)) = f
	*I(p.Add(a, v(u(c))+60)) = 9359917
	*I(p.Add(a, v(u(c))+68)) = V
	o = Fn9478(m, C)
	a = m.M
	if o == f {
		goto g
	}
	F = 95
	if u(o) < u(F) {
		goto h
	}
	q = F
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = q
	r = C
	s = q
	g = c + 100
j:
	if s == 0 {
		goto k
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(G)
	H = 1
	if G != 0 {
		r = r + H
		s = s + -1
		g = g + H
		goto j
	}
a:
	t = Fn9478(m, D)
	a = m.M
	if t == 0 {
		goto l
	}
	K = 255
	if u(t) < u(K) {
		goto m
	}
	w = K
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = w
	x = w
	y = D
	h = c + 564
o:
	if x == 0 {
		goto p
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(L)
	N = 1
	if L != 0 {
		x = x + -1
		y = y + N
		h = h + N
		goto o
	}
b:
	aa = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 853, 1))) = b(aa)
	*I(p.Add(a, v(u(c))+824)) = 2147483647
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4)))
	if z == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4260, 4)))
	if ab != c {
		goto c
	}
	P = 1
	base.AtomicStore32_8(m, z, i(9081), P)
	ac = *I(p.Add(a, v(u(c))+872))
	base.AtomicStore32_8(m, ac, i(9082), P)
c:
	*I(p.Add(a, v(u(d))+3380)) = e + 12
	ad = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4))) = d
	ae = 1
	*B(p.Add(a, v(u(d))+v(k[21]))) = b(ae)
	af = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(af+380)), 0, 4))) = d + 12
	ag = Fn9565(m)
	a = m.M
	*I(p.Add(a, v(u(d))+v(k[22]))) = ag
	ah = m.G1
	l = *I(p.Add(a, v(u(e))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ah+544)), 0, 4)))
	if n == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 3756, 4))) = l
	*I(p.Add(a, v(u(n))+3752)) = l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(6932), 4))), u(n))
q:
	m.G0 = e + 16
	return l
e:
	T = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, A, 9272)
	a = m.M
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
d:
	return 0
g:
	J = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = J
	*B(p.Add(a, v(u(c))+100)) = b(J)
	goto a
h:
	q = o
	goto i
k:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(Y)
	goto a
l:
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = O
	*B(p.Add(a, v(u(c))+564)) = b(O)
	goto b
m:
	w = t
	goto n
p:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(Z)
	goto b
}
func Fn27280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, l, d j
	var n, e, o, f, q, g, h, r, s, c i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if b < 0 {
		goto b
	}
	k = *J(p.Add(a, u(l0)))
	l = Fn65678(m, k, l1, l2, l3)
	a = m.M
	if l != -1 {
		goto c
	}
b:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = -1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if n == 0 {
		goto d
	}
	return 1
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if o != 0 {
		goto e
	}
	f = 0
	if l2&8 != 0 {
		c = f
		goto a
	}
	if b == 0 {
		c = f
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = q | 1
	return 0
d:
	e = 1
	*I(p.Add(a, u(l3))) = e
	return e
a:
	return c
e:
	d = base.I64_div_u_s(b, j(1000))
	g = base.I32_wrap_i64(d)
	*I(p.Add(a, v(u(l1))+24)) = g
	if l2&4 == 0 {
		goto f
	}
	if g != 0 {
		c = 0
		goto a
	}
	h = 0
	*I(p.Add(a, v(u(l1))+24)) = h
	return h
f:
	r = Fn65690(m, l1, base.I32_wrap_i64(b-d*1000), l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto a
	}
	return 0
}
func Fn27322(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, c, l, d, e, n, o, q, r, s, f, t, w, x i
	var g, y, z, A, C, D i
	_, _ = r, A
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 204, 4)))
	c = Fn14702(m, h, l0, k, 335544320, 516, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	m.T0[n].(func(*base.Module, i, i, i))(m, d, c, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1676, 4))) = 0
b:
	return base.B2i32(c != 0)
a:
	return 0
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, d, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 340, 4)))
	*I(p.Add(a, v(u(f))+340)) = t + 1
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1706, 1))))
	if w != 0 {
		goto b
	}
	x = i(*B(p.Add(a, v(u(l0))+1697)))
	if x != 1 {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 260, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, g, 7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = 1
	*B(p.Add(a, v(u(l0))+1706)) = b(D)
	goto b
}
func Fn27663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int64, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	a := m.M
	var s, t, w, c, x, e, f, g, h, l, d, y, n, o i
	var q, z, r j
	_ = s
	s = 17902200
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+132)) = c
	*I(p.Add(a, v(u(l0))+128)) = l13
	*I(p.Add(a, v(u(l0))+124)) = c
	*I(p.Add(a, v(u(l0))+120)) = l12
	*I(p.Add(a, v(u(l0))+116)) = l4
	*I(p.Add(a, v(u(l0))+112)) = l10
	*I(p.Add(a, v(u(l0))+36)) = 4
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+28)) = l3
	*I(p.Add(a, v(u(l0))+24)) = l11
	*B(p.Add(a, v(u(l0))+20)) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = 10272720
	*I(p.Add(a, v(u(l0))+8)) = l1
	x = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = x
	e = 56
	base.MemoryFill(m, l0+e, i(0), e)
	*I(p.Add(a, v(u(l0))+68)) = w
	*I(p.Add(a, v(u(l0))+48)) = l2
	*I(p.Add(a, v(u(l0))+44)) = t
	*I(p.Add(a, v(u(l0))+40)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = 0
	*I(p.Add(a, v(u(l0))+652)) = 1
	*J(p.Add(a, v(u(l0))+72)) = l8
	*I(p.Add(a, v(u(l0))+52)) = l4 + 17709728
	f = 0
	*B(p.Add(a, v(u(l0))+689)) = b(f)
	*B(p.Add(a, v(u(l0))+656)) = b(f)
	g = l0 + 140
	base.MemoryFill(m, g, i(0), i(512))
	*I(p.Add(a, v(u(l0))+96)) = g
	h = *I(p.Add(a, base.MemoryEA(m, 17902200, 4, 4)))
	if h == 0 {
		*I(p.Add(a, k[23])) = l0
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = l0
	}
	*I(p.Add(a, k[24])) = l0
	*I(p.Add(a, v(u(l0))+100)) = l9
	*I(p.Add(a, v(u(l0))+64)) = 8
	*I(p.Add(a, u(l0))) = 10825508
	q = base.I64_extend_i32_u(l9)
	z = base.I64_rem_u_s(l7, q)
	*J(p.Add(a, v(u(l0))+88)) = l7 - z
	l = base.I32_rem_u_s(base.I32_wrap_i64(l6), l9)
	if l != 0 {
		r = q - base.I64_extend_i32_u(l)
	} else {
		r = 0
	}
	*J(p.Add(a, v(u(l0))+80)) = r + l6
	d = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, v(u(l0))+28))
	n = y & 1023
	if n == 2 {
		o = d + 17706392
	} else {
		o = 0
	}
	*I(p.Add(a, v(u(l0))+56)) = o
	if n != 2 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(d+i(k[25]))), 0, 8))) = l7
	}
	if d < 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 17709728, 8))) = l8
	}
	return l0
}
func Fn28131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, e, y, f, z, A, c, C, g, l, n, d, o, h, D, q i
	var E, r, s, F, j, k, G, t, w i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = (i(u(y+31)>>3)&536870908 + 7) & 1073741816
	if u(x-e) < u(f) {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = e + f
	c = e
d:
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	C = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = C
	g = *I(p.Add(a, v(u(l2))+4))
	l = 7
	n = g + l
	d = i(-2) << (uint(n&l) % 32)
	o = *I(p.Add(a, u(l2)))
	if g != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = o
f:
	*I(p.Add(a, v(u(l2))+8)) = 0
	*B(p.Add(a, v(u(l2))+11)) = b(d)
a:
	D = *I(p.Add(a, v(u(l2))+4))
	q = i(u(D+31)>>3) & 536870908
	if q == 0 {
		goto g
	}
	E = *I(p.Add(a, u(l2)))
	base.MemoryFill(m, E, i(0), q)
g:
	r = *I(p.Add(a, u(l2)))
	s = *I(p.Add(a, v(u(l2))+12))
	if u(s) < u(r) {
		goto b
	}
	F = *I(p.Add(a, u(l1)))
	j = r
	k = F
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = G
	t = 4
	w = j + t
	if u(w) <= u(s) {
		j = w
		k = k + t
		goto h
	}
b:
	return base.B2i32(c == 0)
c:
	z = Fn52150(m, l0, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto d
	}
	return 0
e:
	h = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = o + i(u(g+31)>>(uint(h)%32))&536870908 + -4
	switch i(u(n)>>(uint(h)%32)) & h {
	default:
		goto f
	case 1:
		goto i
	case 2:
		goto j
	case 3:
	}
	*I(p.Add(a, v(u(l2))+8)) = -16777216
	*B(p.Add(a, v(u(l2))+10)) = b(d)
	goto a
j:
	*I(p.Add(a, v(u(l2))+8)) = -256
	*B(p.Add(a, v(u(l2))+9)) = b(d)
	goto a
i:
	*I(p.Add(a, v(u(l2))+8)) = -1
	*B(p.Add(a, v(u(l2))+8)) = b(d)
	goto a
}
func Fn28262(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, c, d, q, r, s, t, g, e, h, j, k, w, x i
	var l, n i
	_ = s
	o = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10831152
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto a
	}
	c = b + 4
	d = f
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g != 0 {
		c = c + 4
		d = g
		goto c
	}
a:
	e = 0
d:
	h = 1
	j = 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8+e<<3+j<<2)), 0, 4)))
	if k == 0 {
		goto f
	}
	Fn28342(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
f:
	l = 1
	if h&l != 0 {
		h = 0
		j = l
		goto e
	}
	n = e + 1
	if n != 3 {
		e = n
		goto d
	}
	return l0
b:
	return 0
g:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, d, o, q, e, b, c, g, r, s, h, j, t, k i
	var w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	if -1 < n {
		goto b
	}
	f = l
c:
	if u(l1) <= u(f) {
		goto a
	}
	d = Fn52206(m, l1*56, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	f = 16
	goto c
e:
	q = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		k = e
		goto h
	}
	c = 0
	g = b
i:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto j
	}
	h = l0 + 8
k:
	base.MemoryCopy(m, d+c, h+c, i(56))
	j = g + -1
	if j != 0 {
		c = c + 56
		g = j
		goto i
	}
	t = *I(p.Add(a, v(u(l0))+4))
	k = t
h:
	if -1 < k {
		goto l
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = q
	goto g
j:
	h = r
	goto k
}
func Fn28665(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, r, s, t, w, x, j, k, d, l, n, o, y, e i
	var z, A, q, C, D, E, f i
	_, _, _ = s, t, x
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if 1 < u(g) {
		goto c
	}
	h = 2027
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = h
	r = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	s = Fn9472(m, c+85, r)
	a = m.M
	t = Fn9472(m, c+597, 1081172)
	a = m.M
e:
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	k = 1
	d = j + k
	*I(p.Add(a, v(u(l0))+24)) = d
	l = Fn9478(m, d)
	a = m.M
	*B(p.Add(a, v(u(l0))+72)) = b(k)
	n = 2
	*I(p.Add(a, v(u(l0))+64)) = j + l + n
	*I(p.Add(a, v(u(l0))+68)) = g - l + -2
	o = Fn28708(m, c, d, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = o
	e = 0
	if o == e {
		f = e
		goto b
	}
	z = Fn28655(m, c, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = e
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+56)) = q
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, l0+32, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 16016
	*I(p.Add(a, v(u(l0))+96)) = D
	f = 1
b:
	return f
d:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	x = Fn9472(m, 18366176, w)
	a = m.M
	goto e
a:
	return 0
}
func Fn28717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, o, g, q, d, h, j, r, k, s, f, t, w, x, y i
	var z, A, l, C, e i
	_ = x
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = m.T0[o].(func(*base.Module, i, i, i) i)(m, l0, c+12, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = g
	d = 1
	if g == d {
		e = d
		goto b
	}
	h = *I(p.Add(a, v(u(c))+8))
	if 0 < h {
		goto c
	}
	j = 0
	*I(p.Add(a, u(l4))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
	e = d
b:
	m.G0 = c + 16
	return e
a:
	return 0
c:
	r = *I(p.Add(a, v(u(c))+12))
	k = Fn1324(m, r, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	t = Fn4227(m, k, f, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1144, 4))) = t
	x = Fn1260(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+1144))
	if z != 0 {
		goto d
	}
	Fn2549(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, u(l4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	e = d
	goto b
d:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(C)
	e = 0
	goto b
}
func Fn28755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, g, h, c, j, k, l, n, o, b, q, r, s, t, w i
	var x, d i
	if l3 == l4 {
		goto a
	}
	if l4 == 0 {
		goto a
	}
	if l4 == 15060140 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	g = Fn9471(m, e, f)
	a = m.M
	if g == 0 {
		goto a
	}
	if l3 != 15060140 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	c = base.I32_rem_u_s(l2, h)
	if c != 0 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	j = Fn28756(m, l0, l1, l2, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return j
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4)))
	b = o * l2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(b) < u(q) {
		goto e
	}
	r = Fn28750(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		d = 1
		goto f
	}
e:
	t = *I(p.Add(a, u(l0)))
	w = Fn65624(m, t, b, l4, l1, l2, l3, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = l4
	*I(p.Add(a, v(u(l0))+4)) = w
	d = 0
f:
	return d
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	l = Fn28757(m, l0, l1, l2, c, l4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
b:
	return 0
}
func Fn28817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, G, q, h, k, H, l, r, K, s j
	var t, w, c, d, e, L, n, x, y, z, N, O, P, Q, R, A i
	var S, C, D, T, E, V, W, f, X, Y, F i
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	o = 63
	G = j(v(g) >> (uint(o) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(G)
	q = g >> (uint(o) % 64)
	h = g ^ q - q
	if base.B2i32(h == 0) == 0 {
		goto c
	}
	c = 1
d:
	*I(p.Add(a, v(u(l2))+4)) = 0
	d = *I(p.Add(a, v(u(l2))+8))
	if c < d {
		goto e
	}
	e = d
f:
	*I(p.Add(a, u(l2))) = e * 9
	if d == 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	l = h
	n = e<<2 + L + -4
	x = e
h:
	r = base.I64_div_u_s(l, j(1000000000))
	K = r*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = u(K)
	y = x + -1
	if y != 0 {
		l = r
		n = n + -4
		x = y
		goto h
	}
g:
	if d < c {
		goto i
	}
	z = 0
j:
	N = Fn28811(m, l2, 30, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	if N != 0 {
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if s == 0 {
		goto l
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Q = *I(p.Add(a, u(l2)))
	R = base.I32_div_s(Q+-1, i(9))
	*U(p.Add(a, base.MemoryEA(m, v(u(P+R<<2+4)), 0, 4))) = u(s)
	*I(p.Add(a, v(u(l2))+4)) = 6
l:
	if l1 == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	S = *I(p.Add(a, u(l2)))
	C = 8
	D = 9
	T = base.I32_div_s(S+C, D)
	E = 2
	V = *I(p.Add(a, v(u(l2))+4))
	W = base.I32_div_s(V+C, D)
	f = A
m:
	if u(f) < u(A+T<<(uint(E)%32)+W<<(uint(E)%32)) {
		goto n
	}
	F = 0
o:
	*B(p.Add(a, v(u(l2))+12)) = b(F)
a:
	return l2
c:
	t = 0
	k = h
p:
	w = t + 1
	H = base.I64_div_u_s(k, j(1000000000))
	if 999999999 < v(k) {
		t = w
		k = H
		goto p
	}
	c = w
	goto d
e:
	e = c
	goto f
i:
	z = 2
	goto j
k:
	return 0
b:
	Y = i(*B(p.Add(a, v(u(l2))+12)))
	F = Y ^ 1
	goto o
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if X == 0 {
		f = f + 4
		goto m
	}
	goto b
	goto b
}
func Fn29058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, q, d, r, s, c, t, w, x, y, z, e, A, B i
	var f, C, D, g, h, E, k, l, F, G, H i
	var K j
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-48)), 0, 4)))
	d = l1 + q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	c = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-48)), 0, 4)))
	e = l1 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	f = m.T0[B].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18367188, 4)))
	if g == D {
		goto b
	}
	if x < 0 {
		goto c
	}
	h = c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if k < 0 {
		goto e
	}
	l = k
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	K = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = K
	Fn29111(m, g, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = Fn29070(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 16
		return G
	}
a:
	return 0
c:
	h = w
	goto d
e:
	l = E
	goto f
}
func Fn29337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, e, k, l, f, n, o, g, q, r, s, t, w, x, y i
	var z, A, C, E, F, G, h i
	var H, J d
	j = m.G0
	c = j - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	f = m.T0[l].(func(*base.Module, i) i)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	h = 0
c:
	m.G0 = c + 32
	return h
b:
	o = i(*B(p.Add(a, u(l0))))
	if o != 0 {
		goto d
	}
	g = l0 + 4
	Fn30178(m, g, f<<1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn30179(m, r, s, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+8))
	Fn30180(m, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 1
	*B(p.Add(a, u(l0))) = b(z)
d:
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = H
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = J
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn30181(m, c+8, A, C, c+16)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *I(p.Add(a, v(u(c))+12))
		G = *I(p.Add(a, v(u(c))+8))
		h = i(u((F-G)&16) >> 4)
		goto c
	}
a:
	return 0
}
func Fn29384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, h, q, r, j, s, t, k, w, x, y, z, A, C, E i
	var l, f, F, G, H, g, J, e, K, L, n i
	var N, O d
	o = m.G0
	c = o - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	j = m.T0[r].(func(*base.Module, i) i)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	n = 0
c:
	m.G0 = c + 32
	return n
b:
	t = i(*B(p.Add(a, u(l0))))
	if t != 0 {
		goto d
	}
	k = l0 + 4
	Fn29740(m, k, j<<1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn29741(m, x, y, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	E = m.G0
	l = 16
	f = E - l
	m.G0 = f
	Fn29749(m, A, C, f+15)
	a = m.M
	m.G0 = f + l
	F = 1
	*B(p.Add(a, u(l0))) = b(F)
d:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = N
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = O
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+8))
	g = 16
	J = m.G0
	e = J - g
	m.G0 = e
	Fn29750(m, c+8, G, H, c+g, e+15, e+14)
	a = m.M
	m.G0 = e + g
	K = *I(p.Add(a, v(u(c))+12))
	L = *I(p.Add(a, v(u(c))+8))
	n = i(u((K-L)&16) >> 4)
	goto c
a:
	return 0
}
func Fn29686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn29692(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn29673(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn29673(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn29673(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn29673(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn29685(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn29694(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn29724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn29727(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 100
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn29713(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn29713(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn29713(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn29713(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn29723(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn29729(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn29764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, f, g, k, h, s, c, t, w, l, n, b, o, x, e, y i
	var z, q i
	var A, B, C, E, F, G, H, I d
	var K, L, N, O, P, Q j
	r = m.G0
	f = r - 16
	m.G0 = f
	if l0 == l1 {
	} else {
		g = l0
		k = l0 + -16
		for {
			h = g + 16
			if h == l1 {
				break
			}
			s = m.G0
			c = s - 16
			m.G0 = c
			A = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = A
			B = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			*D(p.Add(a, u(c))) = B
			t = Fn29370(m, c+8, c)
			a = m.M
			if t == 0 {
				C = *D(p.Add(a, v(u(c))+8))
				E = *D(p.Add(a, u(c)))
				l = base.F64_lt(C, E)
			} else {
				w = Fn29770(m, h, g)
				a = m.M
				l = w
			}
			m.G0 = c + 16
			if l == 0 {
			} else {
				n = f + 8
				K = *J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = K
				L = *J(p.Add(a, u(h)))
				*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = L
				b = k
				for {
					N = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
					o = 16
					O = *J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = O
					x = m.G0
					e = x - o
					m.G0 = e
					F = *D(p.Add(a, u(f)))
					*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = F
					G = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					*D(p.Add(a, u(e))) = G
					y = Fn29370(m, e+8, e)
					a = m.M
					if y == 0 {
						H = *D(p.Add(a, v(u(e))+8))
						I = *D(p.Add(a, u(e)))
						q = base.F64_lt(H, I)
					} else {
						z = Fn29770(m, f, b)
						a = m.M
						q = z
					}
					m.G0 = e + 16
					if q != 0 {
						b = b + -16
						continue
					}
					break
					break
				}
				P = *J(p.Add(a, u(f)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = P
				Q = *J(p.Add(a, u(n)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Q
			}
			g = h
			k = k + 16
			continue
			break
		}
	}
	m.G0 = f + 16
	return
}
func Fn29769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, E, n, F, o, q, g, b, ai, c, aj, ak, G, H, I, K i
	var al, e, L, N, O, r, h, P, Q, R, S, T, s, U, am, V i
	var t, w, f, x, y, z, W, X, Y, A, k, Z, aa, ab, ac, ad i
	var B, ae, an, af, C, l, ag i
	var ao, ap, aq, ar d
	var as, at, au, av, aw, ax, ay, az, aA, aB j
	ah = m.G0
	E = ah - 16
	m.G0 = E
	if l0 != l1 {
		goto c
	}
	ag = l2
d:
	m.G0 = E + 16
	return ag
c:
	n = (l1 - l0) >> 4
	if n < 2 {
		goto b
	}
	F = i(u(n+-2) >> 1)
	o = F
	q = l0 + F<<4
e:
	if o < 0 {
		goto b
	}
	Fn29772(m, l0, l3, n, q)
	a = m.M
	o = o + -1
	q = q + -16
	goto e
f:
	g = (l1 - l0) >> 4
	b = l1
g:
	if b == l2 {
		goto h
	}
	ai = m.G0
	c = ai - 16
	m.G0 = c
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, u(c))) = ap
	aj = Fn29370(m, c+8, c)
	a = m.M
	if aj == 0 {
		goto i
	}
	ak = Fn29770(m, b, l0)
	a = m.M
	G = ak
j:
	m.G0 = c + 16
	if G == 0 {
		goto k
	}
	as = *J(p.Add(a, u(b)))
	at = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = at
	H = 8
	I = b + H
	au = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	K = l0 + H
	av = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(I))) = av
	*J(p.Add(a, u(l0))) = as
	*J(p.Add(a, u(K))) = au
	al = m.G0
	e = al - 16
	m.G0 = e
	if g < 2 {
		goto a
	}
	L = i(u(g+-2) >> 1)
	N = l0 - l0
	if L < N>>4 {
		goto a
	}
	O = N >> 3
	r = O + 1
	h = l0 + r<<4
	P = O + 2
	if g <= P {
		s = h
		U = r
		goto l
	}
	Q = h + 16
	R = Fn29759(m, h, Q)
	a = m.M
	if R != 0 {
		goto m
	}
	S = h
n:
	if R != 0 {
		goto o
	}
	T = r
p:
	s = S
	U = T
l:
	am = Fn29759(m, s, l0)
	a = m.M
	if am != 0 {
		goto a
	}
	V = 8
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l0+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 8))) = aw
	ax = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ax
	w = l0
	x = s
	z = U
	t = w
	f = x
	y = z
q:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = ay
	W = 8
	az = *J(p.Add(a, base.MemoryEA(m, v(u(f+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+W)), 0, 8))) = az
	if L < y {
		goto r
	}
	X = 1
	Y = y << (uint(X) % 32)
	A = Y | X
	k = l0 + A<<4
	Z = Y + 2
	if g <= Z {
		B = k
		ae = A
		goto s
	}
	aa = k + 16
	ab = Fn29759(m, k, aa)
	a = m.M
	if ab != 0 {
		goto t
	}
	ac = k
u:
	if ab != 0 {
		goto v
	}
	ad = A
w:
	B = ac
	ae = ad
s:
	an = Fn29759(m, B, e)
	a = m.M
	if an == 0 {
		w = f
		x = B
		z = ae
		t = w
		f = x
		y = z
		goto q
	}
r:
	aA = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(f))) = aA
	af = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(e+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+af)), 0, 8))) = aB
a:
	m.G0 = e + 16
k:
	b = b + 16
	goto g
b:
	goto f
h:
	C = l1
	l = (l1 - l0) >> 4
x:
	if 1 < l {
		goto y
	}
	ag = b
	goto d
i:
	aq = *D(p.Add(a, v(u(c))+8))
	ar = *D(p.Add(a, u(c)))
	G = base.F64_lt(aq, ar)
	goto j
m:
	S = Q
	goto n
o:
	T = P
	goto p
t:
	ac = aa
	goto u
v:
	ad = Z
	goto w
y:
	Fn29774(m, l0, C, l3, l)
	a = m.M
	C = C + -16
	l = l + -1
	goto x
}
func Fn30127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn30131(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn30116(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn30116(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn30116(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn30116(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn30126(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn30133(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn30162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn30165(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 100
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn30151(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn30151(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn30151(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn30151(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn30161(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn30167(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn30202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, f, e, k, l, g, b, n, o i
	var q, r, s, t, w, x j
	h = m.G0
	c = h - 16
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	d = l0
	f = l0 + -16
c:
	e = d + 16
	if e == l1 {
		goto a
	}
	k = Fn30197(m, e, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto d
	}
	g = c + 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	b = f
e:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = t
	n = Fn30197(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		b = b + -16
		goto e
	}
	w = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = w
	x = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = x
d:
	d = e
	f = f + 16
	goto c
a:
	m.G0 = c + 16
	return
b:
	return
}
func Fn30207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, k, b, l, n, d, e, f, o, q, g i
	var r, s, t, w j
	h = m.G0
	c = h - 16
	m.G0 = c
	if l0 != l1 {
		goto b
	}
	g = l2
c:
	m.G0 = c + 16
	return g
b:
	Fn30213(m, l0, l1, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = l1
d:
	if b == l2 {
		goto e
	}
	l = Fn30197(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, u(b))) = s
	d = 8
	e = b + d
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	f = l0 + d
	w = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = w
	*J(p.Add(a, u(l0))) = r
	*J(p.Add(a, u(f))) = t
	Fn30214(m, l0, l3, (l1-l0)>>4, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	b = b + 16
	goto d
a:
	return 0
e:
	Fn30215(m, l0, l1, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = b
	goto c
}
func Fn30316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 144
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 144
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(144))
	if y < 145 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*144
f:
	if j < 0 {
		goto b
	}
	Fn30321(m, l0, l3, z, k)
	j = j + -1
	k = k + -144
	goto f
g:
	d = base.I32_div_s(l1-l0, i(144))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(144))
	base.MemoryCopy(m, a, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	ad = m.G0
	E = 144
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*144
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 144
	L = Fn30305(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn30305(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(144))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(144))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*144
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 144
	U = Fn30305(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn30305(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(144))
a:
	m.G0 = b + 144
k:
	a = a + 144
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(144))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn30315(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn30323(m, l0, x, l3, h)
	x = x + -144
	h = h + -1
	goto x
}
func Fn30349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 144
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 144
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(144))
	if y < 145 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*144
f:
	if j < 0 {
		goto b
	}
	Fn30352(m, l0, l3, z, k)
	j = j + -1
	k = k + -144
	goto f
g:
	d = base.I32_div_s(l1-l0, i(144))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 92
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(144))
	base.MemoryCopy(m, a, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	ad = m.G0
	E = 144
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*144
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 144
	L = Fn30338(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn30338(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(144))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(144))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*144
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 144
	U = Fn30338(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn30338(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(144))
a:
	m.G0 = b + 144
k:
	a = a + 144
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(144))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn30348(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn30354(m, l0, x, l3, h)
	x = x + -144
	h = h + -1
	goto x
}
func Fn30431(m *base.Module, l0 float64, l1 float64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, g, h, j, k, l, n, c, o, q, r, s, d, t, w, x i
	var y, e, z, A, B, C, f, D, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch j {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
c:
	c = *I(p.Add(a, u(l2)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	f = Fn9036(m, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10841624
	Fn9040(m, f, 10755308, 3542)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn30433(m, l0, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
d:
	Fn30432(m, l0, l1, l2, l3, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	return
b:
	return
}
func Fn30572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, o, q, r, g, c, e, k i
	var l, s j
	var t, w, x d
	f = 0
	n = m.G0
	l = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = l
	*J(p.Add(a, v(u(l0))+16)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = f
	*J(p.Add(a, v(u(l0))+64)) = 0
	*J(p.Add(a, v(u(l0))+56)) = -4616189618054758400
	*I(p.Add(a, v(u(l0))+52)) = -1
	*J(p.Add(a, v(u(l0))+44)) = -1
	*H(p.Add(a, v(u(l0))+40)) = h(f)
	*I(p.Add(a, v(u(l0))+8)) = 10841392
	t = Fn33123(m, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		q = i(m.ExcTag)
		s = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		r = m.G0
		g = 16
		c = r - g
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 64
		Fn31816(m, c+12)
		a = m.M
		m.G0 = c + g
		{
			m.ExcTag = u(q)
			m.ExcVals[0] = v(s)
			m.ExcPending = 1
		}
		return 0
	}
	*D(p.Add(a, v(u(l0))+32)) = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e == k {
	} else {
		w = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		*D(p.Add(a, v(u(l0))+16)) = w
		x = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		*D(p.Add(a, v(u(l0))+24)) = x
	}
	*B(p.Add(a, u(l0))) = b(base.B2i32(e != k))
	return l0
}
func Fn30632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, o, q, r, g, c, e, k i
	var l, s j
	var t, w, x d
	f = 0
	n = m.G0
	l = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = l
	*J(p.Add(a, v(u(l0))+16)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = f
	*J(p.Add(a, v(u(l0))+64)) = 0
	*J(p.Add(a, v(u(l0))+56)) = -4616189618054758400
	*I(p.Add(a, v(u(l0))+52)) = -1
	*J(p.Add(a, v(u(l0))+44)) = -1
	*H(p.Add(a, v(u(l0))+40)) = h(f)
	*I(p.Add(a, v(u(l0))+8)) = 10841320
	t = Fn29783(m, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		q = i(m.ExcTag)
		s = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		r = m.G0
		g = 16
		c = r - g
		m.G0 = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 64
		Fn31816(m, c+12)
		a = m.M
		m.G0 = c + g
		{
			m.ExcTag = u(q)
			m.ExcVals[0] = v(s)
			m.ExcPending = 1
		}
		return 0
	}
	*D(p.Add(a, v(u(l0))+32)) = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e == k {
	} else {
		w = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		*D(p.Add(a, v(u(l0))+16)) = w
		x = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		*D(p.Add(a, v(u(l0))+24)) = x
	}
	*B(p.Add(a, u(l0))) = b(base.B2i32(e != k))
	return l0
}
func Fn30762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn30767(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn30751(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn30751(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn30751(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn30751(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn30761(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn30769(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn31070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, c, x, g, h, j, k, y, z, l, n, A, C, o, q, D i
	var E, r, F, d, G, H, J, K, L, N, s, O, e, f, P, t i
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn31305(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != h {
		goto d
	}
	l = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = A + C
	q = n + i(u(o)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != n {
		goto f
	}
	r = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = F
c:
	G = *I(p.Add(a, v(u(c))+4))
	if d == G {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if J != K {
		goto a
	}
	L = Fn31306(m, d, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 1))) = b(s)
	*B(p.Add(a, v(u(d))+108)) = b(s)
a:
	O = *I(p.Add(a, v(u(c))+12))
	e = O + 248
	*I(p.Add(a, v(u(c))+12)) = e
	f = *I(p.Add(a, v(u(c))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-P != 3968 {
		d = e
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = f + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = t
	d = t
	goto c
b:
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = z + j&15*248
	goto e
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = E + o&15*248
	goto g
h:
	m.G0 = c + 16
	return
}
func Fn31646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, o, q, r, s, e, f, t, b, w, x, g, y, z, A i
	var B, C, h, j, k, E, F, l, G, H, J, K, L, N i
	var O, P d
	n = m.G0
	c = n - 16
	m.G0 = c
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
	b = t - 16
	m.G0 = b
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = P
	w = Fn29370(m, b+8, b)
	a = m.M
	if w == f {
		g = f
		goto d
	}
	x = Fn29440(m, e, l1)
	a = m.M
	g = x
d:
	m.G0 = b + 16
	if g != 0 {
		goto b
	}
c:
	Fn31647(m, c+15, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(B) < 3 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = h + -72
	k = h + -48
	E = Fn29558(m, j, k, l1)
	a = m.M
	if E != 0 {
		l = 0
		goto f
	}
	F = Fn29555(m, j, k, l1)
	a = m.M
	l = base.B2i32(F < 1)
f:
	if l == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn31621(m, l0+4, J+-2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn31647(m, c+15, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 16
	return
a:
	return
}
func Fn31699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, t, g, e i
	var w j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn31109(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn31711(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = i(*B(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 1))))
		t = m.G0
		g = 16
		e = t - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn30804(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return (s ^ -1) & 1
	}
a:
	q = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn30804(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	return 0
}
func Fn31931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, c, x, g, h, j, k, y, z, l, n, A, C, o, q, D i
	var E, r, F, d, G, H, J, K, L, N, s, O, e, f, P, t i
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn31977(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != h {
		goto d
	}
	l = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = A + C
	q = n + i(u(o)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != n {
		goto f
	}
	r = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = F
c:
	G = *I(p.Add(a, v(u(c))+4))
	if d == G {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if J != K {
		goto a
	}
	L = Fn31978(m, d, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 1))) = b(s)
	*B(p.Add(a, v(u(d))+108)) = b(s)
a:
	O = *I(p.Add(a, v(u(c))+12))
	e = O + 248
	*I(p.Add(a, v(u(c))+12)) = e
	f = *I(p.Add(a, v(u(c))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-P != 3968 {
		d = e
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = f + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = t
	d = t
	goto c
b:
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = z + j&15*248
	goto e
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = E + o&15*248
	goto g
h:
	m.G0 = c + 16
	return
}
func Fn32086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, t, g, e i
	var w j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn31946(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn32087(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = i(*B(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 1))))
		t = m.G0
		g = 16
		e = t - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn30804(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return (s ^ -1) & 1
	}
a:
	q = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn30804(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	return 0
}
func Fn32106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, g, s, h, t, w, x, k, y, z, A, e, B, c, l i
	var C, D, E, F, G, n, H, o, q, K, f i
	var d j
	_ = x
	r = m.G0
	b = r - 80
	m.G0 = b
	g = Fn30703(m, l0, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		f = g
		goto b
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(b))+44)) = h
	*I(p.Add(a, v(u(b))+40)) = h
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, v(u(l1))+8))
	x = Fn32111(m, b, t, w)
	a = m.M
	k = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if k == y {
		goto e
	}
	e = 0
c:
	if e != 0 {
		goto d
	}
f:
	B = m.G0
	c = B - 32
	m.G0 = c
	l = b + 8
	Fn31801(m, l)
	a = m.M
	C = *I(p.Add(a, u(b)))
	Fn31798(m, c, C)
	a = m.M
	D = Fn31800(m, l, c)
	a = m.M
	if D == 0 {
		goto g
	}
	E = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = E + 44
	Fn32112(m, b)
	a = m.M
g:
	m.G0 = c + 32
	F = Fn32108(m, b, b+40)
	a = m.M
	if F^1 == 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(b))+36))
	n = *I(p.Add(a, v(u(b))+8))
	H = *I(p.Add(a, v(u(b))+12))
	if n == H {
		goto h
	}
	o = n
i:
	q = Fn30703(m, o, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	f = q
b:
	m.G0 = b + 80
	return f
a:
	return 0
d:
	f = 0
	goto b
e:
	z = *I(p.Add(a, v(u(b))+4))
	if k == z {
		e = 1
		goto c
	}
	A = Fn31800(m, b+8, b+48)
	a = m.M
	e = A
	goto c
h:
	o = G
	goto i
}
func Fn32405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, c, x, g, h, j, k, y, z, l, n, A, C, o, q, D i
	var E, r, F, d, G, H, J, K, L, N, s, O, e, f, P, t i
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn32470(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != h {
		goto d
	}
	l = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = A + C
	q = n + i(u(o)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != n {
		goto f
	}
	r = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = F
c:
	G = *I(p.Add(a, v(u(c))+4))
	if d == G {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if J != K {
		goto a
	}
	L = Fn32471(m, d, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 1))) = b(s)
	*B(p.Add(a, v(u(d))+108)) = b(s)
a:
	O = *I(p.Add(a, v(u(c))+12))
	e = O + 248
	*I(p.Add(a, v(u(c))+12)) = e
	f = *I(p.Add(a, v(u(c))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-P != 3968 {
		d = e
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = f + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = t
	d = t
	goto c
b:
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = z + j&15*248
	goto e
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = E + o&15*248
	goto g
h:
	m.G0 = c + 16
	return
}
func Fn32594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, c, x, g, h, j, k, y, z, l, n, A, C, o, q, D i
	var E, r, F, d, G, H, J, K, L, N, s, O, e, f, P, t i
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn32618(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != h {
		goto d
	}
	l = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = A + C
	q = n + i(u(o)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != n {
		goto f
	}
	r = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = F
c:
	G = *I(p.Add(a, v(u(c))+4))
	if d == G {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if J != K {
		goto a
	}
	L = Fn32619(m, d, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 1))) = b(s)
	*B(p.Add(a, v(u(d))+108)) = b(s)
a:
	O = *I(p.Add(a, v(u(c))+12))
	e = O + 248
	*I(p.Add(a, v(u(c))+12)) = e
	f = *I(p.Add(a, v(u(c))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-P != 3968 {
		d = e
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = f + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = t
	d = t
	goto c
b:
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = z + j&15*248
	goto e
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = E + o&15*248
	goto g
h:
	m.G0 = c + 16
	return
}
func Fn32721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, g, s, h, t, w, x, k, y, z, A, e, B, c, l i
	var C, D, E, F, G, n, H, o, q, K, f i
	var d j
	_ = x
	r = m.G0
	b = r - 80
	m.G0 = b
	g = Fn30711(m, l0, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		f = g
		goto b
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(b))+44)) = h
	*I(p.Add(a, v(u(b))+40)) = h
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, v(u(l1))+8))
	x = Fn32111(m, b, t, w)
	a = m.M
	k = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if k == y {
		goto e
	}
	e = 0
c:
	if e != 0 {
		goto d
	}
f:
	B = m.G0
	c = B - 32
	m.G0 = c
	l = b + 8
	Fn31801(m, l)
	a = m.M
	C = *I(p.Add(a, u(b)))
	Fn31798(m, c, C)
	a = m.M
	D = Fn31800(m, l, c)
	a = m.M
	if D == 0 {
		goto g
	}
	E = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = E + 44
	Fn32112(m, b)
	a = m.M
g:
	m.G0 = c + 32
	F = Fn32108(m, b, b+40)
	a = m.M
	if F^1 == 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(b))+36))
	n = *I(p.Add(a, v(u(b))+8))
	H = *I(p.Add(a, v(u(b))+12))
	if n == H {
		goto h
	}
	o = n
i:
	q = Fn30711(m, o, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	f = q
b:
	m.G0 = b + 80
	return f
a:
	return 0
d:
	f = 0
	goto b
e:
	z = *I(p.Add(a, v(u(b))+4))
	if k == z {
		e = 1
		goto c
	}
	A = Fn31800(m, b+8, b+48)
	a = m.M
	e = A
	goto c
h:
	o = G
	goto i
}
func Fn32799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn32804(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn32788(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn32788(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn32788(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn32788(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn32798(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn32806(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn33104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, c, x, g, h, j, k, y, z, l, n, A, C, o, q, D i
	var E, r, F, d, G, H, J, K, L, N, s, O, e, f, P, t i
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn33322(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != h {
		goto d
	}
	l = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = A + C
	q = n + i(u(o)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != n {
		goto f
	}
	r = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = F
c:
	G = *I(p.Add(a, v(u(c))+4))
	if d == G {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if J != K {
		goto a
	}
	L = Fn33323(m, d, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 1))) = b(s)
	*B(p.Add(a, v(u(d))+108)) = b(s)
a:
	O = *I(p.Add(a, v(u(c))+12))
	e = O + 248
	*I(p.Add(a, v(u(c))+12)) = e
	f = *I(p.Add(a, v(u(c))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-P != 3968 {
		d = e
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = f + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = t
	d = t
	goto c
b:
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = z + j&15*248
	goto e
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = E + o&15*248
	goto g
h:
	m.G0 = c + 16
	return
}
func Fn33628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, t, g, e i
	var w j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn33140(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn33637(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = i(*B(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 1))))
		t = m.G0
		g = 16
		e = t - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn32841(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return (s ^ -1) & 1
	}
a:
	q = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn32841(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	return 0
}
func Fn33881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, c, x, g, h, j, k, y, z, l, n, A, C, o, q, D i
	var E, r, F, d, G, H, J, K, L, N, s, O, e, f, P, t i
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn33927(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != h {
		goto d
	}
	l = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = A + C
	q = n + i(u(o)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != n {
		goto f
	}
	r = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = F
c:
	G = *I(p.Add(a, v(u(c))+4))
	if d == G {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if J != K {
		goto a
	}
	L = Fn33928(m, d, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 1))) = b(s)
	*B(p.Add(a, v(u(d))+108)) = b(s)
a:
	O = *I(p.Add(a, v(u(c))+12))
	e = O + 248
	*I(p.Add(a, v(u(c))+12)) = e
	f = *I(p.Add(a, v(u(c))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-P != 3968 {
		d = e
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = f + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = t
	d = t
	goto c
b:
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = z + j&15*248
	goto e
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = E + o&15*248
	goto g
h:
	m.G0 = c + 16
	return
}
func Fn34036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var h, k, a, l, n, o, q, r, f, d, s, t, g, e i
	var w j
	_ = n
	h = l6
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	*J(p.Add(c, v(u(a))+36)) = 0
	Fn33896(m, l0, l2, a+36, l1, 0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(c, v(u(a))+32)) = b(h)
	*I(p.Add(c, v(u(a))+28)) = l5
	*I(p.Add(c, v(u(a))+24)) = l4
	*I(p.Add(c, v(u(a))+20)) = l3
	*I(p.Add(c, v(u(a))+16)) = l2
	*I(p.Add(c, v(u(a))+12)) = l1
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = l1
	n = Fn34037(m, a+36, a+8, a+4, a)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		s = i(*B(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 1))))
		t = m.G0
		g = 16
		e = t - g
		m.G0 = e
		*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 36
		Fn32841(m, e+12)
		c = m.M
		m.G0 = e + g
		m.G0 = a + 48
		return (s ^ -1) & 1
	}
a:
	q = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = m.G0
	f = 16
	d = r - f
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 36
	Fn32841(m, d+12)
	c = m.M
	m.G0 = d + f
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	return 0
}
func Fn34056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, g, s, h, t, w, x, k, y, z, A, e, B, c, l i
	var C, D, E, F, G, n, H, o, q, K, f i
	var d j
	_ = x
	r = m.G0
	b = r - 80
	m.G0 = b
	g = Fn29357(m, l0, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		f = g
		goto b
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(b))+44)) = h
	*I(p.Add(a, v(u(b))+40)) = h
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, v(u(l1))+8))
	x = Fn34061(m, b, t, w)
	a = m.M
	k = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if k == y {
		goto e
	}
	e = 0
c:
	if e != 0 {
		goto d
	}
f:
	B = m.G0
	c = B - 32
	m.G0 = c
	l = b + 8
	Fn33715(m, l)
	a = m.M
	C = *I(p.Add(a, u(b)))
	Fn33712(m, c, C)
	a = m.M
	D = Fn33714(m, l, c)
	a = m.M
	if D == 0 {
		goto g
	}
	E = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = E + 44
	Fn34062(m, b)
	a = m.M
g:
	m.G0 = c + 32
	F = Fn34058(m, b, b+40)
	a = m.M
	if F^1 == 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(b))+36))
	n = *I(p.Add(a, v(u(b))+8))
	H = *I(p.Add(a, v(u(b))+12))
	if n == H {
		goto h
	}
	o = n
i:
	q = Fn29357(m, o, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	f = q
b:
	m.G0 = b + 80
	return f
a:
	return 0
d:
	f = 0
	goto b
e:
	z = *I(p.Add(a, v(u(b))+4))
	if k == z {
		e = 1
		goto c
	}
	A = Fn33714(m, b+8, b+48)
	a = m.M
	e = A
	goto c
h:
	o = G
	goto i
}
func Fn34193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, c, t, e, f, g, w, h, d, x, j, y, k, l i
	var z, n, o, q, A, C i
	_ = A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = s
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == t {
		goto c
	}
	e = c + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	g = c + 12
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if w != 0 {
		goto d
	}
	h = 24
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + h
	d = Fn34213(m, l6, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+8)) = j
	y = i(*B(p.Add(a, u(g))))
	if y != 0 {
		goto f
	}
	k = 24
g:
	*I(p.Add(a, v(u(b))+12)) = j + k
	l = Fn34213(m, l6, l1, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
h:
	if l != 0 {
		goto j
	}
	n = l3
k:
	if d != 0 {
		goto l
	}
	o = l3
m:
	if d != 0 {
		goto n
	}
	q = l4
o:
	A = Fn34191(m, q, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	c = c + 16
	goto b
c:
	m.G0 = b + 16
	return
d:
	h = 0
	goto e
a:
	return
f:
	k = 0
	goto g
j:
	n = l5
	goto k
l:
	o = n
	goto m
n:
	q = o
	goto o
}
func Fn34264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, t, w, x, y, b, z, c, g, h, k, A, B i
	var l, e, n, o, C, D, E, F, G, H, K, f, L i
	var N, O, P, Q j
	q = m.G0
	d = q - 32
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, u(l0)))
	t = Fn34265(m, l0, (r-s)>>5+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, u(l0)))
	b = Fn34266(m, d+12, t, (x-y)>>5, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
	g = 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = O
	h = 16
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = P
	k = 24
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = Q
	*I(p.Add(a, v(u(b))+8)) = c + 32
	A = *I(p.Add(a, v(u(b))+4))
	B = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, u(l0)))
	e = B - l
	n = A - e
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, n, l, e)
b:
	*I(p.Add(a, v(u(b))+4)) = n
	o = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = o
	C = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = C
	*I(p.Add(a, v(u(b))+4)) = o
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = E
	*I(p.Add(a, v(u(b))+8)) = D
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(b))+12)) = F
	H = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = H
	K = *I(p.Add(a, v(u(l0))+4))
	Fn34271(m, b)
	a = m.M
	f = *I(p.Add(a, u(b)))
	if f == 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, f, L-f)
	a = m.M
c:
	m.G0 = d + 32
	return K
a:
	return 0
}
func Fn34393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, c, x, g, h, j, k, y, z, l, n, A, C, o, q, D i
	var E, r, F, d, G, H, J, K, L, N, s, O, e, f, P, t i
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn34454(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != h {
		goto d
	}
	l = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = A + C
	q = n + i(u(o)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != n {
		goto f
	}
	r = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = F
c:
	G = *I(p.Add(a, v(u(c))+4))
	if d == G {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if J != K {
		goto a
	}
	L = Fn34455(m, d, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 1))) = b(s)
	*B(p.Add(a, v(u(d))+108)) = b(s)
a:
	O = *I(p.Add(a, v(u(c))+12))
	e = O + 248
	*I(p.Add(a, v(u(c))+12)) = e
	f = *I(p.Add(a, v(u(c))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-P != 3968 {
		d = e
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = f + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = t
	d = t
	goto c
b:
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = z + j&15*248
	goto e
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = E + o&15*248
	goto g
h:
	m.G0 = c + 16
	return
}
func Fn34578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, c, x, g, h, j, k, y, z, l, n, A, C, o, q, D i
	var E, r, F, d, G, H, J, K, L, N, s, O, e, f, P, t i
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn34602(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	y = *I(p.Add(a, v(u(l0))+8))
	if y != h {
		goto d
	}
	l = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = A + C
	q = n + i(u(o)>>2)&1073741820
	D = *I(p.Add(a, v(u(l0))+8))
	if D != n {
		goto f
	}
	r = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = F
c:
	G = *I(p.Add(a, v(u(c))+4))
	if d == G {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if J != K {
		goto a
	}
	L = Fn34603(m, d, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 1))) = b(s)
	*B(p.Add(a, v(u(d))+108)) = b(s)
a:
	O = *I(p.Add(a, v(u(c))+12))
	e = O + 248
	*I(p.Add(a, v(u(c))+12)) = e
	f = *I(p.Add(a, v(u(c))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-P != 3968 {
		d = e
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = f + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = t
	d = t
	goto c
b:
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = z + j&15*248
	goto e
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = E + o&15*248
	goto g
h:
	m.G0 = c + 16
	return
}
func Fn34705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, g, s, h, t, w, x, k, y, z, A, e, B, c, l i
	var C, D, E, F, G, n, H, o, q, K, f i
	var d j
	_ = x
	r = m.G0
	b = r - 80
	m.G0 = b
	g = Fn30373(m, l0, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		f = g
		goto b
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(b))+44)) = h
	*I(p.Add(a, v(u(b))+40)) = h
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, v(u(l1))+8))
	x = Fn34061(m, b, t, w)
	a = m.M
	k = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if k == y {
		goto e
	}
	e = 0
c:
	if e != 0 {
		goto d
	}
f:
	B = m.G0
	c = B - 32
	m.G0 = c
	l = b + 8
	Fn33715(m, l)
	a = m.M
	C = *I(p.Add(a, u(b)))
	Fn33712(m, c, C)
	a = m.M
	D = Fn33714(m, l, c)
	a = m.M
	if D == 0 {
		goto g
	}
	E = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = E + 44
	Fn34062(m, b)
	a = m.M
g:
	m.G0 = c + 32
	F = Fn34058(m, b, b+40)
	a = m.M
	if F^1 == 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(b))+36))
	n = *I(p.Add(a, v(u(b))+8))
	H = *I(p.Add(a, v(u(b))+12))
	if n == H {
		goto h
	}
	o = n
i:
	q = Fn30373(m, o, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	f = q
b:
	m.G0 = b + 80
	return f
a:
	return 0
d:
	f = 0
	goto b
e:
	z = *I(p.Add(a, v(u(b))+4))
	if k == z {
		e = 1
		goto c
	}
	A = Fn33714(m, b+8, b+48)
	a = m.M
	e = A
	goto c
h:
	o = G
	goto i
}
func Fn35160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, e, f, o, g, c, q, r, s, t, w, x, y, z, A i
	var B, C, E, F, G, H, K i
	var h j
	var L, N, O, P, k, l d
	n = m.G0
	b = n - 32
	m.G0 = b
	h = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = h
	*J(p.Add(a, v(u(b))+16)) = h
	*I(p.Add(a, v(u(b))+8)) = 10841392
	e = 8
	f = b + e
	o = m.G0
	g = 16
	c = o - g
	m.G0 = c
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, u(c))) = N
	Fn29842(m, c+e, c)
	a = m.M
	O = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = O
	P = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = P
	m.G0 = c + g
	k = *D(p.Add(a, v(u(b))+24))
	l = *D(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = l
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8))) = k
	A = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = l
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8))) = k
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn35217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, e, b, f, g, k, l, n i
	var d j
	h = m.G0
	c = h - 112
	m.G0 = c
	e = 0
b:
	b = c + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841468
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = f
	g = e + 56
	if g != 112 {
		e = g
		goto b
	}
	Fn35182(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn35182(m, l0, c+56)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn35183(m, c, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 112
		return
	}
a:
	return
}
func Fn36002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, c, t, e, f, g, w, h, d, x, j, y, k, l i
	var z, n, o, q, A, C i
	_ = A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = s
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == t {
		goto c
	}
	e = c + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	g = c + 12
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if w != 0 {
		goto d
	}
	h = 24
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + h
	d = Fn36008(m, l6, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+8)) = j
	y = i(*B(p.Add(a, u(g))))
	if y != 0 {
		goto f
	}
	k = 24
g:
	*I(p.Add(a, v(u(b))+12)) = j + k
	l = Fn36008(m, l6, l1, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
h:
	if l != 0 {
		goto j
	}
	n = l3
k:
	if d != 0 {
		goto l
	}
	o = l3
m:
	if d != 0 {
		goto n
	}
	q = l4
o:
	A = Fn34191(m, q, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	c = c + 16
	goto b
c:
	m.G0 = b + 16
	return
d:
	h = 0
	goto e
a:
	return
f:
	k = 0
	goto g
j:
	n = l5
	goto k
l:
	o = n
	goto m
n:
	q = o
	goto o
}
func Fn36554(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var g, c, d, e, h, k, l, n, o, q, r, s, t, w, f, x i
	var y, z, A j
	_ = q
	g = m.G0
	c = g - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	*I(p.Add(a, u(l0))) = 10845544
	d = l0 + 4
	e = Fn9012(m, 88)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l2
	*D(p.Add(a, u(c))) = l1
	k = Fn33722(m, e, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = k
	if f == 0 {
		goto e
	}
	Fn9018(m, f, 88)
	a = m.M
e:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(x)
c:
	m.G0 = c + 16
	return l0
a:
	w = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn36557(m, d, 0)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
b:
	o = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	if o == 0 {
		goto f
	}
	m.ExcPending = 1
	goto a
d:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, e, 88)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto b
f:
	m.G0 = c
	q = Fn9042(m, i(z))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(s)
	Fn9043(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn37009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, c, q, g, r, h, s i
	var t, w j
	var k, x, l, y, n d
	o = m.G0
	b = o - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e == f {
		goto b
	}
	c = Fn36718(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = t | 2199023255552
	k = d(0)
	g = *I(p.Add(a, v(u(c))+8))
	if g == 0 {
		l = k
		goto c
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	l = x
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	Fn36668(m, l0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	w = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = w | 2199023255552
	h = *I(p.Add(a, v(u(c))+8))
	if h == 0 {
		n = k
		goto d
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	n = y
d:
	*D(p.Add(a, v(u(b))+8)) = n
	Fn36669(m, l0, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(e != f)
a:
	return 0
}
func Fn37240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 144
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 144
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(144))
	if y < 145 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*144
f:
	if j < 0 {
		goto b
	}
	Fn37245(m, l0, l3, z, k)
	j = j + -1
	k = k + -144
	goto f
g:
	d = base.I32_div_s(l1-l0, i(144))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(144))
	base.MemoryCopy(m, a, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	ad = m.G0
	E = 144
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*144
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 144
	L = Fn37229(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn37229(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(144))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(144))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*144
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 144
	U = Fn37229(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn37229(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(144))
a:
	m.G0 = b + 144
k:
	a = a + 144
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(144))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn37239(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn37247(m, l0, x, l3, h)
	x = x + -144
	h = h + -1
	goto x
}
func Fn37262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 144
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 144
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(144))
	if y < 145 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*144
f:
	if j < 0 {
		goto b
	}
	Fn37265(m, l0, l3, z, k)
	j = j + -1
	k = k + -144
	goto f
g:
	d = base.I32_div_s(l1-l0, i(144))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 92
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(144))
	base.MemoryCopy(m, a, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	ad = m.G0
	E = 144
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*144
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 144
	L = Fn37251(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn37251(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(144))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(144))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*144
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 144
	U = Fn37251(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn37251(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(144))
a:
	m.G0 = b + 144
k:
	a = a + 144
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(144))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn37261(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn37267(m, l0, x, l3, h)
	x = x + -144
	h = h + -1
	goto x
}
func Fn37280(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, d, b, g, o, q, h, r, j, c, s, t, w, e, k i
	var f, x i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, v(u(l0))+4))
	d = l
	b = n
b:
	g = (d - b) >> 2
	if !(u(g) < 3) {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn9018(m, o, 4096)
		a = m.M
		q = *I(p.Add(a, v(u(l0))+4))
		h = q + 4
		*I(p.Add(a, v(u(l0))+4)) = h
		r = *I(p.Add(a, v(u(l0))+8))
		d = r
		b = h
		goto b
	}
	switch g + -1 {
	case 0:
		j = 512
		goto a
	case 1:
		goto c
	default:
	}
d:
	c = b
e:
	if c == d {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9018(m, s, 4096)
	a = m.M
	c = c + 4
	goto e
a:
	*I(p.Add(a, v(u(l0))+16)) = j
	goto d
c:
	j = 1024
	goto a
f:
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	e = w
g:
	if e != t {
		k = e + -4
		*I(p.Add(a, v(u(l0))+8)) = k
		e = k
		goto g
	}
h:
	f = *I(p.Add(a, u(l0)))
	if f == 0 {
		goto i
	}
	x = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, f, x-f)
	a = m.M
i:
	return l0
	goto h
}
func Fn37435(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, d, b, g, o, q, h, r, j, c, s, t, w, e, k i
	var f, x i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, v(u(l0))+4))
	d = l
	b = n
b:
	g = (d - b) >> 2
	if !(u(g) < 3) {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn9018(m, o, 4096)
		a = m.M
		q = *I(p.Add(a, v(u(l0))+4))
		h = q + 4
		*I(p.Add(a, v(u(l0))+4)) = h
		r = *I(p.Add(a, v(u(l0))+8))
		d = r
		b = h
		goto b
	}
	switch g + -1 {
	case 0:
		j = 512
		goto a
	case 1:
		goto c
	default:
	}
d:
	c = b
e:
	if c == d {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9018(m, s, 4096)
	a = m.M
	c = c + 4
	goto e
a:
	*I(p.Add(a, v(u(l0))+16)) = j
	goto d
c:
	j = 1024
	goto a
f:
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	e = w
g:
	if e != t {
		k = e + -4
		*I(p.Add(a, v(u(l0))+8)) = k
		e = k
		goto g
	}
h:
	f = *I(p.Add(a, u(l0)))
	if f == 0 {
		goto i
	}
	x = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, f, x-f)
	a = m.M
i:
	return l0
	goto h
}
func Fn37792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, e, r, s, t, w, f, b, g, x, h, j, k, y i
	var z, A, C, D, E, F, G, H, l, J, d, K, L, c i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 3 {
		c = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if u(e) < 2 {
		c = 1
		goto a
	}
	if e != 2 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = m.G0
	f = 32
	b = w - f
	m.G0 = b
	g = b + 16
	Fn29839(m, s, g)
	a = m.M
	Fn29839(m, t+-24, b)
	a = m.M
	x = Fn29840(m, g, b)
	a = m.M
	m.G0 = b + f
	if x != 0 {
		goto c
	}
e:
	h = *I(p.Add(a, v(u(l0))+8))
	j = 1
	k = h | j
	*I(p.Add(a, v(u(l0))+8)) = k
	if u(j) < u(h) {
		d = k
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = Fn29337(m, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = Fn29337(m, D, E+-24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
f:
	H = *I(p.Add(a, v(u(l0))+8))
	l = H | 2
	*I(p.Add(a, v(u(l0))+8)) = l
	d = l
d:
	if d == 3 {
		c = 0
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	c = L ^ 1
a:
	return c & 1
b:
	return 0
c:
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto d
}
func Fn37829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, w, g, x, h, j, y, b, z, A, k, l, n i
	var o, C, E, F, G, H, J, K, L, N, q, O, e, P, Q, c i
	var R, S d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 3 {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if u(f) < 2 {
		c = 1
		goto a
	}
	if f != 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = x + -24
	j = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	R = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = S
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == j {
		k = j
		goto f
	}
	A = Fn29440(m, g, h)
	a = m.M
	k = A
f:
	m.G0 = b + 16
	if k != 0 {
		goto c
	}
e:
	l = *I(p.Add(a, v(u(l0))+8))
	n = 1
	o = l | n
	*I(p.Add(a, v(u(l0))+8)) = o
	if u(n) < u(l) {
		e = o
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29384(m, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29384(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto c
	}
g:
	N = *I(p.Add(a, v(u(l0))+8))
	q = N | 2
	*I(p.Add(a, v(u(l0))+8)) = q
	e = q
d:
	if e == 3 {
		c = 0
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	c = Q ^ 1
a:
	return c & 1
b:
	return 0
c:
	O = *I(p.Add(a, v(u(l0))+8))
	e = O
	goto d
}
func Fn38102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var x, c, y, z, A, h, C, D, E, F, d, k, l, e, G, H i
	var K, L, n, N, O, P, o, Q, R, S, T, f, q, r, g, U i
	var V, W, X, s, Y, Z, aa, t, w i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	_, _ = O, Z
	x = m.G0
	c = x - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c, l2, i(168))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	z = *I(p.Add(a, v(u(l4))+220))
	if z != 1 {
		goto a
	}
	A = Fn29563(m, l0)
	a = m.M
	if A == 2 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	E = Fn35440(m, l5)
	a = m.M
	F = Fn29558(m, C, D, E)
	a = m.M
	d = l4 + 32
	switch F + 1 {
	case 0:
		goto h
	case 1:
		l = 0
		goto i
	case 2:
		k = 2
		goto b
	default:
	}
j:
	*I(p.Add(a, v(u(c))+16)) = 5
	*I(p.Add(a, v(u(c))+96)) = 3
	t = 64
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, u(c))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	*J(p.Add(a, v(u(c))+56)) = ad
	w = 136
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	*J(p.Add(a, v(u(c))+120)) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ai
	l = 1
i:
	if l == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+32))
	if u(e+-1) < 2 {
		goto k
	}
	G = *I(p.Add(a, v(u(c))+96))
	if 1 < u(G+-1) {
		goto l
	}
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = H
l:
	K = base.B2i32(e != 3)
	*B(p.Add(a, v(u(c))+92)) = b(K)
	if e != 3 {
		goto m
	}
	*I(p.Add(a, v(u(c))+32)) = 4
m:
	L = *I(p.Add(a, v(u(c))+96))
	switch L + -2 {
	case 0:
		goto n
	case 1:
		n = 4
		goto c
	default:
	}
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = Fn38093(m, N, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
a:
	if y != 1 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	S = Fn35441(m, l5)
	a = m.M
	T = Fn29558(m, Q, R, S)
	a = m.M
	f = l4 + 32
	switch T + 1 {
	case 0:
		goto p
	case 1:
		r = 0
		goto q
	case 2:
		q = 2
		goto f
	default:
	}
r:
	*I(p.Add(a, v(u(c))+16)) = 5
	*I(p.Add(a, v(u(c))+32)) = 3
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, u(c))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l4+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	*J(p.Add(a, v(u(c))+120)) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aq
	r = 1
q:
	if r == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(c))+32))
	if u(g+-1) < 2 {
		goto s
	}
	U = *I(p.Add(a, v(u(c))+96))
	if 1 < u(U+-1) {
		goto t
	}
s:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = V
t:
	W = base.B2i32(g != 3)
	*B(p.Add(a, v(u(c))+92)) = b(W)
	if g != 3 {
		goto u
	}
	*I(p.Add(a, v(u(c))+32)) = 4
u:
	X = *I(p.Add(a, v(u(c))+96))
	switch X + -2 {
	case 0:
		goto v
	case 1:
		s = 4
		goto g
	default:
	}
w:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Z = Fn38093(m, Y, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
e:
	m.G0 = c + 176
	return
b:
	*I(p.Add(a, v(u(c))+32)) = k
	goto j
h:
	k = 1
	goto b
c:
	*I(p.Add(a, v(u(c))+96)) = n
	goto o
n:
	n = 1
	goto c
d:
	return
f:
	*I(p.Add(a, v(u(c))+96)) = q
	goto r
p:
	q = 1
	goto f
g:
	*I(p.Add(a, v(u(c))+96)) = s
	goto w
v:
	s = 1
	goto g
}
func Fn38410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, c, z, A, C, h, D, E, F, G, d, k, l, e, H, K i
	var L, N, n, O, P, Q, o, R, S, T, U, f, q, r, s, t i
	var g, V, W, X, Y, w, Z, aa, ab, x i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar j
	_, _ = P, aa
	y = m.G0
	c = y - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c, l2, i(168))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	A = *I(p.Add(a, v(u(l4))+244))
	if A != 1 {
		goto a
	}
	C = Fn30044(m, l0)
	a = m.M
	if C == 2 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	F = Fn35833(m, l5)
	a = m.M
	G = Fn30039(m, l5, D, E, F)
	a = m.M
	d = l4 + 56
	switch G + 1 {
	case 0:
		goto h
	case 1:
		l = 0
		goto i
	case 2:
		k = 2
		goto b
	default:
	}
j:
	*I(p.Add(a, v(u(c))+16)) = 5
	*I(p.Add(a, v(u(c))+96)) = 3
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, u(c))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	*J(p.Add(a, v(u(c))+56)) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	*J(p.Add(a, v(u(c))+120)) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aj
	l = 1
i:
	if l == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+32))
	if u(e+-1) < 2 {
		goto k
	}
	H = *I(p.Add(a, v(u(c))+96))
	if 1 < u(H+-1) {
		goto l
	}
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = K
l:
	L = base.B2i32(e != 3)
	*B(p.Add(a, v(u(c))+92)) = b(L)
	if e != 3 {
		goto m
	}
	*I(p.Add(a, v(u(c))+32)) = 4
m:
	N = *I(p.Add(a, v(u(c))+96))
	switch N + -2 {
	case 0:
		goto n
	case 1:
		n = 4
		goto c
	default:
	}
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn38401(m, O, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
a:
	if z != 1 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	T = Fn35834(m, l5)
	a = m.M
	U = Fn30039(m, l5, R, S, T)
	a = m.M
	f = l4 + 56
	switch U + 1 {
	case 0:
		goto p
	case 1:
		t = 0
		goto q
	case 2:
		q = 2
		goto f
	default:
	}
r:
	*I(p.Add(a, v(u(c))+16)) = 5
	*I(p.Add(a, v(u(c))+32)) = 3
	x = 72
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, u(c))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	*J(p.Add(a, v(u(c))+120)) = ap
	r = 128
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = aq
	s = 136
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = ar
	t = 1
q:
	if t == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(c))+32))
	if u(g+-1) < 2 {
		goto s
	}
	V = *I(p.Add(a, v(u(c))+96))
	if 1 < u(V+-1) {
		goto t
	}
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = W
t:
	X = base.B2i32(g != 3)
	*B(p.Add(a, v(u(c))+92)) = b(X)
	if g != 3 {
		goto u
	}
	*I(p.Add(a, v(u(c))+32)) = 4
u:
	Y = *I(p.Add(a, v(u(c))+96))
	switch Y + -2 {
	case 0:
		goto v
	case 1:
		w = 4
		goto g
	default:
	}
w:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = Fn38401(m, Z, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
e:
	m.G0 = c + 176
	return
b:
	*I(p.Add(a, v(u(c))+32)) = k
	goto j
h:
	k = 1
	goto b
c:
	*I(p.Add(a, v(u(c))+96)) = n
	goto o
n:
	n = 1
	goto c
d:
	return
f:
	*I(p.Add(a, v(u(c))+96)) = q
	goto r
p:
	q = 1
	goto f
g:
	*I(p.Add(a, v(u(c))+96)) = w
	goto w
v:
	w = 1
	goto g
}
func Fn38624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, l, C, n, E, o, q, F, c, G, H, r, e, J i
	var K, L, N, O, P, f, Q, s, R, S, T, t, w, k, U, V i
	var g, W, X, Y, Z, aa, ab, x, h, ac, ad, j i
	var ae, af d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y == 3 {
		j = 0
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	l = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if u(l) < 2 {
		j = 1
		goto a
	}
	if l != 2 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = E + -24
	q = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ae
	af = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, u(c))) = af
	G = Fn29370(m, c+8, c)
	a = m.M
	if G == q {
		r = q
		goto e
	}
	H = Fn29440(m, n, o)
	a = m.M
	r = H
e:
	m.G0 = c + 16
	if r == 0 {
		goto c
	}
	e = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 2, 1))))
	if K != 70 {
		goto f
	}
	L = 1
	*B(p.Add(a, v(u(e))+9)) = b(L)
g:
	P = *I(p.Add(a, v(u(l0))+8))
	h = P
b:
	if h == 3 {
		j = 0
		goto a
	}
	ac = *I(p.Add(a, u(l0)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 9, 1))))
	j = ad ^ 1
a:
	return j & 1
d:
	return 0
c:
	f = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 2, 1))))
	if s == 70 {
		goto h
	}
	if s != 48 {
		goto i
	}
h:
	R = 1
	*B(p.Add(a, v(u(f))+9)) = b(R)
j:
	t = *I(p.Add(a, v(u(l0))+8))
	w = 1
	k = t | w
	*I(p.Add(a, v(u(l0))+8)) = k
	if u(w) < u(t) {
		h = k
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if V == 0 {
		h = k
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 5, 1))))
	if X != 70 {
		goto k
	}
	Y = 1
	*B(p.Add(a, v(u(g))+9)) = b(Y)
l:
	ab = *I(p.Add(a, v(u(l0))+8))
	x = ab | 2
	*I(p.Add(a, v(u(l0))+8)) = x
	h = x
	goto b
f:
	N = i(*B(p.Add(a, v(u(e))+2)))
	if 245 < u((N+-58)&255) {
		goto m
	}
	O = 48
	*B(p.Add(a, v(u(e))+2)) = b(O)
m:
	goto g
i:
	S = i(*B(p.Add(a, v(u(f))+2)))
	if 246 < u((S+-58)&255) {
		goto n
	}
	T = 49
	*B(p.Add(a, v(u(f))+2)) = b(T)
n:
	goto j
k:
	Z = i(*B(p.Add(a, v(u(g))+5)))
	if 245 < u((Z+-58)&255) {
		goto o
	}
	aa = 48
	*B(p.Add(a, v(u(g))+5)) = b(aa)
o:
	goto l
}
func Fn38697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var x, c, y, z, A, h, C, D, E, F, d, k, l, e, G, H i
	var K, L, n, N, O, P, o, Q, R, S, T, f, q, r, g, U i
	var V, W, X, s, Y, Z, aa, t, w i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	_, _ = O, Z
	x = m.G0
	c = x - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c, l2, i(168))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	z = *I(p.Add(a, v(u(l4))+220))
	if z != 1 {
		goto a
	}
	A = Fn29563(m, l0)
	a = m.M
	if A == 2 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	E = Fn35440(m, l5)
	a = m.M
	F = Fn29558(m, C, D, E)
	a = m.M
	d = l4 + 32
	switch F + 1 {
	case 0:
		goto h
	case 1:
		l = 0
		goto i
	case 2:
		k = 2
		goto b
	default:
	}
j:
	*I(p.Add(a, v(u(c))+16)) = 5
	*I(p.Add(a, v(u(c))+96)) = 3
	t = 64
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l4+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, u(c))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	*J(p.Add(a, v(u(c))+56)) = ad
	w = 136
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l4+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	*J(p.Add(a, v(u(c))+120)) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ai
	l = 1
i:
	if l == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+32))
	if u(e+-1) < 2 {
		goto k
	}
	G = *I(p.Add(a, v(u(c))+96))
	if 1 < u(G+-1) {
		goto l
	}
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = H
l:
	K = base.B2i32(e != 3)
	*B(p.Add(a, v(u(c))+92)) = b(K)
	if e != 3 {
		goto m
	}
	*I(p.Add(a, v(u(c))+32)) = 4
m:
	L = *I(p.Add(a, v(u(c))+96))
	switch L + -2 {
	case 0:
		goto n
	case 1:
		n = 4
		goto c
	default:
	}
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = Fn38688(m, N, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
a:
	if y != 1 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	S = Fn35441(m, l5)
	a = m.M
	T = Fn29558(m, Q, R, S)
	a = m.M
	f = l4 + 32
	switch T + 1 {
	case 0:
		goto p
	case 1:
		r = 0
		goto q
	case 2:
		q = 2
		goto f
	default:
	}
r:
	*I(p.Add(a, v(u(c))+16)) = 5
	*I(p.Add(a, v(u(c))+32)) = 3
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, u(c))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l4+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	*J(p.Add(a, v(u(c))+120)) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aq
	r = 1
q:
	if r == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(c))+32))
	if u(g+-1) < 2 {
		goto s
	}
	U = *I(p.Add(a, v(u(c))+96))
	if 1 < u(U+-1) {
		goto t
	}
s:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = V
t:
	W = base.B2i32(g != 3)
	*B(p.Add(a, v(u(c))+92)) = b(W)
	if g != 3 {
		goto u
	}
	*I(p.Add(a, v(u(c))+32)) = 4
u:
	X = *I(p.Add(a, v(u(c))+96))
	switch X + -2 {
	case 0:
		goto v
	case 1:
		s = 4
		goto g
	default:
	}
w:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Z = Fn38688(m, Y, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
e:
	m.G0 = c + 176
	return
b:
	*I(p.Add(a, v(u(c))+32)) = k
	goto j
h:
	k = 1
	goto b
c:
	*I(p.Add(a, v(u(c))+96)) = n
	goto o
n:
	n = 1
	goto c
d:
	return
f:
	*I(p.Add(a, v(u(c))+96)) = q
	goto r
p:
	q = 1
	goto f
g:
	*I(p.Add(a, v(u(c))+96)) = s
	goto w
v:
	s = 1
	goto g
}
func Fn38826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn38829(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn38815(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn38815(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn38815(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn38815(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn38825(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn38831(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn38867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, k, y, z, A, C, l, c, n, D, d, E, F, G i
	var H, J, K, e, L, o, N, O, P, q, r, j, Q, R, f, S i
	var T, U, V, W, X, s, g, Y, Z, h i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == 3 {
		h = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	k = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if u(k) < 2 {
		h = 1
		goto a
	}
	if k != 2 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = m.G0
	l = 32
	c = C - l
	m.G0 = c
	n = c + 16
	Fn29839(m, z, n)
	a = m.M
	Fn29839(m, A+-24, c)
	a = m.M
	D = Fn29840(m, n, c)
	a = m.M
	m.G0 = c + l
	if D == 0 {
		goto c
	}
	d = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 2, 1))))
	if F != 70 {
		goto e
	}
	G = 1
	*B(p.Add(a, v(u(d))+9)) = b(G)
f:
	K = *I(p.Add(a, v(u(l0))+8))
	g = K
b:
	if g == 3 {
		h = 0
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 9, 1))))
	h = Z ^ 1
a:
	return h & 1
d:
	return 0
c:
	e = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 2, 1))))
	if o == 70 {
		goto g
	}
	if o != 48 {
		goto h
	}
g:
	N = 1
	*B(p.Add(a, v(u(e))+9)) = b(N)
i:
	q = *I(p.Add(a, v(u(l0))+8))
	r = 1
	j = q | r
	*I(p.Add(a, v(u(l0))+8)) = j
	if u(r) < u(q) {
		g = j
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if R == 0 {
		g = j
		goto b
	}
	f = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 5, 1))))
	if T != 70 {
		goto j
	}
	U = 1
	*B(p.Add(a, v(u(f))+9)) = b(U)
k:
	X = *I(p.Add(a, v(u(l0))+8))
	s = X | 2
	*I(p.Add(a, v(u(l0))+8)) = s
	g = s
	goto b
e:
	H = i(*B(p.Add(a, v(u(d))+2)))
	if 245 < u((H+-58)&255) {
		goto l
	}
	J = 48
	*B(p.Add(a, v(u(d))+2)) = b(J)
l:
	goto f
h:
	O = i(*B(p.Add(a, v(u(e))+2)))
	if 246 < u((O+-58)&255) {
		goto m
	}
	P = 49
	*B(p.Add(a, v(u(e))+2)) = b(P)
m:
	goto i
j:
	V = i(*B(p.Add(a, v(u(f))+5)))
	if 245 < u((V+-58)&255) {
		goto n
	}
	W = 48
	*B(p.Add(a, v(u(f))+5)) = b(W)
n:
	goto k
}
func Fn38940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, c, z, A, C, h, D, E, F, G, d, k, l, e, H, K i
	var L, N, n, O, P, Q, o, R, S, T, U, f, q, r, s, t i
	var g, V, W, X, Y, w, Z, aa, ab, x i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar j
	_, _ = P, aa
	y = m.G0
	c = y - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c, l2, i(168))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	A = *I(p.Add(a, v(u(l4))+244))
	if A != 1 {
		goto a
	}
	C = Fn30044(m, l0)
	a = m.M
	if C == 2 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	F = Fn35833(m, l5)
	a = m.M
	G = Fn30039(m, l5, D, E, F)
	a = m.M
	d = l4 + 56
	switch G + 1 {
	case 0:
		goto h
	case 1:
		l = 0
		goto i
	case 2:
		k = 2
		goto b
	default:
	}
j:
	*I(p.Add(a, v(u(c))+16)) = 5
	*I(p.Add(a, v(u(c))+96)) = 3
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, u(c))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	*J(p.Add(a, v(u(c))+56)) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	*J(p.Add(a, v(u(c))+120)) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aj
	l = 1
i:
	if l == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+32))
	if u(e+-1) < 2 {
		goto k
	}
	H = *I(p.Add(a, v(u(c))+96))
	if 1 < u(H+-1) {
		goto l
	}
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = K
l:
	L = base.B2i32(e != 3)
	*B(p.Add(a, v(u(c))+92)) = b(L)
	if e != 3 {
		goto m
	}
	*I(p.Add(a, v(u(c))+32)) = 4
m:
	N = *I(p.Add(a, v(u(c))+96))
	switch N + -2 {
	case 0:
		goto n
	case 1:
		n = 4
		goto c
	default:
	}
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = Fn38931(m, O, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
a:
	if z != 1 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	T = Fn35834(m, l5)
	a = m.M
	U = Fn30039(m, l5, R, S, T)
	a = m.M
	f = l4 + 56
	switch U + 1 {
	case 0:
		goto p
	case 1:
		t = 0
		goto q
	case 2:
		q = 2
		goto f
	default:
	}
r:
	*I(p.Add(a, v(u(c))+16)) = 5
	*I(p.Add(a, v(u(c))+32)) = 3
	x = 72
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, u(c))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	*J(p.Add(a, v(u(c))+120)) = ap
	r = 128
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = aq
	s = 136
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = ar
	t = 1
q:
	if t == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(c))+32))
	if u(g+-1) < 2 {
		goto s
	}
	V = *I(p.Add(a, v(u(c))+96))
	if 1 < u(V+-1) {
		goto t
	}
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = W
t:
	X = base.B2i32(g != 3)
	*B(p.Add(a, v(u(c))+92)) = b(X)
	if g != 3 {
		goto u
	}
	*I(p.Add(a, v(u(c))+32)) = 4
u:
	Y = *I(p.Add(a, v(u(c))+96))
	switch Y + -2 {
	case 0:
		goto v
	case 1:
		w = 4
		goto g
	default:
	}
w:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = Fn38931(m, Z, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
e:
	m.G0 = c + 176
	return
b:
	*I(p.Add(a, v(u(c))+32)) = k
	goto j
h:
	k = 1
	goto b
c:
	*I(p.Add(a, v(u(c))+96)) = n
	goto o
n:
	n = 1
	goto c
d:
	return
f:
	*I(p.Add(a, v(u(c))+96)) = q
	goto r
p:
	q = 1
	goto f
g:
	*I(p.Add(a, v(u(c))+96)) = w
	goto w
v:
	w = 1
	goto g
}
func Fn39076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn39079(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn39065(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn39065(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn39065(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn39065(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn39075(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn39081(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn39135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, w, g, x, h, j, y, b, z, A, k, l, n i
	var o, C, E, F, G, H, J, K, L, N, q, O, e, P, Q, c i
	var R, S d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 3 {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if u(f) < 2 {
		c = 1
		goto a
	}
	if f != 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = x + -24
	j = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	R = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = S
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == j {
		k = j
		goto f
	}
	A = Fn29440(m, g, h)
	a = m.M
	k = A
f:
	m.G0 = b + 16
	if k != 0 {
		goto c
	}
e:
	l = *I(p.Add(a, v(u(l0))+8))
	n = 1
	o = l | n
	*I(p.Add(a, v(u(l0))+8)) = o
	if u(n) < u(l) {
		e = o
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29384(m, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29384(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto c
	}
g:
	N = *I(p.Add(a, v(u(l0))+8))
	q = N | 2
	*I(p.Add(a, v(u(l0))+8)) = q
	e = q
d:
	if e == 3 {
		c = 0
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	c = Q ^ 1
a:
	return c & 1
b:
	return 0
c:
	O = *I(p.Add(a, v(u(l0))+8))
	e = O
	goto d
}
func Fn39194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, e, r, s, t, w, f, b, g, x, h, j, k, y i
	var z, A, C, D, E, F, G, H, l, J, d, K, L, c i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 3 {
		c = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if u(e) < 2 {
		c = 1
		goto a
	}
	if e != 2 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = m.G0
	f = 32
	b = w - f
	m.G0 = b
	g = b + 16
	Fn29839(m, s, g)
	a = m.M
	Fn29839(m, t+-24, b)
	a = m.M
	x = Fn29840(m, g, b)
	a = m.M
	m.G0 = b + f
	if x != 0 {
		goto c
	}
e:
	h = *I(p.Add(a, v(u(l0))+8))
	j = 1
	k = h | j
	*I(p.Add(a, v(u(l0))+8)) = k
	if u(j) < u(h) {
		d = k
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = Fn29337(m, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = Fn29337(m, D, E+-24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
f:
	H = *I(p.Add(a, v(u(l0))+8))
	l = H | 2
	*I(p.Add(a, v(u(l0))+8)) = l
	d = l
d:
	if d == 3 {
		c = 0
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	c = L ^ 1
a:
	return c & 1
b:
	return 0
c:
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto d
}
func Fn39279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, e, r, s, t, w, f, b, g, x, h, j, k, y i
	var z, A, C, D, E, F, G, H, l, J, d, K, L, c i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 3 {
		c = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if u(e) < 2 {
		c = 1
		goto a
	}
	if e != 2 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = m.G0
	f = 32
	b = w - f
	m.G0 = b
	g = b + 16
	Fn29839(m, s, g)
	a = m.M
	Fn29839(m, t+-24, b)
	a = m.M
	x = Fn29840(m, g, b)
	a = m.M
	m.G0 = b + f
	if x != 0 {
		goto c
	}
e:
	h = *I(p.Add(a, v(u(l0))+8))
	j = 1
	k = h | j
	*I(p.Add(a, v(u(l0))+8)) = k
	if u(j) < u(h) {
		d = k
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = Fn29337(m, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = Fn29337(m, D, E+-24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
f:
	H = *I(p.Add(a, v(u(l0))+8))
	l = H | 2
	*I(p.Add(a, v(u(l0))+8)) = l
	d = l
d:
	if d == 3 {
		c = 0
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	c = L ^ 1
a:
	return c & 1
b:
	return 0
c:
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto d
}
func Fn39328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, w, g, x, h, j, y, b, z, A, k, l, n i
	var o, C, E, F, G, H, J, K, L, N, q, O, e, P, Q, c i
	var R, S d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 3 {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if u(f) < 2 {
		c = 1
		goto a
	}
	if f != 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = x + -24
	j = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	R = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = S
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == j {
		k = j
		goto f
	}
	A = Fn29440(m, g, h)
	a = m.M
	k = A
f:
	m.G0 = b + 16
	if k != 0 {
		goto c
	}
e:
	l = *I(p.Add(a, v(u(l0))+8))
	n = 1
	o = l | n
	*I(p.Add(a, v(u(l0))+8)) = o
	if u(n) < u(l) {
		e = o
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29384(m, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29384(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto c
	}
g:
	N = *I(p.Add(a, v(u(l0))+8))
	q = N | 2
	*I(p.Add(a, v(u(l0))+8)) = q
	e = q
d:
	if e == 3 {
		c = 0
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	c = Q ^ 1
a:
	return c & 1
b:
	return 0
c:
	O = *I(p.Add(a, v(u(l0))+8))
	e = O
	goto d
}
func Fn39377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, w, g, x, h, j, y, b, z, A, k, l, n i
	var o, C, E, F, G, H, J, K, L, N, q, O, e, P, Q, c i
	var R, S d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 3 {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if u(f) < 2 {
		c = 1
		goto a
	}
	if f != 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = x + -24
	j = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	R = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = S
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == j {
		k = j
		goto f
	}
	A = Fn29440(m, g, h)
	a = m.M
	k = A
f:
	m.G0 = b + 16
	if k != 0 {
		goto c
	}
e:
	l = *I(p.Add(a, v(u(l0))+8))
	n = 1
	o = l | n
	*I(p.Add(a, v(u(l0))+8)) = o
	if u(n) < u(l) {
		e = o
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29384(m, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29384(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto c
	}
g:
	N = *I(p.Add(a, v(u(l0))+8))
	q = N | 2
	*I(p.Add(a, v(u(l0))+8)) = q
	e = q
d:
	if e == 3 {
		c = 0
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	c = Q ^ 1
a:
	return c & 1
b:
	return 0
c:
	O = *I(p.Add(a, v(u(l0))+8))
	e = O
	goto d
}
func Fn39509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, e, r, s, t, w, f, b, g, x, h, j, k, y i
	var z, A, C, D, E, F, G, H, l, J, d, K, L, c i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 3 {
		c = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if u(e) < 2 {
		c = 1
		goto a
	}
	if e != 2 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = m.G0
	f = 32
	b = w - f
	m.G0 = b
	g = b + 16
	Fn29839(m, s, g)
	a = m.M
	Fn29839(m, t+-24, b)
	a = m.M
	x = Fn29840(m, g, b)
	a = m.M
	m.G0 = b + f
	if x != 0 {
		goto c
	}
e:
	h = *I(p.Add(a, v(u(l0))+8))
	j = 1
	k = h | j
	*I(p.Add(a, v(u(l0))+8)) = k
	if u(j) < u(h) {
		d = k
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = Fn29337(m, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = Fn29337(m, D, E+-24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
f:
	H = *I(p.Add(a, v(u(l0))+8))
	l = H | 2
	*I(p.Add(a, v(u(l0))+8)) = l
	d = l
d:
	if d == 3 {
		c = 0
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	c = L ^ 1
a:
	return c & 1
b:
	return 0
c:
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto d
}
func Fn40264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var E, F, G, f, g, h, j, b, k, l, n, H, J, o, q, r i
	var s, c, t, w, x, K, L, y, z, N, A, B, d, C, O, e i
	var D i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch E {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		D = 0
	}
i:
	return D
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	y = K + L*24
	z = Fn40266(m, l0+8, y, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if A == B {
		goto c
	}
	d = A + 24
j:
	if d == B {
		goto c
	}
	C = Fn40266(m, d, y, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if C == 0 {
		d = d + 24
		goto j
	}
	e = C
b:
	D = base.B2i32(-1 < e)
	goto i
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	o = H + J*28
	q = Fn40278(m, l0+8, o, l6)
	a = m.M
	if q != 0 {
		w = q
		goto k
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if r == s {
		goto d
	}
	c = r + 24
l:
	if c == s {
		goto d
	}
	t = Fn40278(m, c, o, l6)
	a = m.M
	if t == 0 {
		c = c + 24
		goto l
	}
	w = t
k:
	x = w
m:
	return base.B2i32(-1 < x)
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = F + G*28
	g = Fn40278(m, l0+8, f, l6)
	a = m.M
	if g != 0 {
		l = g
		goto n
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if h == j {
		goto e
	}
	b = h + 24
o:
	if b == j {
		goto e
	}
	k = Fn40278(m, b, f, l6)
	a = m.M
	if k == 0 {
		b = b + 24
		goto o
	}
	l = k
n:
	n = l
p:
	return base.B2i32(-1 < n)
e:
	n = 0
	goto p
d:
	x = 0
	goto m
a:
	return 0
c:
	e = 0
	goto b
}
func Fn40361(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var k, b, c, d, l, n, e, f, o, q, r, g, h i
	var s j
	k = m.G0
	b = k - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = 10890560
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l2
	*D(p.Add(a, v(u(b))+8)) = l1
	c = l0 + 8
	d = l0 + 4
	l = Fn40362(m, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = l
	if f == e {
		goto b
	}
	Fn9018(m, f, 16)
	a = m.M
b:
	Fn40296(m, b+28, 0)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = l2
	*D(p.Add(a, v(u(b))+8)) = l1
	o = Fn40363(m, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, v(u(b))+28)) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = o
	if h == g {
		goto c
	}
	Fn9018(m, h, 16)
	a = m.M
c:
	Fn40360(m, b+28, 0)
	a = m.M
	m.G0 = b + 32
	return l0
a:
	r = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn40360(m, c, 0)
	a = m.M
	Fn40296(m, d, 0)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	return 0
}
func Fn40440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, k, d, l, n, o, q, r, s, t, e, w, x, y, z i
	var A, C, D, f, E, F, g i
	var G, H j
	_ = z
	h = m.G0
	c = h - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = l1 + 4
	l = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	e = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	z = Fn40754(m, l0+16, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l1))+28))
	D = *I(p.Add(a, v(u(l1))+32))
	f = Fn40754(m, c, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = base.B2i32(u(e) < 2)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(F)
	if u(e) < 2 {
		goto b
	}
	g = -24
c:
	*I(p.Add(a, v(u(l0))+8)) = r + g
	*B(p.Add(a, v(u(l0))+4)) = b(base.B2i32(u(o) < 2))
	*I(p.Add(a, u(l0))) = k
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = H
	m.G0 = c + 16
	return
a:
	return
b:
	g = 0
	goto c
}
func Fn40479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, k, d, l, n, o, q, r, s, t, e, w, x, y, z i
	var A, C, D, f, E, F, g i
	var G, H j
	_ = z
	h = m.G0
	c = h - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = l1 + 4
	l = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	e = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	z = Fn40501(m, l0+16, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l1))+28))
	D = *I(p.Add(a, v(u(l1))+32))
	f = Fn40501(m, c, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = base.B2i32(u(e) < 2)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(F)
	if u(e) < 2 {
		goto b
	}
	g = -24
c:
	*I(p.Add(a, v(u(l0))+8)) = r + g
	*B(p.Add(a, v(u(l0))+4)) = b(base.B2i32(u(o) < 2))
	*I(p.Add(a, u(l0))) = k
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = H
	m.G0 = c + 16
	return
a:
	return
b:
	g = 0
	goto c
}
func Fn40613(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, y, z, A, f, b, k, C, E, F, G, g, H, J, K i
	var l, L, N, O, n, P, Q, R, S, T, o, U, q, V, r, W i
	var c, X, s, t, w, e i
	var Y, Z, aa, ab, ac, x d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 81, 1))))
	if y != 1 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	A = *I(p.Add(a, v(u(j))+60))
	if !(z+1 < A) {
		return 0
	}
c:
	f = 0
	b = l0 + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	F = Fn40617(m, b)
	a = m.M
	G = Fn29558(m, C, E, F)
	a = m.M
	if G != 0 {
		e = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	H = *I(p.Add(a, v(u(l0))+196))
	J = *I(p.Add(a, v(u(l0))+200))
	if H|J != 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+32))
	if K != 2 {
		goto e
	}
	if g != -1 {
		goto b
	}
	e = f
a:
	return e
b:
	l = *I(p.Add(a, v(u(b))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	O = Fn40618(m, b)
	a = m.M
	n = Fn29558(m, L, N, O)
	a = m.M
	P = *I(p.Add(a, v(u(b))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	R = Fn40617(m, b)
	a = m.M
	S = Fn40618(m, b)
	a = m.M
	T = Fn29558(m, Q, R, S)
	a = m.M
	if n != 0-T {
		e = 0
		goto a
	}
	if n == 0 {
		goto f
	}
	return 1
d:
	if g != 1 {
		e = f
		goto a
	}
	goto b
e:
	if g == 0 {
		goto b
	}
	e = f
	goto a
f:
	o = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	V = *I(p.Add(a, v(u(b))+4))
	r = Fn40606(m, V)
	a = m.M
	W = m.G0
	c = W - 32
	m.G0 = c
	Fn29647(m, c, U, q, q)
	a = m.M
	X = Fn29648(m, c)
	a = m.M
	if X != 0 {
		w = 0
		goto g
	}
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	Z = *D(p.Add(a, u(c)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	ac = *D(p.Add(a, v(u(c))+8))
	x = base.F64_add(Y, base.F64_add(base.F64_mul(Z, aa), base.F64_mul(ab, ac)))
	if base.F64_gt(x, d(0)) != 0 {
		goto h
	}
	s = -1
i:
	if base.F64_eq(x, d(0)) != 0 {
		goto j
	}
	t = s
k:
	w = t
g:
	m.G0 = c + 32
	e = base.B2i32(w == -1)
	goto a
h:
	s = 1
	goto i
j:
	t = 0
	goto k
}
func Fn40863(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, n, o, q, d, b, h, r, s, t, w, e, x, y, z i
	var j, A, C, D, k, E, F, G, H, J, l, K, L, N, O, P i
	var Q, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 81, 1))))
	if n != 1 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = *I(p.Add(a, v(u(g))+60))
	if !(o+1 < q) {
		return 0
	}
c:
	d = 0
	b = l0 + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	t = Fn40867(m, b)
	a = m.M
	w = Fn40738(m, b, r, s, t)
	a = m.M
	if w != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	x = *I(p.Add(a, v(u(l0))+220))
	y = *I(p.Add(a, v(u(l0))+224))
	if x|y != 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+56))
	if z != 2 {
		goto e
	}
	if e != -1 {
		goto b
	}
	c = d
a:
	return c
b:
	j = *I(p.Add(a, v(u(b))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	D = Fn40868(m, b)
	a = m.M
	k = Fn40738(m, b, A, C, D)
	a = m.M
	E = *I(p.Add(a, v(u(b))+16))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = Fn40867(m, b)
	a = m.M
	H = Fn40868(m, b)
	a = m.M
	J = Fn40738(m, b, F, G, H)
	a = m.M
	if k != 0-J {
		c = 0
		goto a
	}
	if k == 0 {
		goto f
	}
	return 1
d:
	if e != 1 {
		c = d
		goto a
	}
	goto b
e:
	if e == 0 {
		goto b
	}
	c = d
	goto a
f:
	l = *I(p.Add(a, v(u(l0))+24))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	N = *I(p.Add(a, v(u(b))+16))
	O = Fn40856(m, N)
	a = m.M
	P = Fn30036(m, K, L, O)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = base.B2i32(P == -1)
		goto a
	}
	return 0
}
func Fn41380(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, n, o, q, d, b, h, r, s, t, w, e, x, y, z i
	var j, A, C, D, k, E, F, G, H, J, l, K, L, N, O, P i
	var Q, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 97, 1))))
	if n != 1 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = *I(p.Add(a, v(u(g))+76))
	if !(o+1 < q) {
		return 0
	}
c:
	d = 0
	b = l0 + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	t = Fn41386(m, b)
	a = m.M
	w = Fn30039(m, b, r, s, t)
	a = m.M
	if w != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	x = *I(p.Add(a, v(u(l0))+236))
	y = *I(p.Add(a, v(u(l0))+240))
	if x|y != 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+56))
	if z != 2 {
		goto e
	}
	if e != -1 {
		goto b
	}
	c = d
a:
	return c
b:
	j = *I(p.Add(a, v(u(b))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	D = Fn41387(m, b)
	a = m.M
	k = Fn30039(m, b, A, C, D)
	a = m.M
	E = *I(p.Add(a, v(u(b))+16))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = Fn41386(m, b)
	a = m.M
	H = Fn41387(m, b)
	a = m.M
	J = Fn30039(m, b, F, G, H)
	a = m.M
	if k != 0-J {
		c = 0
		goto a
	}
	if k == 0 {
		goto f
	}
	return 1
d:
	if e != 1 {
		c = d
		goto a
	}
	goto b
e:
	if e == 0 {
		goto b
	}
	c = d
	goto a
f:
	l = *I(p.Add(a, v(u(l0))+24))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	N = *I(p.Add(a, v(u(b))+16))
	O = Fn41374(m, N)
	a = m.M
	P = Fn30036(m, K, L, O)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = base.B2i32(P == -1)
		goto a
	}
	return 0
}
func Fn41487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, c, t, e, f, g, w, h, d, x, j, y, k, l i
	var z, n, o, q, A i
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = s
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == t {
		goto c
	}
	e = c + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	g = c + 12
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if w != 0 {
		goto d
	}
	h = 24
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + h
	d = Fn41493(m, l6, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+8)) = j
	y = i(*B(p.Add(a, u(g))))
	if y != 0 {
		goto f
	}
	k = 24
g:
	*I(p.Add(a, v(u(b))+12)) = j + k
	l = Fn41493(m, l6, l1, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
h:
	if l != 0 {
		goto j
	}
	n = l3
k:
	if d != 0 {
		goto l
	}
	o = l3
m:
	if d != 0 {
		goto n
	}
	q = l4
o:
	Fn41481(m, q, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	c = c + 16
	goto b
c:
	m.G0 = b + 16
	return
d:
	h = 0
	goto e
a:
	return
f:
	k = 0
	goto g
j:
	n = l5
	goto k
l:
	o = n
	goto m
n:
	q = o
	goto o
}
func Fn41523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, c, t, e, f, g, w, h, d, x, j, y, k, l i
	var z, n, o, q, A, C i
	_ = A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = s
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == t {
		goto c
	}
	e = c + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	g = c + 12
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if w != 0 {
		goto d
	}
	h = 24
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + h
	d = Fn41528(m, l6, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(b))+8)) = j
	y = i(*B(p.Add(a, u(g))))
	if y != 0 {
		goto f
	}
	k = 24
g:
	*I(p.Add(a, v(u(b))+12)) = j + k
	l = Fn41528(m, l6, l1, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
h:
	if l != 0 {
		goto j
	}
	n = l3
k:
	if d != 0 {
		goto l
	}
	o = l3
m:
	if d != 0 {
		goto n
	}
	q = l4
o:
	A = Fn34191(m, q, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	c = c + 16
	goto b
c:
	m.G0 = b + 16
	return
d:
	h = 0
	goto e
a:
	return
f:
	k = 0
	goto g
j:
	n = l5
	goto k
l:
	o = n
	goto m
n:
	q = o
	goto o
}
func Fn41898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, c, k, q, d, r, h, s, t, l, e, f, w, x i
	var y, z, A, g i
	var C j
	_, _ = z, A
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = o
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == k {
		d = k
		goto e
	}
	q = Fn41846(m, c, l1)
	a = m.M
	if q == 0 {
		goto f
	}
	d = c
e:
	r = *I(p.Add(a, v(u(l0))+4))
	if d == r {
		goto b
	}
	h = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if t < 0 {
		goto g
	}
	l = d + 12
h:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if e == 0 {
		g = h
		goto a
	}
	if e == 70 {
		goto b
	}
	if e == 84 {
		g = h
		goto a
	}
	if e == 116 {
		g = h
		goto a
	}
	if e == 102 {
		goto b
	}
	f = Fn41819(m, b+16, -8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 369367187709
	*I(p.Add(a, v(u(b))+4)) = 1475316
	*I(p.Add(a, u(b))) = 244736
	Fn41820(m, f, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return g
b:
	g = 0
	goto a
f:
	c = c + 24
	goto d
g:
	l = s
	goto h
c:
	return 0
i:
	y = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10891920
	z = Fn8971(m, f+8)
	a = m.M
	A = Fn8959(m, f)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto c
}
func Fn41913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, o, c, d, P, e, j, q, Q, r, f, k, s, C, t, R i
	var D, E, T, F, b, U, G, V, g, l, w, W, x, h, n, y i
	var H, z, X, J, K, Y, L, N, A, B i
	_, _ = R, X
	O = m.G0
	o = O - 16
	m.G0 = o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = Fn41882(m, o+4, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	e = l2
g:
	if e != l3 {
		goto h
	}
	b = l3
i:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(U) < 9 {
		goto b
	}
	G = *I(p.Add(a, u(d)))
	if G == 0 {
		goto b
	}
	Fn9019(m, G)
	a = m.M
b:
	if b == l3 {
		A = l3
		B = l3
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if V != 0 {
		goto j
	}
	g = b
k:
	if g == l3 {
		N = l3
		goto c
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	w = *I(p.Add(a, v(u(c))+8))
	W = *I(p.Add(a, u(c)))
	if u(w) < 9 {
		goto l
	}
	x = W
m:
	h = x
	n = w
n:
	if n == 0 {
		goto o
	}
	y = i(u(n) >> 1)
	H = h + y
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	X = base.B2i32(z < l)
	if z < l {
		goto p
	}
	J = y
q:
	if z < l {
		goto r
	}
	K = h
s:
	h = K
	n = J
	goto n
f:
	return
h:
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Q = *I(p.Add(a, u(d)))
	if u(q) < 9 {
		goto t
	}
	r = Q
u:
	f = r
	k = q
v:
	if k == 0 {
		goto w
	}
	s = i(u(k) >> 1)
	C = f + s
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	R = base.B2i32(t < j)
	if t < j {
		goto x
	}
	D = s
y:
	if t < j {
		goto z
	}
	E = f
A:
	f = E
	k = D
	goto v
d:
	if F != 0 {
		b = e
		goto i
	}
	e = e + 1
	goto g
t:
	r = d
	goto u
w:
	if f != r+q {
		goto B
	}
	F = 0
	goto d
x:
	D = k + (s ^ -1)
	goto y
z:
	E = C + 1
	goto A
B:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	F = base.B2i32(T <= j)
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = A
	*I(p.Add(a, u(l0))) = B
	m.G0 = o + 16
	return
c:
	A = N
	B = b
	goto a
j:
	N = b + 1
	goto c
C:
	g = g + 1
	goto k
e:
	if L != 0 {
		goto C
	}
	A = g
	B = b
	goto a
l:
	x = c
	goto m
o:
	if h != x+w {
		goto D
	}
	L = 0
	goto e
p:
	J = n + (y ^ -1)
	goto q
r:
	K = H + 1
	goto s
D:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	L = base.B2i32(Y <= l)
	goto e
}
func Fn42056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, e, f, h, c, k, d, l, n, o, q, r, s, t, w, x i
	var y, z, A, C i
	var D, E, F j
	_ = x
	g = m.G0
	e = g - 16
	m.G0 = e
	f = Fn9012(m, 304)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = Fn41958(m, f, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10900292
	d = Fn9646(m, e+4, 131533)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn41898(m, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 1))) = b(n)
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, u(d)))
	C = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
e:
	*I(p.Add(a, u(c))) = 10899828
	*J(p.Add(a, v(u(c))+32)) = 0
	m.G0 = e + 16
	return c
a:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, f, 304)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
c:
	return 0
b:
	w = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	x = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
d:
	q = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
}
func Fn42499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, h, I, J, n, C, K, L, o, E, N, O, q, F, P, Q i
	var r, G, R, S i
	var T, b, k, U, s, t, V, W, X, Y, c, Z, w, x, aa, ab d
	var ac, ad, e, ae, af, y, z, ag, ah, ai, aj, f, l, ak, A, B d
	var al, am, an, ao, g, ap d
	H = m.G0
	h = H - 16
	m.G0 = h
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = base.F64_div(T, d(1.44492))
	b = Fn42012(m, h+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	k = base.F64_mul(b, d(1.36509))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	J = m.G0
	n = J - 16
	m.G0 = n
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(C) {
		goto f
	}
	if u(C) < 1044816030 {
		c = d(1)
		goto a
	}
	U = Fn11982(m, k, d(0))
	a = m.M
	c = U
a:
	m.G0 = n + 16
	L = m.G0
	o = L - 16
	m.G0 = o
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(E) {
		goto g
	}
	if u(E) < 1044816030 {
		e = d(1)
		goto b
	}
	Z = Fn11982(m, b, d(0))
	a = m.M
	e = Z
b:
	m.G0 = o + 16
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(ae, base.F64_mul(base.F64_add(base.F64_div(base.F64_mul(c, d(3)), e), d(1)), d(0.22248)))
	O = m.G0
	q = O - 16
	m.G0 = q
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(F) {
		goto h
	}
	if u(F) < 1045430272 {
		f = b
		goto c
	}
	af = Fn11985(m, b, d(0), 0)
	a = m.M
	f = af
c:
	m.G0 = q + 16
	l = *D(p.Add(a, u(l5)))
	Q = m.G0
	r = Q - 16
	m.G0 = r
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto i
	}
	if u(G) < 1045430272 {
		g = l
		goto d
	}
	ak = Fn11985(m, l, d(0), 0)
	a = m.M
	g = ak
d:
	m.G0 = r + 16
	*D(p.Add(a, v(u(h))+8)) = base.F64_div(base.F64_add(base.F64_mul(f, d(0.45503)), g), d(1.41546))
	ap = Fn42012(m, h+8)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		*D(p.Add(a, u(l5))) = ap
		m.G0 = h + 16
		return
	}
e:
	return
f:
	if !(u(C) < 2146435072) {
		c = base.F64_sub(k, k)
		goto a
	}
	K = Fn11984(m, k, n)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	t = *D(p.Add(a, u(n)))
	switch K & 3 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	V = Fn11982(m, t, s)
	a = m.M
	c = V
	goto a
l:
	Y = Fn11985(m, t, s, 1)
	a = m.M
	c = Y
	goto a
k:
	X = Fn11982(m, t, s)
	a = m.M
	c = base.F64_neg(X)
	goto a
j:
	W = Fn11985(m, t, s, 1)
	a = m.M
	c = base.F64_neg(W)
	goto a
g:
	if !(u(E) < 2146435072) {
		e = base.F64_sub(b, b)
		goto b
	}
	N = Fn11984(m, b, o)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	x = *D(p.Add(a, u(o)))
	switch N & 3 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	aa = Fn11982(m, x, w)
	a = m.M
	e = aa
	goto b
o:
	ad = Fn11985(m, x, w, 1)
	a = m.M
	e = ad
	goto b
n:
	ac = Fn11982(m, x, w)
	a = m.M
	e = base.F64_neg(ac)
	goto b
m:
	ab = Fn11985(m, x, w, 1)
	a = m.M
	e = base.F64_neg(ab)
	goto b
h:
	if !(u(F) < 2146435072) {
		f = base.F64_sub(b, b)
		goto c
	}
	P = Fn11984(m, b, q)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	z = *D(p.Add(a, u(q)))
	switch P & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	ag = Fn11985(m, z, y, 1)
	a = m.M
	f = ag
	goto c
r:
	aj = Fn11982(m, z, y)
	a = m.M
	f = base.F64_neg(aj)
	goto c
q:
	ai = Fn11985(m, z, y, 1)
	a = m.M
	f = base.F64_neg(ai)
	goto c
p:
	ah = Fn11982(m, z, y)
	a = m.M
	f = ah
	goto c
i:
	if !(u(G) < 2146435072) {
		g = base.F64_sub(l, l)
		goto d
	}
	R = Fn11984(m, l, r)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	B = *D(p.Add(a, u(r)))
	switch R & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	al = Fn11985(m, B, A, 1)
	a = m.M
	g = al
	goto d
u:
	ao = Fn11982(m, B, A)
	a = m.M
	g = base.F64_neg(ao)
	goto d
t:
	an = Fn11985(m, B, A, 1)
	a = m.M
	g = base.F64_neg(an)
	goto d
s:
	am = Fn11982(m, B, A)
	a = m.M
	g = am
	goto d
}
func Fn42890(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 int32, l6 int32) float64 {
	c := m.M
	var f, n, o, w, a, g, q, h, b, j, r, k, x, s, t, y d
	var e, l i
	f = d(0)
	n = base.F64_mul(base.F64_add(l2, l2), l4)
	o = base.F64_mul(base.F64_mul(l1, d(-2)), l3)
	w = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 8)))
	g = w
	h = f
	l = 32
	j = f
	k = f
	a = g
	q = h
	e = l
	b = j
	r = k
	for {
		if e == -8 {
			break
		}
		x = *D(p.Add(c, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
		g = base.F64_add(base.F64_add(base.F64_mul(base.F64_neg(o), b), base.F64_sub(base.F64_mul(n, a), q)), x)
		h = a
		l = e + -8
		j = base.F64_add(base.F64_mul(n, b), base.F64_sub(base.F64_mul(o, a), r))
		k = b
		a = g
		q = h
		e = l
		b = j
		r = k
		continue
		break
	}
	s = base.F64_mul(l1, l4)
	t = base.F64_mul(l2, l3)
	*D(p.Add(c, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(base.F64_mul(s, a), base.F64_mul(t, b))
	*D(p.Add(c, base.MemoryEA(m, v(u(l6)), 0, 8))) = base.F64_add(base.F64_mul(s, b), base.F64_mul(t, a))
	y = *D(p.Add(c, u(l5)))
	return y
}
func Fn42896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ao, R, A, ap, aq, ar, S, T, U, as, at, q, G, au, av, aw d
	var ax, ay, V, az, W, l, aA, aB, r, aC, B, C, aD, aE, aF, aG d
	var b, X, c, g, h, Y, e, Z, n, aa, ab, s, ac, H, ad, ae d
	var o, aH, aI, aJ, aK, aL, t, aM, I, f, af, ag, ah d
	var K, L, aN, ai, N, aj, O j
	var w, ak, aO, al, aP, x, P, aQ, y, Q, am, an, E, z, F i
	_ = aO
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	A = base.F64_div(ao, R)
	K = base.I64_reinterpret_f64(A)
	w = base.I32_wrap_i64(j(v(K)>>52)) & 2047
	if 63 <= u(w+-969) {
		goto h
	}
	ak = w
i:
	aO = 0
	ar = *D(p.Add(a, base.MemoryEA(m, 0, 9729384, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, 0, 9729392, 8)))
	T = base.F64_add(base.F64_mul(A, ar), S)
	U = base.F64_sub(T, S)
	as = *D(p.Add(a, base.MemoryEA(m, 0, 9729408, 8)))
	at = *D(p.Add(a, k[26]))
	q = base.F64_add(base.F64_mul(U, as), base.F64_add(base.F64_mul(U, at), A))
	G = base.F64_mul(q, q)
	au = *D(p.Add(a, base.MemoryEA(m, 0, 9729440, 8)))
	av = *D(p.Add(a, k[27]))
	aw = *D(p.Add(a, k[28]))
	ax = *D(p.Add(a, k[29]))
	L = base.I64_reinterpret_f64(T)
	al = base.I32_wrap_i64(L) << 4 & 2032
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 9729496, 8)))
	V = base.F64_add(base.F64_mul(base.F64_mul(G, G), base.F64_add(base.F64_mul(q, au), av)), base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(q, aw), ax)), base.F64_add(ay, q)))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(al+i(k[30]))), 0, 8)))
	ai = aN + L<<45
	if ak != 0 {
		goto j
	}
	az = Fn11977(m, V, ai, L)
	a = m.M
	l = az
b:
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	r = base.F64_add(aA, base.F64_div(aB, R))
	aP = m.G0
	x = aP - 16
	m.G0 = x
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto k
	}
	if u(P) < 1044816030 {
		b = d(1)
		goto c
	}
	aC = Fn11982(m, r, d(0))
	a = m.M
	b = aC
c:
	m.G0 = x + 16
	X = d(1)
	c = base.F64_mul(base.F64_sub(l, base.F64_div(X, l)), d(0.5))
	g = base.F64_sqrt(base.F64_div(base.F64_sub(d(1), base.F64_mul(b, b)), base.F64_add(base.F64_mul(c, c), X)))
	N = base.I64_reinterpret_f64(g)
	y = base.I32_wrap_i64(j(v(N)>>32)) & 2147483647
	if u(y) < 1072693248 {
		goto l
	}
	if y+-1072693248|base.I32_wrap_i64(N) != 0 {
		goto m
	}
	o = base.F64_add(base.F64_mul(g, d(1.5707963267948966)), d(7.52316384526264e-37))
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = o
	aH = *D(p.Add(a, u(l3)))
	if base.F64_lt(aH, d(0)) == 0 {
		goto e
	}
	aI = *D(p.Add(a, v(u(l1))+72))
	if base.F64_lt(aI, o) == 0 {
		goto e
	}
	*D(p.Add(a, u(l5))) = base.F64_neg(o)
e:
	if base.F64_eq(b, b)&base.F64_eq(c, c) != 0 {
		goto n
	}
	f = base.F64_add(c, b)
a:
	af = d(0)
	if base.F64_ne(b, af) != 0 {
		goto o
	}
	ag = af
p:
	if base.F64_ne(c, d(0)) != 0 {
		goto q
	}
	ah = ag
r:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = ah
	return
h:
	if !(969 <= u(w)) {
		l = d(1)
		goto b
	}
	if u(w) < 1033 {
		ak = 0
		goto i
	}
	if K == -4503599627370496 {
		l = d(0)
		goto b
	}
	if w == 2047 {
		l = base.F64_add(A, d(1))
		goto b
	}
	if !(-1 < K) {
		ap = Fn9792(m, 0)
		a = m.M
		l = ap
		goto b
	}
	aq = Fn9791(m, 0)
	a = m.M
	l = aq
	goto b
j:
	W = base.F64_reinterpret_i64(ai)
	l = base.F64_add(base.F64_mul(W, V), W)
	goto b
k:
	if !(u(P) < 2146435072) {
		b = base.F64_sub(r, r)
		goto c
	}
	aQ = Fn11984(m, r, x)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	C = *D(p.Add(a, u(x)))
	switch aQ & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	aD = Fn11982(m, C, B)
	a = m.M
	b = aD
	goto c
u:
	aG = Fn11985(m, C, B, 1)
	a = m.M
	b = aG
	goto c
t:
	aF = Fn11982(m, C, B)
	a = m.M
	b = base.F64_neg(aF)
	goto c
s:
	aE = Fn11985(m, C, B, 1)
	a = m.M
	b = base.F64_neg(aE)
	goto c
l:
	if 1071644671 < u(y) {
		goto v
	}
	if u(y+-1048576) < 1044381696 {
		ae = g
		goto f
	}
	h = base.F64_mul(g, g)
	o = base.F64_add(base.F64_mul(g, base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), g)
	goto d
m:
	o = base.F64_div(d(0), base.F64_sub(g, g))
	goto d
f:
	o = ae
	goto d
v:
	Y = d(1)
	e = base.F64_mul(base.F64_sub(Y, base.F64_abs(g)), d(0.5))
	Z = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), Y))
	n = base.F64_sqrt(e)
	if u(y) < 1072640819 {
		goto w
	}
	aa = base.F64_add(base.F64_mul(n, Z), n)
	H = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aa, aa), d(-6.123233995736766e-17)))
x:
	if N < 0 {
		goto y
	}
	ad = H
z:
	ae = ad
	goto f
w:
	ab = d(0.7853981633974483)
	s = base.F64_reinterpret_i64(base.I64_reinterpret_f64(n) & -4294967296)
	ac = base.F64_div(base.F64_sub(e, base.F64_mul(s, s)), base.F64_add(n, s))
	H = base.F64_add(base.F64_sub(base.F64_sub(ab, base.F64_add(s, s)), base.F64_sub(base.F64_mul(base.F64_add(n, n), Z), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ac, ac)))), ab)
	goto x
y:
	ad = base.F64_neg(H)
	goto z
n:
	aj = base.I64_reinterpret_f64(b)
	Q = base.I32_wrap_i64(j(v(aj) >> 32))
	am = base.I32_wrap_i64(aj)
	if Q+-1072693248|am == 0 {
		aJ = Fn11980(m, c)
		a = m.M
		f = aJ
		goto a
	}
	an = i(u(Q)>>30) & 2
	O = base.I64_reinterpret_f64(c)
	E = an | base.I32_wrap_i64(j(v(O)>>63))
	z = base.I32_wrap_i64(j(v(O)>>32)) & 2147483647
	if z|base.I32_wrap_i64(O) != 0 {
		goto A
	}
	switch E {
	default:
		I = c
	case 2:
		goto B
	case 3:
		goto C
	}
g:
	f = I
	goto a
A:
	F = Q & 2147483647
	if F|am != 0 {
		goto D
	}
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto a
C:
	f = d(-3.141592653589793)
	goto a
B:
	f = d(3.141592653589793)
	goto a
D:
	if F != 2146435072 {
		goto E
	}
	if z == 2146435072 {
		aK = *D(p.Add(a, base.MemoryEA(m, v(u(E<<3)), 9826144, 8)))
		f = aK
		goto a
	}
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(E<<3)), 9826176, 8)))
	I = aM
	goto g
E:
	if z == 2146435072 {
		goto F
	}
	if u(z) <= u(F+67108864) {
		goto G
	}
F:
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto a
G:
	if an == 0 {
		goto H
	}
	if u(z+67108864) < u(F) {
		t = d(0)
		goto I
	}
H:
	aL = Fn11980(m, base.F64_abs(base.F64_div(c, b)))
	a = m.M
	t = aL
I:
	switch E {
	default:
		I = t
		goto g
	case 1:
		goto J
	case 2:
		goto K
	case 3:
	}
	f = base.F64_add(base.F64_add(t, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
K:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(t, d(-1.2246467991473532e-16)))
	goto a
J:
	f = base.F64_neg(t)
	goto a
o:
	ag = f
	goto p
q:
	ah = f
	goto r
}
func Fn43012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, l, a, j, n, f, o, k, g, c, e, q, h, r, s i
	d = Fn43008(m, l0+24, l1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == 0 {
		goto a
	}
	j = base.I32_popcnt(a)
	if 1 < u(j) {
		goto f
	}
	f = (a + -1) & d
c:
	o = *I(p.Add(b, u(l0)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(o+f<<2)), 0, 4)))
	if k == 0 {
		goto a
	}
	g = k
d:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == d {
		goto g
	}
	if 1 < u(j) {
		goto h
	}
	h = e & (a + -1)
e:
	if h != f {
		goto a
	}
	g = c
	goto d
b:
	return 0
a:
	return 0
f:
	if u(d) < u(a) {
		f = d
		goto c
	}
	n = base.I32_rem_u_s(d, a)
	f = n
	goto c
i:
	return c
g:
	r = Fn43009(m, l0+36, c+8, l1)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		g = c
		goto d
	}
	goto i
h:
	if u(e) < u(a) {
		h = e
		goto e
	}
	q = base.I32_rem_u_s(e, a)
	h = q
	goto e
}
func Fn43255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, w, g, x, h, j, y, b, z, A, k, l, n i
	var o, C, E, F, G, H, J, K, L, N, q, O, e, P, Q, c i
	var R, S d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 3 {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if u(f) < 2 {
		c = 1
		goto a
	}
	if f != 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = x + -24
	j = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	R = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = S
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == j {
		k = j
		goto f
	}
	A = Fn29440(m, g, h)
	a = m.M
	k = A
f:
	m.G0 = b + 16
	if k != 0 {
		goto c
	}
e:
	l = *I(p.Add(a, v(u(l0))+8))
	n = 1
	o = l | n
	*I(p.Add(a, v(u(l0))+8)) = o
	if u(n) < u(l) {
		e = o
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29384(m, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29384(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto c
	}
g:
	N = *I(p.Add(a, v(u(l0))+8))
	q = N | 2
	*I(p.Add(a, v(u(l0))+8)) = q
	e = q
d:
	if e == 3 {
		c = 0
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	c = Q ^ 1
a:
	return c & 1
b:
	return 0
c:
	O = *I(p.Add(a, v(u(l0))+8))
	e = O
	goto d
}
func Fn43262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, w, g, x, h, j, y, b, z, A, k, l, n i
	var o, C, E, F, G, H, J, K, L, N, q, O, e, P, Q, c i
	var R, S d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 3 {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if u(f) < 2 {
		c = 1
		goto a
	}
	if f != 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = x + -24
	j = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	R = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(b))) = S
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == j {
		k = j
		goto f
	}
	A = Fn29440(m, g, h)
	a = m.M
	k = A
f:
	m.G0 = b + 16
	if k != 0 {
		goto c
	}
e:
	l = *I(p.Add(a, v(u(l0))+8))
	n = 1
	o = l | n
	*I(p.Add(a, v(u(l0))+8)) = o
	if u(n) < u(l) {
		e = o
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29384(m, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29384(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto c
	}
g:
	N = *I(p.Add(a, v(u(l0))+8))
	q = N | 2
	*I(p.Add(a, v(u(l0))+8)) = q
	e = q
d:
	if e == 3 {
		c = 0
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	c = Q ^ 1
a:
	return c & 1
b:
	return 0
c:
	O = *I(p.Add(a, v(u(l0))+8))
	e = O
	goto d
}
func Fn43282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, e, r, s, t, w, f, b, g, x, h, j, k, y i
	var z, A, C, D, E, F, G, H, l, J, d, K, L, c i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 3 {
		c = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if u(e) < 2 {
		c = 1
		goto a
	}
	if e != 2 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = m.G0
	f = 32
	b = w - f
	m.G0 = b
	g = b + 16
	Fn29839(m, s, g)
	a = m.M
	Fn29839(m, t+-24, b)
	a = m.M
	x = Fn29840(m, g, b)
	a = m.M
	m.G0 = b + f
	if x != 0 {
		goto c
	}
e:
	h = *I(p.Add(a, v(u(l0))+8))
	j = 1
	k = h | j
	*I(p.Add(a, v(u(l0))+8)) = k
	if u(j) < u(h) {
		d = k
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = Fn29337(m, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = Fn29337(m, D, E+-24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
f:
	H = *I(p.Add(a, v(u(l0))+8))
	l = H | 2
	*I(p.Add(a, v(u(l0))+8)) = l
	d = l
d:
	if d == 3 {
		c = 0
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	c = L ^ 1
a:
	return c & 1
b:
	return 0
c:
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto d
}
func Fn43289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, e, r, s, t, w, f, b, g, x, h, j, k, y i
	var z, A, C, D, E, F, G, H, l, J, d, K, L, c i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 3 {
		c = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if u(e) < 2 {
		c = 1
		goto a
	}
	if e != 2 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = m.G0
	f = 32
	b = w - f
	m.G0 = b
	g = b + 16
	Fn29839(m, s, g)
	a = m.M
	Fn29839(m, t+-24, b)
	a = m.M
	x = Fn29840(m, g, b)
	a = m.M
	m.G0 = b + f
	if x != 0 {
		goto c
	}
e:
	h = *I(p.Add(a, v(u(l0))+8))
	j = 1
	k = h | j
	*I(p.Add(a, v(u(l0))+8)) = k
	if u(j) < u(h) {
		d = k
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = Fn29337(m, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = Fn29337(m, D, E+-24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
f:
	H = *I(p.Add(a, v(u(l0))+8))
	l = H | 2
	*I(p.Add(a, v(u(l0))+8)) = l
	d = l
d:
	if d == 3 {
		c = 0
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	c = L ^ 1
a:
	return c & 1
b:
	return 0
c:
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto d
}
func Fn43987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, y j
	var z, A, f, o, C, D, q, E, F, r, g, s, G, K, L, N i
	var t, h, k, O, c, P, d, w, Q, e, R, S, l, T, n i
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = x
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0+19)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+15)), 0, 4))) = z
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = y
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = A + -19
	if f == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+28))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	q = m.T0[D].(func(*base.Module, i, i, i) i)(m, o, l1+19, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if base.I64_extend_i32_s(q) == base.I64_extend_i32_u(f) {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+24))
	if q == -1 {
		goto f
	}
	r = 5
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = r
h:
	n = 1
c:
	return n
a:
	g = 0
	if l2 == g {
		n = g
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+36))
	G = i(*B(p.Add(a, v(u(l1))+4)))
	if G != 15 {
		t = s
		h = l3
		goto i
	}
	K = Fn52573(m, l1, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+36))
	t = N
	h = K
i:
	k = 0
	if h == k {
		l = k
		goto d
	}
	if h == 255 {
		l = k
		goto d
	}
	O = i(*B(p.Add(a, v(u(l1))+4)))
	if O != 15 {
		d = 0
		goto e
	}
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 2))))
	if c&1 == 0 {
		d = c
		goto e
	}
	P = c & 254
	*B(p.Add(a, v(u(l1))+17)) = b(P)
	d = c
e:
	w = t + -4
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w+l1)), 0, 4)))
	e = 0
	R = Fn66510(m, e, e, e)
	a = m.M
	S = Fn66510(m, R, l1, w)
	a = m.M
	if d == e {
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(d)
j:
	l = base.B2i32(S != Q)
d:
	if l == 0 {
		n = g
		goto c
	}
	T = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 8
	goto h
b:
	return 0
f:
	r = 3
	goto g
}
func Fn44428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, c, A, C, k, d, l, D, e, n, o, f, E, g, q, F i
	var r, s, t, h, G, K, L, w, x, N, O, P i
	var y j
	z = m.G0
	c = z - 16
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 157, 1))))
	if u(A) <= u(l2) {
		goto d
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = y
	C = 1
	*B(p.Add(a, u(l0))) = b(C)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+9)), 0, 8))) = y
a:
	m.G0 = c + 16
	return
d:
	k = 0
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if d != 2 {
		w = k
		x = k
		goto b
	}
	l = c + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))))
	n = i(*B(p.Add(a, v(u(l3))+157)))
	o = e + n
	if u(l2) < u(o) {
		goto c
	}
	f = l1 + n
	if e == 11 {
		g = 0
		goto e
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 2))))
	g = E
e:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))))
	F = *I(p.Add(a, v(u(l3))+88))
	if F != 0 {
		goto f
	}
	r = 0
g:
	s = o + g + q + r + 1
	if u(l2) < u(s) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = f + e + q + g + 1
	h = l2 - s
h:
	if h != 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, v(u(l0))+4)) = d
	G = 1
	*B(p.Add(a, u(l0))) = b(G)
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 1))) = b(K)
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = w
	*I(p.Add(a, v(u(l0))+8)) = x
	*I(p.Add(a, v(u(l0))+4)) = d
	N = 0
	*B(p.Add(a, u(l0))) = b(N)
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 2))))
	P = i(u(O&128) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(P)
	goto a
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	w = h
	x = L
	goto b
c:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = t
	h = t
	goto h
f:
	r = 4
	goto g
}
func Fn44445(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, bC, bD, aD, b, aE, s, aF, X, e, Y, q, aG, aH, aI, aJ i
	var t, w, aK, aL, bE, aM, aN, aO, Z, f, aa, r, aP, aQ, aR, aS i
	var x, y, aT, aU, bF, aV, aW, aX, ab, g, ac, ad, z, ae, bG, bH i
	var aY, aZ, a0, a1, A, C, bI, bJ, bK, a2, a3, af, h, ag, ah, D i
	var ai, bL, bM, a4, a5, a6, a7, E, F, bN, bO, bP, a8, a9, aj, j i
	var ak, al, G, am, bQ, bR, ba, bb, bc, bd, H, J, bS, bT, bU, be i
	var bf, an, k, ao, ap, K, aq, bV, bW, bg, bh, bi, bj, L, N, bX i
	var bY, bZ, bk, bl, ar, l, as, at, O, au, b0, b1, bm, bn, bo, bp i
	var P, Q, b2, b3, b4, bq, br, av, n, aw, ax, R, ay, b5, b6, bs i
	var bt, bu, bv, S, T, b7, b8, b9, bw, bx, az, o, aA, aB, U, aC i
	var ca, cb, by, bz, bA, bB, V, W, cc, cd, ce, c i
	d = 0
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC+-12)), 0, 4)))
	aD = l0 + bD
	b = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 92, 4)))
	aE = 860367
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 144, 4)))
	if s != 0 {
		goto k
	}
	aM = 0
l:
	if aM == 0 {
		c = d
		goto a
	}
	aN = 781868
	if s != 0 {
		goto m
	}
	aV = 0
n:
	if aV == 0 {
		c = d
		goto a
	}
	aW = 774517
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aX == 0 {
		a1 = aW
		goto o
	}
	ab = b + 1
	g = aW
	ac = 8
	ad = aX
p:
	z = ad & 255
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ae == 0 {
		A = g
		C = z
		goto b
	}
	if ac == 0 {
		A = g
		C = z
		goto b
	}
	if ad&255 == ae {
		goto q
	}
	bG = Fn9245(m, z)
	a = m.M
	bH = Fn9245(m, ae)
	a = m.M
	if bG != bH {
		A = g
		C = z
		goto b
	}
q:
	aY = 1
	aZ = g + aY
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if a0 != 0 {
		ab = ab + aY
		g = aZ
		ac = ac + -1
		ad = a0
		goto p
	}
	a1 = aZ
o:
	A = a1
	C = 0
b:
	bI = Fn9245(m, C)
	a = m.M
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	bK = Fn9245(m, bJ)
	a = m.M
	if bI-bK == 0 {
		c = d
		goto a
	}
	a2 = 886421
	a3 = i(*B(p.Add(a, u(b))))
	if a3 == 0 {
		a7 = a2
		goto r
	}
	af = b + 1
	h = a2
	ag = 7
	ah = a3
s:
	D = ah & 255
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ai == 0 {
		E = h
		F = D
		goto c
	}
	if ag == 0 {
		E = h
		F = D
		goto c
	}
	if ah&255 == ai {
		goto t
	}
	bL = Fn9245(m, D)
	a = m.M
	bM = Fn9245(m, ai)
	a = m.M
	if bL != bM {
		E = h
		F = D
		goto c
	}
t:
	a4 = 1
	a5 = h + a4
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if a6 != 0 {
		af = af + a4
		h = a5
		ag = ag + -1
		ah = a6
		goto s
	}
	a7 = a5
r:
	E = a7
	F = 0
c:
	bN = Fn9245(m, F)
	a = m.M
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	bP = Fn9245(m, bO)
	a = m.M
	if bN-bP == 0 {
		c = d
		goto a
	}
	a8 = 772564
	a9 = i(*B(p.Add(a, u(b))))
	if a9 == 0 {
		bd = a8
		goto u
	}
	aj = b + 1
	j = a8
	ak = 7
	al = a9
v:
	G = al & 255
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if am == 0 {
		H = j
		J = G
		goto d
	}
	if ak == 0 {
		H = j
		J = G
		goto d
	}
	if al&255 == am {
		goto w
	}
	bQ = Fn9245(m, G)
	a = m.M
	bR = Fn9245(m, am)
	a = m.M
	if bQ != bR {
		H = j
		J = G
		goto d
	}
w:
	ba = 1
	bb = j + ba
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if bc != 0 {
		aj = aj + ba
		j = bb
		ak = ak + -1
		al = bc
		goto v
	}
	bd = bb
u:
	H = bd
	J = 0
d:
	bS = Fn9245(m, J)
	a = m.M
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	bU = Fn9245(m, bT)
	a = m.M
	if bS-bU == 0 {
		c = d
		goto a
	}
	be = 963070
	bf = i(*B(p.Add(a, u(b))))
	if bf == 0 {
		bj = be
		goto x
	}
	an = b + 1
	k = be
	ao = 5
	ap = bf
y:
	K = ap & 255
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if aq == 0 {
		L = k
		N = K
		goto e
	}
	if ao == 0 {
		L = k
		N = K
		goto e
	}
	if ap&255 == aq {
		goto z
	}
	bV = Fn9245(m, K)
	a = m.M
	bW = Fn9245(m, aq)
	a = m.M
	if bV != bW {
		L = k
		N = K
		goto e
	}
z:
	bg = 1
	bh = k + bg
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if bi != 0 {
		an = an + bg
		k = bh
		ao = ao + -1
		ap = bi
		goto y
	}
	bj = bh
x:
	L = bj
	N = 0
e:
	bX = Fn9245(m, N)
	a = m.M
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	bZ = Fn9245(m, bY)
	a = m.M
	if bX-bZ == 0 {
		c = d
		goto a
	}
	bk = 922540
	bl = i(*B(p.Add(a, u(b))))
	if bl == 0 {
		bp = bk
		goto A
	}
	ar = b + 1
	l = bk
	as = 9
	at = bl
B:
	O = at & 255
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if au == 0 {
		P = l
		Q = O
		goto f
	}
	if as == 0 {
		P = l
		Q = O
		goto f
	}
	if at&255 == au {
		goto C
	}
	b0 = Fn9245(m, O)
	a = m.M
	b1 = Fn9245(m, au)
	a = m.M
	if b0 != b1 {
		P = l
		Q = O
		goto f
	}
C:
	bm = 1
	bn = l + bm
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if bo != 0 {
		ar = ar + bm
		l = bn
		as = as + -1
		at = bo
		goto B
	}
	bp = bn
A:
	P = bp
	Q = 0
f:
	b2 = Fn9245(m, Q)
	a = m.M
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	b4 = Fn9245(m, b3)
	a = m.M
	if b2-b4 == 0 {
		c = d
		goto a
	}
	bq = 781865
	br = i(*B(p.Add(a, u(b))))
	if br == 0 {
		bv = bq
		goto D
	}
	av = b + 1
	n = bq
	aw = 8
	ax = br
E:
	R = ax & 255
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ay == 0 {
		S = n
		T = R
		goto g
	}
	if aw == 0 {
		S = n
		T = R
		goto g
	}
	if ax&255 == ay {
		goto F
	}
	b5 = Fn9245(m, R)
	a = m.M
	b6 = Fn9245(m, ay)
	a = m.M
	if b5 != b6 {
		S = n
		T = R
		goto g
	}
F:
	bs = 1
	bt = n + bs
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if bu != 0 {
		av = av + bs
		n = bt
		aw = aw + -1
		ax = bu
		goto E
	}
	bv = bt
D:
	S = bv
	T = 0
g:
	b7 = Fn9245(m, T)
	a = m.M
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	b9 = Fn9245(m, b8)
	a = m.M
	if b7-b9 == 0 {
		c = d
		goto a
	}
	bw = 886418
	bx = i(*B(p.Add(a, u(b))))
	if bx == 0 {
		bB = bw
		goto G
	}
	az = b + 1
	o = bw
	aA = 10
	aB = bx
H:
	U = aB & 255
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aC == 0 {
		V = o
		W = U
		goto h
	}
	if aA == 0 {
		V = o
		W = U
		goto h
	}
	if aB&255 == aC {
		goto I
	}
	ca = Fn9245(m, U)
	a = m.M
	cb = Fn9245(m, aC)
	a = m.M
	if ca != cb {
		V = o
		W = U
		goto h
	}
I:
	by = 1
	bz = o + by
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if bA != 0 {
		az = az + by
		o = bz
		aA = aA + -1
		aB = bA
		goto H
	}
	bB = bz
G:
	V = bB
	W = 0
h:
	cc = Fn9245(m, W)
	a = m.M
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	ce = Fn9245(m, cd)
	a = m.M
	c = base.B2i32(cc-ce != 0)
a:
	return c
k:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aF != 0 {
		goto J
	}
	aK = aE
	aL = 0
K:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	aM = aL - bE
	goto l
J:
	X = b + 1
	e = aE
	Y = s + -1
	q = aF
L:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if q&255 != aG {
		t = e
		w = q
		goto i
	}
	if aG == 0 {
		t = e
		w = q
		goto i
	}
	if Y == 0 {
		t = e
		w = q
		goto i
	}
	aH = 1
	aI = e + aH
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aJ != 0 {
		X = X + aH
		e = aI
		Y = Y + -1
		q = aJ
		goto L
	}
	t = aI
	w = 0
i:
	aK = t
	aL = w & 255
	goto K
m:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aO != 0 {
		goto M
	}
	aT = aN
	aU = 0
N:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	aV = aU - bF
	goto n
M:
	Z = b + 1
	f = aN
	aa = s + -1
	r = aO
O:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if r&255 != aP {
		x = f
		y = r
		goto j
	}
	if aP == 0 {
		x = f
		y = r
		goto j
	}
	if aa == 0 {
		x = f
		y = r
		goto j
	}
	aQ = 1
	aR = f + aQ
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aS != 0 {
		Z = Z + aQ
		f = aR
		aa = aa + -1
		r = aS
		goto O
	}
	x = aR
	y = 0
j:
	aT = x
	aU = y & 255
	goto N
}
func Fn44734(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11012504
	b = l0 + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = 11013000
	*I(p.Add(a, u(b))) = 11012560
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = d
	*J(p.Add(a, v(u(b))+84)) = 0
	*I(p.Add(a, v(u(b))+64)) = 11013000
	e = *I(p.Add(a, v(u(b))+72))
	if e == d {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	f = 0
	*I(p.Add(a, v(u(b))+76)) = f
	*J(p.Add(a, v(u(b))+68)) = 0
	*I(p.Add(a, v(u(b))+32)) = 11012844
	*I(p.Add(a, v(u(b))+16)) = 11012700
	g = *I(p.Add(a, v(u(b))+48))
	if g == f {
	} else {
		Fn9019(m, g)
		a = m.M
		h = 0
		*I(p.Add(a, v(u(b))+60)) = h
		*I(p.Add(a, v(u(b))+48)) = h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 11013000
	*I(p.Add(a, v(u(l0))+44)) = 11012948
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if j == 0 {
	} else {
		Fn9058(m, j)
		a = m.M
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = k
	*J(p.Add(a, v(u(l0))+52)) = 0
	*I(p.Add(a, v(u(l0))+28)) = 11013000
	*I(p.Add(a, v(u(l0))+24)) = 11012948
	l = *I(p.Add(a, v(u(l0))+36))
	if l == k {
	} else {
		Fn9058(m, l)
		a = m.M
	}
	n = 0
	*I(p.Add(a, v(u(l0))+40)) = n
	*J(p.Add(a, v(u(l0))+32)) = 0
	*I(p.Add(a, v(u(l0))+8)) = 11013000
	*I(p.Add(a, v(u(l0))+4)) = 11012948
	o = *I(p.Add(a, v(u(l0))+16))
	if o == n {
	} else {
		Fn9058(m, o)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	*J(p.Add(a, v(u(l0))+12)) = 0
	return l0
}
func Fn44980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == g {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn45246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn45491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, f, g, y, z, h, A, c, k, l, n, d, o, q, B, r i
	var C, D, E, F, s, e, t, G, w, b i
	var H j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if f < 0 {
		goto d
	}
	g = f
e:
	y = Fn28753(m, l1, base.I64_extend_i32_u(g), 0, 15060140)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		b = 1
		goto a
	}
	h = 0
	A = *I(p.Add(a, v(u(l0))+12))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < h {
		goto f
	}
	k = c
g:
	if k == 0 {
		b = h
		goto a
	}
	l = l0 + 8
	n = 0
	d = n
	o = i(u(c) >> 31)
	q = n
h:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if o&1 != 0 {
		goto i
	}
	r = l
j:
	H = j(*U(p.Add(a, base.MemoryEA(m, v(u(r+d)), 0, 4))))
	C = Fn28764(m, l1, 1555618, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto c
	}
	E = Fn28765(m, l1, H)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto c
	}
	s = 0
	e = *I(p.Add(a, v(u(l0))+4))
	t = q + 1
	G = *I(p.Add(a, v(u(l0))+12))
	if e < s {
		goto k
	}
	w = e
l:
	if u(w) <= u(t) {
		b = s
		goto a
	}
	d = d + 4
	o = i(u(e) >> 31)
	q = t
	goto h
a:
	return b
d:
	g = x
	goto e
b:
	return 0
f:
	k = A
	goto g
c:
	b = 1
	goto a
i:
	r = B
	goto j
k:
	w = G
	goto l
}
func Fn45524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, k, l, c, n, o, q, r, s, t, w, x i
	var y, z, d i
	var A, B, C j
	e = m.G0
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto a
	}
	A = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = A
	b = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = g
b:
	c = l0 + 12
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if n < 0 {
		goto c
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = B
	d = 20
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = o
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = z
	return l0
a:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
e:
	return 0
c:
	q = *I(p.Add(a, v(u(l1))+12))
	r = *I(p.Add(a, v(u(l1))+16))
	Fn7948(m, c, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto e
}
func Fn45729(m *base.Module, l0 int32, l1 int32) int32 {
	var r u
	a := m.M
	var s, t, k, f, w, x, g, d, e, l, b, y, z, n, c, A i
	var B, C, D, E, F, G, H, o, K, q, L, h i
	var N, O, P, Q, R, S, T, V, W, X j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	if -1 < t {
		goto b
	}
	k = s
c:
	if u(l1) <= u(k) {
		h = 0
		goto a
	}
	f = Fn52206(m, l1*136, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if f == 0 {
		h = 1
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+4))
	if g < 0 {
		goto e
	}
	d = g
f:
	if d == 0 {
		q = g
		goto g
	}
	e = 0
	l = d
h:
	r++
	if r&4095 == 0 {
		base.SpinRelax()
	}
	b = f + e
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+4))
	if z < 0 {
		goto i
	}
	n = l0 + 8
j:
	c = n + e
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = N
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = B
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = R
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = C
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = S
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = D
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = T
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = E
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(92), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = G
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = X
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = H
	o = l + -1
	if o != 0 {
		e = e + 136
		l = o
		goto h
	}
	K = *I(p.Add(a, v(u(l0))+4))
	q = K
g:
	if -1 < q {
		goto k
	}
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, L)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	h = 0
a:
	return h
b:
	k = 1
	goto c
d:
	return 0
e:
	d = x
	goto f
i:
	n = y
	goto j
}
func Fn46041(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, r, s, g, t, e, w, d, h, f, x, j, l, y, z i
	var n, A, C, D, E, F, G, o i
	_ = w
	q = m.G0
	c = q - 112
	m.G0 = c
	r = Fn46039(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		o = 1
		goto c
	}
	g = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14843920, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, 0, 14843927, 1))))
	w = base.B2i32(e < g)
	if e < g {
		goto d
	}
	d = e
e:
	h = d + 1
	if u(d) < u(h) {
		goto f
	}
	f = h
g:
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	x = *I(p.Add(a, k[31]))
	if e < g {
		goto h
	}
	j = 14843916
i:
	base.MemoryCopy(m, c, j, f)
b:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))) = b(l)
	y = *I(p.Add(a, k[32]))
	z = i(*S(p.Add(a, k[33])))
	if z < l {
		goto j
	}
	n = 14843904
k:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18385264, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, l0, n, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn46040(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = base.B2i32(D != 0) | F
c:
	m.G0 = c + 112
	return o
a:
	return 0
d:
	d = t
	goto e
f:
	f = d
	goto g
h:
	j = x
	goto i
j:
	n = y
	goto k
}
func Fn46359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var f, g, h, b, k, l, n, o, q, r, c, s, t, w, x, d i
	var y, z, A, B, C, D, E, F, G, e i
	var H j
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	b = m.T0[h].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 136, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, b, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-48)), 0, 4)))
	c = l1 + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = 0
	y = Fn46348(m, l0, b, l2, w, l3, l4, l5, l6, l7, d, d, l8, l9)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		e = b
		goto c
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
c:
	return e
b:
	A = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn46690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, e, h, c, o, q, j, r, s, f, t, k, w, l, x i
	var y, g, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+12))
	if d == n {
		goto c
	}
	e = d + -8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if h == 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))))
	if o != 1 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	j = *I(p.Add(a, v(u(c))+12))
	if 0 < q-j {
		f = j
		goto e
	}
	Fn17613(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+12))
	f = s
e:
	*I(p.Add(a, v(u(c))+12)) = f + 1
	t = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(t)
a:
	z = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = z + 1
	return
c:
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(A)
	return
d:
	if h&1 != 0 {
		goto f
	}
	k = 44
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = *I(p.Add(a, v(u(c))+12))
	if 0 < w-l {
		g = l
		goto h
	}
	Fn17613(m, c, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(c))+12))
	g = y
h:
	*I(p.Add(a, v(u(c))+12)) = g + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(k)
	goto a
b:
	return
f:
	k = 58
	goto g
}
func Fn50992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, k, C, D, E, F, G, H, J, l, n, o, q, d i
	var f, r, e, K, s, L, t, g, w, h, x, y, N, O i
	var P j
	_ = K
	z = m.G0
	c = Fn9646(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = Fn9646(m, c+12, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if J < 0 {
		goto c
	}
	l = k
d:
	n = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	if o < 0 {
		goto e
	}
	q = c
f:
	d = q
	f = l
	r = n
	e = o
g:
	K = base.B2i32(base.I32_extend8_s(e) < 0)
	if base.I32_extend8_s(e) < 0 {
		goto h
	}
	s = c
i:
	L = *I(p.Add(a, v(u(c))+4))
	if base.I32_extend8_s(e) < 0 {
		goto j
	}
	t = e & 255
k:
	if d == s+t {
		goto l
	}
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u(g+-65) < 26 {
		goto m
	}
	w = g
n:
	*B(p.Add(a, u(d))) = b(w)
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if u(h+-97) < 26 {
		goto o
	}
	x = h
p:
	*B(p.Add(a, u(f))) = b(x)
	y = 1
	N = *I(p.Add(a, u(c)))
	O = i(*B(p.Add(a, v(u(c))+11)))
	d = d + y
	f = f + y
	r = N
	e = O
	goto g
b:
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto q
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = H
	goto d
e:
	q = n
	goto f
l:
	return c
h:
	s = r
	goto i
j:
	t = L
	goto k
m:
	w = g | 32
	goto n
o:
	x = h & 95
	goto p
}
func Fn51002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, k, C, D, E, F, G, H, J, l, n, o, q, d i
	var f, r, e, K, s, L, t, g, w, h, x, y, N, O i
	var P j
	_ = K
	z = m.G0
	c = Fn9646(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = Fn9646(m, c+12, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if J < 0 {
		goto c
	}
	l = k
d:
	n = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	if o < 0 {
		goto e
	}
	q = c
f:
	d = q
	f = l
	r = n
	e = o
g:
	K = base.B2i32(base.I32_extend8_s(e) < 0)
	if base.I32_extend8_s(e) < 0 {
		goto h
	}
	s = c
i:
	L = *I(p.Add(a, v(u(c))+4))
	if base.I32_extend8_s(e) < 0 {
		goto j
	}
	t = e & 255
k:
	if d == s+t {
		goto l
	}
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u(g+-65) < 26 {
		goto m
	}
	w = g
n:
	*B(p.Add(a, u(d))) = b(w)
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if u(h+-97) < 26 {
		goto o
	}
	x = h
p:
	*B(p.Add(a, u(f))) = b(x)
	y = 1
	N = *I(p.Add(a, u(c)))
	O = i(*B(p.Add(a, v(u(c))+11)))
	d = d + y
	f = f + y
	r = N
	e = O
	goto g
b:
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto q
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = H
	goto d
e:
	q = n
	goto f
l:
	return c
h:
	s = r
	goto i
j:
	t = L
	goto k
m:
	w = g | 32
	goto n
o:
	x = h & 95
	goto p
}
func Fn51042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, k, C, D, E, F, G, H, J, l, n, o, q, d i
	var f, r, e, K, s, L, t, g, w, h, x, y, N, O i
	var P j
	_ = K
	z = m.G0
	c = Fn9646(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = Fn9646(m, c+12, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if J < 0 {
		goto c
	}
	l = k
d:
	n = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, v(u(c))+11)))
	if o < 0 {
		goto e
	}
	q = c
f:
	d = q
	f = l
	r = n
	e = o
g:
	K = base.B2i32(base.I32_extend8_s(e) < 0)
	if base.I32_extend8_s(e) < 0 {
		goto h
	}
	s = c
i:
	L = *I(p.Add(a, v(u(c))+4))
	if base.I32_extend8_s(e) < 0 {
		goto j
	}
	t = e & 255
k:
	if d == s+t {
		goto l
	}
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u(g+-65) < 26 {
		goto m
	}
	w = g
n:
	*B(p.Add(a, u(d))) = b(w)
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if u(h+-97) < 26 {
		goto o
	}
	x = h
p:
	*B(p.Add(a, u(f))) = b(x)
	y = 1
	N = *I(p.Add(a, u(c)))
	O = i(*B(p.Add(a, v(u(c))+11)))
	d = d + y
	f = f + y
	r = N
	e = O
	goto g
b:
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto q
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
a:
	return 0
c:
	l = H
	goto d
e:
	q = n
	goto f
l:
	return c
h:
	s = r
	goto i
j:
	t = L
	goto k
m:
	w = g | 32
	goto n
o:
	x = h & 95
	goto p
}
func Fn51822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, n, o, q, r, c, f, s, t, w, x, y, z, A, C i
	var d, k, D, E, F, G, g, H, J, K, L, N, O, e i
	var P j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	P = m.T0[n].(func(*base.Module, i) j)(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f == 0 {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	w = s & (t ^ -1)
	*B(p.Add(a, u(f))) = b(w)
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	d = z
c:
	k = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, d, P, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		e = k
		goto b
	}
	g = 1
	H = Fn47988(m, l1, g, l0+8, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		e = g
		goto b
	}
	K = Fn47988(m, l1, 2, l0+20, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = g
		goto b
	}
	N = Fn47988(m, l1, 3, l0+32, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
b:
	return e
a:
	return 0
d:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if A != 1 {
		d = c
		goto c
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(C)
	d = c
	goto c
}
func Fn51852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, n, o, q, r, c, f, s, t, w, x, y, z, A, C i
	var d, k, D, E, F, G, g, H, J, K, L, N, O, e i
	var P j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	P = m.T0[n].(func(*base.Module, i) j)(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f == 0 {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	w = s & (t ^ -1)
	*B(p.Add(a, u(f))) = b(w)
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	d = z
c:
	k = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, d, P, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		e = k
		goto b
	}
	g = 1
	H = Fn47988(m, l1, g, l0+8, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		e = g
		goto b
	}
	K = Fn47988(m, l1, 2, l0+20, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = g
		goto b
	}
	N = Fn47988(m, l1, 3, l0+32, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
b:
	return e
a:
	return 0
d:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if A != 1 {
		d = c
		goto c
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(C)
	d = c
	goto c
}
func Fn51894(m *base.Module, l0 int32) {
	a := m.M
	var d, n, e, h, c, o, q, j, r, s, f, t, k, w, l, x i
	var y, g, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l0))+12))
	if d == n {
		goto c
	}
	e = d + -8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if h == 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))))
	if o != 1 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	j = *I(p.Add(a, v(u(c))+12))
	if 0 < q-j {
		f = j
		goto e
	}
	Fn17613(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+12))
	f = s
e:
	*I(p.Add(a, v(u(c))+12)) = f + 1
	t = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(t)
a:
	z = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = z + 1
	return
c:
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(A)
	return
d:
	if h&1 != 0 {
		goto f
	}
	k = 44
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = *I(p.Add(a, v(u(c))+12))
	if 0 < w-l {
		g = l
		goto h
	}
	Fn17613(m, c, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(c))+12))
	g = y
h:
	*I(p.Add(a, v(u(c))+12)) = g + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(k)
	goto a
b:
	return
f:
	k = 58
	goto g
}
func Fn52206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, e, c, h, j, k, l, d, n, o, q, f, r, s, t i
	g = m.G0
	b = g - 16
	m.G0 = b
	e = 1
	if u(e) < u(l0) {
		goto c
	}
	c = e
d:
	if l1&32 == 0 {
		goto e
	}
	h = Fn9060(m, c, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = h
f:
	if d != 0 {
		goto b
	}
	n = m.G1
	o = m.G4
	q = *I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(n+496), 0, 4))) = q
	f = l1 & 8
	if f == 0 {
		goto g
	}
	r = 4196
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4))), u(r))
g:
	if l1&24 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4))) = c
	Fn52178(m, 5, 1088, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
h:
	if f == 0 {
		goto b
	}
	Fn9259(m, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = l0
	goto d
e:
	k = Fn9055(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto f
	}
a:
	return 0
b:
	m.G0 = b + 16
	return d
}
func Fn52405(m *base.Module) int32 {
	a := m.M
	var f, g, h, l, n, o, d, e, q, r, s, t, w, x, c, y i
	var z j
	f = m.G0
	Fn8039(m, 18402644)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18402716, 1))))
	if l == h {
		goto c
	}
	n = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 7
	c = -1
b:
	Fn8040(m, 18402644)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return c
	}
a:
	return 0
c:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18402717, 1))) = b(o)
	d = 0
	e = Fn9533(m, 18402720, d, 22589, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if e == 0 {
		goto e
	}
	t = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = e
	c = -1
	goto b
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn8040(m, 18402644)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
e:
	w = 0
	x = 1
	*B(p.Add(a, k[34])) = b(x)
	c = w
	goto b
}
func Fn52569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == g {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn52797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, h, c, n, j, o, e, q, f, d, g, r, s, t i
	if l1 == 0 {
		goto c
	}
	if l1 == l0 {
		goto d
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6240, 4)))
	if b != 0 {
		h = b
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+v(k[35])))
	h = l
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6240, 4)))
	if c != 0 {
		j = c
		goto f
	}
	n = *I(p.Add(a, v(u(l1))+v(k[35])))
	j = n
f:
	if h == j {
		g = l0
		goto b
	}
	if b != 0 {
		e = b
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+v(k[35])))
	e = o
g:
	if c != 0 {
		f = c
		goto h
	}
	q = *I(p.Add(a, v(u(l1))+v(k[35])))
	f = q
h:
	if f < e {
		goto i
	}
	d = l0
j:
	if e <= f {
		g = d
		goto b
	}
	if d != l1 {
		goto k
	}
	g = d
b:
	return g
k:
	Fn58989(m, 235414, 518332, 1802)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 208091, 518332, 1798)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 205787, 518332, 1797)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = l1
	goto j
a:
	return 0
}
func Fn52800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, b, h, f, k, l, n, o, d, q, r, s, t, w, e i
	var x j
	_, _ = r, t
	g = m.G0
	c = g - 16
	m.G0 = c
	if l2 == 0 {
		goto b
	}
	b = Fn52801(m, c+4, l2+1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	l = Fn27271(m, l1, f, k-f, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	r = Fn9391(m, l, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9415(m, 10, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = e
	Fn9058(m, e)
	a = m.M
d:
	m.G0 = c + 16
	return
b:
	Fn58989(m, 294441, 518332, 2288)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	Fn9058(m, d)
	a = m.M
e:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn52952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, r, s, t, w, c, l, x, y, z, A, n, C, f, d i
	var g, D, E, j, o, q, F, k i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if e == 0 {
		n = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(n)
		C = i(*B(p.Add(a, v(u(l0))+32)))
		f = n
		d = l1 | C
	} else {
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		if r != 0 {
			s = 0
			t = *I(p.Add(a, base.MemoryEA(m, 0, 14853764, 4)))
			w = Fn9471(m, e, t)
			a = m.M
			c = base.B2i32(w != s)
		} else {
			c = 0
		}
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(c)
		l = 1
		if l1 != 0 {
			f = c
			d = l
		} else {
			x = i(*B(p.Add(a, v(u(l0))+32)))
			if x&1 != 0 {
				f = c
				d = l
			} else {
				y = 0
				z = *I(p.Add(a, base.MemoryEA(m, 0, 14853764, 4)))
				A = Fn9471(m, e, z)
				a = m.M
				f = c
				d = base.B2i32(A == y)
			}
		}
	}
	g = 1
	D = d & g
	*B(p.Add(a, v(u(l0))+33)) = b(D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 156, 4)))
	j = 0
	o = d & base.B2i32(E&g == j) & (f ^ g)
	*B(p.Add(a, v(u(l0))+34)) = b(o)
	if o != g {
		k = j
	} else {
		q = *I(p.Add(a, v(u(h))+64))
		if q == 0 {
			k = j
		} else {
			F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
			k = base.B2i32(F != 0)
		}
	}
	*B(p.Add(a, v(u(l0))+35)) = b(k)
	return
}
func Fn53014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, k, l, n, e, f, o, q, g, r, s, t, w, x i
	var y, z, A, C, b, D, E i
	var F j
	_, _ = r, x
	c = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn52818(m, d, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18403180, 1))))
	if l != 1 {
		b = -7
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+504))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 320, 4)))
	if f == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if o == 0 {
		goto c
	}
	q = i(*B(p.Add(a, v(u(e))+49)))
	if q&32 != 0 {
		b = 0
		goto b
	}
	g = 0
	r = Fn54792(m, e, g, 1, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+504))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = Fn54670(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	b = 0
b:
	Fn52819(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	return b
a:
	return 0
c:
	b = 0
	goto b
d:
	z = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		{
			m.ExcTag = u(z)
			m.ExcVals[0] = v(F)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, o, e, q, d, r, g, h, j, s, f, k, l, t, w i
	var x, y, z, A, C, D i
	_ = z
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if e == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 500, 4)))
	if q != 91118598 {
		goto c
	}
	d = *I(p.Add(a, v(u(e))+300))
	if d == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	h = 47
	j = Fn9470(m, g, h)
	a = m.M
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if s == h {
		goto e
	}
	f = 0
f:
	if f != 0 {
		goto g
	}
	k = g
h:
	l = 0
	t = Fn26989(m, k, l1, l2, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 1))) = b(x)
	y = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	z = Fn9423(m, l3, l4, 202486, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return base.B2i32(d != 0)
c:
	Fn58989(m, 842062, 518332, 20107)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 205021, 518332, 20106)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = j
	goto f
g:
	k = f + 1
	goto h
a:
	return 0
}
func Fn53072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, j, l, n, o, e, f, q, r, s, t, w, x, g i
	var b i
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459576, 1))))
	d = 5
	if l0 != 0 {
		goto c
	}
	if c&1 != 0 {
		b = d
		goto a
	}
c:
	if l0 == 0 {
		goto d
	}
	h = 0
	j = *I(p.Add(a, k[38]))
	l = Fn9471(m, l0, j)
	a = m.M
	if l == h {
		b = d
		goto a
	}
	n = *I(p.Add(a, k[39]))
	o = Fn9471(m, l0, n)
	a = m.M
	if o != 0 {
		goto b
	}
	b = 1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	return 0
b:
	f = 0
	q = *I(p.Add(a, k[36]))
	r = Fn9471(m, l0, q)
	a = m.M
	if r == f {
		b = f
		goto a
	}
	s = Fn9471(m, l0, 22293)
	a = m.M
	if s != 0 {
		goto e
	}
	b = 3
	goto a
d:
	e = 1
	if c&e == 0 {
		b = e
		goto a
	}
	goto b
e:
	t = Fn9471(m, l0, 1074876)
	a = m.M
	if t == 0 {
		b = 2
		goto a
	}
	w = *I(p.Add(a, k[37]))
	x = Fn9471(m, l0, w)
	a = m.M
	if x != 0 {
		goto f
	}
	g = 2
g:
	b = g
	goto a
f:
	g = 4
	goto g
}
func Fn53630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, E, t, F, G, H, K, L, N, O i
	var P j
	_ = G
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = C
	*I(p.Add(a, v(u(b))+4)) = B
	*I(p.Add(a, u(b))) = A
	D = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(D+-1) {
		goto d
	}
	t = b + 16
	F = Fn9478(m, t)
	a = m.M
	G = Fn7953(m, l0, t, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[41]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[42]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < L {
		goto j
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto c
}
func Fn53785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a&255)
	h = q
	goto b
f:
	t = i(*B(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 1))))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn53786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a&255)
	h = q
	goto b
f:
	t = i(*B(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 1))))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn53857(m *base.Module) {
	a := m.M
	var E, c, w, F, G, H, K, x i
	var L, n, o, y, z, g, f, q, d, e, r, A, h, l, s, t j
	var C, D j
	_, _ = F, H
	E = m.G0
	c = E - 112
	m.G0 = c
	base.MemoryCopy(m, c+8, i(11152844), i(96))
	w = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = w
	*I(p.Add(a, v(u(c))+104)) = c + w
	L = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = L
	F = Fn52780(m, 18406552, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9255(m, 23117, 0, 1024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18406572, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, 0, 18406580, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, 0, 18406585, 8))) = n
	o = 8
	*J(p.Add(a, base.MemoryEA(m, 0, 18406608, 8))) = o
	*B(p.Add(a, k[43])) = b(x)
	*I(p.Add(a, k[44])) = x
	y = 1
	z = 0
	g = z
	f = 63
	q = y
	d = y
	e = z
c:
	r = o << (uint(f) % 64)
	A = 0
	if f == A {
		goto d
	}
	h = j(v(o) >> (uint(q) % 64))
e:
	if v(h) < v(d) {
		goto f
	}
	if d != h {
		l = g
		s = d
		t = e
		goto b
	}
	if v(e) < v(r) {
		l = g
		s = d
		t = e
		goto b
	}
f:
	l = g + j(1)<<(uint(f)%64)
	s = d - h - base.I64_extend_i32_u(base.B2i32(v(e) < v(r)))
	t = e - r
b:
	C = -1
	D = f + C
	if D != C {
		g = l
		f = D
		q = q + 1
		d = s
		e = t
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8))) = l
	m.G0 = c + 112
	return
a:
	return
d:
	h = A
	goto e
}
func Fn53948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, f, g, o, L, c, q, N, O, h, r, P, s, Q, R, t i
	var S, w, T, U, x, y, j, k, l, V, W, z, d, A, C, D i
	var e, X, Y, n, E, Z, F, aa, ab, G, ac, J i
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	if K == 0 {
	} else {
		f = 16
		g = 4
		o = 0
		for {
			L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			c = L + f
			*I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4))) = -1
			q = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 1))) = b(q)
			*I(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 4))) = q
			N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
			h = O + g
			r = h + 4
			P = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
			s = N&-256 | P
			*I(p.Add(a, u(c))) = s
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4))) = Q
			R = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+5)), 0, 2))))
			t = R<<8 | s&-16776961
			*I(p.Add(a, u(c))) = t
			S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			*I(p.Add(a, u(c))) = t&-520093697 | S&520093696
			w = o + 1
			T = i(*H(p.Add(a, v(u(l0))+2)))
			if u(w) < u(T) {
				f = f + 20
				g = g + 24
				o = w
				continue
			}
			break
			break
		}
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	x = i(u(U)>>20) & 1023
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))))
	if u(x) < u(y) {
		j = x
	} else {
		j = y
	}
	if j == 0 {
	} else {
		k = 4
		l = 0
		for {
			V = *I(p.Add(a, v(u(l0))+8))
			W = i(*H(p.Add(a, v(u(l0))+2)))
			z = 20
			d = V + W*z + l
			A = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
			C = 8
			*I(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 4))) = -1
			D = 4
			*B(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 1))) = b(A)
			e = d + 16
			X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
			n = Y + k
			E = n + D
			Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
			F = X&-256 | Z
			*I(p.Add(a, u(e))) = F
			aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = aa
			ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+5)), 0, 2))))
			G = ab<<(uint(C)%32) | F&-16776961
			*I(p.Add(a, u(e))) = G
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
			*I(p.Add(a, u(e))) = G&-520093697 | ac&520093696
			J = l + z
			if j*20 != J {
				k = k + 40
				l = J
				continue
			}
			break
			break
		}
	}
	return
}
func Fn54586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, l, c, n, o, q, r, s, t, w, x i
	var d, e, y j
	_ = n
	f = m.G0
	b = Fn54625(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	h = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427061, 1))))
	if l&64 == h {
		goto d
	}
	c = 0
	n = 18459160
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(18459160), 8)))))
	e = d + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c, i(18459160), 8))), v(e))
	y = *J(p.Add(a, base.MemoryEA(m, 0, 18459168, 8)))
	if d < y {
		goto d
	}
	*J(p.Add(a, k[45])) = e
d:
	Fn54577(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn54544(m, l0+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto f
	}
	Fn58989(m, 1464818, 507107, 563)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return b ^ 1
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if t == 0 {
		goto c
	}
	Fn58989(m, 1464777, 507107, 564)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn54599(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, j, k, l, n, d, o, q, r, s, t i
	var w i
	_, _, _, _ = j, l, q, t
	e = 0
	f = m.G0
	b = f - 160
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18407776, 4)))
	if g == e {
		goto b
	}
	if 5 < u(l0) {
		goto c
	}
	if i(1)<<(uint(l0)%32)&42 == 0 {
		goto c
	}
	c = Fn52838(m, b+8, 3, 13546)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	j = Fn9639(m, c+4, 481634, 20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn59015(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
e:
	t = Fn59015(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = Fn52838(m, b+8, 3, 13547)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	q = Fn9639(m, d+4, 481071, 21)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
d:
	return
}
func Fn54633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, E, t, F, G, H, K, L, N, O i
	var P j
	_ = G
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = C
	*I(p.Add(a, v(u(b))+4)) = B
	*I(p.Add(a, u(b))) = A
	D = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(D+-1) {
		goto d
	}
	t = b + 16
	F = Fn9478(m, t)
	a = m.M
	G = Fn7953(m, l0, t, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[41]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[42]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < L {
		goto j
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto c
}
func Fn54649(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t i
	var w j
	_, _, _, _, _, _ = e, g, k, n, q, s
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11155528), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	w = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = w
	e = Fn52780(m, 18407688, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23210, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn9255(m, 23211, 0, 1024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23212, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9255(m, 23213, 0, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23214, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn54795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, e, j, d, f, k, g, l, n, o, q, r, s i
	h = m.G0
	c = h - 48
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if j != 1 {
		goto b
	}
	d = *I(p.Add(a, v(u(e))+20))
	f = -32
	if u(d+f) <= u(f) {
		goto c
	}
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(e))+12))
	base.MemoryCopy(m, c+16, k, d)
d:
	g = c + 16
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 1))) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	n = Fn9425(m, g, 47650, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 1 {
		m.G0 = c + 48
		return 0
	}
	Fn58989(m, 1076443, 505868, 2723)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1430076, 505868, 2717)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 833131, 505868, 2716)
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
func Fn54905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, h, e, j, f, k, g, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = i(u(b)>>1) & 15
	if b&32 == 0 {
		goto c
	}
	d = 192
	if b&d == d {
		goto a
	}
	if b&1 == 0 {
		goto a
	}
	if 5 < u(c) {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 172, 4)))
	if c == 0 {
		goto d
	}
	m.T0[e].(func(*base.Module, i, i))(m, l1, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return
a:
	Fn58989(m, 1419036, 500725, 444)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.T0[e].(func(*base.Module, i, i))(m, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return
c:
	f = 192
	if b&f == f {
		goto a
	}
	if c != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 172, 4)))
	if b&1 != 0 {
		goto e
	}
	m.T0[g].(func(*base.Module, i, i))(m, l1, 4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
b:
	return
e:
	m.T0[g].(func(*base.Module, i, i))(m, l1, 5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	return
}
func Fn54930(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var o, d, q, r, c, s, t, w, x i
	var e, f, g, h, k, l, n j
	o = m.G0
	d = o - 32
	m.G0 = d
	if l1 != 0 {
		goto a
	}
	Fn58989(m, 1083916, 504076, 943)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14887108, 4)))
	c = Fn59035(m, d+12, l0, l1, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(c)
		t = i(u(c) >> 8)
		*B(p.Add(a, v(u(l0))+2)) = b(t)
		w = i(u(c) >> 16)
		*B(p.Add(a, v(u(l0))+1)) = b(w)
		x = i(u(c) >> 24)
		*B(p.Add(a, u(l0))) = b(x)
		e = 56
		f = 65280
		g = 40
		h = 16711680
		k = 24
		l = 4278190080
		n = 8
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = l2<<(uint(e)%64) | l2&f<<(uint(g)%64) | (l2&h<<(uint(k)%64) | l2&l<<(uint(n)%64)) | (j(v(l2)>>(uint(n)%64))&l | j(v(l2)>>(uint(k)%64))&h | (j(v(l2)>>(uint(g)%64))&f | j(v(l2)>>(uint(e)%64))))
		m.G0 = d + 32
		return
	}
b:
	return
}
func Fn55068(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, d, o, f, g, e, h, j, k, c, l, q, r i
	n = m.G0
	b = n - 16
	m.G0 = b
	d = Fn9055(m, l1+512)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + 1
	*I(p.Add(a, v(u(b))+8)) = l1 + 511
	f = b + 12
	g = b + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(e) < u(l1) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	j = (h + 511) & -512
	k = j - h
	if u(e-l1) < u(k) {
		goto c
	}
	*I(p.Add(a, u(f))) = j
	*I(p.Add(a, u(g))) = e - k
c:
	c = *I(p.Add(a, v(u(b))+12))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4))) = c - d
	if l1 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	base.MemoryFill(m, c, i(0), l1)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	m.G0 = b + 16
	return
b:
	l = Fn9036(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706628
	Fn9040(m, l, 9706744, 3542)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn55648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, c, q, d, f, r, s, h, t, l, n, w, e, x, y, z i
	var g, A, C, D, E, F, G, H i
	var K j
	_ = G
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 49
	*I(p.Add(a, v(u(c))+8)) = 503172
	K = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = K
	Fn52839(m, l0+20, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(d)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch r + -2 {
	case 0, 1:
		goto e
	case 2:
		goto f
	default:
		e = d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = e
	if e == 0 {
		goto g
	}
	x = 1
	*B(p.Add(a, u(l4))) = b(x)
	g = d
c:
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(A))
	C = base.AtomicLoad32_8u(m, l0, i(48))
	if C != 1 {
		goto h
	}
	D = 0
	base.AtomicStore32_8(m, l0, i(48), D)
	E = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = H + 1
h:
	m.G0 = c + 16
	return g
a:
	return 0
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n+f<<2)), 0, 4)))
	e = w
	goto b
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	l = *I(p.Add(a, v(u(l0))+312))
	if u((t-l)>>2) <= u(f) {
		e = d
		goto b
	}
	n = l
	goto d
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	h = *I(p.Add(a, v(u(l0))+96))
	if u(f) < u((s-h)>>2) {
		n = h
		goto d
	}
	e = d
	goto b
g:
	if l3 == 0 {
		g = d
		goto c
	}
	y = Fn55649(m, l0, l2, l1, 0, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto c
}
func Fn56310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, l, n, o, q, r, s, t, w, x, d, c i
	var y, z, A, B, C, D i
	var E j
	_ = C
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn53842(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 8817
	*I(p.Add(a, v(u(b))+8)) = 508076
	E = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = E
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, l, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn53890(m, q, 1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn53918(m, t, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+20))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = d
	c = *I(p.Add(a, k[47]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(d))
	y = base.AtomicLoad32_8u(m, c, i(28))
	if y != 1 {
		goto b
	}
	z = 0
	base.AtomicStore32_8(m, c, i(28), z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[46])) = D + 1
b:
	m.G0 = b + 16
	return 0
a:
	return 0
}
func Fn56762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, j, d, k, e, c, f, g, h, l, n, o, q, r, s, t i
	var w, x i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 1))))
	d = 8
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	e = j<<(uint(d)%32) | k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	c = *I(p.Add(a, v(u(b))+6))
	f = 24
	g = 65280
	h = c<<(uint(f)%32) | c&g<<(uint(d)%32) | (i(u(c)>>(uint(d)%32))&g | i(u(c)>>(uint(f)%32)))
	*I(p.Add(a, u(l0))) = h
	if h == -1 {
		goto b
	}
	if u(e) <= 37 {
		goto c
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((l+-1)&(b+6)) <= 37 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn54504(m, l3, b, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn56763(m, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, v(u(l1))+4))
	Fn54503(m, l4, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
d:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56800(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, e, f, x, y, b, g, h, j, z, A, k, C, c, l i
	var n, o, D, E, F, G, d, q, r, s i
	_ = D
	t = Fn56801(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 46, 1))))
	if x&192 == 0 {
		k = e
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	g = 24
	h = 65280
	j = 8
	Fn58154(m, f, b<<(uint(g)%32)|b&h<<(uint(j)%32)|(i(u(b)>>(uint(j)%32))&h|i(u(b)>>(uint(g)%32))))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l0)))
	k = A
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	l = 24
	n = 65280
	o = 8
	if c<<(uint(l)%32)|c&n<<(uint(o)%32)|(i(u(c)>>(uint(o)%32))&n|i(u(c)>>(uint(l)%32))) == -1 {
		goto b
	}
d:
	D = Fn56799(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	q = 24
	r = 65280
	s = 8
	if d<<(uint(q)%32)|d&r<<(uint(s)%32)|(i(u(d)>>(uint(s)%32))&r|i(u(d)>>(uint(q)%32))) != -1 {
		goto d
	}
b:
	return 10
a:
	return 0
}
func Fn56974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y, z j
	_, _ = k, r
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 2994
	*I(p.Add(a, v(u(b))+12)) = 512797
	y = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = y
	c = Fn56901(m, b+20, b, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 1
	Fn56970(m, l0, l1, d, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	r = Fn56872(m, c+4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, t+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
b:
	h = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = Fn56872(m, c+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, n+64)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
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
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57084(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57089(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57107(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57109(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57110(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57113(m *base.Module, l0 int32) {
	a := m.M
	var g, c, e, b, h, l j
	var f d
	var n, o, q, r, s, t, u i
	_ = n
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1680), 8)))))
	f = base.F64_convert_i64_u(g)
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18426996, 4)))
	c = base.I64_trunc_sat_f64_u(base.F64_mul(f, d(0.05)))&-512 + base.I64_extend_i32_u(o*(q+10)<<2) + 4096
	e = j(v(base.I64_trunc_sat_f64_u(base.F64_div(base.F64_mul(f, d(55)), d(100))))>>9) * 496
	if v(c) < v(e) {
		b = c
	} else {
		b = e
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2760), 8))), v(b))
	r = base.B2i32(v(c) <= v(e))
	base.AtomicStore32_8(m, l0, i(2768), r)
	s = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427046, 1))))
	if t&4 == s {
	} else {
		u = 0
		atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, u, i(18447256), 8))), v(b))
		h = *J(p.Add(a, base.MemoryEA(m, 0, 18447264, 8)))
		if b <= h {
		} else {
			*J(p.Add(a, k[48])) = b
		}
		l = *J(p.Add(a, base.MemoryEA(m, 0, 18447272, 8)))
		if l <= b {
		} else {
			*J(p.Add(a, k[49])) = b
		}
	}
	return
}
func Fn57161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, q, b, r, f, d, s, t, w, e, g, h, x, k, y i
	var l, z, A, B i
	var n j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 4)))
	*I(p.Add(a, u(l0))) = q
	b = Fn59055(m, c, 100, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = b + 16
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	d = b + 24
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
	*I(p.Add(a, u(f))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	w = t + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(w))
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	e = *I(p.Add(a, v(u(l0))+8))
	if e == 0 {
		goto c
	}
	g = 0
	h = Fn57879(m, g, g, 10, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4))) = e
	k = Fn57880(m, h, b, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 312, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = l
	z = *I(p.Add(a, v(u(k))+4))
	A = Fn57883(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = A
c:
	return l0
a:
	return 0
}
func Fn57241(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, d, o, f, g, e, h, j, k, c, l, q, r i
	n = m.G0
	b = n - 16
	m.G0 = b
	d = Fn9055(m, l2+4096)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + 1
	*I(p.Add(a, v(u(b))+8)) = l2 + 4095
	f = b + 12
	g = b + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(e) < u(l2) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	j = (h + 4095) & -4096
	k = j - h
	if u(e-l2) < u(k) {
		goto c
	}
	*I(p.Add(a, u(f))) = j
	*I(p.Add(a, u(g))) = e - k
c:
	c = *I(p.Add(a, v(u(b))+12))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4))) = c - d
	if l2 == 0 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryFill(m, c, i(0), l2)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	m.G0 = b + 16
	return
b:
	l = Fn9036(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706628
	Fn9040(m, l, 9706744, 3542)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57514(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57515(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57518(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57519(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57520(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57525(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57526(m *base.Module, l0 int32) {
	a := m.M
	var r, s, d, e, b, t, g, k, f, l, w, n, c, o, x, h i
	var q, y, z, A, B, C, D, E, F, G, H i
	var J j
	r = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == r {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto b
	}
	f = k
	l = g
d:
	w = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(w)
	if n < 0 {
		goto e
	}
	c = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto d
	}
	if c == g {
		goto b
	}
	x = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(x) {
		h = c
		goto g
	}
b:
	h = g
g:
	if h == e+100 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	m.T0[z].(func(*base.Module, i))(m, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
h:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
a:
	m.G0 = d + 16
	return
i:
	B = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < C {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
e:
	c = l
	goto f
}
func Fn57852(m *base.Module) {
	a := m.M
	var g, d, e, f, h, j, c, l i
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18425428, 4)))
	if d == g {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if e == 0 {
		} else {
			f = 0
			*I(p.Add(a, u(d))) = f
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
			if h == f {
			} else {
				j = *I(p.Add(a, v(u(e))+4))
				Fn9058(m, j)
				a = m.M
			}
			Fn9058(m, e)
			a = m.M
		}
	}
	Fn9058(m, d)
	a = m.M
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18425468, 4))) = c
	*I(p.Add(a, k[50])) = c
	*I(p.Add(a, k[51])) = c
	*B(p.Add(a, k[52])) = b(c)
	*I(p.Add(a, k[53])) = c
	*I(p.Add(a, k[54])) = c
	*I(p.Add(a, k[55])) = c
	l = *I(p.Add(a, k[56]))
	Fn9058(m, l)
	a = m.M
	*I(p.Add(a, k[57])) = c
	*I(p.Add(a, k[56])) = c
	*I(p.Add(a, k[58])) = c
	return
}
func Fn57906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c j
	var e, b, k, f, d, l, n, o, q, g, h, r, s i
	_ = n
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
	if l1 == 0 {
		goto b
	}
	e = l1
c:
	b = Fn9055(m, 120)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	base.MemoryFill(m, b, i(0), i(36))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = f
	d = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = d
	if d == f {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4))) = b
e:
	*I(p.Add(a, u(l0))) = b
	l = *I(p.Add(a, v(u(l0))+4))
	if l != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = b
f:
	n = 8
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	q = o + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(q))
	g = e + -1
	if g != 0 {
		e = g
		goto c
	}
b:
	return l0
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
	return 0
}
func Fn58082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, f, e, g, h, j, k i
	if l1 == 0 {
		goto b
	}
	base.MemoryFill(m, l0, i(0), l1)
b:
	c = l1 + -8
	if 1 < u(c) {
		goto c
	}
	if 256 <= u(l3) {
		goto d
	}
c:
	if 2 < u(c) {
		goto e
	}
	if 65536 <= u(l3) {
		goto f
	}
e:
	if 3 < u(c) {
		goto g
	}
	if 16777216 <= u(l3) {
		goto h
	}
g:
	d = l3
	f = c
	e = l0
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(d)
	g = f + -1
	if g != 0 {
		d = i(u(d) >> 8)
		f = g
		e = e + 1
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l1+-8)), 0, 4))) = l2
	return
h:
	Fn58989(m, 1045443, 511683, 227)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1045385, 511683, 226)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1045356, 511683, 225)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn58083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, d, c, e, j, k i
	if l0 == 1 {
		goto c
	}
	switch l0 + -2 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	Fn58989(m, 0, 511683, 344)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1453424, 511683, 361)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1453795, 511683, 352)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	if l2&3 != 0 {
		goto f
	}
	if l2 == 0 {
		goto a
	}
	c = l1
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 536870912
	e = c + 4
	if u(e) < u(l1+l2) {
		c = e
		goto h
	}
	goto a
d:
	if l2&1 != 0 {
		goto g
	}
	if l2 == 0 {
		goto a
	}
	b = l1
i:
	g = 8192
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(g)
	d = b + 2
	if u(d) < u(l1+l2) {
		b = d
		goto i
	}
	goto a
c:
	if l2 == 0 {
		goto a
	}
	base.MemoryFill(m, l1, i(32), l2)
	return
b:
	return
}
func Fn58122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, h j
	var k, A, d, e, b, l, n, o, q, r, c, f, g, B, s, C i
	var t, w, x, y i
	if l1 != l2 {
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		k = base.I32_wrap_i64(h)
		A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		d = l2
		e = base.I32_wrap_i64(j(v(h) >> 32))
		b = k
		l = A
		for {
			n = 2
			o = (d - l1) >> (uint(n) % 32)
			q = (e - l) >> (uint(n) % 32)
			if o < q {
				r = o
			} else {
				r = q
			}
			c = r << 2
			f = e - c
			g = d - c
			if c == 0 {
			} else {
				if c == 0 {
				} else {
					base.MemoryCopy(m, f, g, c)
				}
			}
			if l1 != g {
				x = b + -4
				y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
				d = g
				e = y + 4096
				b = x
				l = y
				continue
			}
			break
			break
		}
		B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if f != B+4096 {
			t = f
			w = b
		} else {
			s = b + 4
			C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			t = C
			w = s
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = t
		*I(p.Add(a, v(u(l0))+4)) = w
		*I(p.Add(a, u(l0))) = l2
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = z
	return
}
func Fn58123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, h j
	var k, B, c, l, d, b, n, o, q, g, e, r, s, C, t, D i
	var w, x, y, z, A i
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if l1 != l2 {
		k = base.I32_wrap_i64(f)
		B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		c = l1
		l = B
		d = base.I32_wrap_i64(j(v(f) >> 32))
		b = k
		for {
			n = 2
			o = (l2 - c) >> (uint(n) % 32)
			q = (l - d + 4096) >> (uint(n) % 32)
			if o < q {
				g = o
			} else {
				g = q
			}
			e = g << 2
			r = c + e
			if g == 0 {
			} else {
				if e == 0 {
				} else {
					base.MemoryCopy(m, d, c, e)
				}
			}
			if r != l2 {
				y = b + 4
				z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
				c = r
				l = z
				d = z
				b = y
				continue
			}
			break
			break
		}
		s = d + e
		C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if s != C+4096 {
			w = s
			x = b
		} else {
			t = b + 4
			D = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			w = D
			x = t
		}
		A = l2
		h = base.I64_extend_i32_u(w)<<32 | base.I64_extend_i32_u(x)
	} else {
		A = l1
		h = f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = h
	*I(p.Add(a, u(l0))) = A
	return
}
func Fn58147(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, l, n, c, d, o, e, q, r, s, t i
	var f, w j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != -1 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 131200, 4)))
	Fn54049(m, b+12, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	if c == -1 {
		goto c
	}
	d = Fn9118(m, c)
	a = m.M
	if d != 0 {
		goto d
	}
e:
	*I(p.Add(a, u(l0))) = -1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, u(l0))) = e
	if e == -1 {
		goto a
	}
	q = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427059, 1))))
	if r&1 == q {
		goto a
	}
	s = 0
	f = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s, i(18457048), 8))), base.Ui64(j(1))))
	w = *J(p.Add(a, base.MemoryEA(m, 0, 18457056, 8)))
	if f < w {
		goto a
	}
	*J(p.Add(a, k[59])) = f + 1
a:
	t = *I(p.Add(a, u(l0)))
	m.G0 = b + 16
	return base.B2i32(t != -1)
b:
	return 0
d:
	o = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4))) = d
	goto e
}
func Fn58451(m *base.Module, l0 int32) {
	a := m.M
	var g, h, f, l, d, c, n, e, o, q, r, s, t, w, x, y i
	var z, A, j, C, D, E, k i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if g == 0 {
		goto b
	}
	h = g
	f = 36
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = l + f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d+-32)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != 14 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if e == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = q
	r = i(*B(p.Add(a, v(u(e))+16)))
	*B(p.Add(a, v(u(c))+16)) = b(r)
	s = i(*B(p.Add(a, v(u(c))+17)))
	t = i(*B(p.Add(a, v(u(e))+17)))
	w = s&252 | t&3
	*B(p.Add(a, v(u(c))+17)) = b(w)
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	z = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = z
	A = i(*B(p.Add(a, v(u(c))+16)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 1))) = b(A)
	j = d + -3
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	D = i(*B(p.Add(a, v(u(c))+17)))
	E = C&252 | D&3
	*B(p.Add(a, u(j))) = b(E)
	k = h + -1
	if k != 0 {
		h = k
		f = f + 96
		goto c
	}
b:
	return
d:
	Fn57876(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
	return
}
func Fn58526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, E, t, F, G, H, K, L, N, O i
	var P j
	_ = G
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = C
	*I(p.Add(a, v(u(b))+4)) = B
	*I(p.Add(a, u(b))) = A
	D = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(D+-1) {
		goto d
	}
	t = b + 16
	F = Fn9478(m, t)
	a = m.M
	G = Fn7953(m, l0, t, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[41]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[42]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < L {
		goto j
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto c
}
func Fn59117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b j
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	base.MemoryFill(m, l0+40, i(0), i(65))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = b
	*J(p.Add(a, v(u(l0))+112)) = b
	d = 1
	*H(p.Add(a, v(u(l0))+105)) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 8))) = b
	c = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 2))) = h(c)
	*J(p.Add(a, v(u(l0))+232)) = 34359738368000000
	*J(p.Add(a, v(u(l0))+224)) = b
	*H(p.Add(a, v(u(l0))+144)) = h(c)
	*J(p.Add(a, v(u(l0))+136)) = b
	*J(p.Add(a, v(u(l0))+128)) = -1
	*I(p.Add(a, v(u(l0))+156)) = l0 + 160
	*J(p.Add(a, v(u(l0))+148)) = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8))) = b
	*I(p.Add(a, v(u(l0))+260)) = e
	*J(p.Add(a, v(u(l0))+12)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = c
	return
}
func Fn59275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, l, d, e, n, o, f, g, q, h, j, r, s, t, b i
	var w, x, y, z, A i
	_, _, _ = n, r, w
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k < 1 {
		goto b
	}
	c = Fn59411(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	*I(p.Add(a, u(l0))) = 11206688
	if c != 0 {
		goto c
	}
	e = d
d:
	n = Fn59367(m, l0, c+e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	if l2 != 2 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f != 0 {
		goto f
	}
	g = Fn59411(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = h
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	*I(p.Add(a, u(l0))) = 11206688
	if g != 0 {
		goto g
	}
	j = h
h:
	r = Fn59367(m, l0, g+j)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
c:
	e = 3672
	goto d
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = *I(p.Add(a, v(u(l1))+4))
	Fn59358(m, l0, y, z, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = 0
	w = Fn59375(m, l0, t, b, b, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
g:
	j = 3672
	goto h
}
func Fn59446(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, n, f, o, q, r, c, g, h, d, j, s, t, w, l i
	var x i
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 11206224 {
		goto b
	}
	n = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if f == n {
		goto c
	}
	o = *I(p.Add(a, k[60]))
	m.T0[f].(func(*base.Module, i, i))(m, o, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto e
	}
	g = c + -4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if h == 0 {
		goto f
	}
	d = h * 28
g:
	j = c + d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j+-16)), 0, 4)))
	if s == 0 {
		goto h
	}
	Fn59466(m, j+-28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto i
	}
h:
	l = d + -28
	if l != 0 {
		d = l
		goto g
	}
f:
	Fn60395(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	return l0
c:
	Fn9058(m, b)
	a = m.M
	goto b
d:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, j, k, l, c, n, o, g, q, d, r, s, t, e i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h < 1 {
		goto c
	}
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	return 0
a:
	return e
c:
	c = Fn60392(m, 44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	o = 0
	*B(p.Add(a, v(u(c))+12)) = b(o)
	g = 11274036
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l0
	*I(p.Add(a, v(u(c))+16)) = 11273896
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l0
	*I(p.Add(a, v(u(c))+24)) = 11274176
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(q)
	*I(p.Add(a, v(u(c))+32)) = g
	return c
b:
	return 0
d:
	*I(p.Add(a, u(l1))) = 7
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	m.T0[s].(func(*base.Module, i))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = d
	goto a
}
func Fn59807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, c i
	var F j
	b = 0
	d = m.G0
	if l1 == b {
		c = b
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if e == 0 {
		c = b
		goto b
	}
	Fn60173(m, 18525888)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+76))
	h = Fn60639(m, g, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if h == 0 {
		goto d
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	m.T0[D].(func(*base.Module, i))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 1
b:
	return c
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
c:
	q = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525912), 4)))))
	Fn8040(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn59889(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, e, f, g, a, h i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if u(l0) <= 1114111 {
				if u(l0) <= 919551 {
					f = i(*H(p.Add(b, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
					g = i(*H(p.Add(b, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+f<<1)), 11302144, 2))))
					a = g<<2 + l0&31
				} else {
					a = 13368
				}
			} else {
				a = 3596
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = i(*H(p.Add(b, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11302144, 2))))
			a = e<<2 + l0&31
		}
	} else {
		d = i(*H(p.Add(b, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
		a = d<<2 + l0&31
	}
	h = i(*H(p.Add(b, base.MemoryEA(m, v(u(a<<1)), 11302144, 2))))
	return h & 3
}
func Fn59890(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, e, f, g, a, h i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if u(l0) <= 1114111 {
				if u(l0) <= 919551 {
					f = i(*H(p.Add(b, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
					g = i(*H(p.Add(b, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+f<<1)), 11302144, 2))))
					a = g<<2 + l0&31
				} else {
					a = 13368
				}
			} else {
				a = 3596
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = i(*H(p.Add(b, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11302144, 2))))
			a = e<<2 + l0&31
		}
	} else {
		d = i(*H(p.Add(b, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
		a = d<<2 + l0&31
	}
	h = i(*H(p.Add(b, base.MemoryEA(m, v(u(a<<1)), 11302144, 2))))
	return h & 7
}
func Fn60012(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, j, b, g, o, q, k, c, e, l, n, h i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d <= f {
		goto c
	}
	j = 1
	b = f + j
	*I(p.Add(a, v(u(l0))+8)) = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+f<<(uint(j)%32))), 0, 2))))
	if o&64512 != 55296 {
		c = b
		goto b
	}
	if b == d {
		c = b
		goto b
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+b<<1)), 0, 2))))
	if q&64512 != 56320 {
		c = b
		goto b
	}
	k = f + 2
	*I(p.Add(a, v(u(l0))+8)) = k
	c = k
b:
	if d <= c {
		goto c
	}
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+c<<1)), 0, 2))))
	if e&64512 != 55296 {
		h = e
		goto a
	}
	l = c + 1
	if l == d {
		h = e
		goto a
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+l<<1)), 0, 2))))
	if n&64512 != 56320 {
		h = e
		goto a
	}
	return e<<10 + n + -56613888
a:
	return h
c:
	*I(p.Add(a, v(u(l0))+8)) = d
	h = 65535
	goto a
}
func Fn60165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, w, c, x, y, Q, b, k, R, z, S, d, l, A, B, T i
	var e, C, D, E, U, f, F, V, n, G, J, g, o, q, K, r i
	var W, X, L, N, s, O, P, h, Y i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	w = l3 - t + 1
	if w < l2 {
		goto c
	}
	c = w
d:
	x = l4 - t
	if x < c {
		goto e
	}
	y = 1
	Q = *I(p.Add(a, u(l0)))
	b = c
	k = c<<(uint(y)%32) + l1 + 2
f:
	R = *I(p.Add(a, v(u(l0))+20))
	z = 1
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+b<<(uint(z)%32))), 0, 2))))
	d = b + z
	l = k
	A = S
	B = d
g:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	e = A*37 + T
	C = B + 1
	if C < R+b {
		l = l + 2
		A = e
		B = C
		goto g
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, v(u(l0))+8))
	U = base.I32_rem_u_s(e, E+-1)
	f = U + 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+f<<2)), 0, 4)))
	if F != 0 {
		goto h
	}
	P = f
i:
	h = P ^ -1
b:
	if -1 < h {
		goto j
	}
	Y = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+(h^-1)<<2)), 0, 4))) = i(j(e<<(uint(Y)%32)) | j(d))
j:
	if d != x+y {
		b = d
		k = k + 2
		goto f
	}
e:
	return
c:
	c = l2
	goto d
h:
	V = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, v(u(l0))+20))
	G = 1
	J = *I(p.Add(a, v(u(l0))+16))
	g = f
	o = F
k:
	if o&(J^-1) != e<<(uint(V)%32) {
		goto a
	}
	if n < 1 {
		goto l
	}
	q = l1 + b<<(uint(G)%32)
	K = n + G
	r = l1 + -2 + o&J<<1
m:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if W != X {
		goto a
	}
	L = 2
	N = K + -1
	if N <= 1 {
		h = g
		goto b
	}
	q = q + L
	K = N
	r = r + L
	goto m
n:
	P = s
	goto i
a:
	s = base.I32_rem_s(g+f, E)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(D+s<<2)), 0, 4)))
	if O != 0 {
		g = s
		o = O
		goto k
	}
	goto n
l:
	if n == 0 {
		h = g
		goto b
	}
	goto a
	goto a
}
func Fn61150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, k, e, l, n, o, q, r, s, f i
	var t, w j
	if l1 != -1 {
		c = l1
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	c = g
a:
	if !(-1 < c) {
		h = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(h+496)), 0, 4))) = 124
		return -1
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8)))
	if base.I32_wrap_i64(j(v(t)>>(uint(base.I64_extend_i32_u(c))%64)))&1 != 0 {
		goto b
	}
	w = *J(p.Add(a, v(u(d))+24))
	k = m.G1
	if w == 0 {
		goto c
	}
	e = 124
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+496)), 0, 4))) = e
	return -1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	if l == c {
		goto e
	}
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+304)) = c
	o = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = o&1025 | 48
e:
	q = i(*B(p.Add(a, v(u(l0))+296)))
	if q&16 == 0 {
		goto f
	}
	r = Fn52085(m, l0+368, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if r != 0 {
		f = -1
		goto h
	}
f:
	f = c
h:
	return f
c:
	e = 137
	goto d
g:
	return 0
}
func Fn61568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, b, r, d, s, t, f, w, x, y, g, z, e, h, A i
	var C, c i
	var k, l, n, D, E, F j
	o = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if r != 1 {
		c = o
		goto a
	}
	d = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if s != 1 {
		goto c
	}
	t = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t+544)), 0, 4)))
	if f == 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		c = d
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 436, 1))))
	if w&1 != 0 {
		goto b
	}
	c = d
a:
	m.G0 = b + 16
	return c
b:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if x != 1 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if y != 1 {
		goto d
	}
	g = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	h = Fn9115(m, g, 1, e+8)
	a = m.M
	if h == g {
		goto e
	}
	A = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(A+28)), 0, 4))) = h
f:
	m.G0 = e + 16
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	F = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = E*1000000000 + F
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = C | 1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	c = l0
	goto a
c:
	if l1 == 0 {
		c = d
		goto a
	}
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	l = 1000000000
	n = base.I64_div_u_s(k, l)
	*J(p.Add(a, u(b))) = n
	D = k - n*l
	*U(p.Add(a, v(u(b))+8)) = u(D)
	goto f
}
func Fn61838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n*704
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn62066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n*1984
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn62545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, c, r, f, g, s, d, t, h, j, w, e, x, k, l i
	var n i
	_, _, _ = r, t, x
	base.MemoryCopy(m, l0, l1, i(160))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
	r = base.B2i32(u(c+-1) < 192)
	if u(c+-1) < 192 {
		f = c
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = f
	if u(c+-1) < 192 {
		g = q
	} else {
		g = 0
	}
	*I(p.Add(a, v(u(l0))+164)) = g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	t = base.B2i32(u(d+-1) < 192)
	if u(d+-1) < 192 {
		h = d
	} else {
		h = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = h
	if u(d+-1) < 192 {
		j = s
	} else {
		j = 0
	}
	*I(p.Add(a, v(u(l0))+172)) = j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 180, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	x = base.B2i32(u(e+-1) < 192)
	if u(e+-1) < 192 {
		k = e
	} else {
		k = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4))) = k
	if u(e+-1) < 192 {
		l = w
	} else {
		l = 0
	}
	*I(p.Add(a, v(u(l0))+180)) = l
	n = 188
	base.MemoryCopy(m, l0+n, l1+n, i(44))
	return l0
}
func Fn62591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, b, E, F, t, w, G, H, W, X, c, o, d, J, K, x i
	var y, L, N, Y, Z, e, q, f, O, P, z, A, Q, R, aa, ab i
	var g, r, h, S, T, C, D, U, V, ac, ad, j, s, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto e
	}
	b = 0
	E = base.B2i32(l2 == b)
	F = l0 + 49
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	w = i(*B(p.Add(a, v(u(l0))+48)))
	G = *I(p.Add(a, v(u(l0))+44))
	if G != 0 {
		goto o
	}
	H = E & w
	if l2 == b {
		o = H
		goto f
	}
	if w != 0 {
		o = H
		goto f
	}
	if t == l2 {
		goto p
	}
	d = 0
a:
	if d == 0 {
		l = b
		goto g
	}
	if n == 1 {
		goto e
	}
	J = base.B2i32(l4 == 0)
	K = l0 + 389
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4)))
	y = i(*B(p.Add(a, v(u(l0))+388)))
	L = *I(p.Add(a, v(u(l0))+384))
	if L != 0 {
		goto q
	}
	N = J & y
	if l4 == 0 {
		q = N
		goto h
	}
	if y != 0 {
		q = N
		goto h
	}
	if x == l4 {
		goto r
	}
	f = 0
b:
	if f == 0 {
		l = b
		goto g
	}
	if u(n) < 3 {
		goto e
	}
	O = base.B2i32(l6 == 0)
	P = l0 + 729
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1052, 4)))
	A = i(*B(p.Add(a, v(u(l0))+728)))
	Q = *I(p.Add(a, v(u(l0))+724))
	if Q != 0 {
		goto s
	}
	R = O & A
	if l6 == 0 {
		r = R
		goto i
	}
	if A != 0 {
		r = R
		goto i
	}
	if z == l6 {
		goto t
	}
	h = 0
c:
	if h == 0 {
		l = b
		goto g
	}
	if n == 3 {
		goto e
	}
	S = base.B2i32(l8 == 0)
	T = l0 + 1069
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1392, 4)))
	D = i(*B(p.Add(a, v(u(l0))+1068)))
	U = *I(p.Add(a, v(u(l0))+1064))
	if U != 0 {
		goto u
	}
	V = S & D
	if l8 == 0 {
		s = V
		goto j
	}
	if D != 0 {
		s = V
		goto j
	}
	if C == l8 {
		goto v
	}
	k = 0
d:
	if k == 0 {
		l = b
		goto g
	}
e:
	l = 1
g:
	return l
f:
	d = o
	goto a
o:
	if w == 0 {
		goto w
	}
	c = E ^ 1
k:
	switch G + -1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
		o = 0
		goto f
	}
p:
	W = Fn9479(m, l1, F, t)
	a = m.M
	d = base.B2i32(W == 0)
	goto a
w:
	if l2 == b {
		c = -1
		goto k
	}
	X = Fn9479(m, l1, F, t)
	a = m.M
	c = X
	goto k
z:
	o = base.B2i32(0 < c)
	goto f
A:
	d = i(u(c) >> 31)
	goto a
y:
	d = base.B2i32(c < 1)
	goto a
x:
	d = base.B2i32(-1 < c)
	goto a
h:
	f = q
	goto b
q:
	if y == 0 {
		goto B
	}
	e = J ^ 1
l:
	switch L + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		q = 0
		goto h
	}
r:
	Y = Fn9479(m, l3, K, x)
	a = m.M
	f = base.B2i32(Y == 0)
	goto b
B:
	if l4 == 0 {
		e = -1
		goto l
	}
	Z = Fn9479(m, l3, K, x)
	a = m.M
	e = Z
	goto l
E:
	q = base.B2i32(0 < e)
	goto h
F:
	f = i(u(e) >> 31)
	goto b
D:
	f = base.B2i32(e < 1)
	goto b
C:
	f = base.B2i32(-1 < e)
	goto b
i:
	h = r
	goto c
s:
	if A == 0 {
		goto G
	}
	g = O ^ 1
m:
	switch Q + -1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	default:
		r = 0
		goto i
	}
t:
	aa = Fn9479(m, l5, P, z)
	a = m.M
	h = base.B2i32(aa == 0)
	goto c
G:
	if l6 == 0 {
		g = -1
		goto m
	}
	ab = Fn9479(m, l5, P, z)
	a = m.M
	g = ab
	goto m
J:
	r = base.B2i32(0 < g)
	goto i
K:
	h = i(u(g) >> 31)
	goto c
I:
	h = base.B2i32(g < 1)
	goto c
H:
	h = base.B2i32(-1 < g)
	goto c
j:
	k = s
	goto d
u:
	if D == 0 {
		goto L
	}
	j = S ^ 1
n:
	switch U + -1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	default:
		s = 0
		goto j
	}
v:
	ac = Fn9479(m, l7, T, C)
	a = m.M
	k = base.B2i32(ac == 0)
	goto d
L:
	if l8 == 0 {
		j = -1
		goto n
	}
	ad = Fn9479(m, l7, T, C)
	a = m.M
	j = ad
	goto n
O:
	s = base.B2i32(0 < j)
	goto j
P:
	k = i(u(j) >> 31)
	goto d
N:
	k = base.B2i32(j < 1)
	goto d
M:
	k = base.B2i32(-1 < j)
	goto d
}
func Fn63857(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, d, n, f, o, q, g, r, s, t i
	var e, h j
	c = Fn9012(m, 297240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15051700
	*I(p.Add(a, u(c))) = 11568952
	*I(p.Add(a, v(u(c))+8)) = c + 297224
	d = c + 24
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544424
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 211240, 1))) = b(f)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 211244, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[61]))) = b(f)
	*B(p.Add(a, v(u(d))+v(k[62]))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 214452, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 296064, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[63]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[64]))), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[65]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[66]))), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[67]))), 0, 8))) = e
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = q
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296104, 4))) = g
	*I(p.Add(a, u(d))) = 11543960
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296188, 4))) = g
	h = 0
	*J(p.Add(a, v(u(c))+v(k[68]))) = h
	r = *I(p.Add(a, v(u(c))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 297216, 8))) = h
	*B(p.Add(a, v(u(c))+v(k[69]))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[70]))), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[71]))), 0, 4))) = g
	*B(p.Add(a, v(u(c))+v(k[72]))) = b(base.B2i32(t == 16))
	return c
}
func Fn64461(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, j, l, n, o, q, r, s, t, b, w, x, y, c i
	var z, d, A, C, e i
	_, _ = o, z
	f = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(23987712), 4)))))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17707736, 4)))
	if u(h) <= u(g) {
		goto d
	}
	j = 0
	l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, j, i(23987712), 4))), base.Ui32(l0)))
	n = *I(p.Add(a, k[73]))
	if u(l+l0) <= u(n) {
		e = 1
		goto a
	}
	o = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(23987712), 4))), base.Ui32(l0)))
d:
	q = 0
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(23987716), 4)))))
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 17707752, 1))))
	if s != 1 {
		goto b
	}
	t = *I(p.Add(a, k[74]))
	if u(t) <= u(r) {
		goto b
	}
	b = 0
	w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(23987716), 4))), base.Ui32(l0)))
	x = *I(p.Add(a, k[74]))
	y = i(*B(p.Add(a, k[75])))
	if y != 0 {
		goto e
	}
	c = b
f:
	if u(w+l0) <= u(c) {
		e = b
		goto a
	}
	z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(23987716), 4))), base.Ui32(l0)))
b:
	d = Fn9036(m, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 135
	Fn9040(m, d, 11578000, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return e
e:
	c = x
	goto f
c:
	return 0
}
func Fn64464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, n, o, e, f, b, g, q, r, s, t, w, c, x i
	var h j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	l = *I(p.Add(a, v(u(d))+4))
	if u((l1+3)&-4+k+4) <= u(l) {
		goto c
	}
	n = *I(p.Add(a, v(u(d))+8))
	if n != 0 {
		goto b
	}
	Fn64412(m, l0, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))))
	if v(h) < 9 {
		goto d
	}
	e = 536870912
e:
	f = (l1 + 23) & -4
	if u(f) < u(e) {
		goto f
	}
	b = f
g:
	g = Fn64461(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 1 {
		goto h
	}
	r = Fn64462(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 68719476736
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, u(c))) = g
	*I(p.Add(a, u(l0))) = c
	x = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = x + 1
c:
	return l0
a:
	return 0
h:
	t = Fn64463(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = t
	goto i
d:
	e = base.I32_wrap_i64(j(1048576) << (uint(h) % 64))
	goto e
f:
	b = e
	goto g
}
func Fn65179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, h, c, l, n, o, q, b, r, s, t, w, f, d, x i
	var y, j, z, A, C, D, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if u(g) <= u(e) {
		goto d
	}
	h = g - e
	if u(l2) < u(h) {
		goto e
	}
	c = h
f:
	if c == 0 {
		goto g
	}
	base.MemoryCopy(m, l1, e, c)
g:
	l = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, v(u(l0))+136)) = l + c
	return c
d:
	if 2047 < u(l2) {
		goto h
	}
	n = *I(p.Add(a, v(u(l0))+132))
	o = m.G4
i:
	q = *I(p.Add(a, u(l0)))
	b = Fn9084(m, q, n, 16384, 0)
	a = m.M
	if b != -1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if r != 6 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 1))))
	if s != 1 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+16))
	w = Fn65176(m, l0, 0, t)
	a = m.M
	if u(w+-1) < 4294967294 {
		goto i
	}
a:
	if u(b+-1) <= 4294967293 {
		goto j
	}
	return b
e:
	c = l2
	goto f
c:
	return k
h:
	x = m.G4
k:
	y = *I(p.Add(a, u(l0)))
	j = Fn9084(m, y, l1, l2, 0)
	a = m.M
	if j != -1 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if z != 6 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 1))))
	if A != 1 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+16))
	D = Fn65176(m, l0, 0, C)
	a = m.M
	if u(D+-1) < 4294967294 {
		goto k
	}
b:
	k = j
	goto c
j:
	f = *I(p.Add(a, v(u(l0))+132))
	if u(l2) < u(b) {
		goto l
	}
	d = b
m:
	if d == 0 {
		k = d
		goto c
	}
	base.MemoryCopy(m, l1, f, d)
	return d
l:
	*I(p.Add(a, v(u(l0))+140)) = f + b
	*I(p.Add(a, v(u(l0))+136)) = f + l2
	d = l2
	goto m
}
func Fn65230(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == g {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn65308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var q, G, J, e, g, d, af, ag, h, ah, K, L, ai, aj, ak, j i
	var N, O, P, Q, a, R, S, r, T, s, U, t, V, w, W, f i
	var x, X, y, z, al, Y, k, A, C, D, E, F, am, Z, aa, an i
	var ab, ao, ac, l, ad, ae, n, o, ap, aq i
	q = l1 + l2
	if l2 != 0 {
		goto h
	}
	n = l1
	o = l3
a:
	ap = Fn65360(m, l0, l1, n, q, o, l6)
	c = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	return ap
h:
	G = l4 + l5
	J = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = l1
	g = l3
	d = l4
i:
	if u(G) <= u(d) {
		n = e
		o = g
		goto a
	}
	if g == 0 {
		n = e
		o = g
		goto a
	}
	af = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ag = *I(p.Add(c, base.MemoryEA(m, v(u(af)), 4, 4)))
	h = m.T0[ag].(func(*base.Module, i, i, i) i)(m, l0, d, G)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if h == 0 {
		goto j
	}
	K = q - e
	L = -1
	switch h + L {
	case 0:
		goto k
	case 1:
		goto l
	default:
		w = 0
	case 3:
		goto m
	}
d:
	W = Fn65303(m, l0, d, h, 1)
	c = m.M
	if W != 0 {
		goto n
	}
	f = w
o:
	if u(f) < 65536 {
		y = f
		goto e
	}
	x = 255
	X = 10
	y = f&x + ((i(u(f)>>24)*X+i(u(f)>>16)&x)*126+i(u(f)>>8)&x)*X + -18464434
e:
	z = y
p:
	al = m.G0
	Y = al - 16
	if z == 0 {
		goto f
	}
	k = z
	A = 0
q:
	*B(p.Add(c, base.MemoryEA(m, v(u(Y+12+A)), 0, 1))) = b(k)
	C = A + 1
	if base.B2i32(u(k) < 256) == 0 {
		k = i(u(k) >> 8)
		A = C
		goto q
	}
	if K == 0 {
		goto f
	}
	D = e
	E = 0
r:
	F = E + -1
	am = i(*B(p.Add(c, base.MemoryEA(m, v(u(F+(Y+12+C))), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(D)), 0, 1))) = b(am)
	if C+E == 1 {
		goto s
	}
	Z = D + 1
	if u(Z) < u(e+K) {
		D = Z
		E = F
		goto r
	}
s:
	aa = 0 - F
t:
	l = e + aa
	ad = h
u:
	ae = g + -1
	if u(l) < u(q) {
		e = l
		g = ae
		d = d + ad
		goto i
	}
	n = l
	o = ae
	goto a
j:
	if J == 0 {
		ab = d
		goto v
	}
	an = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	ab = J + an
v:
	ao = i(*B(p.Add(c, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ao)
	ac = 1
	l = e + ac
	ad = ac
	goto u
c:
	return 0
b:
	if 32095 < u(a+-33088) {
		goto w
	}
	R = a & 255
	if 127 < u(R) {
		goto x
	}
	S = -64
y:
	t = (R+i(u(a)>>8)*190+S)<<1 + 12953588
g:
	V = i(*H(p.Add(c, base.MemoryEA(m, v(u(t)), 0, 2))))
	if V == 0 {
		w = a
		goto d
	}
	z = V | -6291456
	goto p
m:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = 24
	O = 65280
	P = 8
	Q = j<<(uint(N)%32) | j&O<<(uint(P)%32) | (i(u(j)>>(uint(P)%32))&O | i(u(j)>>(uint(N)%32)))
	if Q == -29753799 {
		y = L
		goto e
	}
	a = Q
	goto b
l:
	aj = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	ak = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 1))))
	a = aj<<8 | ak
	goto b
k:
	ai = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	a = ai
	goto b
w:
	if 16553210 < u(a+2126971592) {
		goto z
	}
	r = 255
	T = 10
	t = (a&r+((i(u(a)>>24)*T+i(u(a)>>16)&r)*126+i(u(a)>>8)&r)*T)<<1 + 9653212
	goto g
x:
	S = -65
	goto y
z:
	if 50796032 < u(a+1791851978) {
		w = a
		goto d
	}
	s = 255
	U = 10
	t = (a&s+((i(u(a)>>24)*U+i(u(a)>>16)&s)*126+i(u(a)>>8)&s)*U)<<1 + 9182300
	goto g
n:
	f = W
	goto o
f:
	aa = 0
	goto t
}
func Fn65356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, c, d, r, s, h, t, e, j, l, w, x, n, f, g i
	var o i
	q = m.G0
	b = q - 16
	m.G0 = b
	if u(l2) <= u(l1) {
		o = 0
		goto a
	}
	c = l1
	d = 0
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	h = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, c, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if h < 1 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(e) < 65536 {
		goto e
	}
d:
	f = c + 1
	g = d
f:
	if u(f) < u(l2) {
		c = f
		d = g
		goto b
	}
	o = g
a:
	m.G0 = b + 16
	return o
e:
	j = i(u(e)>>5) & 134217720
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 13440484, 4)))
	if l == 0 {
		goto g
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+e&255)), 0, 1))))
	n = w
h:
	f = c + h
	g = d + n + 1
	goto f
c:
	return 0
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[76]))), 0, 4)))
	n = x
	goto h
}
func Fn65623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, d, e, r, f, s, g, h, t, w, j, x, k, l, y i
	var n, z, A, o, B, c i
	q = m.G0
	b = q - 16
	m.G0 = b
	d = l1 + l2
	e = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if r != e {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	c = 3
	goto a
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	j = m.T0[w].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, l1, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if j < 1 {
		c = e
		goto a
	}
	k = l1
	l = j
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if 127 < u(y) {
		goto b
	}
	n = k + l
	z = *I(p.Add(a, v(u(l0))+108))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	o = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, n, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if 0 < o {
		k = n
		l = o
		goto f
	}
	c = e
	goto a
e:
	f = l1
g:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if s < 0 {
		goto b
	}
	g = 1
	h = f + g
	if u(d) <= u(h) {
		c = g
		goto a
	}
	f = h
	goto g
c:
	return 0
}
func Fn65652(m *base.Module, l0 int32) int32 {
	x := m.M
	var a, o, f, q, g, c, r, h, d, s, j, e, t, k, b, w i
	var l, n i
	a = *I(p.Add(x, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a&7 == 0 {
		goto b
	}
	if a&1 == 0 {
		goto c
	}
	return 0
d:
	return 32
a:
	*I(p.Add(x, u(l0))) = l
	return n
b:
	q = a & 65528
	if q != 0 {
		goto e
	}
	g = 16
f:
	if q != 0 {
		goto g
	}
	c = i(u(a) >> 16)
h:
	r = c & 255
	if r != 0 {
		goto i
	}
	h = g | 8
j:
	if r != 0 {
		goto k
	}
	d = i(u(c) >> 8)
l:
	s = d & 15
	if s != 0 {
		goto m
	}
	j = h | 4
n:
	if s != 0 {
		goto o
	}
	e = i(u(d) >> 4)
p:
	t = e & 3
	if t != 0 {
		goto q
	}
	k = j | 2
r:
	if t != 0 {
		goto s
	}
	b = i(u(e) >> 2)
t:
	if b&1 != 0 {
		l = b
		n = k
		goto a
	}
	if b == 0 {
		goto d
	}
	w = 1
	l = i(u(b) >> (uint(w) % 32))
	n = k + w
	goto a
c:
	o = 2
	if a&o == 0 {
		f = o
		goto u
	}
	f = 1
u:
	l = i(u(a) >> (uint(f) % 32))
	n = f
	goto a
e:
	g = 0
	goto f
g:
	c = a
	goto h
i:
	h = g
	goto j
k:
	d = c
	goto l
m:
	j = h
	goto n
o:
	e = d
	goto p
q:
	k = j
	goto r
s:
	b = e
	goto t
}
func Fn65701(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var l, n, o, q, r, c j
	var d, s, e, f, g, t, w, h, k, b i
	l = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	n = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	o = j(*B(p.Add(a, v(u(l0))+2)))
	q = j(*B(p.Add(a, v(u(l0))+1)))
	r = j(*B(p.Add(a, u(l0))))
	c = l<<8 | n | o<<16 | q<<24 | r<<32 + -549755813888
	if 6 < u(l1) {
		goto b
	}
	d = i(1) << (uint(l1) % 32)
	if d&6 != 0 {
		goto c
	}
	if d&24 != 0 {
		goto d
	}
	if i(1)<<(uint(l1)%32)&96 != 0 {
		goto e
	}
b:
	return c << 24
a:
	return c<<24 + base.I64_extend_i32_s(b)
e:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	w = i(*B(p.Add(a, v(u(l0))+6)))
	h = g&255<<16 | t | w<<8
	if g < 0 {
		goto f
	}
	k = h
g:
	b = k
	goto a
d:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 2))))
	f = 8
	b = base.I32_extend16_s(e<<(uint(f)%32)|i(u(e)>>(uint(f)%32))) * 100
	goto a
c:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	b = s * 10000
	goto a
f:
	k = h | -16777216
	goto g
}
func Fn65702(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var d, c, o, q, r, e, s, t, w j
	var x, f, g, k, y, z, l, n, A i
	d = 24
	c = l0 >> (uint(d) % 64)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(c)
	o = j(v(c) >> 8)
	*B(p.Add(a, v(u(l1))+3)) = b(o)
	q = j(v(c) >> 16)
	*B(p.Add(a, v(u(l1))+2)) = b(q)
	r = j(v(c) >> (uint(d) % 64))
	*B(p.Add(a, v(u(l1))+1)) = b(r)
	x = base.I32_wrap_i64(j(v(c)>>32)) ^ 128
	*B(p.Add(a, u(l1))) = b(x)
	if 6 < u(l2) {
		goto a
	}
	f = i(1) << (uint(l2) % 32)
	if f&6 != 0 {
		goto b
	}
	if f&24 != 0 {
		goto c
	}
	if i(1)<<(uint(l2)%32)&96 != 0 {
		e = base.I64_rem_s(l0, j(16777216))
		s = j(v(e) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))) = b(s)
		g = base.I32_wrap_i64(e)
		k = 8
		y = g<<(uint(k)%32) | i(u(g&65280)>>(uint(k)%32))
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 2))) = h(y)
		return
	}
a:
	return
c:
	w = base.I64_rem_s(l0, j(16777216))
	l = base.I32_div_s(base.I32_wrap_i64(w), i(100))
	n = 8
	A = l<<(uint(n)%32) | i(u(l&65280)>>(uint(n)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 2))) = h(A)
	goto a
b:
	t = base.I64_rem_s(l0, j(16777216))
	z = base.I32_div_s(base.I32_wrap_i64(t), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))) = b(z)
	return
}
func Fn65926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, j, A, B, k, l, n, o, e, q, f, c, C, D, r i
	var s, t, w, g, x, y, h, z i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	b = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, v(u(l0))+16))
	if j != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	if u(d) <= u(b) {
		c = b
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = d - b
	c = b
a:
	C = *I(p.Add(a, v(u(l0))+12))
	if C != 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if 7 < u(D) {
		goto f
	}
	r = 64
g:
	*I(p.Add(a, v(u(l0))+12)) = r
e:
	s = *I(p.Add(a, v(u(l0))+8))
	if s != 0 {
		h = s
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	w = 4
	if u(w) < u(t) {
		goto i
	}
	g = w
j:
	x = 8
	if u(g) < u(x) {
		goto k
	}
	y = x
l:
	h = y
h:
	if u(h) < u(c) {
		goto m
	}
	z = c
n:
	*I(p.Add(a, v(u(l0))+8)) = z
	return
b:
	n = d - l
	o = 6
	if u(o) < u(n) {
		goto o
	}
	e = o
p:
	q = 30
	if u(e) < u(q) {
		goto q
	}
	f = q
r:
	*I(p.Add(a, v(u(l0))+4)) = f
	c = f
	goto a
c:
	if b != 0 {
		c = b
		goto a
	}
	l = j
	goto b
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	B = base.I32_div_u_s(A, i(3))
	k = 7 - B
	*I(p.Add(a, v(u(l0))+16)) = k
	l = k
	goto b
o:
	e = n
	goto p
q:
	f = e
	goto r
f:
	r = 32
	goto g
i:
	g = t
	goto j
k:
	y = g
	goto l
m:
	z = h
	goto n
}
func Fn65938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, D, ag, n, o, q, E, b, ah, F, c, r, s, d, e, t i
	var ai, G, aj, ak, H, K, L, N, al, am, O, P, Q, R, S, T i
	var an, U, f, w, x, g, h, y, ao, V, ap, aq, W, X, Y, Z i
	var ar, aa, j, z, A, k, l, B, as, ab, at, au, ac, ad, ae, af i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if C == 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+4))
	if u(D) < u(C) {
		goto e
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = -1
	return
e:
	ag = *I(p.Add(a, u(l0)))
	n = ag + D*12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = *I(p.Add(a, v(u(l0))+8))
	E = o - q
	if u(o) < u(E) {
		goto f
	}
	b = E
g:
	if u(b) < u(l2) {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = -1
	ah = *I(p.Add(a, v(u(l0))+8))
	F = ah + l2
	if F == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+12))
	if u(r) < u(c) {
		goto i
	}
	s = r
j:
	d = c
	e = F
	t = c*12 + 8
k:
	if s != d {
		goto l
	}
	K = s
m:
	if K != r {
		goto n
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
n:
	return
h:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	am = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = am
	O = b + l1
	*I(p.Add(a, v(u(l0))+20)) = O
	P = q - o
	if u(q) < u(P) {
		goto o
	}
	Q = P
p:
	R = al - Q
	S = O + R
	*I(p.Add(a, v(u(l0))+24)) = S
	T = l2 + l1
	if u(S) <= u(T) {
		goto q
	}
	*I(p.Add(a, v(u(l0))+24)) = T
	an = *I(p.Add(a, v(u(l0))+8))
	U = an + l2
	if U == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+12))
	if u(w) < u(f) {
		goto r
	}
	x = w
s:
	g = f
	h = U
	y = f*12 + 8
t:
	if x != g {
		goto u
	}
	X = x
v:
	if X != w {
		goto w
	}
b:
	*I(p.Add(a, v(u(l0))+8)) = 0
w:
	return
f:
	b = 0
	goto g
i:
	s = c
	goto j
x:
	L = d + 1
	*I(p.Add(a, v(u(l0))+4)) = L
	N = e - H
	if N != 0 {
		d = L
		e = N
		t = t + 12
		goto k
	}
	goto a
l:
	ai = *I(p.Add(a, u(l0)))
	G = ai + t
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G+-4)), 0, 4)))
	H = aj + ak
	if u(H) <= u(e) {
		goto x
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	K = d
	goto m
o:
	Q = 0
	goto p
q:
	ar = *I(p.Add(a, v(u(l0))+8))
	aa = ar + (R + b)
	if aa == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+12))
	if u(z) < u(j) {
		goto y
	}
	A = z
z:
	k = j
	l = aa
	B = j*12 + 8
A:
	if A != k {
		goto B
	}
	ad = A
C:
	if ad != z {
		goto D
	}
c:
	*I(p.Add(a, v(u(l0))+8)) = 0
D:
	return
r:
	x = f
	goto s
E:
	Y = g + 1
	*I(p.Add(a, v(u(l0))+4)) = Y
	Z = h - W
	if Z != 0 {
		g = Y
		h = Z
		y = y + 12
		goto t
	}
	goto b
u:
	ao = *I(p.Add(a, u(l0)))
	V = ao + y
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(V+-4)), 0, 4)))
	W = ap + aq
	if u(W) <= u(h) {
		goto E
	}
	*I(p.Add(a, v(u(l0))+8)) = h
	X = g
	goto v
y:
	A = j
	goto z
F:
	ae = k + 1
	*I(p.Add(a, v(u(l0))+4)) = ae
	af = l - ac
	if af != 0 {
		k = ae
		l = af
		B = B + 12
		goto A
	}
	goto c
B:
	as = *I(p.Add(a, u(l0)))
	ab = as + B
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ab+-4)), 0, 4)))
	ac = at + au
	if u(ac) <= u(l) {
		goto F
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	ad = k
	goto C
}
func Fn66138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, d, b, e, f, B, g, h, c, k, l, n, o, q, r, s i
	var t, w, x, C, y, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = A + l0
	b = l1 + -1
	if 31 < u(b) {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+12))
	f = i(1) << (uint(b) % 32)
	if e&f == 0 {
		goto c
	}
	return 0
b:
	B = i(*H(p.Add(a, v(u(l0))+10)))
	g = B + l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(l1) < u(h) {
		goto a
	}
	c = g
	k = h
d:
	l = c + 6
	n = l1 - k
	o = i(u(n) >> 4)
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	if u(q) <= u(o) {
		goto e
	}
	r = n & 15
	s = i(1) << (uint(r) % 32)
	t = l + o<<2
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if s&w != 0 {
		goto a
	}
	x = 12
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 2))))
	return d + (r-base.I32_popcnt(i(j(s)+j(i(-1)))&w))*x + C*x
c:
	return d + (b-base.I32_popcnt(e&i(j(f)+j(i(-1)))))*12
a:
	return 0
e:
	y = l + q<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(z) <= u(l1) {
		c = y
		k = z
		goto d
	}
	goto a
	goto a
}
func Fn66356(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, d, k, l, n, o, q, r, s, b, t, w, x i
	var e, y, z j
	_ = w
	c = m.G0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = e
	f = base.AtomicLoad32_8u(m, i(0), i(23988360))
	if f&1 != 0 {
		goto b
	}
	g = Fn8947(m, 23988360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	d = Fn9012(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 23988356, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14735128
	Fn8949(m, 23988360)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 23988356, 4)))
	Fn66357(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
a:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, b, t-b)
	a = m.M
d:
	w = Fn66443(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
e:
	return 0
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 23988360)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
